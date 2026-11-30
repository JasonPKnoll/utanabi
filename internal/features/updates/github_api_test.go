package updates

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func fakeGitHub(t *testing.T, body []byte, sum string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/repos/o/r/releases/latest", func(w http.ResponseWriter, _ *http.Request) {
		_, err := w.Write([]byte(`{"tag_name":"v0.1.3","html_url":"https://example.com/v0.1.3","assets":[` +
			`{"name":"Utanabi-macos.zip","browser_download_url":"` + srv.URL + `/zip","size":11},` +
			`{"name":"Utanabi-macos.zip.sha256","browser_download_url":"` + srv.URL + `/sum","size":64}]}`))
		if err != nil {
			t.Errorf("write: %v", err)
		}
	})
	mux.HandleFunc("/zip", func(w http.ResponseWriter, _ *http.Request) {
		if _, err := w.Write(body); err != nil {
			t.Errorf("write: %v", err)
		}
	})
	mux.HandleFunc("/sum", func(w http.ResponseWriter, _ *http.Request) {
		if _, err := w.Write([]byte(sum + "\n")); err != nil {
			t.Errorf("write: %v", err)
		}
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func sumOf(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func TestGitHubReadsTheLatestReleaseAndDownloadsAFileThatMatches(t *testing.T) {
	t.Parallel()

	body := []byte("the new app")
	srv := fakeGitHub(t, body, sumOf(body))
	g := NewGitHub(srv.URL, "o/r", srv.Client())
	rel, err := g.Latest(t.Context())
	if err != nil || rel.Version != "0.1.3" || rel.URL != "https://example.com/v0.1.3" || rel.Assets["Utanabi-macos.zip"].Size != 11 {
		t.Fatalf("Latest = %+v, %v", rel, err)
	}
	var done int64
	path, err := g.Download(t.Context(), rel, "Utanabi-macos.zip", t.TempDir(), func(n int64) { done = n })
	if err != nil {
		t.Fatalf("Download: %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "the new app" || done != 11 {
		t.Errorf("downloaded %q, %v, counted %d", got, err, done)
	}
}

func TestGitHubKeepsNothingThatDoesntMatchItsChecksum(t *testing.T) {
	t.Parallel()

	srv := fakeGitHub(t, []byte("not the app that was released"), sumOf([]byte("the new app")))
	g := NewGitHub(srv.URL, "o/r", srv.Client())
	rel, err := g.Latest(t.Context())
	if err != nil {
		t.Fatalf("Latest: %v", err)
	}
	dir := t.TempDir()
	if _, err := g.Download(t.Context(), rel, "Utanabi-macos.zip", dir, nil); err == nil {
		t.Fatal("Download accepted a file that doesn't match its checksum")
	}
	if _, err := os.Stat(filepath.Join(dir, "Utanabi-macos.zip")); !os.IsNotExist(err) {
		t.Errorf("the bad download was kept: %v", err)
	}
}

func TestGitHubFailsForAReleaseWithoutTheFile(t *testing.T) {
	t.Parallel()

	g := NewGitHub("http://unused", "o/r", http.DefaultClient)
	if _, err := g.Download(t.Context(), Release{Assets: map[string]Asset{}}, "x.zip", t.TempDir(), nil); err == nil {
		t.Error("Download found a file the release doesn't have")
	}
}
