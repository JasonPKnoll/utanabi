//go:build android && !server

package updates

import (
	"context"
	"errors"
)

// androidApp can't install over itself: the download opens, and Android's installer takes it from there.
type androidApp struct{}

// NewInstaller returns the installer for the Android app.
func NewInstaller() Installer { return androidApp{} }

func (androidApp) How() string                         { return InstallDownload }
func (androidApp) Asset() string                       { return "Utanabi-android.apk" }
func (androidApp) Dir() (string, error)                { return "", errors.ErrUnsupported }
func (androidApp) Apply(context.Context, string) error { return errors.ErrUnsupported }
func (androidApp) Restart(context.Context) error       { return errors.ErrUnsupported }
