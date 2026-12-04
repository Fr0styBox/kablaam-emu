// Command tick ticks Test list items on a GitHub issue. It fetches the
// issue body fresh with gh, finds the items whose text starts with each
// prefix, checks that their tests pass, writes the body back, and prints the
// ticked count.
//
// Usage, from anywhere inside the repo:
//
//	go run ./cmd/tick -issue 25 -test TestBCC "not taken" "taken when C clear"
//	go run ./cmd/tick -issue 25 -test TestBCC     # list open items, tick nothing
//	go run ./cmd/tick -issue 25 -n "taken"        # dry run: check the match only
//	go run ./cmd/tick -issue 25 -test TestSingleStepTests -no-verify "SingleStepTests pass for JSR"
//
// -test names the bold heading the items sit under (TestBCC), without ** or
// backticks. Each prefix must match exactly one open item, or nothing is
// written. Item text often repeats across headings, so pass -test.
//
// Before writing, tick runs go test -short on the subtests of the -test func
// whose names start with each prefix (spaces as underscores, as t.Run names
// them). If any fails, is skipped, or matches no subtest, nothing is written.
// The package is the one whose tests define the func. If several do, it is the
// one whose _test.go files differ from origin/main (committed, in the working
// tree, or untracked), provided exactly one does; otherwise tick lists the
// candidates. -pkg ./nes/cpu names the package instead and always wins.
// -no-verify skips the run, for a row ticked after the fact, such as a
// SingleStepTests row after the full suite.
//
// Two edit modes change the Test list itself, through the same fetch-edit-write
// path. Both need -test and support -n; neither runs tests, so -pkg and
// -no-verify are refused with them. Flag misuse is reported before the issue
// is fetched.
//
//	go run ./cmd/tick -issue 25 -test TestBCC -add-after "not taken" "new row" "another row"
//	go run ./cmd/tick -issue 25 -test TestBCC -untick "not taken" "taken when C clear"
//
// -add-after takes the prefix of the one row to insert after (ticked or not);
// the new rows come after the flags and are added unticked, in order. It
// changes nothing, and says why, if the prefix matches no row or several, or if
// a new row's text is already under the heading. -untick takes the prefixes of
// ticked rows, each matching exactly one.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "tick:", err)
		os.Exit(1)
	}
}

// options are tick's parsed command line.
type options struct {
	issue    int
	section  string // -test
	dryRun   bool
	pkg      string
	noVerify bool
	addAfter *string // -add-after's prefix; nil when the flag is absent
	untick   bool
	args     []string // prefixes, or for -add-after the new rows
}

// parseArgs parses and checks tick's command line, so a misuse fails before
// the issue is fetched.
func parseArgs(args []string) (options, error) {
	var o options
	fs := flag.NewFlagSet("tick", flag.ContinueOnError)
	fs.IntVar(&o.issue, "issue", 0, "issue number (required)")
	fs.StringVar(&o.section, "test", "", "heading the items sit under, e.g. TestLDA")
	fs.BoolVar(&o.dryRun, "n", false, "dry run: report the match, run no tests, write nothing")
	fs.StringVar(&o.pkg, "pkg", "", "package that defines -test, e.g. ./nes/cpu (default: found by search, then by the branch's changed test files)")
	fs.BoolVar(&o.noVerify, "no-verify", false, "tick without running the rows' tests (rare: a row ticked after the fact)")
	addAfter := fs.String("add-after", "", "insert the rows after the -test row starting with this prefix, unticked")
	fs.BoolVar(&o.untick, "untick", false, "untick the rows instead of ticking them (no test run)")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "add-after" {
			o.addAfter = addAfter
		}
	})
	o.args = fs.Args()

	edit := o.addAfter != nil || o.untick
	switch {
	case o.issue <= 0:
		return o, errors.New("-issue is required")
	case o.addAfter != nil && o.untick:
		return o, errors.New("-add-after and -untick are separate edits; pass one")
	case o.addAfter != nil && *o.addAfter == "":
		return o, errors.New("-add-after needs the prefix of the row to insert after")
	case edit && o.section == "":
		return o, errors.New("-add-after and -untick need -test, the heading the rows sit under")
	case edit && (o.pkg != "" || o.noVerify):
		return o, errors.New("-pkg and -no-verify apply only to ticking; edits run no tests")
	case edit && len(o.args) == 0:
		return o, errors.New("no rows given; pass them after the flags")
	case !edit && len(o.args) > 0 && o.section == "" && !o.dryRun && !o.noVerify:
		return o, errors.New("-test names the test to run; pass it, or -no-verify")
	}
	return o, nil
}

func run(args []string) error {
	o, err := parseArgs(args)
	if err != nil {
		return err
	}
	n := strconv.Itoa(o.issue)
	out, err := runTool("", nil, "gh", "issue", "view", n, "--json", "body", "--jq", ".body")
	if err != nil {
		return err
	}
	body := strings.TrimSuffix(out, "\n")

	var newBody, note string
	switch {
	case o.addAfter != nil:
		newBody, err = addAfter(body, o.section, *o.addAfter, o.args)
		note = "; rows added"
	case o.untick:
		newBody, err = untick(body, o.section, o.args)
		note = "; rows unticked"
	case len(o.args) == 0:
		for _, text := range openItems(body, o.section) {
			fmt.Println("- [ ]", text)
		}
		done, total := count(body)
		fmt.Printf("#%s: %d/%d ticked\n", n, done, total)
		return nil
	default:
		newBody, err = tick(body, o.section, o.args)
		if err == nil && !o.dryRun && !o.noVerify {
			if err = verifyRows(o.pkg, o.section, o.args); err != nil {
				err = fmt.Errorf("nothing ticked:\n%w", err)
			}
		}
	}
	if err != nil {
		return err
	}

	if o.dryRun {
		note += " (dry run: nothing written)"
	} else if _, err := runTool("", strings.NewReader(newBody), "gh", "issue", "edit", n, "--body-file", "-"); err != nil {
		return err
	}
	for _, c := range changes(body, newBody) {
		fmt.Println(c)
	}
	done, total := count(newBody)
	fmt.Printf("#%s: %d/%d ticked%s\n", n, done, total, note)
	return nil
}

// verifyRows checks that the rows the prefixes name, under the heading
// section, pass. pkg, if empty, is the package whose tests define section.
func verifyRows(pkg, section string, prefixes []string) error {
	root, err := moduleRoot()
	if err != nil {
		return err
	}
	if pkg == "" {
		changed := func() ([]string, error) { return gitChangedFiles(root) }
		var inferred bool
		if pkg, inferred, err = findPackage(os.DirFS(root), section, changed); err != nil {
			return err
		}
		if inferred {
			fmt.Printf("%s is defined in several packages; using %s, whose _test.go files changed on this branch\n", section, pkg)
		}
	}
	return checkRows(root, pkg, section, prefixes)
}

// checkRows runs go test -short on pkg, from the module root, for the subtests
// of test that the prefixes name, and returns verify's verdict on the result.
func checkRows(root, pkg, test string, prefixes []string) error {
	cmd := exec.Command("go", "test", "-json", "-short", "-run", runPattern(test, prefixes), pkg)
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, runErr := cmd.Output() // a red row exits non-zero; verify judges it
	if err := verify(out, test, prefixes); err != nil {
		if msg := strings.TrimSpace(stderr.String()); runErr != nil && msg != "" {
			return fmt.Errorf("%w\ngo test: %s", err, msg)
		}
		return err
	}
	return nil
}

// moduleRoot returns the directory of the main module's go.mod.
func moduleRoot() (string, error) {
	out, err := exec.Command("go", "env", "GOMOD").Output()
	if err != nil {
		return "", fmt.Errorf("go env GOMOD: %w", err)
	}
	gomod := strings.TrimSpace(string(out))
	if gomod == "" || gomod == os.DevNull {
		return "", errors.New("not inside a Go module")
	}
	return filepath.Dir(gomod), nil
}

// runTool runs name with args in dir ("" for the current directory), feeding
// it stdin if not nil, and returns its stdout. On failure the error carries
// the command line and what the tool wrote to stderr.
func runTool(dir string, stdin io.Reader, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdin = stdin
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s %s: %v: %s", name, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// gitChangedFiles lists the files, relative to the repo root, that differ from
// origin/main as last fetched: committed on this branch, changed in the
// working tree, or new and untracked. It runs git in dir, which is the module
// root; that is the repo root too, so the paths and package dirs agree.
func gitChangedFiles(dir string) ([]string, error) {
	var files []string
	for _, args := range [][]string{
		{"diff", "--name-only", "origin/main...HEAD"},
		{"diff", "--name-only", "HEAD"},
		{"ls-files", "--others", "--exclude-standard"},
	} {
		out, err := runTool(dir, nil, "git", args...)
		if err != nil {
			return nil, err
		}
		files = append(files, splitPaths(out)...)
	}
	return files, nil
}

// splitPaths returns the paths git printed one a line, dropping blank lines
// and line endings. A path may hold spaces, so only newlines split.
func splitPaths(out string) []string {
	var paths []string
	for line := range strings.Lines(out) {
		if p := strings.TrimRight(line, "\r\n"); p != "" {
			paths = append(paths, p)
		}
	}
	return paths
}
