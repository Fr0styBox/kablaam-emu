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
// path. Both need -test and support -n; neither runs tests.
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

func run(args []string) error {
	fs := flag.NewFlagSet("tick", flag.ContinueOnError)
	issue := fs.Int("issue", 0, "issue number (required)")
	section := fs.String("test", "", "heading the items sit under, e.g. TestLDA")
	dryRun := fs.Bool("n", false, "dry run: report the match, run no tests, write nothing")
	pkg := fs.String("pkg", "", "package that defines -test, e.g. ./nes/cpu (default: found by search, then by the branch's changed test files)")
	noVerify := fs.Bool("no-verify", false, "tick without running the rows' tests (rare: a row ticked after the fact)")
	addPrefix := fs.String("add-after", "", "insert the rows after the -test row starting with this prefix, unticked")
	untickRows := fs.Bool("untick", false, "untick the rows instead of ticking them (no test run)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *issue <= 0 {
		return errors.New("-issue is required")
	}
	n := strconv.Itoa(*issue)

	out, err := gh(nil, "issue", "view", n, "--json", "body", "--jq", ".body")
	if err != nil {
		return err
	}
	body := strings.TrimSuffix(out, "\n")

	if *addPrefix != "" || *untickRows {
		return runEdit(n, body, *section, *addPrefix, *untickRows, *dryRun, fs.Args())
	}

	prefixes := fs.Args()
	if len(prefixes) == 0 {
		for _, text := range openItems(body, *section) {
			fmt.Println("- [ ]", text)
		}
		done, total := count(body)
		fmt.Printf("#%s: %d/%d ticked\n", n, done, total)
		return nil
	}

	newBody, err := tick(body, *section, prefixes)
	if err != nil {
		return err
	}
	if !*dryRun && !*noVerify {
		if err := verifyRows(*pkg, *section, prefixes); err != nil {
			return fmt.Errorf("nothing ticked:\n%w", err)
		}
	}
	if !*dryRun {
		if _, err := gh(strings.NewReader(newBody), "issue", "edit", n, "--body-file", "-"); err != nil {
			return err
		}
	}
	before := parse(body)
	for i, it := range parse(newBody) {
		if it.done != before[i].done {
			fmt.Printf("- [x] %s (%s)\n", it.text, it.section)
		}
	}
	done, total := count(newBody)
	verb := "ticked"
	if *dryRun {
		verb = "would be ticked (dry run)"
	}
	fmt.Printf("#%s: %d/%d %s\n", n, done, total, verb)
	return nil
}

// verifyRows checks that the rows the prefixes name, under the heading
// section, pass. pkg, if empty, is the package whose tests define section.
func verifyRows(pkg, section string, prefixes []string) error {
	if section == "" {
		return errors.New("-test names the test to run; pass it, or -no-verify")
	}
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

// gh runs the GitHub CLI and returns its stdout.
func gh(stdin *strings.Reader, args ...string) (string, error) {
	cmd := exec.Command("gh", args...)
	if stdin != nil {
		cmd.Stdin = stdin
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("gh %s: %v: %s", strings.Join(args[:2], " "), err, strings.TrimSpace(stderr.String()))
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
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
		}
		// One path a line: a path may hold spaces, so don't split on them.
		for line := range strings.Lines(string(out)) {
			if f := strings.TrimRight(line, "\r\n"); f != "" {
				files = append(files, f)
			}
		}
	}
	return files, nil
}
