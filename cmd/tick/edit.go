package main

import (
	"errors"
	"fmt"
	"strings"
)

// matchIn returns the items under section whose text starts with prefix,
// compared literally and limited to those with the given done state.
func matchIn(items []item, section, prefix string, done bool) []item {
	var out []item
	for _, it := range items {
		if it.section == section && it.done == done && strings.HasPrefix(it.text, prefix) {
			out = append(out, it)
		}
	}
	return out
}

// addAfter returns body with each of rows inserted as an open item, in order,
// right after the one item under section whose text starts with prefix (ticked
// or not). It returns body unchanged and an error when the prefix matches no
// item or several, or when a row's text is already under section or repeated
// in rows: row text is unique per heading.
func addAfter(body, section, prefix string, rows []string) (string, error) {
	if section == "" {
		return body, errors.New("-add-after needs -test, the heading to add under")
	}
	if len(rows) == 0 {
		return body, errors.New("no rows to add; pass them after the flags")
	}
	items := parse(body)
	var matches []item
	for _, done := range []bool{false, true} {
		matches = append(matches, matchIn(items, section, prefix, done)...)
	}
	switch {
	case len(matches) == 0:
		return body, fmt.Errorf("no item in %s starts with %q", section, prefix)
	case len(matches) > 1:
		var names []string
		for _, it := range matches {
			names = append(names, "  "+it.text)
		}
		return body, fmt.Errorf("%d items match %q in %s; pass a longer prefix:\n%s",
			len(matches), prefix, section, strings.Join(names, "\n"))
	}
	existing := map[string]bool{}
	for _, it := range items {
		if it.section == section {
			existing[it.text] = true
		}
	}
	given := map[string]bool{}
	for _, row := range rows {
		if existing[row] {
			return body, fmt.Errorf("row %q is already under %s", row, section)
		}
		if given[row] {
			return body, fmt.Errorf("row %q given twice", row)
		}
		given[row] = true
	}

	lines := strings.Split(body, "\n")
	at := matches[0].line
	cr := ""
	if strings.HasSuffix(lines[at], "\r") {
		cr = "\r"
	}
	added := make([]string, len(rows))
	for i, row := range rows {
		added[i] = "- [ ] " + row + cr
	}
	lines = append(lines[:at+1], append(added, lines[at+1:]...)...)
	return strings.Join(lines, "\n"), nil
}

// untick returns body with one ticked item under section unticked per prefix.
// Each prefix must match exactly one ticked item, or untick returns body
// unchanged and an error.
func untick(body, section string, prefixes []string) (string, error) {
	if section == "" {
		return body, errors.New("-untick needs -test, the heading the rows sit under")
	}
	if len(prefixes) == 0 {
		return body, errors.New("no rows to untick; pass their prefixes after the flags")
	}
	items := parse(body)
	lines := strings.Split(body, "\n")
	for _, p := range prefixes {
		done := matchIn(items, section, p, true)
		switch {
		case len(done) == 1:
			l := done[0].line
			lines[l] = strings.Replace(lines[l], "- [x] ", "- [ ] ", 1)
			lines[l] = strings.Replace(lines[l], "- [X] ", "- [ ] ", 1)
		case len(done) > 1:
			var names []string
			for _, it := range done {
				names = append(names, "  "+it.text)
			}
			return body, fmt.Errorf("%d ticked items match %q in %s; pass a longer prefix:\n%s",
				len(done), p, section, strings.Join(names, "\n"))
		case len(matchIn(items, section, p, false)) > 0:
			return body, fmt.Errorf("%q in %s is not ticked", p, section)
		default:
			return body, fmt.Errorf("no ticked item in %s starts with %q", section, p)
		}
	}
	return strings.Join(lines, "\n"), nil
}

// runEdit applies -add-after or -untick to body, writes the result back unless
// dryRun, and reports what changed.
func runEdit(n, body, section, addPrefix string, doUntick, dryRun bool, args []string) error {
	var newBody string
	var err error
	verb := "added"
	switch {
	case addPrefix != "" && doUntick:
		return errors.New("-add-after and -untick are separate edits; pass one")
	case addPrefix != "":
		newBody, err = addAfter(body, section, addPrefix, args)
	default:
		verb = "unticked"
		newBody, err = untick(body, section, args)
	}
	if err != nil {
		return err
	}
	if dryRun {
		verb = "would be " + verb + " (dry run)"
	} else if _, err := gh(strings.NewReader(newBody), "issue", "edit", n, "--body-file", "-"); err != nil {
		return err
	}
	if doUntick {
		before := parse(body)
		for i, it := range parse(newBody) {
			if it.done != before[i].done {
				fmt.Printf("- [ ] %s (%s)\n", it.text, it.section)
			}
		}
	} else {
		for _, row := range args {
			fmt.Printf("- [ ] %s (%s)\n", row, section)
		}
	}
	done, total := count(newBody)
	fmt.Printf("#%s: %d/%d ticked; rows %s\n", n, done, total, verb)
	return nil
}
