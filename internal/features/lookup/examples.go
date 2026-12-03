package lookup

import (
	"context"
	"strconv"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

// Piece is a run of a line, with the furigana over it when it has kanji. Mark is set on the word looked up.
type Piece struct {
	Text    string `json:"text"`
	Reading string `json:"reading"`
	Mark    bool   `json:"mark"`
}

// Example is a line of one of your songs that uses a word. A line sung more than once in a song (a chorus) is one
// example, at the first place it's sung. It has the grammar guide's example's fields, so the app shows both the same
// way.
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

// examples is what a word's examples allow: no search, one sort, and pages of up to 100.
var examples = page.Spec{Name: "dictionary-examples", Sorts: []string{SortSong}, DefaultLimit: 30, MaxLimit: 100}

// ExampleRepository finds the lines of the caller's songs that use a word.
type ExampleRepository interface {
	// Examples returns one page of the caller's lines with a word that's the JMdict entry entryID.
	Examples(ctx context.Context, entryID int64, q page.Query) (page.Page[Example], error)
}

// Examples returns one page of the lines of your songs that use the word with JMdict entry number id, by song title.
// Examples can't be searched.
func Examples(ctx context.Context, repo ExampleRepository, id int64, req page.Request) (page.Page[Example], error) {
	if id <= 0 {
		return page.Page[Example]{}, fault.Invalid("id", "must be positive")
	}
	if req.Query != "" {
		return page.Page[Example]{}, fault.Invalid("query", "examples aren't searched")
	}
	q, err := examples.Parse(req, strconv.FormatInt(id, 10))
	if err != nil {
		return page.Page[Example]{}, err
	}
	return repo.Examples(ctx, id, q)
}
