package grammar

import (
	"context"

	"github.com/JasonPKnoll/utanabi/internal/app"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

// Service is the bound Wails service for the grammar guide. Every exported method here is callable by the frontend.
type Service struct {
	guide Guide
	repo  ExampleRepository
}

// NewService returns the service for the guide to points, finding examples in repo.
func NewService(points []Point, repo ExampleRepository) *Service {
	return &Service{guide: NewGuide(points), repo: repo}
}

// Points returns every grammar point, in the list's order. The list is built into the app, so it never changes while
// it runs.
func (s *Service) Points(_ context.Context) ([]Point, error) {
	return s.guide.Points(), nil
}

// Examples returns one page of the lines of your songs that use the grammar point with the given ID, by song title.
func (s *Service) Examples(ctx context.Context, id string, req page.Request) (page.Page[Example], error) {
	p, err := s.guide.Examples(ctx, s.repo, id, req)
	return p, app.Fail(ctx, err)
}
