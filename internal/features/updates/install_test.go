//go:build !server && ((darwin && !ios) || (linux && !android))

package updates

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSwapIntoPutsTheNewAppInPlaceAndRemovesTheOld(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	app := filepath.Join(dir, "Utanabi.app")
	next := filepath.Join(dir, ".utanabi-update", "Utanabi.app")
	for path, body := range map[string]string{app: "old", next: "new"} {
		if err := os.MkdirAll(filepath.Join(path, "Contents"), 0o700); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(path, "Contents", "version"), []byte(body), 0o600); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	if err := swapInto(app, next); err != nil {
		t.Fatalf("swapInto: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(app, "Contents", "version")); err != nil || string(got) != "new" {
		t.Errorf("app holds %q, %v, want the new one", got, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, e := range entries {
		if e.Name() != "Utanabi.app" && e.Name() != ".utanabi-update" {
			t.Errorf("left %s behind", e.Name())
		}
	}
}

func TestSwapIntoPutsTheOldAppBackWhenTheNewOneCantMoveIn(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	app := filepath.Join(dir, "Utanabi.app")
	if err := os.MkdirAll(app, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := swapInto(app, filepath.Join(dir, "missing.app")); err == nil {
		t.Fatal("swapInto moved in an app that isn't there")
	}
	if _, err := os.Stat(app); err != nil {
		t.Errorf("the old app wasn't put back: %v", err)
	}
}

func TestWritable(t *testing.T) {
	t.Parallel()

	if !writable(t.TempDir()) {
		t.Error("a temp folder isn't writable")
	}
	if writable(filepath.Join(t.TempDir(), "missing")) {
		t.Error("a missing folder is writable")
	}
}
