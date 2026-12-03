package study

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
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
		`SELECT s.title FROM songs s JOIN library_songs l ON l.song_id = s.id
		 WHERE s.id = ? AND l.owner = ? AND l.deleted_at IS NULL`,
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
		`SELECT s.title FROM songs s JOIN library_songs l ON l.song_id = s.id
		 WHERE s.id = ? AND l.owner = ? AND l.deleted_at IS NULL`,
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

// RecordAnswer adds one answer to the card's progress (a right one lengthens its streak, a wrong one ends it) and to
// the cards answered on day.
func (s *SQLite) RecordAnswer(ctx context.Context, cardID int64, right bool, now time.Time, day Day) (Progress, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return Progress{}, err
	}
	var p Progress
	var reviewed int64
	err = s.db.WithTx(ctx, func(q store.Querier) error {
		var kind string
		// Someone else's card is not found.
		err := q.QueryRowContext(ctx, `SELECT kind FROM cards WHERE id = ? AND owner = ?`, cardID, owner).Scan(&kind)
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
		if err != nil {
			return store.Translate(err)
		}
		p.ReviewedAt = fromMillis(reviewed)
		if err := countAnswer(ctx, q, owner, day); err != nil {
			return err
		}
		if !right || kind != "word" || day.Learns <= 0 || p.Streak != day.Learns {
			return nil
		}
		_, err = q.ExecContext(ctx, `UPDATE study_days SET learned = learned + 1 WHERE owner = ? AND day = ?`,
			owner, day.Date)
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

// SpanLines returns the song's lines at positions first to last, with their tokens, their words that the dictionary
// has, and their natural English. A song outside the caller's library is fault.ErrNotFound.
func (s *SQLite) SpanLines(ctx context.Context, songID int64, first, last int) ([]SpanLine, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return nil, err
	}
	q := s.db.Querier()
	var in int
	err = q.QueryRowContext(ctx, `SELECT 1 FROM library_songs WHERE owner = ? AND song_id = ? AND deleted_at IS NULL`, owner, songID).Scan(&in)
	if err != nil {
		return nil, store.Translate(err)
	}
	return spanLines(ctx, q, songID, first, last)
}

func spanLines(ctx context.Context, q store.Querier, songID int64, first, last int) ([]SpanLine, error) {
	ids, lines, err := readSpanLines(ctx, q, songID, first, last)
	if err != nil {
		return nil, err
	}
	for i, id := range ids {
		if err := fillSpanLine(ctx, q, id, &lines[i]); err != nil {
			return nil, err
		}
	}
	return lines, nil
}

// readSpanLines reads the lines alone, with their IDs, so their rows are closed before each line's own are read.
func readSpanLines(ctx context.Context, q store.Querier, songID int64, first, last int) ([]int64, []SpanLine, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT id, position, text FROM lyric_lines WHERE song_id = ? AND position BETWEEN ? AND ? ORDER BY position`,
		songID, first, last)
	if err != nil {
		return nil, nil, store.Translate(err)
	}
	defer rows.Close()
	var ids []int64
	var lines []SpanLine
	for rows.Next() {
		var id int64
		var l SpanLine
		if err := rows.Scan(&id, &l.Position, &l.Text); err != nil {
			return nil, nil, store.Translate(err)
		}
		ids = append(ids, id)
		lines = append(lines, l)
	}
	return ids, lines, store.Translate(rows.Err())
}

func fillSpanLine(ctx context.Context, q store.Querier, lineID int64, l *SpanLine) error {
	tokens, err := lineTokens(ctx, q, lineID)
	if err != nil {
		return err
	}
	l.Tokens = tokens

	words, err := q.QueryContext(ctx, `
		SELECT first_token, last_token, entry_id, sense_index, lemma, coalesce(lemma_reading, '')
		FROM line_words
		WHERE line_id = ? AND kind = 'content' AND entry_id IS NOT NULL AND sense_index IS NOT NULL
		ORDER BY first_token`, lineID)
	if err != nil {
		return store.Translate(err)
	}
	defer words.Close()
	for words.Next() {
		var w SpanWord
		if err := words.Scan(&w.FirstToken, &w.LastToken, &w.EntryID, &w.SenseIndex, &w.Lemma,
			&w.LemmaReading); err != nil {
			return store.Translate(err)
		}
		l.Words = append(l.Words, w)
	}
	if err := words.Err(); err != nil {
		return store.Translate(err)
	}

	// Yours first, then a lyrics source's, then a model's, as the song view shows them.
	err = q.QueryRowContext(ctx, `
		SELECT text FROM line_translations
		WHERE line_id = ? AND lang = 'en' AND style = 'natural'
		ORDER BY CASE origin WHEN 'user' THEN 0 WHEN 'source' THEN 1 ELSE 2 END
		LIMIT 1`, lineID).Scan(&l.English)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	return store.Translate(err)
}

// lineTokens returns a line's tokens in order.
func lineTokens(ctx context.Context, q store.Querier, lineID int64) ([]SpanToken, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT surface, coalesce(reading, '') FROM line_tokens WHERE line_id = ? ORDER BY position`, lineID)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()
	var tokens []SpanToken
	for rows.Next() {
		var t SpanToken
		if err := rows.Scan(&t.Surface, &t.Reading); err != nil {
			return nil, store.Translate(err)
		}
		tokens = append(tokens, t)
	}
	return tokens, store.Translate(rows.Err())
}

// SavePhrase pins a phrase from a song in the caller's library, or finds the one already pinned at the same place,
// giving it the new note when there is one, and bringing it back when it was unpinned.
func (s *SQLite) SavePhrase(ctx context.Context, p NewPhrase, now time.Time) (int64, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return 0, err
	}
	var id int64
	err = s.db.Querier().QueryRowContext(ctx, `
		INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text, note, created_at)
		SELECT ?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9
		WHERE EXISTS (SELECT 1 FROM library_songs WHERE owner = ?1 AND song_id = ?2 AND deleted_at IS NULL)
		ON CONFLICT (owner, song_id, first_line, first_char, last_line, end_char)
			DO UPDATE SET note = coalesce(excluded.note, note), text = excluded.text, unpinned_at = NULL
		RETURNING id`,
		owner, p.SongID, p.FirstLine, p.FirstChar, p.LastLine, p.EndChar, p.Text,
		sql.NullString{String: p.Note, Valid: p.Note != ""}, now.UnixMilli(),
	).Scan(&id)
	return id, store.Translate(err)
}

// Phrases returns the caller's pinned phrases from songs in their library, from songID alone unless it's 0, newest
// first, each with its song's lines as they are now.
func (s *SQLite) Phrases(ctx context.Context, songID int64) ([]StoredPhrase, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return nil, err
	}
	q := s.db.Querier()
	list, err := readPhrases(ctx, q, owner, songID)
	if err != nil {
		return nil, err
	}
	for i, p := range list {
		lines, err := spanLines(ctx, q, p.SongID, p.FirstLine, p.LastLine)
		if err != nil {
			return nil, err
		}
		list[i].Lines = lines
	}
	return list, nil
}

// readPhrases reads the phrases alone, so their rows are closed before each one's lines are read.
func readPhrases(ctx context.Context, q store.Querier, owner, songID int64) ([]StoredPhrase, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT p.id, p.song_id, s.title, s.artist, p.first_line, p.first_char, p.last_line, p.end_char, p.text,
			coalesce(p.note, ''), p.streak, p.right_count, p.wrong_count, coalesce(p.reviewed_at, 0)
		FROM pinned_phrases AS p
		JOIN songs AS s ON s.id = p.song_id
		JOIN library_songs AS l ON l.song_id = p.song_id AND l.owner = p.owner AND l.deleted_at IS NULL
		WHERE p.owner = ?1 AND (?2 = 0 OR p.song_id = ?2) AND p.unpinned_at IS NULL
		ORDER BY p.created_at DESC, p.id DESC`, owner, songID)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()
	var list []StoredPhrase
	for rows.Next() {
		var p StoredPhrase
		var reviewed int64
		if err := rows.Scan(&p.ID, &p.SongID, &p.Title, &p.Artist, &p.FirstLine, &p.FirstChar, &p.LastLine,
			&p.EndChar, &p.Text, &p.Note, &p.Progress.Streak, &p.Progress.Right, &p.Progress.Wrong,
			&reviewed); err != nil {
			return nil, store.Translate(err)
		}
		p.Progress.ReviewedAt = fromMillis(reviewed)
		list = append(list, p)
	}
	return list, store.Translate(rows.Err())
}

// PhraseProgress returns the caller's progress on each phrase pinned from a song in their library.
func (s *SQLite) PhraseProgress(ctx context.Context) ([]Progress, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Querier().QueryContext(ctx, `
		SELECT p.streak, p.right_count, p.wrong_count, coalesce(p.reviewed_at, 0)
		FROM pinned_phrases AS p
		JOIN library_songs AS l ON l.song_id = p.song_id AND l.owner = p.owner AND l.deleted_at IS NULL
		WHERE p.owner = ? AND p.unpinned_at IS NULL`, owner)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()
	var list []Progress
	for rows.Next() {
		var p Progress
		var reviewed int64
		if err := rows.Scan(&p.Streak, &p.Right, &p.Wrong, &reviewed); err != nil {
			return nil, store.Translate(err)
		}
		p.ReviewedAt = fromMillis(reviewed)
		list = append(list, p)
	}
	return list, store.Translate(rows.Err())
}

// SetPhraseNote replaces the note on one of the caller's phrases, or clears it for "".
func (s *SQLite) SetPhraseNote(ctx context.Context, id int64, note string) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	res, err := s.db.Querier().ExecContext(ctx, `UPDATE pinned_phrases SET note = ? WHERE id = ? AND owner = ? AND unpinned_at IS NULL`,
		sql.NullString{String: note, Valid: note != ""}, id, owner)
	return affectedOne(res, err)
}

// Unpin hides one of the caller's phrases, unpinned at at, and lets go for good their phrases unpinned before purge.
func (s *SQLite) Unpin(ctx context.Context, id int64, at, purge time.Time) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	return s.db.WithTx(ctx, func(q store.Querier) error {
		res, err := q.ExecContext(ctx,
			`UPDATE pinned_phrases SET unpinned_at = ? WHERE id = ? AND owner = ? AND unpinned_at IS NULL`,
			at.UnixMilli(), id, owner)
		if err := affectedOne(res, err); err != nil {
			return err
		}
		_, err = q.ExecContext(ctx, `DELETE FROM pinned_phrases WHERE owner = ? AND unpinned_at < ?`, owner,
			purge.UnixMilli())
		return store.Translate(err)
	})
}

// Repin brings back one of the caller's unpinned phrases that's still kept, and returns its song.
func (s *SQLite) Repin(ctx context.Context, id int64) (int64, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return 0, err
	}
	var songID int64
	err = s.db.Querier().QueryRowContext(ctx,
		`UPDATE pinned_phrases SET unpinned_at = NULL WHERE id = ? AND owner = ? AND unpinned_at IS NOT NULL
		 RETURNING song_id`, id, owner).Scan(&songID)
	return songID, store.Translate(err)
}

// AnswerPhrase adds one answer to the progress on one of the caller's phrases (a right one lengthens its streak, a
// wrong one ends it) and to the cards answered on day.
func (s *SQLite) AnswerPhrase(ctx context.Context, id int64, right bool, now time.Time, day Day) (Progress, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return Progress{}, err
	}
	r := 0
	if right {
		r = 1
	}
	var p Progress
	var reviewed int64
	err = s.db.WithTx(ctx, func(q store.Querier) error {
		err := q.QueryRowContext(ctx, `
			UPDATE pinned_phrases SET
				streak = CASE WHEN ?2 = 1 THEN streak + 1 ELSE 0 END,
				right_count = right_count + ?2,
				wrong_count = wrong_count + 1 - ?2,
				reviewed_at = ?3
			WHERE id = ?1 AND owner = ?4 AND unpinned_at IS NULL
			RETURNING streak, right_count, wrong_count, reviewed_at`,
			id, r, now.UnixMilli(), owner,
		).Scan(&p.Streak, &p.Right, &p.Wrong, &reviewed)
		if err != nil {
			return store.Translate(err)
		}
		return countAnswer(ctx, q, owner, day)
	})
	if err != nil {
		return Progress{}, err
	}
	p.ReviewedAt = fromMillis(reviewed)
	return p, nil
}

// countAnswer adds one to the cards owner answered on day, which is met from the answer that reaches its goal on.
func countAnswer(ctx context.Context, q store.Querier, owner int64, day Day) error {
	_, err := q.ExecContext(ctx, `
		INSERT INTO study_days (owner, day, answered, met) VALUES (?1, ?2, 1, 1 >= ?3)
		ON CONFLICT (owner, day) DO UPDATE SET answered = answered + 1, met = met OR answered + 1 >= ?3`,
		owner, day.Date, day.Goal)
	return store.Translate(err)
}

// DaySettings returns the caller's daily goal and time zone, with the defaults where they've set none.
func (s *SQLite) DaySettings(ctx context.Context) (DaySettings, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return DaySettings{}, err
	}
	settings := DaySettings{DailyGoal: DefaultDailyGoal}
	var goal sql.NullInt64
	var zone sql.NullString
	err = s.db.Querier().QueryRowContext(ctx,
		`SELECT daily_goal, time_zone FROM study_settings WHERE owner = ?`, owner).Scan(&goal, &zone)
	if errors.Is(err, sql.ErrNoRows) {
		return settings, nil
	}
	if err != nil {
		return DaySettings{}, store.Translate(err)
	}
	if goal.Valid {
		settings.DailyGoal = int(goal.Int64)
	}
	settings.TimeZone = zone.String
	return settings, nil
}

// SetDailyGoal saves the caller's daily goal.
func (s *SQLite) SetDailyGoal(ctx context.Context, goal int) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	_, err = s.db.Querier().ExecContext(ctx, `
		INSERT INTO study_settings (owner, daily_goal) VALUES (?, ?)
		ON CONFLICT (owner) DO UPDATE SET daily_goal = excluded.daily_goal`, owner, goal)
	return store.Translate(err)
}

// SetTimeZone saves the time zone the caller's days run in, writing nothing when it's the one saved already.
func (s *SQLite) SetTimeZone(ctx context.Context, zone string) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	_, err = s.db.Querier().ExecContext(ctx, `
		INSERT INTO study_settings (owner, time_zone) VALUES (?, ?)
		ON CONFLICT (owner) DO UPDATE SET time_zone = excluded.time_zone
		WHERE time_zone IS NOT excluded.time_zone`, owner, zone)
	return store.Translate(err)
}

// StudyDays returns the caller's days with an answer, newest first, with the words learned on each.
func (s *SQLite) StudyDays(ctx context.Context) ([]StudyDay, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Querier().QueryContext(ctx,
		`SELECT day, answered, met, learned FROM study_days WHERE owner = ? ORDER BY day DESC`, owner)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()
	var days []StudyDay
	for rows.Next() {
		var d StudyDay
		if err := rows.Scan(&d.Date, &d.Answered, &d.Met, &d.Learned); err != nil {
			return nil, store.Translate(err)
		}
		days = append(days, d)
	}
	return days, store.Translate(rows.Err())
}

// affectedOne is fault.ErrNotFound when a write changed no row.
func affectedOne(res sql.Result, err error) error {
	if err != nil {
		return store.Translate(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return store.Translate(err)
	}
	if n == 0 {
		return fault.ErrNotFound
	}
	return nil
}

// LibraryProgress counts, for each song in the caller's library, its word meanings the dictionary has, as its deck
// counts them, and the caller's word cards for them with a streak of at least goal.
func (s *SQLite) LibraryProgress(ctx context.Context, goal int) ([]SongProgress, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Querier().QueryContext(ctx, `
		WITH meanings AS (
			SELECT DISTINCT l.song_id, w.entry_id, w.sense_index
			FROM library_songs AS ls
			JOIN lyric_lines AS l ON l.song_id = ls.song_id
			JOIN line_words AS w ON w.line_id = l.id
			WHERE ls.owner = ?1 AND ls.deleted_at IS NULL AND w.kind = 'content' AND w.entry_id IS NOT NULL AND w.sense_index IS NOT NULL
		)
		SELECT m.song_id, count(*),
			count(CASE WHEN p.streak >= ?2 THEN 1 END)
		FROM meanings AS m
		LEFT JOIN cards AS c ON c.kind = 'word' AND c.owner = ?1 AND c.entry_id = m.entry_id
			AND c.sense_index = m.sense_index
		LEFT JOIN card_progress AS p ON p.card_id = c.id
		GROUP BY m.song_id
		ORDER BY m.song_id`, owner, goal)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()
	var list []SongProgress
	for rows.Next() {
		var p SongProgress
		if err := rows.Scan(&p.SongID, &p.Words, &p.WordsLearned); err != nil {
			return nil, store.Translate(err)
		}
		list = append(list, p)
	}
	return list, store.Translate(rows.Err())
}

// mineCTE is the caller's word meanings, ?1 the owner, as mine (entry_id, sense_index, word_id): each sung in a song
// of their library, and each they've practised whose songs have since left it. word_id is a line word of it to take
// its label and part of speech from: its first in the library, or for a practised word, the one its card was made
// from, while that line is there.
const mineCTE = `
WITH sung AS (
	SELECT w.entry_id, w.sense_index, min(w.id) AS word_id
	FROM library_songs AS ls
	JOIN lyric_lines AS l ON l.song_id = ls.song_id
	JOIN line_words AS w ON w.line_id = l.id
	WHERE ls.owner = ?1 AND ls.deleted_at IS NULL AND w.kind = 'content' AND w.entry_id IS NOT NULL
		AND w.sense_index IS NOT NULL AND w.sense_index < ` + senseSpanSQL + `
	GROUP BY w.entry_id, w.sense_index
),
mine AS (
	SELECT entry_id, sense_index, word_id FROM sung
	UNION ALL
	SELECT c.entry_id, c.sense_index,
		(SELECT min(x.id) FROM line_words AS x
		 WHERE x.line_id = c.context_line_id AND x.entry_id = c.entry_id AND x.sense_index = c.sense_index)
	FROM cards AS c
	JOIN card_progress AS p ON p.card_id = c.id
	WHERE c.owner = ?1 AND c.kind = 'word' AND c.sense_index < ` + senseSpanSQL + `
		AND NOT EXISTS (SELECT 1 FROM sung AS s WHERE s.entry_id = c.entry_id AND s.sense_index = c.sense_index)
)`

// wordsCTE adds to mineCTE, as words, each word's key, line word, card, label, reading, part of speech, progress, status, and
// when it's due (a new word never is, and sorts as due last), with ?2 the streak that learns a card and ?3 now.
var wordsCTE = mineCTE + `,
scheduled AS (
	SELECT m.entry_id * ` + senseSpanSQL + ` + m.sense_index AS key, m.entry_id, m.sense_index, m.word_id,
		coalesce(c.id, 0) AS card_id,
		coalesce(c.label, w.lemma, '') AS label,
		coalesce(c.label_reading, w.lemma_reading, '') AS reading,
		CASE
			WHEN w.conj_class GLOB 'v*' OR t.pos = 'verb' THEN 'verb'
			WHEN w.conj_class GLOB 'adj*' OR t.pos = 'adjective' THEN 'adjective'
			WHEN t.pos IN ('noun', 'pronoun') THEN 'noun'
			WHEN t.pos = 'adverb' THEN 'adverb'
			ELSE 'other'
		END AS part,
		coalesce(p.streak, 0) AS streak, coalesce(p.right_count, 0) AS right_count,
		coalesce(p.wrong_count, 0) AS wrong_count, coalesce(p.reviewed_at, 0) AS reviewed_at,
		CASE WHEN p.card_id IS NULL THEN 'new' WHEN p.streak >= ?2 THEN 'learned' ELSE 'learning' END AS status,
		CASE
			WHEN p.card_id IS NULL THEN ` + neverDue + `
			WHEN p.streak < ?2 THEN p.reviewed_at
			ELSE p.reviewed_at + ` + reviewGapSQL() + `
		END AS due_at
	FROM mine AS m
	LEFT JOIN line_words AS w ON w.id = m.word_id
	LEFT JOIN line_tokens AS t ON t.line_id = w.line_id AND t.position = w.first_token
	LEFT JOIN cards AS c ON c.kind = 'word' AND c.owner = ?1 AND c.entry_id = m.entry_id
		AND c.sense_index = m.sense_index
	LEFT JOIN card_progress AS p ON p.card_id = c.id
),
words AS (SELECT *, status <> 'new' AND due_at <= ?3 AS due FROM scheduled)`

// senseSpanSQL is senseSpan, written into the queries.
const senseSpanSQL = "1000"

// neverDue is when a new word is due, which is never: it sorts after every word that will be.
const neverDue = "9223372036854775807"

// reviewGapSQL is how long a learned card waits after its last answer, from how far its streak is past ?2, as
// schedule has it.
func reviewGapSQL() string {
	gaps := reviewGapMillis()
	var b strings.Builder
	b.WriteString("CASE min(p.streak - ?2, " + strconv.Itoa(len(gaps)-1) + ")")
	for i, g := range gaps[:len(gaps)-1] {
		b.WriteString(" WHEN " + strconv.Itoa(i) + " THEN " + strconv.FormatInt(g, 10))
	}
	b.WriteString(" ELSE " + strconv.FormatInt(gaps[len(gaps)-1], 10) + " END")
	return b.String()
}

// songWordsSQL is the keys of the word meanings sung in one song, its one parameter.
const songWordsSQL = `SELECT w.entry_id * ` + senseSpanSQL + ` + w.sense_index
	FROM lyric_lines AS l JOIN line_words AS w ON w.line_id = l.id
	WHERE l.song_id = ? AND w.kind = 'content' AND w.entry_id IS NOT NULL AND w.sense_index IS NOT NULL`

type wordSort struct {
	order    string
	after    string
	position func(w ListedWord) page.Position
	args     func(p page.Position) []any
}

// wordSorts are the words list's sorts. Readings are hiragana, so sorting them by character is kana order.
var wordSorts = map[string]wordSort{
	WordSortDue: {
		order:    `due_at, key`,
		after:    `(due_at, key) > (?, ?)`,
		position: func(w ListedWord) page.Position { return page.Position{Number: w.dueAt, ID: w.Key} },
		args:     func(p page.Position) []any { return []any{p.Number, p.ID} },
	},
	WordSortWord: {
		order: `reading = '', reading, label, key`,
		after: `(reading = '', reading, label, key) > (?, ?, ?, ?)`,
		position: func(w ListedWord) page.Position {
			return page.Position{Number: boolInt(w.Reading == ""), Text: w.Reading, Then: w.Label, ID: w.Key}
		},
		args: func(p page.Position) []any { return []any{p.Number, p.Text, p.Then, p.ID} },
	},
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// WordEntries returns the dictionary entries of the caller's words, of the song songID alone unless it's 0.
func (s *SQLite) WordEntries(ctx context.Context, songID int64) ([]int64, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Querier().QueryContext(ctx, mineCTE+`
		SELECT DISTINCT entry_id FROM mine
		WHERE ?2 = 0 OR entry_id * `+senseSpanSQL+` + sense_index IN (`+strings.Replace(songWordsSQL, "?", "?2", 1)+`)
		ORDER BY entry_id`, owner, songID)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, store.Translate(err)
		}
		ids = append(ids, id)
	}
	return ids, store.Translate(rows.Err())
}

// WordPage returns one page of the caller's words for q, with how many they have, how many match, and the counts by
// status of those that match all but the status filter. A song filter outside their library is fault.ErrNotFound.
func (s *SQLite) WordPage(ctx context.Context, q WordQuery) (WordPage, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return WordPage{}, err
	}
	sorting, ok := wordSorts[q.Sort]
	if !ok {
		return WordPage{}, fault.Invalid("sort", "is not a words sort")
	}
	db := s.db.Querier()
	if q.Filters.SongID != 0 {
		var in int
		err := db.QueryRowContext(ctx,
			`SELECT 1 FROM library_songs WHERE owner = ? AND song_id = ? AND deleted_at IS NULL`,
			owner, q.Filters.SongID).Scan(&in)
		if err != nil {
			return WordPage{}, store.Translate(err)
		}
	}
	match, matchArgs, err := wordConditions(q)
	if err != nil {
		return WordPage{}, err
	}
	status := statusCondition(q.Filters.Status)
	base := []any{owner, q.Goal, q.Now.UnixMilli()}

	args := append(slices.Clone(base), matchArgs...)
	where := `m AND st`
	if q.After != nil {
		where += ` AND ` + sorting.after
		args = append(args, sorting.args(*q.After)...)
	}
	// One statement, so each word is worked out and matched once for the counts and the page. The counts' one row is
	// joined to the page's rows, and stands alone, with a key of 0, when the page is empty.
	rows, err := db.QueryContext(ctx, wordsCTE+`,
		listed AS MATERIALIZED (SELECT *, `+match+` AS m, `+status+` AS st FROM words),
		counts AS (
			SELECT count(*) AS total, coalesce(sum(m AND st), 0) AS matched,
				coalesce(sum(m AND status = 'new'), 0) AS new, coalesce(sum(m AND status = 'learning'), 0) AS learning,
				coalesce(sum(m AND status = 'learned'), 0) AS learned, coalesce(sum(m AND due), 0) AS due
			FROM listed
		),
		shown AS (SELECT * FROM listed WHERE `+where+` ORDER BY `+sorting.order+` LIMIT ?)
		SELECT total, matched, new, learning, learned, counts.due,
			coalesce(key, 0), coalesce(entry_id, 0), coalesce(sense_index, 0), coalesce(card_id, 0),
			coalesce(label, ''), coalesce(reading, ''), coalesce(part, ''), coalesce(status, ''),
			coalesce(streak, 0), coalesce(right_count, 0), coalesce(wrong_count, 0), coalesce(reviewed_at, 0),
			coalesce(due_at, 0)
		FROM counts LEFT JOIN shown ON 1
		ORDER BY `+sorting.order, append(args, q.Limit+1)...)
	if err != nil {
		return WordPage{}, store.Translate(err)
	}
	defer rows.Close()
	result := WordPage{Items: []ListedWord{}}
	for rows.Next() {
		var w ListedWord
		var reviewed int64
		c := &result.Counts
		err := rows.Scan(&result.Total, &result.Matched, &c.New, &c.Learning, &c.Learned, &c.Due,
			&w.Key, &w.EntryID, &w.SenseIndex, &w.CardID, &w.Label, &w.Reading, &w.PartOfSpeech, &w.Status,
			&w.Progress.Streak, &w.Progress.Right, &w.Progress.Wrong, &reviewed, &w.dueAt)
		if err != nil {
			return WordPage{}, store.Translate(err)
		}
		if w.Key == 0 {
			continue
		}
		w.Progress.ReviewedAt = fromMillis(reviewed)
		if len(result.Items) == q.Limit {
			result.Next = q.Next(sorting.position(result.Items[len(result.Items)-1]))
			break
		}
		result.Items = append(result.Items, w)
	}
	return result, store.Translate(rows.Err())
}

// wordConditions is the condition for a word that matches q's search, song, and part of speech, with its arguments
// in order: always true for none. It uses only the columns of words, so the counts and the page share it.
func wordConditions(q WordQuery) (string, []any, error) {
	var conds []string
	var args []any
	if terms := page.Terms(q.Text); len(terms) > 0 {
		ors := make([]string, 0, len(terms)+1)
		for _, term := range terms {
			ors = append(ors, `label LIKE ? ESCAPE '\' OR reading LIKE ? ESCAPE '\'`)
			pattern := page.Pattern(term)
			args = append(args, pattern, pattern)
		}
		if len(q.Meanings) > 0 {
			keys := make([]int64, len(q.Meanings))
			for i, m := range q.Meanings {
				keys[i] = m.EntryID*senseSpan + int64(m.SenseIndex)
			}
			list, err := json.Marshal(keys)
			if err != nil {
				return "", nil, fmt.Errorf("study: encode meanings failed (%v)", err)
			}
			ors = append(ors, `key IN (SELECT value FROM json_each(?))`)
			args = append(args, string(list))
		}
		conds = append(conds, `(`+strings.Join(ors, ` OR `)+`)`)
	}
	if q.Filters.SongID != 0 {
		conds = append(conds, `key IN (`+songWordsSQL+`)`)
		args = append(args, q.Filters.SongID)
	}
	if q.Filters.PartOfSpeech != "" {
		conds = append(conds, `part = ?`)
		args = append(args, q.Filters.PartOfSpeech)
	}
	if len(conds) == 0 {
		return `1`, nil, nil
	}
	return `(` + strings.Join(conds, ` AND `) + `)`, args, nil
}

// statusCondition is the condition for a word of the status filter, which takes no arguments.
func statusCondition(status string) string {
	switch status {
	case StatusNew, StatusLearning, StatusLearned:
		return `(status = '` + status + `')`
	case StatusDue:
		return `due`
	}
	return `1`
}

// dueAtSQL is when a word card is due, from its progress p, with ?2 the streak that learns a card, as schedule has
// it: a card being learned is due from its last answer, and a learned one a review gap after.
func dueAtSQL() string {
	return `CASE WHEN p.streak < ?2 THEN p.reviewed_at ELSE p.reviewed_at + ` + reviewGapSQL() + ` END`
}

// DueWords counts the caller's word cards due now, ?2 the streak that learns one and ?3 now. Every word card with
// progress is one of their words (mineCTE), so this is the words list's due count without working out the rest.
func (s *SQLite) DueWords(ctx context.Context, goal int, now time.Time) (int, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return 0, err
	}
	var n int
	err = s.db.Querier().QueryRowContext(ctx, `
		SELECT count(*) FROM cards AS c JOIN card_progress AS p ON p.card_id = c.id
		WHERE c.owner = ?1 AND c.kind = 'word' AND c.sense_index < `+senseSpanSQL+` AND `+dueAtSQL()+` <= ?3`,
		owner, goal, now.UnixMilli()).Scan(&n)
	return n, store.Translate(err)
}

// DueCards returns up to limit of the caller's word cards due now, the longest due first, each with the line word
// the words list takes it from, that line's song, and the line's tokens.
func (s *SQLite) DueCards(ctx context.Context, goal int, now time.Time, limit int) ([]DueCard, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return nil, err
	}
	q := s.db.Querier()
	rows, err := q.QueryContext(ctx, wordsCTE+`
		SELECT d.card_id, d.entry_id, d.sense_index, d.label, d.reading,
			d.streak, d.right_count, d.wrong_count, d.reviewed_at,
			coalesce(w.lemma, d.label), coalesce(l.id, 0), coalesce(l.position, 0), coalesce(l.text, ''),
			coalesce(l.song_id, 0), coalesce(s.title, ''),
			coalesce((SELECT sum(length(t.surface)) FROM line_tokens AS t
				WHERE t.line_id = w.line_id AND t.position < w.first_token), 0),
			coalesce((SELECT group_concat(t.surface, '' ORDER BY t.position) FROM line_tokens AS t
				WHERE t.line_id = w.line_id AND t.position BETWEEN w.first_token AND w.last_token), '')
		FROM words AS d
		LEFT JOIN line_words AS w ON w.id = d.word_id
		LEFT JOIN lyric_lines AS l ON l.id = w.line_id
		LEFT JOIN songs AS s ON s.id = l.song_id
		WHERE d.due
		ORDER BY d.due_at, d.key
		LIMIT ?4`, owner, goal, now.UnixMilli(), limit)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()
	var cards []DueCard
	for rows.Next() {
		var c DueCard
		var reviewed int64
		err := rows.Scan(&c.Card.ID, &c.Card.EntryID, &c.Card.SenseIndex, &c.Card.Label, &c.Card.LabelReading,
			&c.Card.Progress.Streak, &c.Card.Progress.Right, &c.Card.Progress.Wrong, &reviewed,
			&c.Word.Lemma, &c.Word.LineID, &c.Word.LinePosition, &c.Word.LineText, &c.SongID, &c.Title,
			&c.Word.WordStart, &c.Word.WordText)
		if err != nil {
			return nil, store.Translate(err)
		}
		c.Card.Progress.ReviewedAt = fromMillis(reviewed)
		c.Word.EntryID, c.Word.SenseIndex = c.Card.EntryID, c.Card.SenseIndex
		cards = append(cards, c)
	}
	if err := rows.Err(); err != nil {
		return nil, store.Translate(err)
	}
	for i, c := range cards {
		if c.Word.LineID == 0 {
			continue
		}
		if cards[i].Tokens, err = lineTokens(ctx, q, c.Word.LineID); err != nil {
			return nil, err
		}
	}
	return cards, nil
}

// studiedSongsSQL is the songs in the library of ?1 that they're studying, as recent (song_id, at), with when they
// last studied each: a song with a word whose card they've answered, a line whose card they've answered, or a pinned
// line they've practised, as the songs list's Studying filter has it.
const studiedSongsSQL = `
WITH studied AS (
	SELECT l.song_id, max(p.reviewed_at) AS at
	FROM cards AS c
	JOIN card_progress AS p ON p.card_id = c.id
	JOIN line_words AS w ON w.entry_id = c.entry_id AND w.sense_index = c.sense_index
	JOIN lyric_lines AS l ON l.id = w.line_id
	WHERE c.owner = ?1 AND c.kind = 'word'
	GROUP BY l.song_id
	UNION ALL
	SELECT l.song_id, max(p.reviewed_at)
	FROM cards AS c
	JOIN card_progress AS p ON p.card_id = c.id
	JOIN lyric_lines AS l ON l.id = c.line_id
	WHERE c.owner = ?1 AND c.kind = 'line'
	GROUP BY l.song_id
	UNION ALL
	SELECT song_id, max(reviewed_at) FROM pinned_phrases
	WHERE owner = ?1 AND reviewed_at IS NOT NULL AND unpinned_at IS NULL
	GROUP BY song_id
),
recent AS (
	SELECT st.song_id, max(st.at) AS at
	FROM studied AS st
	JOIN library_songs AS ls ON ls.song_id = st.song_id AND ls.owner = ?1 AND ls.deleted_at IS NULL
	GROUP BY st.song_id
)`

// StudiedSongs returns up to limit (at least 1) of the songs in the caller's library they're studying, the most
// recently studied first, each with its words counted as LibraryProgress counts them, how many are due now, and when the next comes
// due, and how many songs they're studying in all.
func (s *SQLite) StudiedSongs(ctx context.Context, goal int, now time.Time, limit int) ([]StudiedSong, int, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.db.Querier().QueryContext(ctx, studiedSongsSQL+`,
		top AS (SELECT song_id, at FROM recent ORDER BY at DESC, song_id DESC LIMIT ?4),
		meanings AS (
			SELECT DISTINCT t.song_id, w.entry_id, w.sense_index
			FROM top AS t
			JOIN lyric_lines AS l ON l.song_id = t.song_id
			JOIN line_words AS w ON w.line_id = l.id
			WHERE w.kind = 'content' AND w.entry_id IS NOT NULL AND w.sense_index IS NOT NULL
		),
		scored AS (
			SELECT m.song_id, p.streak >= ?2 AS learned,
				CASE WHEN p.card_id IS NULL THEN NULL ELSE `+dueAtSQL()+` END AS due_at
			FROM meanings AS m
			LEFT JOIN cards AS c ON c.kind = 'word' AND c.owner = ?1 AND c.entry_id = m.entry_id
				AND c.sense_index = m.sense_index
			LEFT JOIN card_progress AS p ON p.card_id = c.id
		)
		SELECT t.song_id, s.title, s.artist, (SELECT count(*) FROM recent),
			count(sc.song_id), count(CASE WHEN sc.learned THEN 1 END), count(CASE WHEN sc.due_at <= ?3 THEN 1 END),
			coalesce(min(CASE WHEN sc.learned AND sc.due_at > ?3 THEN sc.due_at END), 0)
		FROM top AS t
		JOIN songs AS s ON s.id = t.song_id
		LEFT JOIN scored AS sc ON sc.song_id = t.song_id
		GROUP BY t.song_id
		ORDER BY t.at DESC, t.song_id DESC`, owner, goal, now.UnixMilli(), limit)
	if err != nil {
		return nil, 0, store.Translate(err)
	}
	defer rows.Close()
	var songs []StudiedSong
	studying := 0
	for rows.Next() {
		var song StudiedSong
		if err := rows.Scan(&song.SongID, &song.Title, &song.Artist, &studying, &song.Words, &song.WordsLearned,
			&song.WordsDue, &song.NextDueAt); err != nil {
			return nil, 0, store.Translate(err)
		}
		songs = append(songs, song)
	}
	// Each row carries the count; with none, none is studied, as limit is never 0.
	return songs, studying, store.Translate(rows.Err())
}
