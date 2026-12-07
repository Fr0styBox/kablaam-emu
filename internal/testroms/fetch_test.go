package testroms_test

import (
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/testroms"
)

// Fixture files and their SHA-256, computed once with sha256sum.
var (
	ldaFile = testroms.File{
		Name:   "a9.json",
		SHA256: "08409ce108cc084dbe6489bf8722706a08a73a2be46016456026f6d2c26c107f",
	}
	ldaBody = "lda immediate\n"

	staFile = testroms.File{
		Name:   "8d.json",
		SHA256: "1edd51aaf7a3f2c26ed2b8f0f98368bc32b0b1362850f7e8c2d77329bb81bd2a",
	}
	staBody = "sta absolute\n"
)

// fakeUpstream serves fixed bodies by path and counts requests per path.
type fakeUpstream struct {
	bodies map[string]string // "/a9.json" -> body

	mu   sync.Mutex
	hits map[string]int
}

func (f *fakeUpstream) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.hits[r.URL.Path]++
	f.mu.Unlock()

	body, ok := f.bodies[r.URL.Path]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Write([]byte(body))
}

func (f *fakeUpstream) hitCount(path string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.hits[path]
}

// serve starts an httptest server for bodies and returns the fake and its URL.
func serve(t *testing.T, bodies map[string]string) (*fakeUpstream, string) {
	t.Helper()
	f := &fakeUpstream{bodies: bodies, hits: map[string]int{}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return f, srv.URL
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestFetchDownloadsAndStores(t *testing.T) {
	_, url := serve(t, map[string]string{
		"/a9.json": ldaBody,
		"/8d.json": staBody,
	})
	dir := t.TempDir()
	src := testroms.Source{BaseURL: url, Files: []testroms.File{ldaFile, staFile}}

	got, err := testroms.Fetch(t.Context(), http.DefaultClient, src, dir)
	if err != nil {
		t.Fatalf("Fetch error: %v", err)
	}

	want := testroms.Report{Downloaded: 2, Bytes: int64(len(ldaBody) + len(staBody))}
	if got != want {
		t.Errorf("Fetch report = %+v, want %+v", got, want)
	}
	if got := readFile(t, filepath.Join(dir, "a9.json")); got != ldaBody {
		t.Errorf("a9.json = %q, want %q", got, ldaBody)
	}
	if got := readFile(t, filepath.Join(dir, "8d.json")); got != staBody {
		t.Errorf("8d.json = %q, want %q", got, staBody)
	}
}

func TestFetchRefusesHashMismatch(t *testing.T) {
	_, url := serve(t, map[string]string{"/a9.json": "tampered\n"})
	dir := t.TempDir()
	src := testroms.Source{BaseURL: url, Files: []testroms.File{ldaFile}}

	_, err := testroms.Fetch(t.Context(), http.DefaultClient, src, dir)

	mismatch, ok := errors.AsType[*testroms.HashMismatchError](err)
	if !ok {
		t.Fatalf("Fetch error = %v, want a *HashMismatchError", err)
	}
	if mismatch.Name != "a9.json" {
		t.Errorf("HashMismatchError.Name = %q, want %q", mismatch.Name, "a9.json")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		t.Errorf("cache holds %s after a hash mismatch, want it empty", e.Name())
	}
}

func TestFetchUsesCache(t *testing.T) {
	tests := []struct {
		name     string
		cached   string // a9.json's content before Fetch
		wantHits int    // requests for /a9.json
		want     testroms.Report
	}{
		{
			name:     "right hash is skipped",
			cached:   ldaBody,
			wantHits: 0,
			want:     testroms.Report{Skipped: 1},
		},
		{
			name:     "wrong hash is fetched again",
			cached:   "stale\n",
			wantHits: 1,
			want:     testroms.Report{Downloaded: 1, Bytes: int64(len(ldaBody))},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			upstream, url := serve(t, map[string]string{"/a9.json": ldaBody})
			dir := t.TempDir()
			path := filepath.Join(dir, "a9.json")
			if err := os.WriteFile(path, []byte(tt.cached), 0o644); err != nil {
				t.Fatal(err)
			}
			src := testroms.Source{BaseURL: url, Files: []testroms.File{ldaFile}}

			got, err := testroms.Fetch(t.Context(), http.DefaultClient, src, dir)
			if err != nil {
				t.Fatalf("Fetch error: %v", err)
			}

			if got != tt.want {
				t.Errorf("Fetch report = %+v, want %+v", got, tt.want)
			}
			if got := upstream.hitCount("/a9.json"); got != tt.wantHits {
				t.Errorf("requests for /a9.json = %d, want %d", got, tt.wantHits)
			}
			if got := readFile(t, path); got != ldaBody {
				t.Errorf("a9.json = %q, want %q", got, ldaBody)
			}
		})
	}
}

func TestFetchAssetsStoresEachPathOnce(t *testing.T) {
	upstream, url := serve(t, map[string]string{
		"/roms/a9.json": ldaBody,
		"/logs/8d.json": staBody,
	})
	lda := testroms.Asset{Path: "suite/a9.json", URL: url + "/roms/a9.json", SHA256: ldaFile.SHA256}
	sta := testroms.Asset{Path: "suite/logs/8d.json", URL: url + "/logs/8d.json", SHA256: staFile.SHA256}
	dir := t.TempDir()

	// Manifest entries share files, so the same Asset can come twice.
	got, err := testroms.FetchAssets(t.Context(), http.DefaultClient, []testroms.Asset{lda, sta, lda}, dir)
	if err != nil {
		t.Fatalf("FetchAssets error: %v", err)
	}

	want := testroms.Report{Downloaded: 2, Bytes: int64(len(ldaBody) + len(staBody))}
	if got != want {
		t.Errorf("FetchAssets report = %+v, want %+v", got, want)
	}
	if got := upstream.hitCount("/roms/a9.json"); got != 1 {
		t.Errorf("requests for /roms/a9.json = %d, want 1", got)
	}
	if got := readFile(t, filepath.Join(dir, "suite", "a9.json")); got != ldaBody {
		t.Errorf("suite/a9.json = %q, want %q", got, ldaBody)
	}
	if got := readFile(t, filepath.Join(dir, "suite", "logs", "8d.json")); got != staBody {
		t.Errorf("suite/logs/8d.json = %q, want %q", got, staBody)
	}
}

func TestFetchAssetsRefusesHashMismatch(t *testing.T) {
	_, url := serve(t, map[string]string{"/a9.json": "tampered\n"})
	asset := testroms.Asset{Path: "suite/a9.json", URL: url + "/a9.json", SHA256: ldaFile.SHA256}

	_, err := testroms.FetchAssets(t.Context(), http.DefaultClient, []testroms.Asset{asset}, t.TempDir())

	if _, ok := errors.AsType[*testroms.HashMismatchError](err); !ok {
		t.Fatalf("FetchAssets error = %v, want a *HashMismatchError", err)
	}
}

// A committed asset (one with no URL) is already in testdata/roms, so
// FetchAssets leaves it alone and fetches the rest.
func TestFetchAssetsSkipsCommitted(t *testing.T) {
	_, url := serve(t, map[string]string{"/a9.json": ldaBody})
	committed := testroms.Asset{Path: "suite/committed.nes", SHA256: staFile.SHA256}
	fetched := testroms.Asset{Path: "suite/a9.json", URL: url + "/a9.json", SHA256: ldaFile.SHA256}
	dir := t.TempDir()

	got, err := testroms.FetchAssets(t.Context(), http.DefaultClient, []testroms.Asset{committed, fetched}, dir)
	if err != nil {
		t.Fatalf("FetchAssets error: %v", err)
	}

	if want := (testroms.Report{Downloaded: 1, Bytes: int64(len(ldaBody))}); got != want {
		t.Errorf("FetchAssets report = %+v, want %+v", got, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "suite", "committed.nes")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("committed asset in the cache: Stat error = %v, want fs.ErrNotExist", err)
	}
}
