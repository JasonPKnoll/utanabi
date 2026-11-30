package updates

import (
	"context"
	"errors"
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/JasonPKnoll/utanabi/internal/app"
)

// Service is the bound Wails service for updates. Every exported method here is callable by the frontend.
type Service struct {
	u *Updater
}

// NewService returns the service over u.
func NewService(u *Updater) *Service {
	return &Service{u: u}
}

// Status says whether a newer version is out, and how far an update has got.
func (s *Service) Status(ctx context.Context) (Status, error) {
	st, err := s.u.Status(ctx, false)
	return st, app.Fail(ctx, err)
}

// Check asks for the newest release now.
func (s *Service) Check(ctx context.Context) (Status, error) {
	st, err := s.u.Status(ctx, true)
	return st, app.Fail(ctx, err)
}

// Install starts downloading and installing the newest version. Status shows how far it is.
func (s *Service) Install(ctx context.Context) error {
	return app.Fail(ctx, s.u.Install(ctx))
}

// Restart opens the version just installed, and quits this one.
func (s *Service) Restart(ctx context.Context) error {
	if err := s.u.Restart(ctx); err != nil {
		return app.Fail(ctx, err)
	}
	application.Get().Quit()
	return nil
}

// OpenDownload opens the newest release's page in the browser, for an app that can't update itself. The page is the
// one GitHub gave for the release, never one from the frontend.
func (s *Service) OpenDownload(ctx context.Context) error {
	st, err := s.u.Status(ctx, false)
	if err != nil {
		return app.Fail(ctx, err)
	}
	if st.NotesURL == "" {
		return app.Fail(ctx, errNotRelease)
	}
	if err := application.Get().Browser.OpenURL(st.NotesURL); err != nil {
		return app.Fail(ctx, errors.Join(errDownloadNotOpened, fmt.Errorf("updates: browser (%v)", err)))
	}
	return nil
}

var errDownloadNotOpened = errors.New("updates: download page not opened")
