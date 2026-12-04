package main

import (
	"fmt"
	"slices"
	"strings"
)

// addAfter returns body with each of rows inserted as an open item, in order,
// right after the one item under section whose text starts with prefix (ticked
// or not), indented as that item is. It returns body unchanged and an error
// when the prefix matches no item or several, or when a row's text is already
// under section or repeated in rows: row text is unique per heading.
func addAfter(body, section, prefix string, rows []string) (string, error) {
	items := parse(body)
	open, done := matchIn(items, section, prefix)
	matches := append(open, done...)
	switch {
	case len(matches) == 0:
		return body, fmt.Errorf("no item in %s starts with %q", where(section), prefix)
	case len(matches) > 1:
		return body, ambiguous("items", prefix, section, matches)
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
	indent := lines[at][:len(lines[at])-len(strings.TrimLeft(lines[at], " \t"))]
	cr := ""
	if strings.HasSuffix(lines[at], "\r") {
		cr = "\r"
	}
	added := make([]string, len(rows))
	for i, row := range rows {
		added[i] = indent + "- [ ] " + row + cr
	}
	return strings.Join(slices.Insert(lines, at+1, added...), "\n"), nil
}

// untick returns body with one ticked item under section unticked per prefix.
// Each prefix must match exactly one ticked item, and no two prefixes the same
// one, or untick returns body unchanged and an error.
func untick(body, section string, prefixes []string) (string, error) {
	items := parse(body)
	lines := strings.Split(body, "\n")
	named := map[int]string{}
	for _, p := range prefixes {
		open, done := matchIn(items, section, p)
		switch {
		case len(done) == 1:
			if err := nameOnce(named, done[0].line, p); err != nil {
				return body, err
			}
			lines[done[0].line] = setMark(lines[done[0].line], ' ')
		case len(done) > 1:
			return body, ambiguous("ticked items", p, section, done)
		case len(open) > 0:
			return body, fmt.Errorf("%q in %s is not ticked", p, where(section))
		default:
			return body, fmt.Errorf("no ticked item in %s starts with %q", where(section), p)
		}
	}
	return strings.Join(lines, "\n"), nil
}
