package main

import (
	"fmt"
	"strings"
)

// item is one checklist line of an issue body.
type item struct {
	line    int    // index into the body's lines
	section string // the bold heading above it, without ** or backticks
	text    string // the text after "- [ ] " or "- [x] "
	done    bool
}

// parse finds every checklist item in body. An item's section is the latest
// bold-only line above it (**`TestLDA`**) or Markdown heading (## Test list).
func parse(body string) []item {
	var items []item
	section := ""
	for i, raw := range strings.Split(body, "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case strings.HasPrefix(line, "#"):
			section = strings.TrimSpace(strings.TrimLeft(line, "#"))
		case len(line) > 4 && strings.HasPrefix(line, "**") && strings.HasSuffix(line, "**"):
			section = strings.Trim(line, "*`")
		case strings.HasPrefix(line, "- [ ] "):
			items = append(items, item{line: i, section: section, text: line[len("- [ ] "):]})
		case strings.HasPrefix(line, "- [x] "), strings.HasPrefix(line, "- [X] "):
			items = append(items, item{line: i, section: section, text: line[len("- [x] "):], done: true})
		}
	}
	return items
}

// matchIn returns the items whose text starts with prefix, compared literally,
// split into open and done. section, if not empty, limits the search to items
// under that heading.
func matchIn(items []item, section, prefix string) (open, done []item) {
	for _, it := range items {
		if (section == "" || it.section == section) && strings.HasPrefix(it.text, prefix) {
			if it.done {
				done = append(done, it)
			} else {
				open = append(open, it)
			}
		}
	}
	return open, done
}

// where names section in messages.
func where(section string) string {
	if section == "" {
		return "any section"
	}
	return section
}

// ambiguous is the error for a prefix that matches several items; kind names
// them ("open items"). It lists the matches so a longer prefix is easy to pick.
func ambiguous(kind, prefix, section string, matches []item) error {
	hint := "a longer prefix"
	if section == "" {
		hint = "-test or a longer prefix"
	}
	var names []string
	for _, it := range matches {
		names = append(names, fmt.Sprintf("  %s: %s", it.section, it.text))
	}
	return fmt.Errorf("%d %s match %q in %s; pass %s:\n%s",
		len(matches), kind, prefix, where(section), hint, strings.Join(names, "\n"))
}

// setMark returns line, a checklist line, with the character between its
// brackets replaced by mark: 'x' ticks it, ' ' unticks it.
func setMark(line string, mark byte) string {
	i := strings.Index(line, "- [") + len("- [")
	return line[:i] + string(mark) + line[i+1:]
}

// tick returns body with one open item ticked per prefix. An item matches a
// prefix when its text starts with it, compared literally; section, if not
// empty, limits the search to items under that heading. Each prefix must match
// exactly one open item, and no two prefixes the same one, or tick returns
// body unchanged and an error.
func tick(body, section string, prefixes []string) (string, error) {
	items := parse(body)
	lines := strings.Split(body, "\n")
	named := map[int]string{} // line -> the prefix that named it
	for _, p := range prefixes {
		open, done := matchIn(items, section, p)
		switch {
		case len(open) == 1:
			if err := nameOnce(named, open[0].line, p); err != nil {
				return body, err
			}
			lines[open[0].line] = setMark(lines[open[0].line], 'x')
		case len(open) > 1:
			return body, ambiguous("open items", p, section, open)
		case len(done) > 0:
			return body, fmt.Errorf("%q in %s is already ticked", p, where(section))
		default:
			return body, fmt.Errorf("no open item in %s starts with %q", where(section), p)
		}
	}
	return strings.Join(lines, "\n"), nil
}

// nameOnce records that prefix p names the item on line, and returns an error
// if an earlier prefix already named it.
func nameOnce(named map[int]string, line int, p string) error {
	if q, ok := named[line]; ok {
		if q == p {
			return fmt.Errorf("%q given twice", p)
		}
		return fmt.Errorf("%q and %q name the same item", q, p)
	}
	named[line] = p
	return nil
}

// count reports how many checklist items are ticked, out of all of them.
func count(body string) (done, total int) {
	for _, it := range parse(body) {
		total++
		if it.done {
			done++
		}
	}
	return done, total
}

// openItems lists the text of every open item, limited to section if it is
// not empty.
func openItems(body, section string) []string {
	var out []string
	for _, it := range parse(body) {
		if !it.done && (section == "" || it.section == section) {
			out = append(out, it.text)
		}
	}
	return out
}

// changes lists the items of after that are new since before or whose state
// changed, as "- [x] text (section)" or "- [ ] text (section)". Items are
// keyed by section and text, which are unique within a Test list heading.
func changes(before, after string) []string {
	type key struct{ section, text string }
	was := map[key]bool{}
	for _, it := range parse(before) {
		was[key{it.section, it.text}] = it.done
	}
	var out []string
	for _, it := range parse(after) {
		done, ok := was[key{it.section, it.text}]
		if ok && done == it.done {
			continue
		}
		mark := " "
		if it.done {
			mark = "x"
		}
		out = append(out, fmt.Sprintf("- [%s] %s (%s)", mark, it.text, it.section))
	}
	return out
}
