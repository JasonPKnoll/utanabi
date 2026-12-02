package recents

import (
	"context"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/app"
)

// Service is the bound Wails service for recent searches and songs. Every exported method here is callable by the
// frontend.
type Service struct {
	repo Repository
	now  func() time.Time
}

// NewService returns the service over repo.
func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

// Searches returns your recent searches, newest first.
func (s *Service) Searches(ctx context.Context) ([]Search, error) {
	list, err := ListSearches(ctx, s.repo)
	return list, app.Fail(ctx, err)
}

// AddSearch keeps a search you ran, at the top of your recent searches.
func (s *Service) AddSearch(ctx context.Context, query string) error {
	return app.Fail(ctx, AddSearch(ctx, s.repo, query, s.now()))
}

// ClearSearches forgets your recent searches.
func (s *Service) ClearSearches(ctx context.Context) error {
	return app.Fail(ctx, ClearSearches(ctx, s.repo))
}

// Songs returns the songs you opened lately, newest first.
func (s *Service) Songs(ctx context.Context) ([]Song, error) {
	list, err := ListSongs(ctx, s.repo)
	return list, app.Fail(ctx, err)
}

// OpenedSong keeps a song of your library at the top of your recent songs, as the song view opens it.
func (s *Service) OpenedSong(ctx context.Context, songID int64) error {
	return app.Fail(ctx, AddSong(ctx, s.repo, songID, s.now()))
}
