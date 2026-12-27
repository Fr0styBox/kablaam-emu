// Package settingsfile keeps the player's settings between runs, in a small JSON
// file (docs/design/ui.md, 4.6). The caller says where the file is, and what the
// defaults are.
//
// Nothing in the file can stop the program from starting: a file that is missing
// or damaged gives the defaults, and so does each setting that is missing or out
// of range. A name it doesn't know is ignored, so a later version's file loads.
package settingsfile

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/seanscott00/kablaam-emu/frontend/tv"
)

// Settings is what is kept. It is a plain value, so it can be compared with ==.
type Settings struct {
	Display    tv.Settings
	Volume     int // 0 to 100
	TVSounds   bool
	Fullscreen bool
	ROMFolder  string // a full path, or "" for none
}

// Load reads the file at path. What it can't read is as defaults has it. A
// missing file is no error; for a damaged or unreadable one, the error says why
// all the settings are the defaults.
func Load(path string, defaults Settings) (Settings, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return defaults, nil
	}
	if err != nil {
		return defaults, fmt.Errorf("load settings: %w", err)
	}
	s, err := Decode(data, defaults)
	if err != nil {
		return defaults, fmt.Errorf("load settings: %s: %w", path, err)
	}
	return s, nil
}

// Save writes s to the file at path, in place of any there, and makes its folder
// if need be.
func Save(path string, s Settings) error {
	data, err := Encode(s)
	if err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	return nil
}

// Decode reads a file's contents over defaults. Its error is for contents that
// aren't a JSON object; a setting with a value it can't have is left as it is in
// defaults.
func Decode(data []byte, defaults Settings) (Settings, error) {
	var values map[string]json.RawMessage
	if err := json.Unmarshal(data, &values); err != nil {
		return defaults, err
	}
	s := defaults
	for name, setting := range s.byName() {
		if value, ok := values[name]; ok {
			_ = json.Unmarshal(value, setting) // on an error, setting is unchanged
		}
	}
	return s, nil
}

// Encode is s as the file's contents.
func Encode(s Settings) ([]byte, error) {
	data, err := json.MarshalIndent(s.byName(), "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// byName is a pointer to each of s's settings, by its name in the file. Each
// pointer's type reads only the values the setting can have, and leaves it alone
// on any other. The display's names are those of kablaam's -display flag.
func (s *Settings) byName() map[string]any {
	d := &s.Display
	return map[string]any{
		"effects":      (*percent)(&d.Effects),
		"curve":        (*percent)(&d.Curve),
		"scanlines":    (*percent)(&d.Scanlines),
		"glow":         (*percent)(&d.Glow),
		"shimmer":      (*percent)(&d.Shimmer),
		"phosphor":     (*percent)(&d.Phosphor),
		"glass":        (*percent)(&d.Glass),
		"room":         (*percent)(&d.RoomLight),
		"overscan":     (*percent)(&d.Overscan),
		"shape":        &choice[tv.Shape]{&d.Shape, map[string]tv.Shape{"fill": tv.FillGlass, "nes": tv.NESShape}},
		"frame":        &choice[tv.Frame]{&d.Frame, map[string]tv.Frame{"tv": tv.FrameTV, "none": tv.FrameNone}},
		"reduceMotion": &d.ReduceMotion,
		"fullscreen":   &s.Fullscreen,
		"tvSounds":     &s.TVSounds,
		"volume":       (*percent)(&s.Volume),
		"romFolder":    (*folder)(&s.ROMFolder),
	}
}

// percent is a whole number from 0 to 100.
type percent int

func (p *percent) UnmarshalJSON(data []byte) error {
	n := int(*p) // which null leaves as it is
	if err := json.Unmarshal(data, &n); err != nil {
		return err
	}
	if n < 0 || n > 100 {
		return fmt.Errorf("want 0 to 100, not %d", n)
	}
	*p = percent(n)
	return nil
}

// folder is a folder's full path.
type folder string

func (f *folder) UnmarshalJSON(data []byte) error {
	var path string
	if err := json.Unmarshal(data, &path); err != nil {
		return err
	}
	if !filepath.IsAbs(path) {
		return fmt.Errorf("want a full path, not %q", path)
	}
	*f = folder(path)
	return nil
}

// choice is a setting with a few values, each with a name in the file.
type choice[T comparable] struct {
	value *T
	names map[string]T
}

func (c *choice[T]) MarshalJSON() ([]byte, error) {
	for name, v := range c.names {
		if v == *c.value {
			return json.Marshal(name)
		}
	}
	return nil, fmt.Errorf("%v has no name", *c.value)
}

func (c *choice[T]) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	v, ok := c.names[name]
	if !ok {
		return fmt.Errorf("there is no choice %q", name)
	}
	*c.value = v
	return nil
}
