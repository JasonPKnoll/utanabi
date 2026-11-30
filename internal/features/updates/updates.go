// Package updates keeps the desktop app up to date: it asks for the newest release, and on Update now downloads this
// machine's file, checks it against its SHA-256, and puts it in place, so a restart opens the new version. Every merge
// to main is a release (.github/workflows/release-on-merge.yml), so this is how those reach the app. Where the app
// can't replace itself, a .deb or .rpm install or a phone, it offers the download instead; the server is updated on
// the machine it runs on, and has none of this.
package updates

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
)

// How this app gets a new version.
const (
	// InstallSelf: Update now downloads and installs it, and a restart opens it.
	InstallSelf = "self"
	// InstallDownload: the app can't replace itself here, so it opens the download.
	InstallDownload = "download"
	// InstallNone: no updates here, as for the server, or a build that isn't a release.
	InstallNone = "none"
)

// checkEvery is how long a check's answer is kept, so opening Settings again doesn't ask GitHub again.
const checkEvery = 15 * time.Minute

// Status is the app's version, the newest release's, and how far an install has got.
type Status struct {
	Current string `json:"current"`
	Latest  string `json:"latest"`
	// Available is true when the newest release is newer than this app.
	Available bool `json:"available"`
	// How is InstallSelf, InstallDownload, or InstallNone.
	How string `json:"how"`
	// NotesURL is the newest release's page.
	NotesURL string `json:"notesUrl"`
	// While it installs: bytes downloaded of Total. Ready is true once it's in place and a restart opens it.
	Installing bool   `json:"installing"`
	Done       int64  `json:"done"`
	Total      int64  `json:"total"`
	Ready      bool   `json:"ready"`
	Error      string `json:"error"`
}

// Release is a published release: its version (without the v), its page, and its files by name.
type Release struct {
	Version string
	URL     string
	Assets  map[string]Asset
}

// Asset is one file of a release.
type Asset struct {
	URL  string
	Size int64
}

// Releases is where releases come from.
type Releases interface {
	// Latest returns the newest published release.
	Latest(ctx context.Context) (Release, error)
	// Download fetches the asset to a file in dir, checks it against the release's SHA-256 for it (the asset of the
	// same name with .sha256 after it), and returns the file's path. progress is told how many bytes have come.
	Download(ctx context.Context, release Release, name, dir string, progress func(done int64)) (string, error)
}

// Installer is how this machine takes a new version.
type Installer interface {
	// How says whether the app can replace itself here: InstallSelf, InstallDownload, or InstallNone.
	How() string
	// Asset is the release file for this machine, such as Utanabi-macos.zip.
	Asset() string
	// Dir is a folder to download into.
	Dir() (string, error)
	// Apply puts the downloaded file in place, so a restart opens it. It leaves the app as it was when it fails.
	Apply(ctx context.Context, file string) error
	// Restart opens the new version; the caller then quits this one.
	Restart(ctx context.Context) error
}

var (
	errNotRelease = fault.Invalid("update", "updates are only for released builds")
	errNoUpdate   = fault.Invalid("update", "this is already the newest version")
	errNotHere    = fault.Invalid("update", "this app can't update itself here; download the new version instead")
	errNotReady   = fault.Invalid("update", "there's no update ready to restart into")
	errNoFile     = errors.New("updates: the release has no file for this machine")
)

// Updater checks for and installs updates for one running app.
type Updater struct {
	current  string
	releases Releases
	install  Installer
	now      func() time.Time
	// run starts the install in the background; tests run it at once.
	run func(func())

	mu      sync.Mutex
	latest  *Release
	checked time.Time
	state   Status
}

// NewUpdater returns the updater for an app at version current, which is "dev" for a build that isn't a release.
func NewUpdater(current string, releases Releases, install Installer, now func() time.Time) *Updater {
	return &Updater{current: current, releases: releases, install: install, now: now,
		run: func(f func()) { go f() }}
}

func (u *Updater) how() string {
	if u.install == nil || !released(u.current) {
		return InstallNone
	}
	return u.install.How()
}

// Status says whether there's a newer release, checking at most every few minutes unless again, and how far an
// install has got.
func (u *Updater) Status(ctx context.Context, again bool) (Status, error) {
	how := u.how()
	if how == InstallNone {
		return Status{Current: u.current, How: InstallNone}, nil
	}
	u.mu.Lock()
	stale := u.latest == nil || again || u.now().Sub(u.checked) > checkEvery
	u.mu.Unlock()
	if stale {
		latest, err := u.releases.Latest(ctx)
		if err != nil {
			return Status{}, err
		}
		u.mu.Lock()
		u.latest, u.checked = &latest, u.now()
		u.mu.Unlock()
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	s := u.state
	s.Current, s.How = u.current, how
	s.Latest, s.NotesURL = u.latest.Version, u.latest.URL
	s.Available = newer(u.latest.Version, u.current)
	return s, nil
}

// Install starts downloading and putting in place the newest release, when it's newer and this app can install it.
// Status shows how far it is.
func (u *Updater) Install(ctx context.Context) error {
	if u.how() == InstallNone {
		return errNotRelease
	}
	if u.how() != InstallSelf {
		return errNotHere
	}
	s, err := u.Status(ctx, false)
	if err != nil {
		return err
	}
	if !s.Available {
		return errNoUpdate
	}
	u.mu.Lock()
	if u.state.Installing || u.state.Ready {
		u.mu.Unlock()
		return nil
	}
	release := *u.latest
	asset, ok := release.Assets[u.install.Asset()]
	if !ok {
		u.mu.Unlock()
		return fmt.Errorf("%w (%s)", errNoFile, u.install.Asset())
	}
	u.state = Status{Installing: true, Total: asset.Size}
	u.mu.Unlock()

	// The install outlives the call that started it, as the translation model's does.
	work := context.WithoutCancel(ctx)
	u.run(func() {
		err := u.installNow(work, release)
		u.mu.Lock()
		defer u.mu.Unlock()
		u.state.Installing = false
		if err != nil {
			u.state.Error = "The update didn't install. Try again, or download it from the release page."
			return
		}
		u.state.Ready = true
	})
	return nil
}

func (u *Updater) installNow(ctx context.Context, release Release) error {
	dir, err := u.install.Dir()
	if err != nil {
		return err
	}
	file, err := u.releases.Download(ctx, release, u.install.Asset(), dir, func(done int64) {
		u.mu.Lock()
		u.state.Done = done
		u.mu.Unlock()
	})
	if err != nil {
		return err
	}
	return u.install.Apply(ctx, file)
}

// Restart opens the version that was installed; the caller then quits this one.
func (u *Updater) Restart(ctx context.Context) error {
	u.mu.Lock()
	ready := u.state.Ready
	u.mu.Unlock()
	if !ready {
		return errNotReady
	}
	return u.install.Restart(ctx)
}

// released reports whether v is a release's version, 1.2.3, and not a dev build's.
func released(v string) bool {
	_, ok := parse(v)
	return ok
}

// newer reports whether version a is after version b, part by part: 0.1.10 is after 0.1.9.
func newer(a, b string) bool {
	pa, okA := parse(a)
	pb, okB := parse(b)
	if !okA || !okB {
		return false
	}
	for i := range pa {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return false
}

func parse(v string) ([3]int, bool) {
	var out [3]int
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}
