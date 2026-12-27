// Command growth builds docs/atlas/growth.html, the animated build history.
// It reads the commits from git and the layout from growth.json, and puts both
// into page.html with the fonts, so the result is one file that works offline.
//
// Run it from the repository root:
//
//	go run ./docs/atlas/src/growth
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const (
	dir     = "docs/atlas/src/growth/"
	fontDir = "internal/widget/fonts/"
	output  = "docs/atlas/growth.html"
)

// block is one part of the drawing. Files lists the path prefixes it counts.
// A prefix that starts with "test:" counts only _test.go files, and any other
// prefix counts everything except them.
type block struct {
	ID    string   `json:"id"`
	Files []string `json:"files"`
}

// layout holds the parts of growth.json this command needs. The page gets the
// whole file.
type layout struct {
	Blocks  []block  `json:"blocks"`
	Ignore  []string `json:"ignore"`
	Moments []struct {
		Commit string `json:"commit"`
	} `json:"moments"`
	Milestones []struct {
		Last string `json:"last"`
	} `json:"milestones"`
	Wires []struct {
		Commit string `json:"commit"`
	} `json:"wires"`
}

// change is the lines one commit added to and deleted from a block.
type change struct {
	block, added, deleted int
}

type commit struct {
	hash, date, subject string
	changes             []change
}

// MarshalJSON writes a commit as an array, which keeps the page small.
func (c commit) MarshalJSON() ([]byte, error) {
	changes := make([][3]int, len(c.changes))
	for i, ch := range c.changes {
		changes[i] = [3]int{ch.block, ch.added, ch.deleted}
	}
	return json.Marshal([]any{c.hash, c.date, c.subject, changes})
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("growth: ")
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	raw, err := os.ReadFile(dir + "growth.json")
	if err != nil {
		return err
	}
	var l layout
	if err := json.Unmarshal(raw, &l); err != nil {
		return fmt.Errorf("growth.json: %w", err)
	}

	// The subject can hold any character, so it goes last on the line.
	history, err := exec.Command("git", "log", "--no-merges", "--reverse", "--no-renames",
		"--numstat", "--date=format:%Y-%m-%d", "--format=format:@%h %ad %s").Output()
	if err != nil {
		return fmt.Errorf("git log: %w", err)
	}
	commits, err := parseHistory(string(history), l)
	if err != nil {
		return err
	}
	if err := checkCommits(l, commits); err != nil {
		return err
	}

	page, err := os.ReadFile(dir + "page.html")
	if err != nil {
		return err
	}
	history, err = json.Marshal(commits)
	if err != nil {
		return err
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, raw); err != nil {
		return err
	}
	// json.Marshal escapes <, but growth.json is copied as it is.
	html := strings.Replace(string(page), "/*LAYOUT*/", strings.ReplaceAll(compact.String(), "<", `\u003c`), 1)
	html = strings.Replace(html, "/*COMMITS*/", string(history), 1)
	for mark, file := range map[string]string{
		"/*FONT-TEXT*/": "AtkinsonHyperlegibleNext-wght.ttf",
		"/*FONT-OSD*/":  "DepartureMono-Regular.otf",
	} {
		font, err := os.ReadFile(fontDir + file)
		if err != nil {
			return err
		}
		html = strings.Replace(html, mark, base64.StdEncoding.EncodeToString(font), 1)
	}
	if err := os.WriteFile(output, []byte(html), 0o644); err != nil {
		return err
	}
	fmt.Printf("%s: %d commits, %d parts\n", output, len(commits), len(l.Blocks))
	return nil
}

// parseHistory reads git's --numstat output. It fails on a file that no block
// counts and the layout doesn't ignore, so a new package can't go missing from
// the drawing.
func parseHistory(history string, l layout) ([]commit, error) {
	var commits []commit
	for line := range strings.Lines(history) {
		line = strings.TrimSpace(line)
		if head, ok := strings.CutPrefix(line, "@"); ok {
			f := strings.SplitN(head, " ", 3)
			if len(f) != 3 {
				return nil, fmt.Errorf("commit line %q: want hash, date and subject", line)
			}
			commits = append(commits, commit{hash: f[0], date: f[1], subject: f[2]})
			continue
		}
		if line == "" {
			continue
		}
		f := strings.SplitN(line, "\t", 3)
		if len(f) != 3 || len(commits) == 0 {
			return nil, fmt.Errorf("unexpected git output %q", line)
		}
		added, errAdded := strconv.Atoi(f[0])
		deleted, errDeleted := strconv.Atoi(f[1])
		if errAdded != nil || errDeleted != nil {
			continue // git writes "-" for a binary file
		}
		b, ok := l.find(f[2])
		if !ok {
			return nil, fmt.Errorf("%s: no block counts it, add it to growth.json", f[2])
		}
		if b >= 0 {
			commits[len(commits)-1].add(change{b, added, deleted})
		}
	}
	return commits, nil
}

// find returns the index of the block with the longest prefix that matches
// path, or -1 if the layout ignores the path.
func (l layout) find(path string) (index int, ok bool) {
	longest := -1
	match := func(prefix string, i int) {
		if len(prefix) > longest && strings.HasPrefix(path, prefix) {
			longest, index, ok = len(prefix), i, true
		}
	}
	for _, prefix := range l.Ignore {
		match(prefix, -1)
	}
	for i, b := range l.Blocks {
		for _, prefix := range b.Files {
			prefix, wantTest := strings.CutPrefix(prefix, "test:")
			if wantTest == strings.HasSuffix(path, "_test.go") {
				match(prefix, i)
			}
		}
	}
	return index, ok
}

// add merges ch into the commit's change for the same block, if it has one.
func (c *commit) add(ch change) {
	for i := range c.changes {
		if c.changes[i].block == ch.block {
			c.changes[i].added += ch.added
			c.changes[i].deleted += ch.deleted
			return
		}
	}
	c.changes = append(c.changes, ch)
}

// checkCommits checks that every commit growth.json names is in the history.
func checkCommits(l layout, commits []commit) error {
	known := make(map[string]bool, len(commits))
	for _, c := range commits {
		known[c.hash] = true
	}
	var named []string
	for _, m := range l.Moments {
		named = append(named, m.Commit)
	}
	for _, m := range l.Milestones {
		named = append(named, m.Last)
	}
	for _, w := range l.Wires {
		named = append(named, w.Commit)
	}
	for _, hash := range named {
		if !known[hash] {
			return fmt.Errorf("growth.json names commit %q, which is not in the history", hash)
		}
	}
	return nil
}
