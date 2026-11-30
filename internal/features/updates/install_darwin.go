//go:build darwin && !server && !ios

package updates

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// macApp updates Utanabi.app in place: the zip unpacked beside it with ditto, which keeps its links and signature, and
// swapped in. An app macOS runs from a read-only copy (opened straight from Downloads), or from a folder you can't
// write, gets the download instead.
type macApp struct {
	bundle string
	dir    string
}

// NewInstaller returns the installer for this Mac app.
func NewInstaller() Installer {
	m := &macApp{}
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			// The executable is Utanabi.app/Contents/MacOS/utanabi.
			if b := filepath.Dir(filepath.Dir(filepath.Dir(real))); strings.HasSuffix(b, ".app") {
				m.bundle = b
			}
		}
	}
	return m
}

func (m *macApp) How() string {
	if m.bundle == "" || !writable(filepath.Dir(m.bundle)) {
		return InstallDownload
	}
	return InstallSelf
}

func (m *macApp) Asset() string { return "Utanabi-macos.zip" }

func (m *macApp) Dir() (string, error) {
	dir, err := updateDir(m.bundle)
	m.dir = dir
	return dir, err
}

func (m *macApp) Apply(ctx context.Context, file string) error {
	out := filepath.Join(m.dir, "unpacked")
	//nolint:gosec // ditto is the system's, and the zip is the release's, checked against its SHA-256.
	if b, err := exec.CommandContext(ctx, "/usr/bin/ditto", "-x", "-k", file, out).CombinedOutput(); err != nil {
		return fmt.Errorf("updates: download not unpacked (%v: %s)", err, strings.TrimSpace(string(b)))
	}
	app := filepath.Join(out, filepath.Base(m.bundle))
	if _, err := os.Stat(filepath.Join(app, "Contents", "MacOS")); err != nil {
		return errors.New("updates: the download has no app in it")
	}
	if err := swapInto(m.bundle, app); err != nil {
		return err
	}
	if err := os.RemoveAll(m.dir); err != nil {
		return fmt.Errorf("updates: download not cleared (%v)", err)
	}
	return nil
}

func (m *macApp) Restart(context.Context) error {
	// -n opens a new copy, the new version, while this one quits.
	//nolint:gosec,noctx // open is the system's; the new app runs on after this one, so it isn't tied to a context.
	if err := exec.Command("/usr/bin/open", "-n", m.bundle).Start(); err != nil {
		return fmt.Errorf("updates: new version not opened (%v)", err)
	}
	return nil
}
