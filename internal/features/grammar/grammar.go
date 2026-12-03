// Package grammar is the grammar guide: every point of the grammar list built into the app, and for each the lines
// of your own songs that use it, each opening the song at that line.
package grammar

import (
	"context"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

// Point is one point of the guide: one use of a particle, one conjugation, or one pattern.
type Point struct {
	// ID is the point's stable slug, such as ni-place or te-form, never renamed or reused.
	ID string `json:"id"`
	// Kind is particle, conjugation, or pattern.
	Kind    string `json:"kind"`
	Pattern string `json:"pattern"`
	Title   string `json:"title"`
	Meaning string `json:"meaning"`
	// Explanation is the longer text, with its examples written inline (frontend/src/lib/explanation.ts reads them).
	Explanation string `json:"explanation"`
	// Formation says how each conjugation class forms a conjugation, empty for the rest.
	Formation string `json:"formation"`
	// StandardID points a spoken, short, or old form at the standard form it stands for: teru's is teiru.
	StandardID string `json:"standardId"`
}

// Piece is a run of an example line, with the furigana over it when it has kanji. Mark is set on the words that
// carry the grammar point.
type Piece struct {
	Text    string `json:"text"`
	Reading string `json:"reading"`
	Mark    bool   `json:"mark"`
}

// Example is a line of one of your songs that uses a grammar point. A line sung more than once in a song (a chorus)
// is one example, at the first place it's sung.
type Example struct {
	SongID int64  `json:"songId"`
	Title  string `json:"title"`
	Artist string `json:"artist"`
	// Position is the line's place in the song, which the song opens at.
	Position int     `json:"position"`
	Pieces   []Piece `json:"pieces"`
}

// SortSong is the examples' one sort: by song title, A to Z, and each song's lines in the order they're sung.
const SortSong = "song"

// examples is what a point's examples allow: no search, one sort, and pages of up to 100.
var examples = page.Spec{Name: "grammar-examples", Sorts: []string{SortSong}, DefaultLimit: 30, MaxLimit: 100}

// ExampleRepository finds the lines of the caller's songs that use a grammar point.
type ExampleRepository interface {
	// Examples returns one page of the caller's lines that carry the point with the given ID, on a word of their own
	// (a particle or a set phrase) or as a step in a word's conjugation.
	Examples(ctx context.Context, pointID string, q page.Query) (page.Page[Example], error)
}

// Guide is the grammar list, in its own order, with each point findable by ID.
type Guide struct {
	points []Point
	byID   map[string]int
}

// NewGuide returns the guide to points.
func NewGuide(points []Point) Guide {
	byID := make(map[string]int, len(points))
	for i, p := range points {
		byID[p.ID] = i
	}
	return Guide{points: points, byID: byID}
}

// Points returns every point, in the list's order: the particles, then the conjugations, then the patterns, as
// grammar.json has them.
func (g Guide) Points() []Point {
	return append([]Point{}, g.points...)
}

// Examples returns one page of the lines of your songs that use the point with the given ID. A point the list doesn't
// have is fault.ErrNotFound; examples can't be searched.
func (g Guide) Examples(ctx context.Context, repo ExampleRepository, id string, req page.Request) (
	page.Page[Example], error,
) {
	if _, ok := g.byID[id]; !ok {
		return page.Page[Example]{}, fault.ErrNotFound
	}
	if req.Query != "" {
		return page.Page[Example]{}, fault.Invalid("query", "examples aren't searched")
	}
	q, err := examples.Parse(req, id)
	if err != nil {
		return page.Page[Example]{}, err
	}
	return repo.Examples(ctx, id, q)
}
