package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// undocumented is an exported top-level name with no doc comment.
type undocumented struct {
	line int
	name string // "Name", or "Type.Method" for a method
}

func (u undocumented) String() string { return fmt.Sprintf("%d: %s", u.line, u.name) }

// missingDocs lists the exported top-level funcs, methods, types, consts and
// vars in f that have no doc comment, in source order. Methods count only on
// exported types. In a parenthesized group, a doc comment on the group
// covers every member, and a member's own doc or line comment covers it.
// Outside a group only a doc comment counts.
func missingDocs(fset *token.FileSet, f *ast.File) []undocumented {
	var us []undocumented
	add := func(id *ast.Ident, name string) {
		us = append(us, undocumented{fset.Position(id.Pos()).Line, name})
	}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Doc != nil || !d.Name.IsExported() {
				continue
			}
			if d.Recv == nil {
				add(d.Name, d.Name.Name)
				continue
			}
			recv := recvType(d.Recv.List[0].Type)
			if recv != nil && recv.IsExported() {
				add(d.Name, recv.Name+"."+d.Name.Name)
			}
		case *ast.GenDecl:
			if d.Doc != nil {
				continue // covers a single spec, or the whole group
			}
			grouped := d.Lparen.IsValid()
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if !s.Name.IsExported() || s.Doc != nil || grouped && s.Comment != nil {
						continue
					}
					add(s.Name, s.Name.Name)
				case *ast.ValueSpec:
					if s.Doc != nil || grouped && s.Comment != nil {
						continue
					}
					for _, id := range s.Names {
						if id.IsExported() {
							add(id, id.Name)
						}
					}
				}
			}
		}
	}
	return us
}

// recvType returns the type name in a method receiver such as T, *T or
// *G[E], or nil if it has none.
func recvType(expr ast.Expr) *ast.Ident {
	for {
		switch e := expr.(type) {
		case *ast.Ident:
			return e
		case *ast.StarExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		case *ast.ParenExpr:
			expr = e.X
		default:
			return nil
		}
	}
}

// runDocs prints file:line: Name for each exported name missing a doc comment
// in paths, or in the non-test Go files this branch changed since main if
// paths is empty. It reports false if it found any.
func runDocs(paths []string) (bool, error) {
	if len(paths) == 0 {
		var err error
		if paths, err = changedGoFiles(); err != nil {
			return false, err
		}
		if len(paths) == 0 {
			// Say so, or a check that had nothing to read looks like a pass.
			fmt.Println("no non-test Go files changed since main")
			return true, nil
		}
	}
	ok := true
	fset := token.NewFileSet()
	for _, path := range paths {
		f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return false, err
		}
		for _, m := range missingDocs(fset, f) {
			ok = false
			fmt.Printf("%s:%s\n", path, m)
		}
	}
	return ok, nil
}

// changedGoFiles lists the non-test .go files changed between main and HEAD
// that still exist, relative to the working directory. It reads committed
// changes only: a file not yet committed on the branch isn't listed.
func changedGoFiles() ([]string, error) {
	// --relative gives paths from the working directory, as the explicit
	// file arguments are, and leaves out files outside it.
	out, err := exec.Command("git", "diff", "--name-only", "--relative", "main...HEAD").Output()
	if err != nil {
		return nil, fmt.Errorf("git diff main...HEAD: %w", err)
	}
	var paths []string
	for _, path := range nonTestGoFiles(string(out)) {
		if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
			continue // deleted on this branch
		} else if err != nil {
			return nil, err
		}
		paths = append(paths, path)
	}
	return paths, nil
}

// nonTestGoFiles picks the non-test .go paths out of git's --name-only
// output, one slash-separated path per line, and returns them as OS paths.
func nonTestGoFiles(nameOnly string) []string {
	var paths []string
	for _, line := range strings.Split(nameOnly, "\n") {
		path := strings.TrimSpace(line)
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			continue
		}
		paths = append(paths, filepath.FromSlash(path))
	}
	return paths
}
