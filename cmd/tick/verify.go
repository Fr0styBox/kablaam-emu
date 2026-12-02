package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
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
// It is an error if no package or more than one defines test.
func findPackage(fsys fs.FS, test string) (string, error) {
	decl := regexp.MustCompile(`(?m)^func ` + regexp.QuoteMeta(test) + `\(`)
	var dirs []string
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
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
		return "", err
	}
	switch len(dirs) {
	case 0:
		return "", fmt.Errorf("no package defines %s; pass -pkg, or -no-verify", test)
	case 1:
		return dirs[0], nil
	default:
		return "", fmt.Errorf("%s is defined in %s; pass -pkg", test, strings.Join(dirs, " and "))
	}
}

// testEvent is the part of a go test -json line that verify reads.
type testEvent struct {
	Action string // run, pass, fail, skip, output, ...
	Test   string // full name, e.g. TestLDA/immediate_sets_Z
}

// verify reads go test -json output and checks that, for each prefix, the
// subtests of test whose names start with it ran, and that at least one
// passed and none failed. Lines that are not JSON events are ignored. The
// error names every row that did not pass, one per line.
func verify(output []byte, test string, prefixes []string) error {
	var evs []testEvent
	parentSkipped := false
	for line := range bytes.Lines(output) {
		var ev testEvent
		if json.Unmarshal(line, &ev) == nil && ev.Test != "" {
			evs = append(evs, ev)
			if ev.Test == test && ev.Action == "skip" {
				parentSkipped = true
			}
		}
	}
	var problems []string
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
			problems = append(problems, fmt.Sprintf("%q failed", p))
		case passed > 0:
		case skipped > 0:
			problems = append(problems, fmt.Sprintf("%q was skipped", p))
		case parentSkipped:
			problems = append(problems, fmt.Sprintf("%q was skipped: %s skipped (slow tests skip under -short)", p, test))
		default:
			problems = append(problems, fmt.Sprintf("%q matched no subtest of %s", p, test))
		}
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "\n"))
	}
	return nil
}
