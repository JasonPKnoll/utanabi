package study

import (
	"context"
	"database/sql"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/identity"
	"github.com/JasonPKnoll/utanabi/internal/store"
)

// SQLite is the Repository backed by the app's database. Its songs are the caller's library, and its cards the
// caller's own: owners says whose those are.
type SQLite struct {
	db     *store.DB
	owners identity.Owners
}

// NewSQLite returns a Repository that keeps cards and their progress in db, for the owners owners picks.
func NewSQLite(db *store.DB, owners identity.Owners) *SQLite {
	return &SQLite{db: db, owners: owners}
}

// SongWords returns the song's title and its content words that point at a dictionary meaning, in the order they're sung, with
// where each one sits in its line. A missing song is fault.ErrNotFound, through store.Translate.
func (s *SQLite) SongWords(ctx context.Context, songID int64) (string, []SongWord, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return "", nil, err
	}
	q := s.db.Querier()
	var title string
	err = q.QueryRowContext(ctx,
		`SELECT s.title FROM songs s JOIN library_songs l ON l.song_id = s.id WHERE s.id = ? AND l.owner = ?`,
		songID, owner).Scan(&title)
	if err != nil {
		return "", nil, store.Translate(err)
	}
	rows, err := q.QueryContext(ctx, `
		SELECT w.entry_id, w.sense_index, w.lemma, coalesce(w.lemma_reading, ''), l.id, l.position, l.text,
			(SELECT coalesce(sum(length(t.surface)), 0) FROM line_tokens AS t
			 WHERE t.line_id = l.id AND t.position < w.first_token),
			(SELECT group_concat(t.surface, '' ORDER BY t.position) FROM line_tokens AS t
			 WHERE t.line_id = l.id AND t.position BETWEEN w.first_token AND w.last_token)
		FROM line_words AS w
		JOIN lyric_lines AS l ON l.id = w.line_id
		WHERE l.song_id = ? AND w.kind = 'content' AND w.entry_id IS NOT NULL AND w.sense_index IS NOT NULL
		ORDER BY l.position, w.first_token`, songID)
	if err != nil {
		return "", nil, store.Translate(err)
	}
	defer rows.Close()

	var words []SongWord
	for rows.Next() {
		var w SongWord
		var text sql.NullString
		if err := rows.Scan(&w.EntryID, &w.SenseIndex, &w.Lemma, &w.LemmaReading, &w.LineID, &w.LinePosition, &w.LineText,
			&w.WordStart, &text); err != nil {
			return "", nil, store.Translate(err)
		}
		w.WordText = text.String
		words = append(words, w)
	}
	return title, words, store.Translate(rows.Err())
}

// WordCards saves a word card for each word that has none, from the line it's first sung in, and returns every
// word's card with its progress, in order.
func (s *SQLite) WordCards(ctx context.Context, words []SongWord, now time.Time) ([]StoredCard, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return nil, err
	}
	cards := make([]StoredCard, 0, len(words))
	err = s.db.WithTx(ctx, func(q store.Querier) error {
		cards = cards[:0]
		for _, w := range words {
			_, err := q.ExecContext(ctx, `
				INSERT INTO cards (kind, owner, entry_id, sense_index, context_line_id, label, label_reading, created_at)
				VALUES ('word', ?, ?, ?, ?, ?, ?, ?)
				ON CONFLICT (owner, entry_id, sense_index) WHERE kind = 'word' DO NOTHING`,
				owner, w.EntryID, w.SenseIndex, w.LineID, w.Lemma,
				sql.NullString{String: w.LemmaReading, Valid: w.LemmaReading != ""}, now.UnixMilli())
			if err != nil {
				return store.Translate(err)
			}
			c := StoredCard{EntryID: w.EntryID, SenseIndex: w.SenseIndex}
			var reading sql.NullString
			var reviewed int64
			err = q.QueryRowContext(ctx, `
				SELECT c.id, c.label, c.label_reading,
					coalesce(p.streak, 0), coalesce(p.right_count, 0), coalesce(p.wrong_count, 0),
					coalesce(p.reviewed_at, 0)
				FROM cards AS c
				LEFT JOIN card_progress AS p ON p.card_id = c.id
				WHERE c.kind = 'word' AND c.owner = ? AND c.entry_id = ? AND c.sense_index = ?`,
				owner, w.EntryID, w.SenseIndex,
			).Scan(&c.ID, &c.Label, &reading, &c.Progress.Streak, &c.Progress.Right, &c.Progress.Wrong, &reviewed)
			if err != nil {
				return store.Translate(err)
			}
			c.Progress.ReviewedAt = fromMillis(reviewed)
			c.LabelReading = reading.String
			cards = append(cards, c)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return cards, nil
}

// SongLines returns the song's title, its lines in order, and its parts in order, labelled as the song view labels
// them. A song outside the caller's library is fault.ErrNotFound, through store.Translate.
func (s *SQLite) SongLines(ctx context.Context, songID int64) (string, []PathLine, []PathSection, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return "", nil, nil, err
	}
	q := s.db.Querier()
	var title string
	err = q.QueryRowContext(ctx,
		`SELECT s.title FROM songs s JOIN library_songs l ON l.song_id = s.id WHERE s.id = ? AND l.owner = ?`,
		songID, owner).Scan(&title)
	if err != nil {
		return "", nil, nil, store.Translate(err)
	}
	rows, err := q.QueryContext(ctx,
		`SELECT id, position, text FROM lyric_lines WHERE song_id = ? ORDER BY position`, songID)
	if err != nil {
		return "", nil, nil, store.Translate(err)
	}
	defer rows.Close()
	var lines []PathLine
	for rows.Next() {
		var l PathLine
		if err := rows.Scan(&l.ID, &l.Position, &l.Text); err != nil {
			return "", nil, nil, store.Translate(err)
		}
		lines = append(lines, l)
	}
	if err := rows.Err(); err != nil {
		return "", nil, nil, store.Translate(err)
	}

	secs, err := q.QueryContext(ctx,
		`SELECT kind, number, first_line, last_line FROM song_sections WHERE song_id = ? ORDER BY position`, songID)
	if err != nil {
		return "", nil, nil, store.Translate(err)
	}
	defer secs.Close()
	var sections []PathSection
	for secs.Next() {
		var sec PathSection
		var number int
		if err := secs.Scan(&sec.Kind, &number, &sec.FirstLine, &sec.LastLine); err != nil {
			return "", nil, nil, store.Translate(err)
		}
		sec.Label = sectionLabel(sec.Kind, number)
		sections = append(sections, sec)
	}
	return title, lines, sections, store.Translate(secs.Err())
}

// LineCards saves a line card for each line that has none, and returns every line's card with its progress, in
// order.
func (s *SQLite) LineCards(ctx context.Context, lines []LineRef, now time.Time) ([]StoredLineCard, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return nil, err
	}
	cards := make([]StoredLineCard, 0, len(lines))
	err = s.db.WithTx(ctx, func(q store.Querier) error {
		cards = cards[:0]
		for _, l := range lines {
			_, err := q.ExecContext(ctx, `
				INSERT INTO cards (kind, owner, line_id, label, created_at) VALUES ('line', ?, ?, ?, ?)
				ON CONFLICT (owner, line_id) WHERE kind = 'line' DO UPDATE SET label = excluded.label`,
				owner, l.LineID, l.Label, now.UnixMilli())
			if err != nil {
				return store.Translate(err)
			}
			var c StoredLineCard
			var reviewed int64
			err = q.QueryRowContext(ctx, `
				SELECT c.id, coalesce(p.streak, 0), coalesce(p.right_count, 0), coalesce(p.wrong_count, 0),
					coalesce(p.reviewed_at, 0)
				FROM cards AS c
				LEFT JOIN card_progress AS p ON p.card_id = c.id
				WHERE c.kind = 'line' AND c.owner = ? AND c.line_id = ?`,
				owner, l.LineID,
			).Scan(&c.ID, &c.Progress.Streak, &c.Progress.Right, &c.Progress.Wrong, &reviewed)
			if err != nil {
				return store.Translate(err)
			}
			c.Progress.ReviewedAt = fromMillis(reviewed)
			cards = append(cards, c)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return cards, nil
}

// RecordAnswer adds one answer to the card's progress: a right one lengthens its streak, a wrong one ends it.
func (s *SQLite) RecordAnswer(ctx context.Context, cardID int64, right bool, now time.Time) (Progress, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return Progress{}, err
	}
	var p Progress
	var reviewed int64
	err = s.db.WithTx(ctx, func(q store.Querier) error {
		var exists int
		// Someone else's card is not found.
		err := q.QueryRowContext(ctx, `SELECT 1 FROM cards WHERE id = ? AND owner = ?`, cardID, owner).Scan(&exists)
		if err != nil {
			return store.Translate(err)
		}
		r := 0
		if right {
			r = 1
		}
		err = q.QueryRowContext(ctx, `
			INSERT INTO card_progress (card_id, streak, right_count, wrong_count, reviewed_at)
			VALUES (?1, ?2, ?2, 1 - ?2, ?3)
			ON CONFLICT (card_id) DO UPDATE SET
				streak = CASE WHEN ?2 = 1 THEN streak + 1 ELSE 0 END,
				right_count = right_count + ?2,
				wrong_count = wrong_count + 1 - ?2,
				reviewed_at = ?3
			RETURNING streak, right_count, wrong_count, reviewed_at`,
			cardID, r, now.UnixMilli(),
		).Scan(&p.Streak, &p.Right, &p.Wrong, &reviewed)
		p.ReviewedAt = fromMillis(reviewed)
		return store.Translate(err)
	})
	if err != nil {
		return Progress{}, err
	}
	return p, nil
}

// fromMillis is a time saved as Unix milliseconds, or the zero time for none.
func fromMillis(ms int64) time.Time {
	if ms == 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms)
}
