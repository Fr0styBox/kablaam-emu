package main

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"testing"
)

func TestMissingDocs(t *testing.T) {
	tests := []struct {
		name string
		src  string // the body of a file after "package p"
		want []string
	}{
		{
			name: "documented func",
			src: `
// F does nothing.
func F() {}
`,
		},
		{
			name: "undocumented func",
			src: `
func F() {}
`,
			want: []string{"3: F"},
		},
		{
			name: "unexported names ignored",
			src: `
func f() {}

type t int

const c = 1

var v int
`,
		},
		{
			name: "method",
			src: `
// T is a type.
type T int

func (T) M() {}

func (t *T) N() {}

// O is documented.
func (T) O() {}
`,
			want: []string{"6: T.M", "8: T.N"},
		},
		{
			name: "method on generic type",
			src: `
// G is a type.
type G[E any] struct{}

func (g *G[E]) M() {}
`,
			want: []string{"6: G.M"},
		},
		{
			name: "exported method on unexported type ignored",
			src: `
type t int

func (t) M() {}
`,
		},
		{
			name: "undocumented type, const and var",
			src: `
type T int

const C = 1

var V, W int
`,
			want: []string{"3: T", "5: C", "7: V", "7: W"},
		},
		{
			name: "grouped const with a group comment",
			src: `
// Colours.
const (
	Red = iota
	Green
)
`,
		},
		{
			name: "grouped const without a group comment",
			src: `
const (
	// Red is documented.
	Red = iota
	Green
	blue
)
`,
			want: []string{"6: Green"},
		},
		{
			name: "grouped const with line comments",
			src: `
const (
	Red   = iota // the first
	Green        // the second
	Blue
)
`,
			want: []string{"6: Blue"},
		},
		{
			name: "grouped var with a group comment",
			src: `
// Errors.
var (
	ErrA = 1
	ErrB = 2
)
`,
		},
		{
			name: "line comment outside a group doesn't count",
			src: `
type T int // a type

const C = 1 // a constant
`,
			want: []string{"3: T", "5: C"},
		},
		{
			name: "receivers with type parameters and parentheses",
			src: `
// P is a type.
type P[K comparable, V any] map[K]V

func (p P[K, V]) M() {}

func (p (*P[K, V])) N() {}
`,
			want: []string{"6: P.M", "8: P.N"},
		},
		{
			name: "grouped type without a group comment",
			src: `
type (
	// A is documented.
	A int
	B int
)
`,
			want: []string{"6: B"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "p.go", "package p\n"+tt.src, parser.ParseComments)
			if err != nil {
				t.Fatalf("ParseFile() error = %v", err)
			}
			var got []string
			for _, m := range missingDocs(fset, f) {
				got = append(got, m.String())
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("missingDocs() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNonTestGoFiles(t *testing.T) {
	out := "cmd/codeonly/docs.go\ncmd/codeonly/docs_test.go\ndocs/agents/x.md\nmain.go\n"
	got := nonTestGoFiles(out)
	want := []string{filepath.FromSlash("cmd/codeonly/docs.go"), "main.go"}
	if !slices.Equal(got, want) {
		t.Errorf("nonTestGoFiles() = %q, want %q", got, want)
	}
	if got := nonTestGoFiles(""); got != nil {
		t.Errorf("nonTestGoFiles(\"\") = %q, want none", got)
	}
}
