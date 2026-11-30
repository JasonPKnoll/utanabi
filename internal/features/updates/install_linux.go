//go:build linux && !server && !android

package updates

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// appImage updates an AppImage in place: the new one downloaded beside it and swapped in. The AppImage runtime says
// where the running one is, in APPIMAGE. A .deb or .rpm install has none, and needs your password to update, so it
// gets the download instead.
type appImage struct {
	path string
}

// NewInstaller returns the installer for this Linux app.
func NewInstaller() Installer {
	return &appImage{path: os.Getenv("APPIMAGE")}
}

func (a *appImage) How() string {
	if a.path == "" || !writable(filepath.Dir(a.path)) {
		return InstallDownload
	}
	return InstallSelf
}

func (a *appImage) Asset() string { return "Utanabi-linux-x86_64.AppImage" }

func (a *appImage) Dir() (string, error) { return updateDir(a.path) }

func (a *appImage) Apply(_ context.Context, file string) error {
	//nolint:gosec // An AppImage has to be executable to run; it's the release's, checked against its SHA-256.
	if err := os.Chmod(file, 0o755); err != nil {
		return fmt.Errorf("updates: download not made runnable (%v)", err)
	}
	if err := swapInto(a.path, file); err != nil {
		return err
	}
	if err := os.RemoveAll(filepath.Join(filepath.Dir(a.path), ".utanabi-update")); err != nil {
		return fmt.Errorf("updates: download not cleared (%v)", err)
	}
	return nil
}

func (a *appImage) Restart(context.Context) error {
	//nolint:gosec,noctx // The AppImage is the one just installed; it runs on after this one, tied to no context.
	if err := exec.Command(a.path).Start(); err != nil {
		return fmt.Errorf("updates: new version not opened (%v)", err)
	}
	return nil
}
