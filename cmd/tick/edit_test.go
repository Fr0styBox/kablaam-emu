package main

import (
	"slices"
	"strings"
	"testing"
)

func TestAddAfter(t *testing.T) {
	tests := []struct {
		name    string
		section string
		prefix  string
		rows    []string
		want    []string // open and ticked items under section afterwards, as "[ ] text" / "[x] text"
		wantErr string
	}{
		{
			name:    "inserts one row right after the match",
			section: "TestLDA",
			prefix:  "immediate loads A",
			rows:    []string{"immediate sets C"},
			want: []string{
				"[x] immediate loads A",
				"[ ] immediate sets C",
				"[ ] immediate sets Z when the operand is zero",
				"[ ] immediate sets N when bit 7 is set",
			},
		},
		{
			name:    "several rows keep their order",
			section: "TestLDA",
			prefix:  "immediate sets Z",
			rows:    []string{"first new", "second new"},
			want: []string{
				"[x] immediate loads A",
				"[ ] immediate sets Z when the operand is zero",
				"[ ] first new",
				"[ ] second new",
				"[ ] immediate sets N when bit 7 is set",
			},
		},
		{
			name:    "after the last row of a section",
			section: "TestLDX",
			prefix:  "immediate &",
			rows:    []string{"tail row"},
			want: []string{
				"[ ] immediate sets Z when the operand is zero",
				"[ ] immediate & more",
				"[ ] tail row",
			},
		},
		{
			name:    "text already under the heading is refused",
			section: "TestLDA",
			prefix:  "immediate loads A",
			rows:    []string{"immediate sets N when bit 7 is set"},
			wantErr: "already under TestLDA",
		},
		{
			name:    "a repeated new row is refused",
			section: "TestLDA",
			prefix:  "immediate loads A",
			rows:    []string{"dup", "dup"},
			wantErr: "given twice",
		},
		{
			name:    "no prefix match is refused",
			section: "TestLDA",
			prefix:  "absolute",
			rows:    []string{"new"},
			wantErr: `no item in TestLDA starts with "absolute"`,
		},
		{
			name:    "an ambiguous prefix is refused",
			section: "TestLDA",
			prefix:  "immediate sets",
			rows:    []string{"new"},
			wantErr: "2 items match",
		},
	}
	doneBefore, totalBefore := count(body)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := addAfter(body, tt.section, tt.prefix, tt.rows)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, tt.wantErr)
				}
				if got != body {
					t.Errorf("body changed on error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if items := sectionItems(got, tt.section); !slices.Equal(items, tt.want) {
				t.Errorf("items = %q, want %q", items, tt.want)
			}
			// Nothing outside the section moved or changed state.
			wantTotal := totalBefore + len(tt.rows)
			if done, total := count(got); done != doneBefore || total != wantTotal {
				t.Errorf("count = %d/%d, want %d/%d", done, total, doneBefore, wantTotal)
			}
		})
	}
}

func TestAddAfterKeepsCRLF(t *testing.T) {
	crlf := strings.ReplaceAll(body, "\n", "\r\n")
	got, err := addAfter(crlf, "TestLDX", "immediate &", []string{"tail row"})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(crlf, "- [ ] immediate & more\r\n", "- [ ] immediate & more\r\n- [ ] tail row\r\n", 1)
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAddAfterKeepsIndent(t *testing.T) {
	nested := "**TestLDA**\n- [x] loads A\n  - [ ] sub row\n- [ ] sets Z\n"
	got, err := addAfter(nested, "TestLDA", "sub row", []string{"new sub row"})
	if err != nil {
		t.Fatal(err)
	}
	want := "**TestLDA**\n- [x] loads A\n  - [ ] sub row\n  - [ ] new sub row\n- [ ] sets Z\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestUntick(t *testing.T) {
	ticked := strings.Replace(body, "- [ ] immediate sets N", "- [X] immediate sets N", 1)
	tests := []struct {
		name     string
		section  string
		prefixes []string
		want     []string // changes(ticked, result)
		wantErr  string
	}{
		{
			name:     "unticks one row",
			section:  "TestLDA",
			prefixes: []string{"immediate loads"},
			want:     []string{"- [ ] immediate loads A (TestLDA)"},
		},
		{
			name:     "unticks several rows, one ticked with an uppercase X",
			section:  "TestLDA",
			prefixes: []string{"immediate loads", "immediate sets N"},
			want: []string{
				"- [ ] immediate loads A (TestLDA)",
				"- [ ] immediate sets N when bit 7 is set (TestLDA)",
			},
		},
		{
			name:     "an open row is refused",
			section:  "TestLDX",
			prefixes: []string{"immediate &"},
			wantErr:  "not ticked",
		},
		{
			name:     "no match is refused",
			section:  "TestLDA",
			prefixes: []string{"absolute"},
			wantErr:  `no ticked item in TestLDA starts with "absolute"`,
		},
		{
			name:     "an ambiguous prefix is refused",
			section:  "TestLDA",
			prefixes: []string{"immediate"},
			wantErr:  "2 ticked items match",
		},
		{
			name:     "the same prefix twice is refused",
			section:  "TestLDA",
			prefixes: []string{"immediate loads", "immediate loads"},
			wantErr:  `"immediate loads" given twice`,
		},
		{
			name:     "two prefixes naming one row are refused",
			section:  "TestLDA",
			prefixes: []string{"immediate loads", "immediate loads A"},
			wantErr:  "name the same item",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := untick(ticked, tt.section, tt.prefixes)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, tt.wantErr)
				}
				if got != ticked {
					t.Errorf("body changed on error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if changed := changes(ticked, got); !slices.Equal(changed, tt.want) {
				t.Errorf("changes = %q, want %q", changed, tt.want)
			}
		})
	}
}

func TestUntickKeepsCRLF(t *testing.T) {
	crlf := strings.ReplaceAll(body, "\n", "\r\n")
	got, err := untick(crlf, "TestLDA", []string{"immediate loads A"})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(crlf, "- [x] immediate loads A", "- [ ] immediate loads A", 1)
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// sectionItems lists the items under section as "[ ] text" or "[x] text".
func sectionItems(body, section string) []string {
	var out []string
	for _, it := range parse(body) {
		if it.section == section {
			mark := "[ ] "
			if it.done {
				mark = "[x] "
			}
			out = append(out, mark+it.text)
		}
	}
	return out
}
