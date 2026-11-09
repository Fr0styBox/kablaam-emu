package main

import (
	"slices"
	"strings"
	"testing"
)

const body = "## Test list\n\n" +
	"Intro text.\n\n" +
	"**`TestLDA`**\n" +
	"- [x] immediate loads A\n" +
	"- [ ] immediate sets Z when the operand is zero\n" +
	"- [ ] immediate sets N when bit 7 is set\n\n" +
	"**`TestLDX`**\n" +
	"- [ ] immediate sets Z when the operand is zero\n" +
	"- [ ] immediate & more\n\n" +
	"**SingleStepTests**\n" +
	"- [ ] LDA, LDX pass\n"

func TestTick(t *testing.T) {
	tests := []struct {
		name     string
		section  string
		prefixes []string
		want     []string // lines of the result that changed, as "old => new"
		wantErr  string   // substring; "" means no error
	}{
		{
			name:     "ticks the one match in a section",
			section:  "TestLDX",
			prefixes: []string{"immediate sets Z"},
			want:     []string{"- [x] immediate sets Z when the operand is zero (TestLDX)"},
		},
		{
			name:     "same text in two sections is ambiguous without a section",
			prefixes: []string{"immediate sets Z"},
			wantErr:  "2 open items match",
		},
		{
			name:     "no match is an error",
			section:  "TestLDA",
			prefixes: []string{"absolute"},
			wantErr:  `no open item in TestLDA starts with "absolute"`,
		},
		{
			name:     "several prefixes tick together",
			section:  "TestLDA",
			prefixes: []string{"immediate sets Z", "immediate sets N"},
			want: []string{
				"- [x] immediate sets Z when the operand is zero (TestLDA)",
				"- [x] immediate sets N when bit 7 is set (TestLDA)",
			},
		},
		{
			name:     "special characters are matched literally",
			prefixes: []string{"immediate & more"},
			want:     []string{"- [x] immediate & more (TestLDX)"},
		},
		{
			name:     "section names ignore bold and backticks",
			section:  "SingleStepTests",
			prefixes: []string{"LDA, LDX"},
			want:     []string{"- [x] LDA, LDX pass (SingleStepTests)"},
		},
		{
			name:     "an already-ticked item is not matched again",
			section:  "TestLDA",
			prefixes: []string{"immediate loads A"},
			wantErr:  "already ticked",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tick(body, tt.section, tt.prefixes)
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
			if changed := changedItems(body, got); !slices.Equal(changed, tt.want) {
				t.Errorf("changed items = %q, want %q", changed, tt.want)
			}
		})
	}
}

func TestTickKeepsCRLF(t *testing.T) {
	crlf := strings.ReplaceAll(body, "\n", "\r\n")
	got, err := tick(crlf, "TestLDX", []string{"immediate & more"})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(crlf, "- [ ] immediate & more", "- [x] immediate & more", 1)
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCount(t *testing.T) {
	done, total := count(body)
	if done != 1 || total != 6 {
		t.Errorf("count = %d/%d, want 1/6", done, total)
	}
}

func TestOpenItems(t *testing.T) {
	got := openItems(body, "TestLDX")
	want := []string{"immediate sets Z when the operand is zero", "immediate & more"}
	if !slices.Equal(got, want) {
		t.Errorf("openItems = %q, want %q", got, want)
	}
}

// changedItems returns each item whose state differs between before and
// after, formatted as it reads in after, with its section.
func changedItems(before, after string) []string {
	b, a := parse(before), parse(after)
	var out []string
	for i := range a {
		if a[i].done != b[i].done {
			out = append(out, "- [x] "+a[i].text+" ("+a[i].section+")")
		}
	}
	return out
}
