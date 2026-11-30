package updates

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
)

type fakeReleases struct {
	latest  Release
	checks  int
	fail    error
	dlError error
}

func (f *fakeReleases) Latest(context.Context) (Release, error) {
	f.checks++
	return f.latest, f.fail
}

func (f *fakeReleases) Download(_ context.Context, _ Release, name, dir string, progress func(int64)) (string, error) {
	if f.dlError != nil {
		return "", f.dlError
	}
	progress(50)
	return dir + "/" + name, nil
}

type fakeInstaller struct {
	how       string
	applied   string
	restarted bool
	applyErr  error
}

func (f *fakeInstaller) How() string                   { return f.how }
func (f *fakeInstaller) Asset() string                 { return "Utanabi-macos.zip" }
func (f *fakeInstaller) Dir() (string, error)          { return "/tmp/u", nil }
func (f *fakeInstaller) Restart(context.Context) error { f.restarted = true; return nil }
func (f *fakeInstaller) Apply(_ context.Context, file string) error {
	f.applied = file
	return f.applyErr
}

var release = Release{Version: "0.1.3", URL: "https://example.com/releases/v0.1.3",
	Assets: map[string]Asset{"Utanabi-macos.zip": {URL: "https://example.com/z", Size: 100}}}

func newTest(current string, inst *fakeInstaller, rel *fakeReleases) *Updater {
	u := NewUpdater(current, rel, inst, func() time.Time { return time.Unix(1000, 0) })
	u.run = func(f func()) { f() }
	return u
}

func TestNewerComparesVersionsByNumber(t *testing.T) {
	t.Parallel()

	tests := []struct {
		a, b string
		want bool
	}{
		{"0.1.3", "0.1.2", true},
		{"0.1.10", "0.1.9", true},
		{"1.0.0", "0.9.9", true},
		{"0.1.2", "0.1.2", false},
		{"0.1.2", "0.1.3", false},
		{"v0.2.0", "0.1.9", true},
		{"0.1.3", "dev", false},
		{"junk", "0.1.0", false},
	}
	for _, tt := range tests {
		if got := newer(tt.a, tt.b); got != tt.want {
			t.Errorf("newer(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestADevBuildOrTheServerHasNoUpdates(t *testing.T) {
	t.Parallel()

	rel := &fakeReleases{latest: release}
	for name, u := range map[string]*Updater{
		"dev build": newTest("dev", &fakeInstaller{how: InstallSelf}, rel),
		"server":    NewUpdater("0.1.2", rel, nil, time.Now),
	} {
		st, err := u.Status(t.Context(), true)
		if err != nil || st.How != InstallNone || st.Available {
			t.Errorf("%s: Status = %+v, %v, want no updates", name, st, err)
		}
		var invalid *fault.InvalidError
		if err := u.Install(t.Context()); !errors.As(err, &invalid) {
			t.Errorf("%s: Install = %v, want refused", name, err)
		}
	}
	if rel.checks != 0 {
		t.Errorf("asked for releases %d times, want never", rel.checks)
	}
}

func TestStatusChecksAtMostEveryFewMinutesUnlessAskedAgain(t *testing.T) {
	t.Parallel()

	rel := &fakeReleases{latest: release}
	u := newTest("0.1.2", &fakeInstaller{how: InstallSelf}, rel)
	st, err := u.Status(t.Context(), false)
	if err != nil || !st.Available || st.Latest != "0.1.3" || st.Current != "0.1.2" || st.NotesURL != release.URL {
		t.Fatalf("Status = %+v, %v, want 0.1.3 available", st, err)
	}
	if _, err := u.Status(t.Context(), false); err != nil || rel.checks != 1 {
		t.Errorf("checks = %d, %v, want the answer kept", rel.checks, err)
	}
	if _, err := u.Status(t.Context(), true); err != nil || rel.checks != 2 {
		t.Errorf("checks = %d, %v, want a new check when asked again", rel.checks, err)
	}
}

func TestInstallDownloadsAppliesAndThenRestarts(t *testing.T) {
	t.Parallel()

	inst := &fakeInstaller{how: InstallSelf}
	u := newTest("0.1.2", inst, &fakeReleases{latest: release})
	if err := u.Restart(t.Context()); !errors.Is(err, errNotReady) {
		t.Errorf("Restart before installing = %v, want not ready", err)
	}
	if err := u.Install(t.Context()); err != nil {
		t.Fatalf("Install: %v", err)
	}
	st, err := u.Status(t.Context(), false)
	if err != nil || !st.Ready || st.Installing || st.Done != 50 || st.Total != 100 || st.Error != "" {
		t.Fatalf("Status = %+v, %v, want ready, with what came counted", st, err)
	}
	if inst.applied != "/tmp/u/Utanabi-macos.zip" {
		t.Errorf("applied %q, want the download", inst.applied)
	}
	if err := u.Restart(t.Context()); err != nil || !inst.restarted {
		t.Errorf("Restart = %v, restarted %v, want the new version opened", err, inst.restarted)
	}
}

func TestAFailedInstallSaysSoAndIsntReady(t *testing.T) {
	t.Parallel()

	for name, rel := range map[string]*fakeReleases{
		"download": {latest: release, dlError: errors.New("bad checksum")},
		"apply":    {latest: release},
	} {
		inst := &fakeInstaller{how: InstallSelf, applyErr: errors.New("disk full")}
		u := newTest("0.1.2", inst, rel)
		if err := u.Install(t.Context()); err != nil {
			t.Fatalf("%s: Install: %v", name, err)
		}
		st, _ := u.Status(t.Context(), false)
		if st.Ready || st.Installing || st.Error == "" {
			t.Errorf("%s: Status = %+v, want an error and not ready", name, st)
		}
	}
}

func TestInstallRefusesWhenThereIsNothingNewerOrTheAppCantReplaceItself(t *testing.T) {
	t.Parallel()

	if err := newTest("0.1.3", &fakeInstaller{how: InstallSelf}, &fakeReleases{latest: release}).
		Install(t.Context()); !errors.Is(err, errNoUpdate) {
		t.Errorf("Install when up to date = %v, want %v", err, errNoUpdate)
	}
	if err := newTest("0.1.2", &fakeInstaller{how: InstallDownload}, &fakeReleases{latest: release}).
		Install(t.Context()); !errors.Is(err, errNotHere) {
		t.Errorf("Install where it can't = %v, want %v", err, errNotHere)
	}
	noFile := release
	noFile.Assets = map[string]Asset{}
	if err := newTest("0.1.2", &fakeInstaller{how: InstallSelf}, &fakeReleases{latest: noFile}).
		Install(t.Context()); !errors.Is(err, errNoFile) {
		t.Errorf("Install with no file for this machine = %v, want %v", err, errNoFile)
	}
}
