// Command release builds the Windows download: a zip with kablaam.exe, a README
// for players, and the licences of everything in it.
//
//	go run ./cmd/release -version v1 -out <folder>
//
// The release workflow runs it on each push to a release branch
// (docs/agents/releases.md).
//
// It writes <folder>/kablaam-v1-windows-amd64.zip, from the files as they are now,
// committed or not. The .exe has no console window, and carries its version and an
// icon, which Ebitengine gives the window too. It isn't signed.
//
// The icon and the version are put in with go-winres, which the first run
// downloads. A Go program can't overwrite a file under Documents
// (docs/agents/windows.md), so write to a scratch folder.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// goWinres is the tool that puts resources in an .exe, pinned.
const goWinres = "github.com/tc-hib/go-winres@v0.3.3"

func main() {
	version := flag.String("version", "", "the release to build, such as v1 or v1.2")
	out := flag.String("out", "", "the folder to write the zip to")
	flag.Parse()
	if *version == "" || *out == "" || flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: release -version v1 -out <folder>")
		os.Exit(2)
	}
	path, err := run(*version, *out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "release:", err)
		os.Exit(1)
	}
	fmt.Println(path)
}

// file is a file for the zip, its name slash-separated.
type file struct {
	name string
	data []byte
}

// run builds the release called version, writes its zip in the folder out, and
// returns the zip's path.
func run(version, out string) (string, error) {
	if _, err := fileVersion(version); err != nil {
		return "", err
	}
	top, err := command("", nil, "git", "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	root := strings.TrimSpace(string(top))

	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		return "", err
	}
	if readme, err = playersReadme(readme); err != nil {
		return "", err
	}
	own, err := ownLicences(root)
	if err != nil {
		return "", err
	}
	pkgs, err := packages(root)
	if err != nil {
		return "", err
	}
	libraries, err := libraryLicences(pkgs)
	if err != nil {
		return "", err
	}
	golang, err := goLicences()
	if err != nil {
		return "", err
	}
	exe, err := build(root, version)
	if err != nil {
		return "", err
	}

	files := []file{{"kablaam.exe", exe}, {"README.txt", readme}}
	files = append(files, own...)
	files = append(files, golang...)
	files = append(files, libraries...)
	var buf bytes.Buffer
	if err := archive(&buf, "kablaam-"+version, files); err != nil {
		return "", err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(out, "kablaam-"+version+"-windows-amd64.zip")
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// windowsEnv is the environment that makes the go command work on the release's
// platform, whatever this one is.
var windowsEnv = []string{"GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0"}

// packages lists every package built into the release.
func packages(root string) ([]goPackage, error) {
	list, err := command(root, windowsEnv, "go", "list", "-deps", "-json=Dir,Module", "./cmd/kablaam")
	if err != nil {
		return nil, err
	}
	var pkgs []goPackage
	for dec := json.NewDecoder(bytes.NewReader(list)); ; {
		var p goPackage
		switch err := dec.Decode(&p); {
		case errors.Is(err, io.EOF):
			return pkgs, nil
		case err != nil:
			return nil, fmt.Errorf("go list: %w", err)
		}
		pkgs = append(pkgs, p)
	}
}

// build is kablaam.exe, with version and the icon in it.
func build(root, version string) ([]byte, error) {
	dir, err := os.MkdirTemp("", "kablaam-release")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir) // a scratch folder left behind doesn't spoil the release

	path := filepath.Join(dir, "kablaam.exe")
	ldflags := "-s -w -H windowsgui -X main.version=" + version
	if _, err := command(root, windowsEnv, "go", "build", "-trimpath", "-ldflags", ldflags, "-o", path, "./cmd/kablaam"); err != nil {
		return nil, err
	}

	config, err := resources(version, iconSizes)
	if err != nil {
		return nil, err
	}
	const configName = "winres.json"
	if err := os.WriteFile(filepath.Join(dir, configName), config, 0o644); err != nil {
		return nil, err
	}
	for _, size := range iconSizes {
		var buf bytes.Buffer
		if err := png.Encode(&buf, drawIcon(size)); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(dir, iconFile(size)), buf.Bytes(), 0o644); err != nil {
			return nil, err
		}
	}
	if _, err := command(dir, nil, "go", "run", goWinres, "patch", "--no-backup", "--in", configName, path); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// command runs a command in dir, with env added to the environment, and returns
// what it prints.
func command(dir string, env []string, name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w\n%s", name, args[0], err, stderr.Bytes())
	}
	return out, nil
}

// archive writes files to w as a zip, all in one folder, so that they stay
// together wherever it is extracted.
func archive(w io.Writer, folder string, files []file) error {
	z := zip.NewWriter(w)
	now := time.Now()
	for _, f := range files {
		fw, err := z.CreateHeader(&zip.FileHeader{Name: folder + "/" + f.name, Method: zip.Deflate, Modified: now})
		if err != nil {
			return err
		}
		if _, err := fw.Write(f.data); err != nil {
			return err
		}
	}
	return z.Close()
}
