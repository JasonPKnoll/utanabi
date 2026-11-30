package translations

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

type entry struct {
	name, body, link string
}

func tarGz(t *testing.T, entries ...entry) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		h := &tar.Header{Name: e.name, Mode: 0o755, Size: int64(len(e.body)), Typeflag: tar.TypeReg}
		if e.link != "" {
			h = &tar.Header{Name: e.name, Linkname: e.link, Typeflag: tar.TypeSymlink}
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatalf("tar header: %v", err)
		}
		if e.link == "" {
			if _, err := tw.Write([]byte(e.body)); err != nil {
				t.Fatalf("tar write: %v", err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("tar close: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	return buf.Bytes()
}

func files(t *testing.T, dir string) []string {
	t.Helper()
	list, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	var names []string
	for _, e := range list {
		names = append(names, e.Name())
	}
	slices.Sort(names)
	return names
}

func TestUnpackKeepsTheServerProgramAndItsLibrariesFlat(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	archive := filepath.Join(dir, "a.tar.gz")
	data := tarGz(t,
		entry{name: "llama-b1/llama-server", body: "#!/bin/sh"},
		entry{name: "llama-b1/llama-cli", body: "other program"},
		entry{name: "llama-b1/libllama.dylib", body: "lib"},
		entry{name: "llama-b1/libllama.1.dylib", link: "libllama.dylib"},
		entry{name: "llama-b1/LICENSE", body: "MIT"},
		entry{name: "llama-b1/README.md", body: "docs"},
	)
	if err := os.WriteFile(archive, data, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	out := filepath.Join(dir, "out")
	if err := unpack(archive, out, false); err != nil {
		t.Fatalf("unpack: %v", err)
	}
	if got, want := files(t, out), []string{"LICENSE", "libllama.1.dylib", "libllama.dylib", "llama-server"}; !reflect.DeepEqual(got, want) {
		t.Errorf("unpacked %v, want %v", got, want)
	}
	if target, err := os.Readlink(filepath.Join(out, "libllama.1.dylib")); err != nil || target != "libllama.dylib" {
		t.Errorf("link = %q, %v, want libllama.dylib", target, err)
	}
}

func TestUnpackRefusesALinkOutOfItsFolder(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		link string
	}{
		{"up a folder", "../../etc/passwd"},
		{"an absolute path", "/etc/passwd"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			archive := filepath.Join(dir, "a.tar.gz")
			if err := os.WriteFile(archive, tarGz(t, entry{name: "x/libevil.so", link: tt.link}), 0o600); err != nil {
				t.Fatalf("write: %v", err)
			}
			if err := unpack(archive, filepath.Join(dir, "out"), false); err == nil {
				t.Errorf("unpack accepted a link to %q, want an error", tt.link)
			}
		})
	}
}

func TestUnpackTakesOnlyTheNameOfAPathThatClimbsOut(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	archive := filepath.Join(dir, "a.tar.gz")
	if err := os.WriteFile(archive, tarGz(t, entry{name: "../../llama-server", body: "x"}), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	out := filepath.Join(dir, "out")
	if err := unpack(archive, out, false); err != nil {
		t.Fatalf("unpack: %v", err)
	}
	if got := files(t, out); !reflect.DeepEqual(got, []string{"llama-server"}) {
		t.Errorf("unpacked %v, want llama-server inside the folder", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "..", "llama-server")); err == nil {
		t.Error("a file was written outside the folder")
	}
}

func TestUnpackAZip(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range []string{"llama-server.exe", "ggml.dll", "llama-cli.exe"} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create: %v", err)
		}
		if _, err := w.Write([]byte(name)); err != nil {
			t.Fatalf("zip write: %v", err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	dir := t.TempDir()
	archive := filepath.Join(dir, "a.zip")
	if err := os.WriteFile(archive, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	out := filepath.Join(dir, "out")
	if err := unpack(archive, out, true); err != nil {
		t.Fatalf("unpack: %v", err)
	}
	if got, want := files(t, out), []string{"ggml.dll", "llama-server.exe"}; !reflect.DeepEqual(got, want) {
		t.Errorf("unpacked %v, want %v", got, want)
	}
}

func pinned(url string, body []byte) download {
	sum := sha256.Sum256(body)
	return download{url: url, sha256: hex.EncodeToString(sum[:]), size: int64(len(body))}
}

// fakeRelease serves a llama.cpp release and a model, and returns a LocalLlama pinned to them in dir.
func fakeRelease(t *testing.T, dir string, model []byte) *LocalLlama {
	t.Helper()
	release := tarGz(t, entry{name: "llama-" + llamaBuild + "/llama-server", body: "#!/bin/sh"},
		entry{name: "llama-" + llamaBuild + "/libllama.so", body: "lib"})
	mux := http.NewServeMux()
	mux.HandleFunc("/release.tar.gz", func(w http.ResponseWriter, _ *http.Request) {
		if _, err := w.Write(release); err != nil {
			t.Errorf("write: %v", err)
		}
	})
	mux.HandleFunc("/model.gguf", func(w http.ResponseWriter, _ *http.Request) {
		if _, err := w.Write(model); err != nil {
			t.Errorf("write: %v", err)
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	l, err := NewLocalLlama(dir, srv.Client())
	if err != nil {
		t.Fatalf("NewLocalLlama: %v", err)
	}
	l.ok = true
	l.runtime = pinned(srv.URL+"/release.tar.gz", release)
	l.model = pinned(srv.URL+"/model.gguf", []byte("the model"))
	return l
}

func waitInstalled(t *testing.T, l *LocalLlama) Local {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if st := l.Status(); !st.Installing {
			return st
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the install didn't finish")
	return Local{}
}

func TestLocalLlamaInstallsTheReleaseAndTheModelInItsFolder(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "translation")
	l := fakeRelease(t, dir, []byte("the model"))
	if err := l.Install(t.Context()); err != nil {
		t.Fatalf("Install: %v", err)
	}
	st := waitInstalled(t, l)
	if !st.Installed || st.Error != "" || st.Done != l.runtime.size+l.model.size {
		t.Fatalf("Status = %+v, want installed with every byte counted", st)
	}
	if got := files(t, dir); !reflect.DeepEqual(got, []string{modelFile, "installed", "llama-" + llamaBuild}) {
		t.Errorf("folder holds %v, want the model, the program's folder, and the marker", got)
	}
	if err := l.Remove(t.Context()); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) || l.Status().Installed {
		t.Errorf("after Remove: stat err %v, installed %v, want the folder gone", err, l.Status().Installed)
	}
}

func TestLocalLlamaKeepsNothingFromADownloadThatIsntThePinnedFile(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "translation")
	l := fakeRelease(t, dir, []byte("not the model that was pinned"))
	if err := l.Install(t.Context()); err != nil {
		t.Fatalf("Install: %v", err)
	}
	st := waitInstalled(t, l)
	if st.Installed || st.Error == "" {
		t.Fatalf("Status = %+v, want not installed, with an error", st)
	}
	for _, name := range files(t, dir) {
		if strings.HasSuffix(name, ".gguf") || strings.HasSuffix(name, ".download") || name == "installed" {
			t.Errorf("kept %s, want no model, download, or marker", name)
		}
	}
	if _, err := l.acquire(t.Context()); err == nil {
		t.Error("acquire started a model that isn't installed")
	}
}

// The model's server runs in its own folder, so a relative folder for the model would be looked for inside it.
func TestLocalLlamaKeepsItsFolderAsAnAbsolutePath(t *testing.T) {
	t.Parallel()

	l, err := NewLocalLlama(filepath.Join("data", "translation"), http.DefaultClient)
	if err != nil {
		t.Fatalf("NewLocalLlama: %v", err)
	}
	for _, path := range []string{l.serverPath(), l.modelPath(), l.binDir()} {
		if !filepath.IsAbs(path) {
			t.Errorf("%s is relative, want an absolute path", path)
		}
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if want := filepath.Join(wd, "data", "translation", modelFile); l.modelPath() != want {
		t.Errorf("modelPath = %s, want %s", l.modelPath(), want)
	}
}
