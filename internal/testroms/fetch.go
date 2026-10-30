// Package testroms fetches and caches the external test data the Core is
// checked against. See docs/agents/test-rom-harness.md.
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
		got, err := hashFile(path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return rep, err
		}
		if got == f.SHA256 {
			rep.Skipped++
			continue
		}
		n, err := download(ctx, client, src.BaseURL+"/"+f.Name, path, f.SHA256)
		if err != nil {
			return rep, err
		}
		rep.Downloaded++
		rep.Bytes += n
	}
	return rep, nil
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
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("get %s: %s", url, resp.Status)
	}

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
