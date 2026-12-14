package main

import "testing"

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    options
		wantErr bool
	}{
		{"ROM only plays it", []string{"game.nes"}, options{rom: "game.nes", frames: 60}, false},
		{"shot at the default Frame", []string{"-shot", "out.png", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 60}, false},
		{"shot with every flag", []string{"-shot", "out.png", "-frames", "90", "-debugger", "game.nes"},
			options{rom: "game.nes", shot: "out.png", frames: 90, debugger: true}, false},
		{"no ROM", nil, options{}, true},
		{"two ROMs", []string{"a.nes", "b.nes"}, options{}, true},
		{"flag after the ROM", []string{"game.nes", "-shot", "out.png"}, options{}, true},
		{"unknown flag", []string{"-fast", "game.nes"}, options{}, true},
		{"Frame 0, which never starts", []string{"-shot", "out.png", "-frames", "0", "game.nes"}, options{}, true},
		{"frames not a number", []string{"-shot", "out.png", "-frames", "ninety", "game.nes"}, options{}, true},
		{"frames without shot", []string{"-frames", "90", "game.nes"}, options{}, true},
		{"debugger without shot", []string{"-debugger", "game.nes"}, options{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseArgs(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Errorf("parseArgs(%q) = %+v, nil; want an error", tt.args, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseArgs(%q) error = %v, want nil", tt.args, err)
			}
			if got != tt.want {
				t.Errorf("parseArgs(%q) = %+v, want %+v", tt.args, got, tt.want)
			}
		})
	}
}
