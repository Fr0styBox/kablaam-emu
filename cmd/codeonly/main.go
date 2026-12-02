// Command codeonly checks that edits to Go files changed only comments and
// layout. It compares each file's tokens, with comments skipped, against the
// same file at a git revision, and exits 1 if any code token differs.
//
// Usage, from anywhere inside the repo:
//
//	go run ./cmd/codeonly [-base rev] file.go...
//
// The base defaults to HEAD, so after a comment pass on uncommitted changes
// it checks the working copy against the last commit.
//
// With -docs it instead lists exported top-level names that have no doc
// comment, as file:line: Name, and exits 1 if there are any:
//
//	go run ./cmd/codeonly -docs [file.go...]
//
// With no files it checks the non-test Go files changed since main
// (git diff main...HEAD). The wrap-up's comment pass runs it; pre-commit and
// CI don't, because mid-loop Core commits have no comments yet.
package main

import (
	"flag"
	"fmt"
	"go/scanner"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	ok, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "codeonly:", err)
		os.Exit(2)
	}
	if !ok {
		os.Exit(1)
	}
}

// run compares each file named in args with its base revision, or with
// -docs hands them to runDocs. It reports false if any file's code differs.
func run(args []string) (bool, error) {
	fs := flag.NewFlagSet("codeonly", flag.ContinueOnError)
	base := fs.String("base", "HEAD", "git revision to compare against")
	docs := fs.Bool("docs", false, "list exported names without a doc comment instead")
	if err := fs.Parse(args); err != nil {
		return false, err
	}
	if *docs {
		baseSet := false
		fs.Visit(func(f *flag.Flag) { baseSet = baseSet || f.Name == "base" })
		if baseSet {
			return false, fmt.Errorf("-base doesn't apply to -docs, which always diffs against main")
		}
		return runDocs(fs.Args())
	}
	if fs.NArg() == 0 {
		return false, fmt.Errorf("no files given")
	}

	allSame := true
	for _, path := range fs.Args() {
		work, err := os.ReadFile(path)
		if err != nil {
			return false, err
		}
		// "rev:./path" makes git resolve path against the working directory,
		// not the repo root.
		old, err := exec.Command("git", "show", *base+":./"+filepath.ToSlash(path)).Output()
		if err != nil {
			return false, fmt.Errorf("git show %s:%s: %w", *base, path, err)
		}
		d, err := compare(old, work)
		if err != nil {
			return false, fmt.Errorf("%s: %w", path, err)
		}
		if d == nil {
			fmt.Printf("%s: code unchanged since %s\n", path, *base)
			continue
		}
		allSame = false
		fmt.Printf("%s: code differs from %s\n  %s line %d: %s\n  working line %d: %s\n",
			path, *base, *base, d.baseLine, d.baseTok, d.workLine, d.workTok)
	}
	return allSame, nil
}

// tok is one code token and the line it starts on.
type tok struct {
	text string
	line int
}

// difference is the first pair of tokens that differ between two versions.
type difference struct {
	baseLine, workLine int
	baseTok, workTok   string
}

// compare returns the first code difference between base and work, or nil if
// they differ only in comments and layout.
func compare(base, work []byte) (*difference, error) {
	b, err := tokens(base)
	if err != nil {
		return nil, fmt.Errorf("base: %w", err)
	}
	w, err := tokens(work)
	if err != nil {
		return nil, fmt.Errorf("working copy: %w", err)
	}
	for i := 0; i < len(b) || i < len(w); i++ {
		bt, wt := at(b, i), at(w, i)
		if bt.text != wt.text {
			return &difference{bt.line, wt.line, bt.text, wt.text}, nil
		}
	}
	return nil, nil
}

// at returns ts[i], or an end-of-file marker past the end.
func at(ts []tok, i int) tok {
	if i < len(ts) {
		return ts[i]
	}
	return tok{text: "end of file"}
}

// tokens scans src without comments. The scanner still inserts the
// semicolons Go's grammar implies at line ends, and a line-ending comment
// doesn't change where they go, so comment edits leave the sequence alone.
func tokens(src []byte) ([]tok, error) {
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(src))
	var errs scanner.ErrorList
	var s scanner.Scanner
	s.Init(file, src, errs.Add, 0) // mode 0: comments are skipped
	var ts []tok
	for {
		pos, t, lit := s.Scan()
		if t == token.EOF {
			break
		}
		text := t.String()
		if lit != "" {
			text = lit
		}
		if t == token.SEMICOLON {
			text = ";" // implied semicolons have lit "\n"; explicit ones ";"
		}
		ts = append(ts, tok{text, file.Line(pos)})
	}
	if errs.Len() > 0 {
		return nil, errs.Err()
	}
	return ts, nil
}
