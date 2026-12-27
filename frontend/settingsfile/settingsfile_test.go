package settingsfile_test

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend/settingsfile"
	"github.com/seanscott00/kablaam-emu/frontend/tv"
)

// settingsfileDefaults is what the tests' files are read over.
func settingsfileDefaults() settingsfile.Settings {
	return settingsfile.Settings{Display: tv.Default(), Volume: 80, TVSounds: true}
}

// settingsfileChanged is Settings with none of the defaults' values.
func settingsfileChanged(t *testing.T) settingsfile.Settings {
	t.Helper()
	return settingsfile.Settings{
		Display: tv.Settings{
			Effects: 1, Curve: 2, Scanlines: 3, Glow: 4, Shimmer: 5, Phosphor: 6, Glass: 7,
			RoomLight: 0, Overscan: 100, Shape: tv.NESShape, Frame: tv.FrameNone, ReduceMotion: true,
		},
		Volume:     10,
		TVSounds:   false,
		Fullscreen: true,
		ROMFolder:  filepath.Join(t.TempDir(), "Jeux vidéo & <ROMs>"),
	}
}

func TestSaveThenLoad(t *testing.T) {
	want := settingsfileChanged(t)
	// Every field must differ from the defaults, or the round trip could lose
	// one unseen. This catches a setting added later, too.
	differs := func(a, b any) {
		va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
		for i := range va.NumField() {
			if va.Field(i).Interface() == vb.Field(i).Interface() {
				t.Fatalf("%T.%s is the default's: give it another value in settingsfileChanged", a, va.Type().Field(i).Name)
			}
		}
	}
	differs(want, settingsfileDefaults())
	differs(want.Display, settingsfileDefaults().Display)

	path := filepath.Join(t.TempDir(), "kablaam", "settings.json") // in a folder still to be made
	for _, s := range []settingsfile.Settings{settingsfileDefaults(), want} {
		if err := settingsfile.Save(path, s); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}
	got, err := settingsfile.Load(path, settingsfileDefaults())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got != want {
		t.Errorf("Load = %+v, want what was saved last, %+v", got, want)
	}
}

func TestLoadMissingFile(t *testing.T) {
	got, err := settingsfile.Load(filepath.Join(t.TempDir(), "none", "settings.json"), settingsfileDefaults())
	if err != nil {
		t.Errorf("Load error = %v, want nil: a first run has no file", err)
	}
	if got != settingsfileDefaults() {
		t.Errorf("Load = %+v, want the defaults", got)
	}
}

func TestLoadUnreadableFile(t *testing.T) {
	got, err := settingsfile.Load(t.TempDir(), settingsfileDefaults()) // a folder, not a file
	if err == nil {
		t.Error("Load error = nil, want one")
	}
	if got != settingsfileDefaults() {
		t.Errorf("Load = %+v, want the defaults", got)
	}
}

func TestSaveUnwritableFile(t *testing.T) {
	if err := settingsfile.Save(t.TempDir(), settingsfileDefaults()); err == nil { // a folder, not a file
		t.Error("Save error = nil, want one")
	}
}

func TestDecode(t *testing.T) {
	with := func(change func(s *settingsfile.Settings)) settingsfile.Settings {
		s := settingsfileDefaults()
		change(&s)
		return s
	}
	volume30 := with(func(s *settingsfile.Settings) { s.Volume = 30 })
	tests := []struct {
		name    string
		data    string
		want    settingsfile.Settings
		wantErr bool
	}{
		{"settings left out keep their defaults", `{"volume": 30}`, volume30, false},
		{"a later version's settings are ignored", `{"volume": 30, "palette": {"hue": 3}}`, volume30, false},
		{"0 and 100 are in range", `{"volume": 0, "curve": 100}`,
			with(func(s *settingsfile.Settings) { s.Volume, s.Display.Curve = 0, 100 }), false},
		{"the choices by name", `{"shape": "nes", "frame": "none"}`,
			with(func(s *settingsfile.Settings) { s.Display.Shape, s.Display.Frame = tv.NESShape, tv.FrameNone }), false},

		{"a number past 100 is that setting's default", `{"curve": 101, "volume": 30}`, volume30, false},
		{"a number below 0", `{"curve": -1, "volume": 30}`, volume30, false},
		{"a number that isn't whole", `{"curve": 5.5, "volume": 30}`, volume30, false},
		{"a choice there isn't", `{"shape": "round", "frame": "", "volume": 30}`, volume30, false},
		{"settings of the wrong kind", `{"curve": "20", "shape": 1, "tvSounds": 0, "romFolder": 7, "volume": 30}`, volume30, false},
		{"null is no value", `{"curve": null, "shape": null, "tvSounds": null, "volume": 30}`, volume30, false},
		{"a folder that isn't a full path", `{"romFolder": "roms", "volume": 30}`, volume30, false},

		{"empty", ``, settingsfileDefaults(), true},
		{"cut short", `{"volume": 30, "cur`, settingsfileDefaults(), true},
		{"not JSON", "\x00\x00\x00", settingsfileDefaults(), true},
		{"not an object", `[30]`, settingsfileDefaults(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := settingsfile.Decode([]byte(tt.data), settingsfileDefaults())
			if (err != nil) != tt.wantErr {
				t.Errorf("Decode error = %v, want one: %t", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Decode = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// The names are the file's format: changing one loses the setting for every
// player who has saved it.
func TestEncodeNames(t *testing.T) {
	const want = `{
  "curve": 55,
  "effects": 100,
  "frame": "tv",
  "fullscreen": false,
  "glass": 50,
  "glow": 50,
  "overscan": 25,
  "phosphor": 20,
  "reduceMotion": false,
  "romFolder": "",
  "room": 70,
  "scanlines": 45,
  "shape": "fill",
  "shimmer": 35,
  "tvSounds": true,
  "volume": 80
}
`
	got, err := settingsfile.Encode(settingsfileDefaults())
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if string(got) != want {
		t.Errorf("Encode = %s, want %s", got, want)
	}
}
