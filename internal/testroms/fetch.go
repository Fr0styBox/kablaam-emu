// Package testroms is the Test-ROM harness's library: the Manifest of test
// ROMs, the judges that decide whether a ROM passed, and the fetching and
// caching of the external test data the Core is checked against. TestROMs in
// harness_test.go runs it. See docs/agents/test-rom-harness.md.
package testroms

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
)

// File is one file of a Source, pinned by its SHA-256.
type File struct {
	Name   string // name upstream and in the cache, e.g. "a9.json"
	SHA256 string // lower-case hex
}

// Source is a set of files served from one base URL.
type Source struct {
	BaseURL string // each file is fetched from BaseURL + "/" + Name
	Files   []File
}

// Report says what a Fetch did.
type Report struct {
	Downloaded int
	Skipped    int   // already cached with the right hash
	Bytes      int64 // bytes downloaded
}

// HashMismatchError reports a downloaded file whose SHA-256 is not the pinned
// one. The file is not kept.
type HashMismatchError struct {
	Name      string
	Want, Got string // lower-case hex
}

func (e *HashMismatchError) Error() string {
	return fmt.Sprintf("%s: sha256 %s, want %s", e.Name, e.Got, e.Want)
}

// Fetch downloads every file of src into dir, refusing any file whose SHA-256
// does not match. Files already in dir with the right hash are skipped; any
// other file at that name is replaced.
func Fetch(ctx context.Context, client *http.Client, src Source, dir string) (Report, error) {
	var rep Report
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return rep, err
	}
	for _, f := range src.Files {
		path := filepath.Join(dir, f.Name)
		if err := fetchFile(ctx, client, src.BaseURL+"/"+f.Name, path, f.SHA256, &rep); err != nil {
			return rep, err
		}
	}
	return rep, nil
}

// Asset is one file the harness reads, with where it comes from and its
// pinned hash. Manifest entries carry them, and FetchAssets fetches them.
//
// A fetched asset lives in the cache directory (testdata/cache). A committed
// one, such as a zlib-licensed ROM kept in the repository, has no URL and
// lives in testdata/roms instead.
type Asset struct {
	Path   string // under its directory, slash-separated, e.g. "nestest/nestest.nes"
	URL    string // empty for a committed asset
	SHA256 string // lower-case hex
}

// Committed reports whether a is kept in testdata/roms rather than fetched.
func (a Asset) Committed() bool {
	return a.URL == ""
}

// FetchAssets downloads each asset to its Path under cacheDir, as Fetch does
// for a Source: a file whose SHA-256 doesn't match is refused, and one
// already cached with the right hash is skipped. An asset listed more than
// once is fetched once, and a Committed one is not fetched at all.
func FetchAssets(ctx context.Context, client *http.Client, assets []Asset, cacheDir string) (Report, error) {
	var rep Report
	seen := make(map[string]bool)
	for _, a := range assets {
		if seen[a.Path] || a.Committed() {
			continue
		}
		seen[a.Path] = true
		path := filepath.Join(cacheDir, filepath.FromSlash(a.Path))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return rep, err
		}
		if err := fetchFile(ctx, client, a.URL, path, a.SHA256, &rep); err != nil {
			return rep, err
		}
	}
	return rep, nil
}

// fetchFile makes path hold url's content with SHA-256 want, downloading it
// unless path already does, and counts what it did in rep.
func fetchFile(ctx context.Context, client *http.Client, url, path, want string, rep *Report) error {
	got, err := hashFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if got == want {
		rep.Skipped++
		return nil
	}
	n, err := download(ctx, client, url, path, want)
	if err != nil {
		return err
	}
	rep.Downloaded++
	rep.Bytes += n
	return nil
}

// hashFile returns the lower-case hex SHA-256 of the file at path.
func hashFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	h := sha256.New()
	if _, err := io.Copy(h, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// download writes url to a temporary file beside path, checks its SHA-256
// against want, then renames it into place, so path never holds a partial or
// unverified download.
func download(ctx context.Context, client *http.Client, url, path, want string) (int64, error) {
	resp, err := get(ctx, client, url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return 0, err
	}
	defer os.Remove(tmp.Name()) // no-op once renamed

	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), resp.Body)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return 0, fmt.Errorf("get %s: %w", url, err)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		return 0, &HashMismatchError{Name: filepath.Base(path), Want: want, Got: got}
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return 0, err
	}
	return n, nil
}

// Download returns the body at url, unpinned: it is how a new file's hash is
// found before it joins the Manifest. Anything already pinned goes through
// Fetch or FetchAssets, which check the hash.
func Download(ctx context.Context, client *http.Client, url string) ([]byte, error) {
	resp, err := get(ctx, client, url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", url, err)
	}
	return body, nil
}

// get sends a GET for url and returns the response if its status is 200 OK.
// The caller closes the body.
func get(ctx context.Context, client *http.Client, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("get %s: %s", url, resp.Status)
	}
	return resp, nil
}
