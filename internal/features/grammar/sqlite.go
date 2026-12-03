package grammar

import (
	"context"
	"strings"

	"github.com/JasonPKnoll/utanabi/internal/common/jtext"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
	"github.com/JasonPKnoll/utanabi/internal/identity"
	"github.com/JasonPKnoll/utanabi/internal/store"
)

// SQLite is the ExampleRepository backed by the app's database. It reads the songs slice's tables (a song's lines,
// their tokens, and the words with their grammar) and writes nothing; owners says whose library a call reads.
type SQLite struct {
	db     *store.DB
	owners identity.Owners
}

// NewSQLite returns an ExampleRepository over db, for the owners owners picks.
func NewSQLite(db *store.DB, owners identity.Owners) *SQLite {
	return &SQLite{db: db, owners: owners}
}

// examplesSQL is the caller's lines that carry the point ?1, one per song and text at the first place it's sung. A
// word carries a point as its own (a particle or a set phrase) or as a step of its conjugation. The bare line_id
// beside min(position) is that row's, as SQLite does for min.
const examplesSQL = `
	WITH hits AS (
		SELECT line_id FROM line_words WHERE grammar_point_id = ?1
		UNION
		SELECT w.line_id FROM word_inflections AS i JOIN line_words AS w ON w.id = i.word_id
		WHERE i.grammar_point_id = ?1
	),
	firsts AS (
		SELECT s.id AS song_id, s.title, s.artist, l.id AS line_id, min(l.position) AS position
		FROM library_songs AS ls
		JOIN songs AS s ON s.id = ls.song_id
		JOIN lyric_lines AS l ON l.song_id = s.id
		WHERE ls.owner = ?2 AND ls.deleted_at IS NULL AND l.id IN (SELECT line_id FROM hits)
		GROUP BY s.id, l.text
	)`

// exampleLine is an example as found, with its line's ID to read its pieces by.
type exampleLine struct {
	Example
	lineID int64
}

// Examples returns one page of the caller's lines that carry the point pointID, by song title, each in pieces with
// furigana and the words that carry it marked.
func (s *SQLite) Examples(ctx context.Context, pointID string, q page.Query) (page.Page[Example], error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return page.Page[Example]{}, err
	}
	p := page.Page[Example]{Items: []Example{}}
	err = s.db.Querier().QueryRowContext(ctx, examplesSQL+` SELECT count(*) FROM firsts`, pointID, owner).
		Scan(&p.Total)
	if err != nil {
		return page.Page[Example]{}, store.Translate(err)
	}
	p.Matched = p.Total

	list, err := s.exampleLines(ctx, pointID, owner, q)
	if err != nil {
		return page.Page[Example]{}, err
	}
	if len(list) > q.Limit {
		list = list[:q.Limit]
		last := list[len(list)-1]
		p.Next = q.Next(page.Position{Text: last.Title, Number: last.SongID, ID: int64(last.Position)})
	}
	for _, l := range list {
		if l.Pieces, err = s.pieces(ctx, l.lineID, pointID); err != nil {
			return page.Page[Example]{}, err
		}
		p.Items = append(p.Items, l.Example)
	}
	return p, nil
}

// exampleLines reads the page's lines, and one more when there's a page after it.
func (s *SQLite) exampleLines(ctx context.Context, pointID string, owner int64, q page.Query) ([]exampleLine, error) {
	after, args := "", []any{pointID, owner, q.Limit + 1}
	if q.After != nil {
		after = `WHERE (title COLLATE NOCASE, song_id, position) > (?4, ?5, ?6)`
		args = append(args, q.After.Text, q.After.Number, q.After.ID)
	}
	rows, err := s.db.Querier().QueryContext(ctx, examplesSQL+`
		SELECT song_id, title, artist, line_id, position FROM firsts `+after+`
		ORDER BY title COLLATE NOCASE, song_id, position
		LIMIT ?3`, args...)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()
	var list []exampleLine
	for rows.Next() {
		var l exampleLine
		if err := rows.Scan(&l.SongID, &l.Title, &l.Artist, &l.lineID, &l.Position); err != nil {
			return nil, store.Translate(err)
		}
		list = append(list, l)
	}
	return list, store.Translate(rows.Err())
}

type token struct{ surface, reading string }

// pieces is a line in runs with their furigana, the words that carry the point marked. A line whose tokens don't join
// into its text, which happens only while it's being analysed again, is its text whole, unmarked.
func (s *SQLite) pieces(ctx context.Context, lineID int64, pointID string) ([]Piece, error) {
	var text string
	err := s.db.Querier().QueryRowContext(ctx, `SELECT text FROM lyric_lines WHERE id = ?`, lineID).Scan(&text)
	if err != nil {
		return nil, store.Translate(err)
	}
	tokens, err := s.tokens(ctx, lineID)
	if err != nil {
		return nil, err
	}
	var joined strings.Builder
	for _, t := range tokens {
		joined.WriteString(t.surface)
	}
	if joined.String() != text {
		return []Piece{{Text: text}}, nil
	}
	marked, err := s.marked(ctx, lineID, pointID, len(tokens))
	if err != nil {
		return nil, err
	}

	pieces := []Piece{}
	for i, t := range tokens {
		for _, r := range jtext.Ruby(t.surface, t.reading) {
			// Text with no furigana runs on into one piece, so the line isn't cut where it needn't be.
			if n := len(pieces); n > 0 && r.Reading == "" && pieces[n-1].Reading == "" && pieces[n-1].Mark == marked[i] {
				pieces[n-1].Text += r.Text
				continue
			}
			pieces = append(pieces, Piece{Text: r.Text, Reading: r.Reading, Mark: marked[i]})
		}
	}
	return pieces, nil
}

// tokens returns a line's tokens in order.
func (s *SQLite) tokens(ctx context.Context, lineID int64) ([]token, error) {
	rows, err := s.db.Querier().QueryContext(ctx,
		`SELECT surface, coalesce(reading, '') FROM line_tokens WHERE line_id = ? ORDER BY position`, lineID)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()
	var tokens []token
	for rows.Next() {
		var t token
		if err := rows.Scan(&t.surface, &t.reading); err != nil {
			return nil, store.Translate(err)
		}
		tokens = append(tokens, t)
	}
	return tokens, store.Translate(rows.Err())
}

// marked says which of a line's n tokens belong to a word that carries the point.
func (s *SQLite) marked(ctx context.Context, lineID int64, pointID string, n int) ([]bool, error) {
	rows, err := s.db.Querier().QueryContext(ctx, `
		SELECT first_token, last_token FROM line_words AS w
		WHERE line_id = ?1 AND (grammar_point_id = ?2
			OR EXISTS (SELECT 1 FROM word_inflections AS i WHERE i.word_id = w.id AND i.grammar_point_id = ?2))`,
		lineID, pointID)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()
	marked := make([]bool, n)
	for rows.Next() {
		var first, last int
		if err := rows.Scan(&first, &last); err != nil {
			return nil, store.Translate(err)
		}
		for i := max(first, 0); i <= last && i < n; i++ {
			marked[i] = true
		}
	}
	return marked, store.Translate(rows.Err())
}
