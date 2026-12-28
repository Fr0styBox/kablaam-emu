package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// repo is the repo's root, from this package's folder.
var repo = filepath.Join("..", "..")

func TestFileVersion(t *testing.T) {
	tests := []struct {
		version, want string
		wantErr       bool
	}{
		{"v1", "1.0.0.0", false},
		{"v1.2", "1.2.0.0", false},
		{"v1.2.30", "1.2.30.0", false},
		{"", "", true},
		{"1", "", true},
		{"v", "", true},
		{"v1.2.3.4", "", true},
		{"v1-beta", "", true},
		{"v99999", "", true}, // each part is 16 bits
		{"v1 -X main.x=y", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			got, err := fileVersion(tt.version)
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Errorf("fileVersion(%q) = %q, %v, want %q, error %t", tt.version, got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestPlayersReadme(t *testing.T) {
	const readme = "# kablaam\n\nPlay.\n\n## Building it\n\nSee [docs](docs).\n"
	got, err := playersReadme([]byte(readme))
	if err != nil {
		t.Fatalf("playersReadme: %v", err)
	}
	if text := string(got); !strings.HasPrefix(text, "# kablaam\n\nPlay.\n") || strings.Contains(text, "docs") {
		t.Errorf("playersReadme = %q, want only what is before Building it", text)
	}
	if !strings.Contains(string(got), "licenses") {
		t.Errorf("playersReadme = %q, want it to say where the licences are", got)
	}

	for name, bad := range map[string]string{
		"no part for developers to leave out": "# kablaam\n\nPlay.\n",
		"a link, which leads nowhere there":   "Play [this](docs).\n\n## Building it\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := playersReadme([]byte(bad)); err == nil {
				t.Error("playersReadme = nil error, want one")
			}
		})
	}
}

// TestReadmeTellsPlayers checks the repo's own README against what a player
// must be told.
func TestReadmeTellsPlayers(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join(repo, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	text, err := playersReadme(readme)
	if err != nil {
		t.Fatalf("playersReadme: %v", err)
	}
	for _, want := range []string{"NROM", "No ROMs are included", "SmartScreen", "Run anyway", "Controls", "Alt+Enter", "settings.json"} {
		if !strings.Contains(string(text), want) {
			t.Errorf("the players' README doesn't mention %q", want)
		}
	}
}

// writeFiles writes each file, by slash-separated path, under dir.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// names is the files' names, sorted.
func names(files []file) []string {
	var ns []string
	for _, f := range files {
		ns = append(ns, f.name)
	}
	slices.Sort(ns)
	return ns
}

func TestLibraryLicences(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"a/LICENSE":          "a's",
		"a/NOTICE.md":        "a's notice",
		"a/font/font.go":     "",
		"a/shape/LICENSE":    "shape's",
		"a/shape/deep/x.go":  "",
		"a/examples/LICENSE": "not built in",
		"a/license_check.go": "",
		"b/COPYING":          "b's",
		"bare/main.go":       "",
		"kablaam/LICENSE":    "ours, which is listed elsewhere",
		"kablaam/x/x.go":     "",
	})
	module := func(name string, main bool) *goModule {
		return &goModule{Path: "example.com/" + name, Dir: filepath.Join(dir, name), Main: main}
	}
	a, b := module("a", false), module("b", false)
	pkgs := []goPackage{
		{Dir: "fmt"}, // the standard library has no module
		{Dir: filepath.Join(dir, "a", "font"), Module: a},
		{Dir: filepath.Join(dir, "a", "shape", "deep"), Module: a},
		{Dir: filepath.Join(dir, "b"), Module: b},
		{Dir: filepath.Join(dir, "kablaam"), Module: module("kablaam", true)},
	}

	got, err := libraryLicences(pkgs)
	if err != nil {
		t.Fatalf("libraryLicences: %v", err)
	}
	want := []string{
		"licenses/libraries/example.com/a/LICENSE.txt",
		"licenses/libraries/example.com/a/NOTICE.md",
		"licenses/libraries/example.com/a/shape/LICENSE.txt",
		"licenses/libraries/example.com/b/COPYING.txt",
	}
	if n := names(got); !slices.Equal(n, want) {
		t.Errorf("libraryLicences = %q, want %q", n, want)
	}

	bare := module("bare", false)
	if _, err := libraryLicences([]goPackage{{Dir: bare.Dir, Module: bare}}); err == nil {
		t.Error("libraryLicences = nil error for a library with no licence, want one")
	}
}

func TestOwnLicences(t *testing.T) {
	got, err := ownLicences(repo)
	if err != nil {
		t.Fatalf("ownLicences: %v", err)
	}
	want := []string{
		"licenses/art/debugger.md",
		"licenses/art/tv.md",
		"licenses/fonts/OFL-AtkinsonHyperlegibleMono.txt",
		"licenses/fonts/OFL-AtkinsonHyperlegibleNext.txt",
		"licenses/fonts/OFL-DepartureMono.txt",
		"licenses/kablaam.txt",
	}
	if n := names(got); !slices.Equal(n, want) {
		t.Errorf("ownLicences = %q, want %q", n, want)
	}
	for _, f := range got {
		if strings.HasPrefix(f.name, "licenses/art/") && !strings.Contains(string(f.data), "CC BY 4.0") {
			t.Errorf("%s doesn't name the art's licence", f.name)
		}
	}
}

func TestResources(t *testing.T) {
	data, err := resources("v1.2", []int{16, 256})
	if err != nil {
		t.Fatalf("resources: %v", err)
	}
	var got struct {
		Icon    map[string]map[string][]string `json:"RT_GROUP_ICON"`
		Version map[string]map[string]struct {
			Fixed map[string]string            `json:"fixed"`
			Info  map[string]map[string]string `json:"info"`
		} `json:"RT_VERSION"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("resources isn't JSON: %v", err)
	}
	if icons := got.Icon["APP"]["0000"]; !slices.Equal(icons, []string{"icon16.png", "icon256.png"}) {
		t.Errorf("icons = %q, want icon16.png and icon256.png", icons)
	}
	v := got.Version["#1"]["0000"]
	if want := map[string]string{"file_version": "1.2.0.0", "product_version": "1.2.0.0"}; !reflect.DeepEqual(v.Fixed, want) {
		t.Errorf("fixed version = %v, want %v", v.Fixed, want)
	}
	for key, want := range map[string]string{"ProductVersion": "v1.2", "FileVersion": "v1.2", "ProductName": "kablaam"} {
		if got := v.Info["0409"][key]; got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestDrawIcon(t *testing.T) {
	for _, size := range iconSizes {
		t.Run(fmt.Sprintf("%d px", size), func(t *testing.T) { checkIcon(t, size) })
	}
}

// checkIcon checks the icon at size.
func checkIcon(t *testing.T, size int) {
	t.Helper()
	img := drawIcon(size)
	if got := img.Bounds().Size(); got.X != size || got.Y != size {
		t.Fatalf("the icon at %d px is %v", size, got)
	}
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Errorf("at %d px the corner isn't transparent", size)
	}
	// The 3 must still be on the screen: some of its left two thirds is
	// much greener than it is red or blue.
	green := 0
	for y := range size {
		for x := range size * 2 / 3 {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if c.A > 200 && int(c.G) > 100 && int(c.G) > 2*int(c.R) && int(c.G) > 2*int(c.B) {
				green++
			}
		}
	}
	if share := float64(green) / float64(size*size); share < 0.05 {
		t.Errorf("at %d px %.1f%% of the icon is the green 3, want 5%% or more", size, 100*share)
	}
}

func TestArchive(t *testing.T) {
	var buf bytes.Buffer
	files := []file{{"kablaam.exe", []byte("MZ")}, {"licenses/kablaam.txt", []byte("MIT")}}
	if err := archive(&buf, "kablaam-v1", files); err != nil {
		t.Fatalf("archive: %v", err)
	}

	r, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("read it back: %v", err)
	}
	got := map[string]string{}
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		got[f.Name] = string(data)
	}
	want := map[string]string{"kablaam-v1/kablaam.exe": "MZ", "kablaam-v1/licenses/kablaam.txt": "MIT"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the zip has %v, want %v", got, want)
	}
}
