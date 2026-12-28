package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// licenceFolder is where the licences are in the zip.
const licenceFolder = "licenses"

// goPackage is what go list says of a package.
type goPackage struct {
	Dir    string
	Module *goModule // nil for the standard library
}

// goModule is a package's module.
type goModule struct {
	Path string
	Dir  string
	Main bool // whether it is this repo
}

// licencePattern matches the names of the files that a library's terms are in.
var licencePattern = regexp.MustCompile(`(?i)^(licen[cs]e|notice|patents|copying)(\.(md|txt))?$`)

// licenceName is name with an extension, so that Windows can open it.
func licenceName(name string) string {
	if path.Ext(name) == "" {
		return name + ".txt"
	}
	return name
}

// ownLicences are the terms of what this repo has in the .exe: the code, the
// fonts and the art. The art's are part of the notes beside it.
func ownLicences(root string) ([]file, error) {
	sources := map[string]string{ // the name in the zip, and the path in the repo
		"kablaam.txt":     "LICENSE",
		"art/tv.md":       "frontend/tv/model/README.md",
		"art/debugger.md": "internal/widget/kit/README.md",
	}
	fonts, err := filepath.Glob(filepath.Join(root, "internal", "widget", "fonts", "OFL-*.txt"))
	if err != nil {
		return nil, err
	}
	for _, f := range fonts {
		name := filepath.Base(f)
		sources["fonts/"+name] = "internal/widget/fonts/" + name
	}
	var files []file
	for name, source := range sources {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(source)))
		if err != nil {
			return nil, err
		}
		files = append(files, file{path.Join(licenceFolder, name), data})
	}
	sortFiles(files)
	return files, nil
}

// goLicences are the terms of Go, whose standard library and runtime are in the
// .exe.
func goLicences() ([]file, error) {
	root, err := command("", nil, "go", "env", "GOROOT")
	if err != nil {
		return nil, err
	}
	dir := strings.TrimSpace(string(root))
	files, err := licencesIn(dir, path.Join(licenceFolder, "go"))
	if err == nil && len(files) == 0 {
		err = fmt.Errorf("no licence found for Go, in %s", dir)
	}
	return files, err
}

// libraryLicences are the terms of the libraries that pkgs come from: the licences
// in each package's folder, and in those above it up to its module's. A library
// with none is an error, since it can't be shipped.
func libraryLicences(pkgs []goPackage) ([]file, error) {
	seen := map[string]bool{} // the folders looked in
	var files []file
	modules := map[string]int{} // how many licences each has
	for _, p := range pkgs {
		if p.Module == nil || p.Module.Main {
			continue
		}
		modules[p.Module.Path] += 0
		for dir := p.Dir; ; dir = filepath.Dir(dir) {
			rel, err := filepath.Rel(p.Module.Dir, dir)
			if err != nil || !filepath.IsLocal(rel) {
				return nil, fmt.Errorf("%s isn't in its module's folder, %s", p.Dir, p.Module.Dir)
			}
			if !seen[dir] {
				seen[dir] = true
				found, err := licencesIn(dir, path.Join(licenceFolder, "libraries", p.Module.Path, filepath.ToSlash(rel)))
				if err != nil {
					return nil, err
				}
				files = append(files, found...)
				modules[p.Module.Path] += len(found)
			}
			if rel == "." {
				break
			}
		}
	}
	for module, n := range modules {
		if n == 0 {
			return nil, fmt.Errorf("no licence found for %s", module)
		}
	}
	sortFiles(files)
	return files, nil
}

// licencesIn are the licences in the folder dir, as they go in the zip's folder.
func licencesIn(dir, folder string) ([]file, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []file
	for _, e := range entries {
		if e.IsDir() || !licencePattern.MatchString(e.Name()) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		files = append(files, file{path.Join(folder, licenceName(e.Name())), data})
	}
	return files, nil
}

// sortFiles sorts files by name.
func sortFiles(files []file) {
	slices.SortFunc(files, func(a, b file) int { return strings.Compare(a.name, b.name) })
}
