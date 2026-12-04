package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strings"
)

// subtestName returns prefix as t.Run names a subtest: spaces become
// underscores.
func subtestName(prefix string) string {
	return strings.ReplaceAll(prefix, " ", "_")
}

// runPattern builds the go test -run pattern that runs the subtests of test
// whose names start with one of prefixes. go test matches a pattern one
// slash-separated level at a time, so each prefix stops at its first slash;
// verify still checks the full prefix.
func runPattern(test string, prefixes []string) string {
	alts := make([]string, len(prefixes))
	for i, p := range prefixes {
		p, _, _ = strings.Cut(p, "/")
		alts[i] = regexp.QuoteMeta(subtestName(p))
	}
	return "^" + regexp.QuoteMeta(test) + "$/^(?:" + strings.Join(alts, "|") + ")"
}

// findPackage returns the package directory, as a ./-relative go test
// argument, whose _test.go files define the top-level func test. fsys is the
// module root; testdata and dot directories are skipped, as go test skips them.
// It is an error if no package defines test. If several do, changed (which may
// be nil) lists the files changed on the branch, and the package whose _test.go
// files changed is chosen, reported by inferred; see choosePackage.
func findPackage(fsys fs.FS, test string, changed func() ([]string, error)) (pkg string, inferred bool, err error) {
	decl := regexp.MustCompile(`(?m)^func ` + regexp.QuoteMeta(test) + `\(`)
	var dirs []string
	err = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != "." && (d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".")) {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, "_test.go") {
			return nil
		}
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		if decl.Match(data) {
			dir := "./" + path.Dir(p)
			if dir == "./." {
				dir = "."
			}
			if !slices.Contains(dirs, dir) {
				dirs = append(dirs, dir)
			}
		}
		return nil
	})
	if err != nil {
		return "", false, err
	}
	switch len(dirs) {
	case 0:
		return "", false, fmt.Errorf("no package defines %s; pass -pkg, or -no-verify", test)
	case 1:
		return dirs[0], false, nil
	}
	if changed == nil {
		return "", false, fmt.Errorf("%s is defined in %s; pass -pkg", test, joinDirs(dirs))
	}
	files, err := changed()
	if err != nil {
		return "", false, fmt.Errorf("%s is defined in %s; pass -pkg (could not infer from git: %v)", test, joinDirs(dirs), err)
	}
	pkg, err = choosePackage(test, dirs, files)
	return pkg, err == nil, err
}

// choosePackage picks, from the dirs that define test, the one with a changed
// _test.go file in it (not in a subdirectory). changed holds repo-root-relative
// paths as git prints them. It is an error unless exactly one dir qualifies;
// the error lists the candidates.
func choosePackage(test string, dirs, changed []string) (string, error) {
	var hit []string
	for _, dir := range dirs {
		want := strings.TrimPrefix(dir, "./")
		for _, f := range changed {
			f = strings.ReplaceAll(f, `\`, "/")
			if strings.HasSuffix(f, "_test.go") && path.Dir(f) == want {
				hit = append(hit, dir)
				break
			}
		}
	}
	switch len(hit) {
	case 1:
		return hit[0], nil
	case 0:
		return "", fmt.Errorf("%s is defined in %s; no _test.go file of them changed on this branch; pass -pkg", test, joinDirs(dirs))
	default:
		return "", fmt.Errorf("%s is defined in %s; _test.go files changed in %s; pass -pkg", test, joinDirs(dirs), joinDirs(hit))
	}
}

// joinDirs renders dirs as "a, b and c".
func joinDirs(dirs []string) string {
	if len(dirs) < 2 {
		return strings.Join(dirs, "")
	}
	return strings.Join(dirs[:len(dirs)-1], ", ") + " and " + dirs[len(dirs)-1]
}

// gitChangedFiles lists the files, relative to the repo root, that differ from
// origin/main: committed on this branch, changed in the working tree, or new
// and untracked. It runs git in dir.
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
		files = append(files, strings.Fields(string(out))...)
	}
	return files, nil
}

// testEvent is the part of a go test -json line that verify reads.
type testEvent struct {
	Action string // run, pass, fail, skip, build-output, build-fail, ...
	Test   string // full name, e.g. TestLDA/immediate_sets_Z
	Output string // a line of output, for output and build-output events
}

// verify reads go test -json output and checks that, for each prefix, the
// subtests of test whose names start with it ran, and that at least one
// passed and none failed. Lines that are not JSON events are ignored. A
// build failure is reported with the compiler's output; otherwise the error
// names every row that did not pass, one per line.
func verify(output []byte, test string, prefixes []string) error {
	var evs []testEvent
	var build strings.Builder
	buildFailed, parentSkipped := false, false
	for line := range bytes.Lines(output) {
		var ev testEvent
		if json.Unmarshal(line, &ev) != nil {
			continue
		}
		switch {
		case ev.Action == "build-output":
			build.WriteString(ev.Output)
		case ev.Action == "build-fail":
			buildFailed = true
		case ev.Test == test && ev.Action == "skip":
			parentSkipped = true
		}
		if ev.Test != "" {
			evs = append(evs, ev)
		}
	}
	if buildFailed {
		return fmt.Errorf("build failed:\n%s", strings.TrimSpace(build.String()))
	}
	var problems []error
	for _, p := range prefixes {
		name := test + "/" + subtestName(p)
		var passed, failed, skipped int
		for _, ev := range evs {
			if !strings.HasPrefix(ev.Test, name) {
				continue
			}
			switch ev.Action {
			case "pass":
				passed++
			case "fail":
				failed++
			case "skip":
				skipped++
			}
		}
		switch {
		case failed > 0:
			problems = append(problems, fmt.Errorf("%q failed", p))
		case passed > 0:
		case skipped > 0:
			problems = append(problems, fmt.Errorf("%q was skipped", p))
		case parentSkipped:
			problems = append(problems, fmt.Errorf("%q was skipped: %s skipped (slow tests skip under -short)", p, test))
		default:
			problems = append(problems, fmt.Errorf("%q matched no subtest of %s", p, test))
		}
	}
	return errors.Join(problems...) // nil when problems is empty
}
