package testroms_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/testroms"
)

func TestDownload(t *testing.T) {
	_, url := serve(t, map[string]string{"/cpu_reset/registers.nes": "rom bytes"})

	got, err := testroms.Download(context.Background(), http.DefaultClient, url+"/cpu_reset/registers.nes")
	if err != nil {
		t.Fatalf("Download: %v", err)
	}
	if string(got) != "rom bytes" {
		t.Errorf("Download = %q, want %q", got, "rom bytes")
	}
}

func TestDownloadNotFound(t *testing.T) {
	_, url := serve(t, nil)

	_, err := testroms.Download(context.Background(), http.DefaultClient, url+"/missing.nes")
	if err == nil {
		t.Error("Download of a missing file: no error")
	}
}

// BlarggURL must point where the Manifest's blargg entries already do, so a
// new pin comes from the same mirror commit.
func TestBlarggURLMatchesManifest(t *testing.T) {
	const name, path = "blargg/cpu_reset/registers", "cpu_reset/registers.nes"
	for _, e := range testroms.Manifest {
		if e.Name != name {
			continue
		}
		if got := testroms.BlarggURL(path); got != e.ROM.URL {
			t.Errorf("BlarggURL(%q) = %s, want the Manifest's %s", path, got, e.ROM.URL)
		}
		return
	}
	t.Fatalf("no Manifest entry %s", name)
}
