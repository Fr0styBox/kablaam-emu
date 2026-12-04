package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// checkErr fails the test now unless err matches want: nil when want is "",
// otherwise an error whose text contains want.
func checkErr(t *testing.T, err error, want string) {
	t.Helper()
	switch {
	case want == "" && err != nil:
		t.Fatalf("unexpected error: %v", err)
	case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
		t.Fatalf("err = %v, want it to contain %q", err, want)
	}
}

func TestFindPackage(t *testing.T) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	repo := fstest.MapFS{
		"go.mod":                        file("module example\n"),
		"nes/cpu/cpu_test.go":           file("package cpu\n\nfunc TestLDA(t *testing.T) {}\n\nfunc TestLDAX(t *testing.T) {}\n"),
		"nes/cpu/cpu.go":                file("package cpu\n\nfunc TestBus() {}\n"),
		"nes/bus_test.go":               file("package nes\n\nfunc TestWorkRAM(t *testing.T) {}\n"),
		"nes/cartridge/a_test.go":       file("package cartridge\n\nfunc TestShared(t *testing.T) {}\n"),
		"nes/ppu/b_test.go":             file("package ppu\n\nfunc TestShared(t *testing.T) {}\n"),
		"nes/ppu/testdata/x_test.go":    file("package x\n\nfunc TestHidden(t *testing.T) {}\n"),
		".git/hooks/y_test.go":          file("package y\n\nfunc TestHidden(t *testing.T) {}\n"),
		"root_test.go":                  file("package main\n\nfunc TestRoot(t *testing.T) {}\n"),
		"nes/cpu/comment_only_test.go":  file("package cpu\n\n// func TestComment(t *testing.T) {}\n"),
		"nes/cpu/indented_only_test.go": file("package cpu\n\nvar s = `\n\tfunc TestIndented(t *testing.T) {}\n`\n"),
	}
	tests := []struct {
		test    string
		want    string
		wantErr string // substring; "" means no error
	}{
		{test: "TestLDA", want: "./nes/cpu"},
		{test: "TestWorkRAM", want: "./nes"},
		{test: "TestRoot", want: "."},
		{test: "TestBus", wantErr: "no package defines TestBus"},
		{test: "TestMissing", wantErr: "no package defines TestMissing; pass -pkg"},
		{test: "TestShared", wantErr: "TestShared is defined in ./nes/cartridge and ./nes/ppu; pass -pkg"},
		{test: "TestHidden", wantErr: "no package defines TestHidden"},
		{test: "TestComment", wantErr: "no package defines TestComment"},
		{test: "TestIndented", wantErr: "no package defines TestIndented"},
	}
	for _, tt := range tests {
		t.Run(tt.test, func(t *testing.T) {
			got, _, err := findPackage(repo, tt.test, nil)
			checkErr(t, err, tt.wantErr)
			if got != tt.want {
				t.Errorf("findPackage = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRunPattern(t *testing.T) {
	tests := []struct {
		name     string
		test     string
		prefixes []string
		want     string
	}{
		{
			name:     "spaces become underscores, as t.Run names them",
			test:     "TestLDA",
			prefixes: []string{"immediate sets Z"},
			want:     `^TestLDA$/^(?:immediate_sets_Z)`,
		},
		{
			name:     "several rows share one run",
			test:     "TestLDA",
			prefixes: []string{"immediate sets Z", "immediate sets N"},
			want:     `^TestLDA$/^(?:immediate_sets_Z|immediate_sets_N)`,
		},
		{
			name:     "regexp metacharacters are quoted",
			test:     "TestLoad",
			prefixes: []string{"mapper 1 is *UnsupportedMapperError{Mapper: 1}"},
			want:     `^TestLoad$/^(?:mapper_1_is_\*UnsupportedMapperError\{Mapper:_1\})`,
		},
		{
			name:     "a slash ends the prefix, since go test splits the pattern there",
			test:     "TestWorkRAM",
			prefixes: []string{"reads from $0800/$1000 mirror"},
			want:     `^TestWorkRAM$/^(?:reads_from_\$0800)`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runPattern(tt.test, tt.prefixes); got != tt.want {
				t.Errorf("runPattern = %s, want %s", got, tt.want)
			}
		})
	}
}

// rowsModule is a throwaway module for TestCheckRows: one green, one red and
// one skipped row, a row with a slash, and a test whose name extends TestRows.
const rowsModule = `package rows

import "testing"

func TestRows(t *testing.T) {
	t.Run("green row", func(t *testing.T) {})
	t.Run("red row", func(t *testing.T) { t.Error("red") })
	t.Run("skipped row", func(t *testing.T) { t.Skip("not now") })
	t.Run("reads $0800/$1000", func(t *testing.T) {})
	t.Run("reads $0800/$2000", func(t *testing.T) { t.Error("red") })
}

func TestRowsX(t *testing.T) {
	t.Run("green row", func(t *testing.T) { t.Error("wrong test ran") })
}
`

// TestCheckRows runs the real go test, to pin that the -run pattern selects
// the subtests verify expects.
func TestCheckRows(t *testing.T) {
	if testing.Short() {
		t.Skip("slow: builds a module with go test")
	}
	root := t.TempDir()
	for name, data := range map[string]string{
		"go.mod":            "module example\n\ngo 1.22\n",
		"rows/rows_test.go": rowsModule,
		"broken/b_test.go":  "package broken\n\nimport \"testing\"\n\nfunc TestRows(t *testing.T) { undefinedThing() }\n",
	} {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tests := []struct {
		prefixes []string
		wantErr  string // substring; "" means no error
	}{
		{prefixes: []string{"green"}},
		{prefixes: []string{"reads $0800/$1000"}},
		{prefixes: []string{"green row", "red row"}, wantErr: `"red row" failed`},
		{prefixes: []string{"skipped row"}, wantErr: `"skipped row" was skipped`},
		{prefixes: []string{"blue row"}, wantErr: `"blue row" matched no subtest of TestRows`},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.prefixes, ","), func(t *testing.T) {
			checkErr(t, checkRows(root, "./rows", "TestRows", tt.prefixes), tt.wantErr)
		})
	}
	t.Run("a build failure shows the compiler's error", func(t *testing.T) {
		checkErr(t, checkRows(root, "./broken", "TestRows", []string{"green row"}), "undefined: undefinedThing")
	})
}

// events renders go test -json lines, one per "action Test" pair.
func events(pairs ...string) []byte {
	var out []byte
	for _, p := range pairs {
		action, test, _ := strings.Cut(p, " ")
		line, err := json.Marshal(map[string]any{
			"Time": "2026-12-02T10:00:00Z", "Action": action,
			"Package": "example/nes/cpu", "Test": test, "Elapsed": 0,
		})
		if err != nil {
			panic(err) // a map of strings and ints always marshals
		}
		out = append(append(out, line...), '\n')
	}
	return out
}

func TestVerify(t *testing.T) {
	tests := []struct {
		name     string
		test     string
		output   []byte
		prefixes []string
		wantErr  string // substring; "" means no error
	}{
		{
			name:     "a passing row verifies",
			test:     "TestLDA",
			output:   events("run TestLDA", "run TestLDA/immediate_sets_Z", "pass TestLDA/immediate_sets_Z", "pass TestLDA"),
			prefixes: []string{"immediate sets Z"},
		},
		{
			name:     "a failing row is named",
			test:     "TestLDA",
			output:   events("run TestLDA/immediate_sets_Z", "fail TestLDA/immediate_sets_Z", "fail TestLDA"),
			prefixes: []string{"immediate sets Z"},
			wantErr:  `"immediate sets Z" failed`,
		},
		{
			name:     "a row that matches no subtest is named",
			test:     "TestLDA",
			output:   events("run TestLDA", "pass TestLDA"),
			prefixes: []string{"immediate sets Z"},
			wantErr:  `"immediate sets Z" matched no subtest of TestLDA`,
		},
		{
			name:     "a skipped row has not passed",
			test:     "TestLDA",
			output:   events("run TestLDA/immediate_sets_Z", "skip TestLDA/immediate_sets_Z"),
			prefixes: []string{"immediate sets Z"},
			wantErr:  `"immediate sets Z" was skipped`,
		},
		{
			name:     "a row under a skipped test was skipped",
			test:     "TestSingleStepTests",
			output:   events("run TestSingleStepTests", "skip TestSingleStepTests"),
			prefixes: []string{"JSR"},
			wantErr:  `"JSR" was skipped: TestSingleStepTests skipped`,
		},
		{
			name:     "one bad row among several fails the lot",
			test:     "TestLDA",
			output:   events("pass TestLDA/immediate_sets_Z", "fail TestLDA/immediate_sets_N", "fail TestLDA"),
			prefixes: []string{"immediate sets Z", "immediate sets N"},
			wantErr:  `"immediate sets N" failed`,
		},
		{
			name:     "the row is a prefix of the subtest name",
			test:     "TestBCC",
			output:   events("pass TestBCC/not_taken_when_C_set"),
			prefixes: []string{"not taken"},
		},
		{
			name: "a failing nested subtest fails its row",
			test: "TestSingleStepTests",
			output: events("pass TestSingleStepTests/JSR/20_1", "fail TestSingleStepTests/JSR/20_2",
				"fail TestSingleStepTests/JSR"),
			prefixes: []string{"JSR"},
			wantErr:  `"JSR" failed`,
		},
		{
			name:     "a slash in the row matches the nested name",
			test:     "TestWorkRAM",
			output:   events("pass TestWorkRAM/reads_from_$0800/$1000_mirror", "fail TestWorkRAM/reads_from_$0800/other"),
			prefixes: []string{"reads from $0800/$1000"},
		},
		{
			name:     "another test with the same name prefix is ignored",
			test:     "TestLDA",
			output:   events("fail TestLDAX/immediate_sets_Z", "pass TestLDA/immediate_sets_Z"),
			prefixes: []string{"immediate sets Z"},
		},
		{
			name: "a build failure is reported with the compiler's output",
			test: "TestLDA",
			output: []byte(`{"ImportPath":"example/nes/cpu [example/nes/cpu.test]","Action":"build-output","Output":"# example/nes/cpu\n"}` + "\n" +
				`{"ImportPath":"example/nes/cpu [example/nes/cpu.test]","Action":"build-output","Output":"cpu_test.go:9:2: undefined: Foo\n"}` + "\n" +
				`{"ImportPath":"example/nes/cpu [example/nes/cpu.test]","Action":"build-fail"}` + "\n" +
				`{"Action":"fail","Package":"example/nes/cpu","FailedBuild":"example/nes/cpu [example/nes/cpu.test]"}` + "\n"),
			prefixes: []string{"immediate sets Z"},
			wantErr:  "build failed:\n# example/nes/cpu\ncpu_test.go:9:2: undefined: Foo",
		},
		{
			name:     "lines that are not JSON are ignored",
			test:     "TestLDA",
			output:   append([]byte("# example/nes/cpu\nsome build noise\n"), events("pass TestLDA/immediate_sets_Z")...),
			prefixes: []string{"immediate sets Z"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkErr(t, verify(tt.output, tt.test, tt.prefixes), tt.wantErr)
		})
	}
}

func TestChoosePackage(t *testing.T) {
	shared := []string{"./nes", "./nes/cpu", "./nes/ppu"}
	tests := []struct {
		name    string
		dirs    []string
		changed []string
		want    string
		wantErr string // substring; "" means no error
	}{
		{
			name:    "the one whose test files changed wins",
			dirs:    shared,
			changed: []string{"nes/cpu/cpu_test.go", "nes/cpu/cpu.go", "docs/x.md"},
			want:    "./nes/cpu",
		},
		{
			name:    "root package matches a root test file",
			dirs:    []string{".", "./nes"},
			changed: []string{"root_test.go"},
			want:    ".",
		},
		{
			name:    "a non-test change does not count",
			dirs:    shared,
			changed: []string{"nes/cpu/cpu.go"},
			wantErr: "TestNMI is defined in ./nes, ./nes/cpu and ./nes/ppu; none has a _test.go file changed on this branch; pass -pkg",
		},
		{
			name:    "a test file in a nested directory is not its parent's",
			dirs:    shared,
			changed: []string{"nes/cpu/sub/x_test.go"},
			wantErr: "none has a _test.go file changed",
		},
		{
			name:    "two packages changed stays ambiguous",
			dirs:    shared,
			changed: []string{"nes/cpu/a_test.go", "nes/ppu/b_test.go"},
			wantErr: "TestNMI is defined in ./nes, ./nes/cpu and ./nes/ppu; _test.go files changed in ./nes/cpu and ./nes/ppu; pass -pkg",
		},
		{
			name:    "backslash paths are normalized",
			dirs:    shared,
			changed: []string{`nes\ppu\b_test.go`},
			want:    "./nes/ppu",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := choosePackage("TestNMI", tt.dirs, tt.changed)
			checkErr(t, err, tt.wantErr)
			if got != tt.want {
				t.Errorf("choosePackage = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFindPackageInfers(t *testing.T) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	repo := fstest.MapFS{
		"nes/cpu/a_test.go":    file("package cpu\n\nfunc TestShared(t *testing.T) {}\n"),
		"nes/ppu/b_test.go":    file("package ppu\n\nfunc TestShared(t *testing.T) {}\n"),
		"nes/cpu/only_test.go": file("package cpu\n\nfunc TestOnce(t *testing.T) {}\n"),
	}
	tests := []struct {
		name         string
		test         string
		noChanged    bool  // pass a nil changed func
		gitErr       error // what the changed func returns as its error
		want         string
		wantInferred bool
		wantCalled   bool
		wantErr      string // substring; "" means no error
	}{
		{
			name:         "several candidates: the changed one is inferred",
			test:         "TestShared",
			want:         "./nes/ppu",
			wantInferred: true,
			wantCalled:   true,
		},
		{
			name:      "several candidates and no changed func",
			test:      "TestShared",
			noChanged: true,
			wantErr:   "TestShared is defined in ./nes/cpu and ./nes/ppu; pass -pkg",
		},
		{
			name:       "git failing is reported",
			test:       "TestShared",
			gitErr:     errors.New("not a git repository"),
			wantCalled: true,
			wantErr:    "could not infer from git: not a git repository",
		},
		{
			name: "a single candidate does not ask git",
			test: "TestOnce",
			want: "./nes/cpu",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			changed := func() ([]string, error) {
				called = true
				return []string{"nes/ppu/b_test.go"}, tt.gitErr
			}
			if tt.noChanged {
				changed = nil
			}
			got, inferred, err := findPackage(repo, tt.test, changed)
			checkErr(t, err, tt.wantErr)
			if got != tt.want || inferred != tt.wantInferred || called != tt.wantCalled {
				t.Errorf("findPackage = %q, inferred %v, called %v; want %q, %v, %v",
					got, inferred, called, tt.want, tt.wantInferred, tt.wantCalled)
			}
		})
	}
}

func TestSplitPaths(t *testing.T) {
	tests := []struct {
		name string
		out  string
		want []string
	}{
		{name: "empty", out: "", want: nil},
		{name: "one a line", out: "a.go\nb/c_test.go\n", want: []string{"a.go", "b/c_test.go"}},
		{name: "spaces stay in a path", out: "my dir/x_test.go\n", want: []string{"my dir/x_test.go"}},
		{name: "CRLF and a missing final newline", out: "a.go\r\nb.go", want: []string{"a.go", "b.go"}},
		{name: "blank lines dropped", out: "\na.go\n\n", want: []string{"a.go"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := splitPaths(tt.out); !slices.Equal(got, tt.want) {
				t.Errorf("splitPaths(%q) = %q, want %q", tt.out, got, tt.want)
			}
		})
	}
}
