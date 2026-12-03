package grammar

import (
	"context"
	"errors"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

type fakeExamples struct {
	id    string
	query page.Query
	calls int
}

func (f *fakeExamples) Examples(_ context.Context, id string, q page.Query) (page.Page[Example], error) {
	f.id, f.query = id, q
	f.calls++
	return page.Page[Example]{Items: []Example{{SongID: 1, Title: "夜", Position: 3}}, Total: 1, Matched: 1}, nil
}

func guide() Guide {
	return NewGuide([]Point{
		{ID: "ga-subject", Kind: "particle", Pattern: "が", Title: "Subject marker"},
		{ID: "teiru", Kind: "conjugation", Pattern: "〜ている", Title: "Ongoing action or state"},
		{ID: "teru", Kind: "conjugation", Pattern: "〜てる", Title: "Ongoing action (spoken)", StandardID: "teiru"},
	})
}

func TestBuiltInHasEveryPointOnce(t *testing.T) {
	t.Parallel()

	points, err := BuiltIn()
	if err != nil {
		t.Fatalf("BuiltIn: %v", err)
	}
	if len(points) < 100 {
		t.Fatalf("got %d points, want the whole list", len(points))
	}
	seen := map[string]bool{}
	for _, p := range points {
		if seen[p.ID] {
			t.Errorf("%s twice", p.ID)
		}
		seen[p.ID] = true
		if p.Title == "" || p.Pattern == "" || p.Meaning == "" || p.Explanation == "" {
			t.Errorf("%s is missing a field: %+v", p.ID, p)
		}
	}
	for _, p := range points {
		if p.StandardID != "" && !seen[p.StandardID] {
			t.Errorf("%s stands for %s, which isn't in the list", p.ID, p.StandardID)
		}
	}
}

func TestPointsKeepTheListsOrderAndAreACopy(t *testing.T) {
	t.Parallel()

	g := guide()
	got := g.Points()
	if len(got) != 3 || got[0].ID != "ga-subject" || got[2].StandardID != "teiru" {
		t.Fatalf("Points = %+v", got)
	}
	got[0].ID = "changed"
	if g.Points()[0].ID != "ga-subject" {
		t.Errorf("changing what Points returned changed the guide")
	}
}

func TestExamplesAsksForThePointsPage(t *testing.T) {
	t.Parallel()

	repo := &fakeExamples{}
	got, err := guide().Examples(t.Context(), repo, "teiru", page.Request{Limit: 10})
	if err != nil {
		t.Fatalf("Examples: %v", err)
	}
	if repo.id != "teiru" || repo.query.Limit != 10 || repo.query.Sort != SortSong || repo.query.After != nil {
		t.Errorf("asked for %q with %+v", repo.id, repo.query)
	}
	if len(got.Items) != 1 || got.Total != 1 {
		t.Errorf("Examples = %+v", got)
	}
}

func TestExamplesRefusesWhatItCantAnswer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		id    string
		req   page.Request
		field string
	}{
		{name: "a point the list doesn't have", id: "no-such-point"},
		{name: "an id of the wrong shape", id: "../x"},
		{name: "a search", id: "teiru", req: page.Request{Query: "夜"}, field: "query"},
		{name: "a sort it doesn't have", id: "teiru", req: page.Request{Sort: "added"}, field: "sort"},
		{name: "too many at once", id: "teiru", req: page.Request{Limit: 101}, field: "limit"},
		{name: "a cursor it didn't give", id: "teiru", req: page.Request{Cursor: "nope"}, field: "cursor"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeExamples{}
			_, err := guide().Examples(t.Context(), repo, tt.id, tt.req)
			if tt.field == "" {
				if !errors.Is(err, fault.ErrNotFound) {
					t.Errorf("err = %v, want not found", err)
				}
			} else {
				var invalid *fault.InvalidError
				if !errors.As(err, &invalid) || invalid.Field != tt.field {
					t.Errorf("err = %v, want %s invalid", err, tt.field)
				}
			}
			if repo.calls != 0 {
				t.Errorf("the repository was asked")
			}
		})
	}
}

func TestACursorBelongsToItsPoint(t *testing.T) {
	t.Parallel()

	q, err := examples.Parse(page.Request{}, "teiru")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	cursor := q.Next(page.Position{Text: "夜", Number: 1, ID: 3})
	repo := &fakeExamples{}
	if _, err := guide().Examples(t.Context(), repo, "teiru", page.Request{Cursor: cursor}); err != nil {
		t.Fatalf("the point's own cursor: %v", err)
	}
	if repo.query.After == nil || repo.query.After.ID != 3 {
		t.Errorf("After = %+v, want where the page left off", repo.query.After)
	}
	var invalid *fault.InvalidError
	if _, err := guide().Examples(t.Context(), repo, "teru", page.Request{Cursor: cursor}); !errors.As(err, &invalid) {
		t.Errorf("another point's cursor: err = %v, want invalid", err)
	}
}

func TestServiceListsThePoints(t *testing.T) {
	t.Parallel()

	s := NewService(guide().Points(), &fakeExamples{})
	got, err := s.Points(t.Context())
	if err != nil || len(got) != 3 {
		t.Errorf("Points = %v, %v", got, err)
	}
}
