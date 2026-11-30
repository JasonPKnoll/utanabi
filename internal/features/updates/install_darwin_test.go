//go:build darwin && !server && !ios

package updates

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestTheMacAppIsReplacedByTheReleasesZip(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	apps := filepath.Join(dir, "Applications")
	app := filepath.Join(apps, "Utanabi.app")
	built := filepath.Join(dir, "built", "Utanabi.app")
	for path, body := range map[string]string{app: "0.1.2", built: "0.1.3"} {
		if err := os.MkdirAll(filepath.Join(path, "Contents", "MacOS"), 0o700); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(path, "Contents", "MacOS", "utanabi"), []byte(body), 0o600); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	// The release's zip, made as scripts/package-macos.sh makes it.
	zip := filepath.Join(dir, "Utanabi-macos.zip")
	//nolint:gosec // ditto is the system's, and the paths are this test's own.
	if out, err := exec.CommandContext(t.Context(), "/usr/bin/ditto", "-c", "-k", "--keepParent", built, zip).CombinedOutput(); err != nil {
		t.Fatalf("ditto: %v %s", err, out)
	}

	m := &macApp{bundle: app}
	if m.How() != InstallSelf {
		t.Fatalf("How = %s, want self for an app in a folder it can write", m.How())
	}
	if _, err := m.Dir(); err != nil {
		t.Fatalf("Dir: %v", err)
	}
	if err := m.Apply(t.Context(), zip); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(app, "Contents", "MacOS", "utanabi")); err != nil || string(got) != "0.1.3" {
		t.Errorf("the app is %q, %v, want the release's", got, err)
	}
	if entries, err := os.ReadDir(apps); err != nil || len(entries) != 1 {
		t.Errorf("Applications holds %v, %v, want only Utanabi.app", entries, err)
	}
}

func TestAMacAppOutsideABundleOffersTheDownload(t *testing.T) {
	t.Parallel()

	if got := (&macApp{}).How(); got != InstallDownload {
		t.Errorf("How = %s, want download", got)
	}
}
