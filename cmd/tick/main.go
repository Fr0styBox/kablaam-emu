// Command tick ticks Test list items on a GitHub issue. It fetches the
// issue body fresh with gh, ticks the items whose text starts with each
// prefix, writes the body back, and prints the ticked count.
//
// Usage, from anywhere inside the repo:
//
//	go run ./cmd/tick -issue 25 -test TestBCC "not taken" "taken when C clear"
//	go run ./cmd/tick -issue 25 -test TestBCC     # list open items, tick nothing
//	go run ./cmd/tick -issue 25 -n "taken"        # dry run: check the match only
//
// -test names the bold heading the items sit under (TestBCC, SingleStepTests),
// without ** or backticks. Each prefix must match exactly one open item, or
// nothing is written. Item text often repeats across headings, so pass -test.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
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
	dryRun := fs.Bool("n", false, "dry run: report the match, write nothing")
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
