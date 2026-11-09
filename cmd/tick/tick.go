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

// tick returns body with one open item ticked per prefix. An item matches a
// prefix when its text starts with it, compared literally; section, if not
// empty, limits the search to items under that heading. Each prefix must match
// exactly one open item, or tick returns body unchanged and an error.
func tick(body, section string, prefixes []string) (string, error) {
	items := parse(body)
	lines := strings.Split(body, "\n")
	where := "any section"
	if section != "" {
		where = section
	}
	for _, p := range prefixes {
		var open, done []item
		for _, it := range items {
			if (section == "" || it.section == section) && strings.HasPrefix(it.text, p) {
				if it.done {
					done = append(done, it)
				} else {
					open = append(open, it)
				}
			}
		}
		switch {
		case len(open) == 1:
			l := open[0].line
			lines[l] = strings.Replace(lines[l], "- [ ] ", "- [x] ", 1)
		case len(open) > 1:
			var names []string
			for _, it := range open {
				names = append(names, fmt.Sprintf("  %s: %s", it.section, it.text))
			}
			return body, fmt.Errorf("%d open items match %q; pass -test or a longer prefix:\n%s",
				len(open), p, strings.Join(names, "\n"))
		case len(done) > 0:
			return body, fmt.Errorf("%q in %s is already ticked", p, where)
		default:
			return body, fmt.Errorf("no open item in %s starts with %q", where, p)
		}
	}
	return strings.Join(lines, "\n"), nil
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
