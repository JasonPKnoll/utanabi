//go:build !server && ((darwin && !ios) || (linux && !android))

package updates

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// swapInto puts replacement where target is, a file or a folder (a Mac's Utanabi.app), so the next start opens it.
// The two must be on the same disk, so each move is a rename. When the second move fails the first is undone, so the
// app is never left without itself. The old one is removed last; the running app keeps what it has open.
func swapInto(target, replacement string) error {
	old := target + ".old-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	if err := os.Rename(target, old); err != nil {
		return fmt.Errorf("updates: app not moved aside (%v)", err)
	}
	if err := os.Rename(replacement, target); err != nil {
		if undo := os.Rename(old, target); undo != nil {
			return fmt.Errorf("updates: new app not moved in (%v), and the old one not put back (%v)", err, undo)
		}
		return fmt.Errorf("updates: new app not moved in (%v)", err)
	}
	if err := os.RemoveAll(old); err != nil {
		return fmt.Errorf("updates: old app not removed (%v)", err)
	}
	return nil
}

// writable reports whether the app can make files in dir, which replacing itself there needs.
func writable(dir string) bool {
	f, err := os.CreateTemp(dir, ".utanabi-write-check-*")
	if err != nil {
		return false
	}
	name := f.Name()
	return errors.Join(f.Close(), os.Remove(name)) == nil
}

// Shared by the installers that replace the app in its own folder, the Mac app and the AppImage.

// updateDir is the folder beside the app that a download is unpacked in, so moving it into place is a rename.
func updateDir(beside string) (string, error) {
	dir := filepath.Join(filepath.Dir(beside), ".utanabi-update")
	if err := os.RemoveAll(dir); err != nil {
		return "", fmt.Errorf("updates: old download not cleared (%v)", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("updates: download folder not made (%v)", err)
	}
	return dir, nil
}
