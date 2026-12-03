package lookup

import (
	"context"

	"github.com/JasonPKnoll/utanabi/internal/app"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

// Service is the bound Wails service for the dictionary lookup. Every exported method here is callable by the
// frontend.
type Service struct {
	dict   Dictionary
	points []GrammarPoint
	repo   ExampleRepository
}

// NewService returns the service over dict, linking words to the grammar points points, and finding their lines in
// your songs in repo.
func NewService(dict Dictionary, points []GrammarPoint, repo ExampleRepository) *Service {
	return &Service{dict: dict, points: points, repo: repo}
}

// Status says whether the dictionary is installed, how many words it has, and JMdict's credit.
func (s *Service) Status(ctx context.Context) (Status, error) {
	st, err := StatusOf(ctx, s.dict)
	return st, app.Fail(ctx, err)
}

// Search returns one page of the words that match a search by how they're written, read, or what they mean, best
// first.
func (s *Service) Search(ctx context.Context, req page.Request) (page.Page[Result], error) {
	p, err := Search(ctx, s.dict, req)
	return p, app.Fail(ctx, err)
}

// Entry returns the page of the word with the given JMdict entry number.
func (s *Service) Entry(ctx context.Context, id int64) (Entry, error) {
	e, err := Look(ctx, s.dict, s.points, id)
	return e, app.Fail(ctx, err)
}

// Examples returns one page of the lines of your songs that use the word with the given JMdict entry number, by song
// title.
func (s *Service) Examples(ctx context.Context, id int64, req page.Request) (page.Page[Example], error) {
	p, err := Examples(ctx, s.repo, id, req)
	return p, app.Fail(ctx, err)
}
