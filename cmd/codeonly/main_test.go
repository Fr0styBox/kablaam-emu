package main

import "testing"

const baseSrc = `package p

func f(x int) int {
	y := x + 1
	return y
}
`

func TestCompare(t *testing.T) {
	tests := []struct {
		name     string
		work     string
		wantSame bool
		wantLine int // working-copy line of the first difference
	}{
		{
			name:     "identical",
			work:     baseSrc,
			wantSame: true,
		},
		{
			name: "doc comment and group comment added",
			work: `package p

// f returns x plus one.
func f(x int) int {
	// Add one.
	y := x + 1
	return y
}
`,
			wantSame: true,
		},
		{
			name: "line-ending comment added",
			work: `package p

func f(x int) int {
	y := x + 1 // add one
	return y
}
`,
			wantSame: true,
		},
		{
			name:     "layout changed: CRLF line endings and a blank line",
			work:     "package p\r\n\r\nfunc f(x int) int {\r\n\ty := x + 1\r\n\r\n\treturn y\r\n}\r\n",
			wantSame: true,
		},
		{
			name: "operator changed",
			work: `package p

func f(x int) int {
	y := x - 1
	return y
}
`,
			wantLine: 4,
		},
		{
			name: "code commented out",
			work: `package p

func f(x int) int {
	y := x + 1
	// return y
}
`,
			wantLine: 6, // the first token that differs is the }, where return was
		},
		{
			name: "function added at the end",
			work: baseSrc + `
func g() {}
`,
			wantLine: 8,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := compare([]byte(baseSrc), []byte(tt.work))
			if err != nil {
				t.Fatalf("compare() error = %v", err)
			}
			if tt.wantSame {
				if d != nil {
					t.Fatalf("compare() = %+v, want no difference", *d)
				}
				return
			}
			if d == nil {
				t.Fatal("compare() = no difference, want one")
			}
			if d.workLine != tt.wantLine {
				t.Errorf("difference at working line %d, want %d (%+v)", d.workLine, tt.wantLine, *d)
			}
		})
	}
}
