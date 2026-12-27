package main

import (
	"reflect"
	"strings"
	"testing"
)

var testLayout = layout{
	Blocks: []block{
		{ID: "cpu", Files: []string{"nes/cpu/"}},
		{ID: "opcodes", Files: []string{"nes/cpu/opcodes.go"}},
		{ID: "cpu-tests", Files: []string{"test:nes/cpu/"}},
	},
	Ignore: []string{"testdata/"},
}

func TestFind(t *testing.T) {
	tests := []struct {
		path   string
		index  int
		wantOK bool
	}{
		{"nes/cpu/cpu.go", 0, true},
		{"nes/cpu/opcodes.go", 1, true}, // the longer prefix wins
		{"nes/cpu/cpu_test.go", 2, true},
		{"testdata/a.nes", -1, true},
		{"nes/ppu/ppu.go", 0, false},
	}
	for _, tt := range tests {
		index, ok := testLayout.find(tt.path)
		if ok != tt.wantOK || (ok && index != tt.index) {
			t.Errorf("find(%q) = %d, %t, want %d, %t", tt.path, index, ok, tt.index, tt.wantOK)
		}
	}
}

func TestParseHistory(t *testing.T) {
	// Two files of one block add up, and a binary file counts for nothing.
	history := "@abc1234 2026-10-30 Add cpu.Step\n" +
		"10\t2\tnes/cpu/cpu.go\n5\t0\tnes/cpu/alu.go\n3\t1\tnes/cpu/cpu_test.go\n-\t-\tnes/cpu/a.bin\n" +
		"\n@def5678 2026-11-01 Notes\n"
	got, err := parseHistory(history, testLayout)
	if err != nil {
		t.Fatal(err)
	}
	want := []commit{
		{hash: "abc1234", date: "2026-10-30", subject: "Add cpu.Step", changes: []change{{0, 15, 2}, {2, 3, 1}}},
		{hash: "def5678", date: "2026-11-01", subject: "Notes"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}

func TestParseHistoryUncountedFile(t *testing.T) {
	_, err := parseHistory("@abc1234 2026-10-30 Add the PPU\n1\t0\tnes/ppu/ppu.go\n", testLayout)
	if err == nil || !strings.Contains(err.Error(), "nes/ppu/ppu.go") {
		t.Errorf("err = %v, want one that names nes/ppu/ppu.go", err)
	}
}
