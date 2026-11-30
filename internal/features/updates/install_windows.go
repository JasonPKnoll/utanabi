//go:build windows && !server

package updates

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// windowsApp updates with the release's installer: downloaded and checked, then, on Restart, run silently once this
// app has quit (a small script waits a moment, runs it, and opens the app again), since Windows can't replace a
// program that's running.
type windowsApp struct {
	exe       string
	dir       string
	installer string
}

// NewInstaller returns the installer for this Windows app.
func NewInstaller() Installer {
	exe, err := os.Executable()
	if err != nil {
		exe = ""
	}
	return &windowsApp{exe: exe}
}

func (w *windowsApp) How() string {
	if w.exe == "" {
		return InstallDownload
	}
	return InstallSelf
}

func (w *windowsApp) Asset() string { return "Utanabi-windows-x64-setup.exe" }

func (w *windowsApp) Dir() (string, error) {
	w.dir = filepath.Join(os.TempDir(), "utanabi-update")
	if err := os.MkdirAll(w.dir, 0o700); err != nil {
		return "", fmt.Errorf("updates: download folder not made (%v)", err)
	}
	return w.dir, nil
}

func (w *windowsApp) Apply(_ context.Context, file string) error {
	w.installer = file
	return nil
}

const restartScript = "@echo off\r\n" +
	"timeout /t 2 /nobreak >nul\r\n" +
	"start \"\" /wait \"%~1\" /S\r\n" +
	"start \"\" \"%~2\"\r\n"

func (w *windowsApp) Restart(context.Context) error {
	script := filepath.Join(w.dir, "update.cmd")
	if err := os.WriteFile(script, []byte(restartScript), 0o600); err != nil {
		return fmt.Errorf("updates: update script not written (%v)", err)
	}
	//nolint:gosec,noctx // The installer is the release's, checked; it runs after this app quits, tied to no context.
	if err := exec.Command("cmd", "/C", script, w.installer, w.exe).Start(); err != nil {
		return fmt.Errorf("updates: installer not started (%v)", err)
	}
	return nil
}
