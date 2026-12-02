package reading

import (
	"context"

	"github.com/JasonPKnoll/utanabi/internal/app"
)

// Service is the bound Wails service for your reading settings. Every exported method here is callable by the
// frontend.
type Service struct {
	repo Repository
}

// NewService returns the service over repo.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Get returns your reading settings, the defaults when you never chose, and whether you did.
func (s *Service) Get(ctx context.Context) (Saved, error) {
	saved, err := Get(ctx, s.repo)
	return saved, app.Fail(ctx, err)
}

// Set keeps your reading settings: the song's Reading sheet and You › Reading both change them.
func (s *Service) Set(ctx context.Context, settings Settings) error {
	return app.Fail(ctx, Set(ctx, s.repo, settings))
}
