package songs

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/morph"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
	"github.com/JasonPKnoll/utanabi/internal/identity"
	"github.com/JasonPKnoll/utanabi/internal/store"
)

// SQLite is the Repository backed by the app's database. Every song it reads or changes is one in the caller's
// library: owners says whose that is.
type SQLite struct {
	db     *store.DB
	owners identity.Owners
}

// NewSQLite returns a Repository that stores songs in db, in the libraries owners picks.
func NewSQLite(db *store.DB, owners identity.Owners) *SQLite {
	return &SQLite{db: db, owners: owners}
}

// AddSong inserts the song, its lines, and their tokens in one transaction, and returns the song with its new ID.
func (s *SQLite) AddSong(ctx context.Context, song Song) (Song, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return Song{}, err
	}
	now := time.Now().UnixMilli()
	err = s.db.WithTx(ctx, func(q store.Querier) error {
		err := q.QueryRowContext(ctx,
			`INSERT INTO songs (title, artist, source, source_ref, duration_ms, from_romaji, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
			song.Title, song.Artist, song.Source, nullString(song.SourceRef), nullPositive(song.DurationMS),
			song.FromRomaji, now, now,
		).Scan(&song.ID)
		if err != nil {
			return store.Translate(err)
		}
		if _, err := q.ExecContext(ctx, `INSERT INTO library_songs (owner, song_id, added_at) VALUES (?, ?, ?)`,
			owner, song.ID, now); err != nil {
			return store.Translate(err)
		}
		return insertLines(ctx, q, song.ID, song.Lines)
	})
	if err != nil {
		return Song{}, err
	}
	return song, nil
}

// insertLines inserts a song's lines with their tokens and words.
func insertLines(ctx context.Context, q store.Querier, songID int64, lines []Line) error {
	for _, line := range lines {
		var lineID int64
		err := q.QueryRowContext(ctx,
			`INSERT INTO lyric_lines (song_id, position, stanza, text, start_ms) VALUES (?, ?, ?, ?, ?) RETURNING id`,
			songID, line.Position, line.Stanza, line.Text, line.StartMS,
		).Scan(&lineID)
		if err != nil {
			return store.Translate(err)
		}
		if err := insertTokens(ctx, q, lineID, line.Tokens); err != nil {
			return err
		}
		if err := insertWords(ctx, q, lineID, line.Analysis); err != nil {
			return err
		}
	}
	return nil
}

// Songs returns every song without its lines, newest first.
func (s *SQLite) Songs(ctx context.Context) ([]Summary, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Querier().QueryContext(ctx,
		`SELECT s.id, s.title, s.artist,
		   EXISTS (SELECT 1 FROM lyric_lines x WHERE x.song_id = s.id AND x.start_ms IS NOT NULL), l.added_at,
		   l.favourited_at IS NOT NULL, coalesce(l.played_at, 0), coalesce(s.duration_ms, 0)
		 FROM songs s JOIN library_songs l ON l.song_id = s.id
		 WHERE l.owner = ? AND l.deleted_at IS NULL
		 ORDER BY l.added_at DESC, s.id DESC`, owner)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()

	list := []Summary{}
	for rows.Next() {
		var sum Summary
		err := rows.Scan(&sum.ID, &sum.Title, &sum.Artist, &sum.Synced, &sum.AddedAt, &sum.Favourite, &sum.PlayedAt,
			&sum.DurationMS)
		if err != nil {
			return nil, store.Translate(err)
		}
		list = append(list, sum)
	}
	if err := rows.Err(); err != nil {
		return nil, store.Translate(err)
	}
	return list, nil
}

// songSort is a sort of the songs list: its ORDER BY, the condition for the rows after a cursor, both ending in the
// song's ID, so songs with the same key keep one order and a page never skips or repeats one, and the cursor's
// position for a row, whose fields fill the condition's parameters in order.
type songSort struct {
	order, after string
	position     func(sum Summary) page.Position
	args         func(p page.Position) []any
}

// songSorts are the list's sorts. Title and artist ignore ASCII case; Japanese sorts by character, kana before kanji.
var songSorts = map[string]songSort{
	SortAdded: {
		order:    `l.added_at DESC, l.song_id DESC`,
		after:    `(l.added_at, l.song_id) < (?, ?)`,
		position: func(sum Summary) page.Position { return page.Position{Number: sum.AddedAt, ID: sum.ID} },
		args:     func(p page.Position) []any { return []any{p.Number, p.ID} },
	},
	SortTitle: {
		order:    `s.title COLLATE NOCASE, s.id`,
		after:    `(s.title COLLATE NOCASE, s.id) > (?, ?)`,
		position: func(sum Summary) page.Position { return page.Position{Text: sum.Title, ID: sum.ID} },
		args:     func(p page.Position) []any { return []any{p.Text, p.ID} },
	},
	// Never played is 0, after every song played; library_songs_by_played (026) has this order.
	SortPlayed: {
		order:    `coalesce(l.played_at, 0) DESC, l.song_id DESC`,
		after:    `(coalesce(l.played_at, 0), l.song_id) < (?, ?)`,
		position: func(sum Summary) page.Position { return page.Position{Number: sum.PlayedAt, ID: sum.ID} },
		args:     func(p page.Position) []any { return []any{p.Number, p.ID} },
	},
	// A length not known sorts as the longest there can be, so those songs go last.
	SortLength: {
		order:    `coalesce(s.duration_ms, ` + unknownLength + `), s.id`,
		after:    `(coalesce(s.duration_ms, ` + unknownLength + `), s.id) > (?, ?)`,
		position: func(sum Summary) page.Position { return page.Position{Number: lengthKey(sum.DurationMS), ID: sum.ID} },
		args:     func(p page.Position) []any { return []any{p.Number, p.ID} },
	},
	// Only with a playlist, joined as p.
	SortPlaylist: {
		order:    `p.position, l.song_id`,
		after:    `(p.position, l.song_id) > (?, ?)`,
		position: func(sum Summary) page.Position { return page.Position{Number: sum.order, ID: sum.ID} },
		args:     func(p page.Position) []any { return []any{p.Number, p.ID} },
	},
	// Songs with no artist go last, after every artist's.
	SortArtist: {
		order: `s.artist = '', s.artist COLLATE NOCASE, s.title COLLATE NOCASE, s.id`,
		after: `(s.artist = '', s.artist COLLATE NOCASE, s.title COLLATE NOCASE, s.id) > (?, ?, ?, ?)`,
		position: func(sum Summary) page.Position {
			return page.Position{Number: boolInt(sum.Artist == ""), Text: sum.Artist, Then: sum.Title, ID: sum.ID}
		},
		args: func(p page.Position) []any { return []any{p.Number, p.Text, p.Then, p.ID} },
	},
}

// SongPage returns one page of the caller's library for q, with the library's total and how many songs match.
func (s *SQLite) SongPage(ctx context.Context, q SongQuery) (page.Page[Summary], error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return page.Page[Summary]{}, err
	}
	sorting, ok := songSorts[q.Sort]
	if !ok || (q.Sort == SortPlaylist && q.Filters.Playlist == 0) {
		return page.Page[Summary]{}, fault.Invalid("sort", "is not a songs sort")
	}
	match, matchArgs := songConditions(owner, q)

	// A playlist's songs are the library's joined to its entries, which are only ever the owner's own.
	from, fromArgs, order := `library_songs l JOIN songs s ON s.id = l.song_id`, []any(nil), `0`
	if q.Filters.Playlist != 0 {
		if err := playlistExists(ctx, s.db.Querier(), owner, q.Filters.Playlist); err != nil {
			return page.Page[Summary]{}, err
		}
		from += ` JOIN playlist_songs p ON p.owner = l.owner AND p.song_id = l.song_id AND p.playlist_id = ?`
		fromArgs, order = []any{q.Filters.Playlist}, `p.position`
	}

	result := page.Page[Summary]{Items: []Summary{}}
	err = s.db.Querier().QueryRowContext(ctx,
		`SELECT COUNT(*), COALESCE(SUM(`+match+`), 0)
		 FROM `+from+`
		 WHERE l.owner = ? AND l.deleted_at IS NULL`, append(append(matchArgs, fromArgs...), owner)...,
	).Scan(&result.Total, &result.Matched)
	if err != nil {
		return page.Page[Summary]{}, store.Translate(err)
	}

	where := `l.owner = ? AND l.deleted_at IS NULL AND ` + match
	args := append(append(fromArgs, owner), matchArgs...)
	if q.After != nil {
		where += ` AND ` + sorting.after
		args = append(args, sorting.args(*q.After)...)
	}
	rows, err := s.db.Querier().QueryContext(ctx,
		`SELECT s.id, s.title, s.artist,
		   EXISTS (SELECT 1 FROM lyric_lines x WHERE x.song_id = s.id AND x.start_ms IS NOT NULL),
		   l.added_at, l.favourited_at IS NOT NULL, coalesce(l.played_at, 0), coalesce(s.duration_ms, 0), `+order+`
		 FROM `+from+`
		 WHERE `+where+`
		 ORDER BY `+sorting.order+`
		 LIMIT ?`, append(args, q.Limit+1)...)
	if err != nil {
		return page.Page[Summary]{}, store.Translate(err)
	}
	defer rows.Close()

	for rows.Next() {
		var sum Summary
		err := rows.Scan(&sum.ID, &sum.Title, &sum.Artist, &sum.Synced, &sum.AddedAt, &sum.Favourite, &sum.PlayedAt,
			&sum.DurationMS, &sum.order)
		if err != nil {
			return page.Page[Summary]{}, store.Translate(err)
		}
		if len(result.Items) == q.Limit {
			result.Next = q.Next(sorting.position(result.Items[len(result.Items)-1]))
			break
		}
		result.Items = append(result.Items, sum)
	}
	if err := rows.Err(); err != nil {
		return page.Page[Summary]{}, store.Translate(err)
	}
	return result, nil
}

// songConditions is the condition for a song that matches q's search and filters, and its arguments, in order: always
// true for none. Each uses only l (library_songs) and s (songs), so the counts and the page share it.
func songConditions(owner int64, q SongQuery) (string, []any) {
	var conds []string
	var args []any
	add := func(cond string, a ...any) {
		conds = append(conds, cond)
		args = append(args, a...)
	}

	switch {
	case q.SpotifyTrack != "":
		add(`EXISTS (SELECT 1 FROM spotify_tracks t WHERE t.song_id = s.id AND t.track_id = ?)`, q.SpotifyTrack)
	case q.YouTubeVideo != "":
		add(`EXISTS (SELECT 1 FROM youtube_videos v WHERE v.owner = l.owner AND v.song_id = s.id AND v.video_id = ?)`,
			q.YouTubeVideo)
	default:
		if terms := page.Terms(q.Text); len(terms) > 0 {
			ors := make([]string, 0, len(terms))
			termArgs := make([]any, 0, 2*len(terms))
			for _, term := range terms {
				ors = append(ors, `s.title LIKE ? ESCAPE '\' OR s.artist LIKE ? ESCAPE '\'`)
				pattern := page.Pattern(term)
				termArgs = append(termArgs, pattern, pattern)
			}
			add(`(`+strings.Join(ors, ` OR `)+`)`, termArgs...)
		}
	}

	f := q.Filters
	if f.Favourites {
		add(`l.favourited_at IS NOT NULL`)
	}
	if f.Played {
		add(`l.played_at IS NOT NULL`)
	}
	if f.Synced {
		add(`EXISTS (SELECT 1 FROM lyric_lines x WHERE x.song_id = s.id AND x.start_ms IS NOT NULL)`)
	}
	if f.Artist != "" {
		add(`s.artist = ? COLLATE NOCASE`, f.Artist)
	}
	if f.AddedFrom > 0 {
		add(`l.added_at >= ?`, f.AddedFrom)
	}
	if f.AddedTo > 0 {
		add(`l.added_at < ?`, f.AddedTo)
	}
	switch f.Progress {
	case ProgressStudying:
		add(`l.song_id IN (`+studiedSongs+`)`, owner, owner, owner)
	case ProgressNotStarted:
		add(`l.song_id NOT IN (`+studiedSongs+`)`, owner, owner, owner)
	}

	if len(conds) == 0 {
		return `1`, nil
	}
	return `(` + strings.Join(conds, `) AND (`) + `)`, args
}

// studiedSongs are the songs an owner, its three parameters, is studying: those with a word whose card they've
// answered, a line whose card they've answered, or a pinned line they've practised. It reads the study slice's tables
// as they stand, without importing it. It isn't correlated with the row, so SQLite runs it once a query.
const studiedSongs = `
	SELECT ll.song_id FROM cards c
	  JOIN card_progress p ON p.card_id = c.id
	  JOIN line_words w ON w.entry_id = c.entry_id AND w.sense_index = c.sense_index
	  JOIN lyric_lines ll ON ll.id = w.line_id
	 WHERE c.owner = ? AND c.kind = 'word'
	UNION
	SELECT ll.song_id FROM cards c
	  JOIN card_progress p ON p.card_id = c.id
	  JOIN lyric_lines ll ON ll.id = c.line_id
	 WHERE c.owner = ? AND c.kind = 'line'
	UNION
	SELECT pp.song_id FROM pinned_phrases pp WHERE pp.owner = ? AND pp.reviewed_at IS NOT NULL
	   AND pp.unpinned_at IS NULL`

// unknownLength is where a song with no known length sorts by length: after every real one.
const unknownLength = "9223372036854775807"

func lengthKey(ms int64) int64 {
	if ms <= 0 {
		return math.MaxInt64
	}
	return ms
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// SongByID returns one song with its lines and their tokens in order, or fault.ErrNotFound.
func (s *SQLite) SongByID(ctx context.Context, id int64) (Song, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return Song{}, err
	}
	// One statement reads the song, its lines, and their tokens, so a delete can't land between them and leave a song
	// with no lines. Each row is one token, or one line when it has no tokens. A song in someone else's library is
	// not found.
	rows, err := s.db.Querier().QueryContext(ctx,
		`SELECT s.id, s.title, s.artist, s.source, s.source_ref, s.duration_ms, s.from_romaji,
		        b.favourited_at IS NOT NULL,
		        l.position, l.stanza, l.text, l.start_ms, t.surface, t.reading, t.pos
		 FROM songs s
		 JOIN library_songs b ON b.song_id = s.id AND b.owner = ? AND b.deleted_at IS NULL
		 LEFT JOIN lyric_lines l ON l.song_id = s.id
		 LEFT JOIN line_tokens t ON t.line_id = l.id
		 WHERE s.id = ?
		 ORDER BY l.position, t.position`, owner, id)
	if err != nil {
		return Song{}, store.Translate(err)
	}
	defer rows.Close()

	var song Song
	found := false
	for rows.Next() {
		var ref, text, surface, reading, pos sql.NullString
		var duration, position, stanza, start sql.NullInt64
		err := rows.Scan(&song.ID, &song.Title, &song.Artist, &song.Source, &ref, &duration, &song.FromRomaji,
			&song.Favourite, &position, &stanza, &text, &start, &surface, &reading, &pos)
		if err != nil {
			return Song{}, store.Translate(err)
		}
		if !found {
			found = true
			song.SourceRef, song.DurationMS = ref.String, duration.Int64
			song.Lines = []Line{}
		}
		if !position.Valid {
			continue
		}
		n := len(song.Lines)
		if n == 0 || song.Lines[n-1].Position != int(position.Int64) {
			line := Line{Position: int(position.Int64), Stanza: int(stanza.Int64), Text: text.String}
			if start.Valid {
				line.StartMS = &start.Int64
			}
			song.Lines = append(song.Lines, line)
			n++
		}
		if surface.Valid {
			song.Lines[n-1].Tokens = append(song.Lines[n-1].Tokens,
				Token{Surface: surface.String, Reading: reading.String, POS: morph.POS(pos.String)})
		}
	}
	if err := rows.Err(); err != nil {
		return Song{}, store.Translate(err)
	}
	if !found {
		return Song{}, fault.ErrNotFound
	}
	if err := s.addWords(ctx, &song); err != nil {
		return Song{}, err
	}
	if err := s.addSungReadings(ctx, &song, owner); err != nil {
		return Song{}, err
	}
	if err := s.addWordTimes(ctx, &song, owner); err != nil {
		return Song{}, err
	}
	if err := s.addSections(ctx, &song); err != nil {
		return Song{}, err
	}
	return song, nil
}

// addSections reads the song's parts, in order. A song whose parts haven't been worked out has none.
func (s *SQLite) addSections(ctx context.Context, song *Song) error {
	rows, err := s.db.Querier().QueryContext(ctx,
		`SELECT kind, number, first_line, last_line, again FROM song_sections WHERE song_id = ? ORDER BY position`,
		song.ID)
	if err != nil {
		return store.Translate(err)
	}
	defer rows.Close()
	for rows.Next() {
		var sec Section
		var again int
		if err := rows.Scan(&sec.Kind, &sec.Number, &sec.FirstLine, &sec.LastLine, &again); err != nil {
			return store.Translate(err)
		}
		sec.Again = again == 1
		sec.Label = labelOf(sec.Kind, sec.Number)
		song.Sections = append(song.Sections, sec)
	}
	return store.Translate(rows.Err())
}

// SaveSections replaces the song's parts in one transaction. A song outside the owner's library is
// fault.ErrNotFound.
func (s *SQLite) SaveSections(ctx context.Context, songID int64, sections []Section) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	return s.db.WithTx(ctx, func(q store.Querier) error {
		var in int
		err := q.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM library_songs WHERE owner = ? AND song_id = ? AND deleted_at IS NULL`, owner, songID).Scan(&in)
		if err != nil {
			return store.Translate(err)
		}
		if in == 0 {
			return fault.ErrNotFound
		}
		if _, err := q.ExecContext(ctx, `DELETE FROM song_sections WHERE song_id = ?`, songID); err != nil {
			return store.Translate(err)
		}
		for i, sec := range sections {
			again := 0
			if sec.Again {
				again = 1
			}
			if _, err := q.ExecContext(ctx,
				`INSERT INTO song_sections (song_id, position, kind, number, first_line, last_line, again)
				 VALUES (?, ?, ?, ?, ?, ?, ?)`,
				songID, i, sec.Kind, sec.Number, sec.FirstLine, sec.LastLine, again); err != nil {
				return store.Translate(err)
			}
		}
		return nil
	})
}

// addWordTimes reads the owner's word times for the song's lines, in order. A line with none keeps nil Times.
func (s *SQLite) addWordTimes(ctx context.Context, song *Song, owner int64) error {
	byPosition := make(map[int]int, len(song.Lines))
	for i, line := range song.Lines {
		byPosition[line.Position] = i
	}
	rows, err := s.db.Querier().QueryContext(ctx,
		`SELECT l.position, w.at, w.start_ms, w.source
		 FROM word_times w JOIN lyric_lines l ON l.id = w.line_id
		 WHERE l.song_id = ? AND w.owner = ?
		 ORDER BY l.position, w.at`, song.ID, owner)
	if err != nil {
		return store.Translate(err)
	}
	defer rows.Close()
	for rows.Next() {
		var position int
		var t WordTime
		var source string
		if err := rows.Scan(&position, &t.At, &t.MS, &source); err != nil {
			return store.Translate(err)
		}
		if i, ok := byPosition[position]; ok {
			song.Lines[i].Times = append(song.Lines[i].Times, t)
			song.Lines[i].TimesBy = source
		}
	}
	return store.Translate(rows.Err())
}

// SetWordTimes replaces the owner's word times of each listed line in one transaction. From a source other than the
// user, a line with times of the user's own is left alone. A song outside the owner's library is fault.ErrNotFound;
// a position the song has no line at is skipped.
func (s *SQLite) SetWordTimes(ctx context.Context, songID int64, source string, lines []LineTimes) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	return s.db.WithTx(ctx, func(q store.Querier) error {
		var in int
		err := q.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM library_songs WHERE owner = ? AND song_id = ? AND deleted_at IS NULL`, owner, songID).Scan(&in)
		if err != nil {
			return store.Translate(err)
		}
		if in == 0 {
			return fault.ErrNotFound
		}
		for _, line := range lines {
			var lineID int64
			err := q.QueryRowContext(ctx, `SELECT id FROM lyric_lines WHERE song_id = ? AND position = ?`,
				songID, line.Line).Scan(&lineID)
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			if err != nil {
				return store.Translate(err)
			}
			if source != TimesByUser {
				var mine int
				err := q.QueryRowContext(ctx,
					`SELECT COUNT(*) FROM word_times WHERE owner = ? AND line_id = ? AND source = ?`,
					owner, lineID, TimesByUser).Scan(&mine)
				if err != nil {
					return store.Translate(err)
				}
				if mine > 0 {
					continue
				}
			}
			if _, err := q.ExecContext(ctx, `DELETE FROM word_times WHERE owner = ? AND line_id = ?`,
				owner, lineID); err != nil {
				return store.Translate(err)
			}
			for _, t := range line.Times {
				if _, err := q.ExecContext(ctx,
					`INSERT INTO word_times (owner, line_id, at, start_ms, source) VALUES (?, ?, ?, ?, ?)`,
					owner, lineID, t.At, t.MS, source); err != nil {
					return store.Translate(err)
				}
			}
		}
		return nil
	})
}

// ReplaceLines replaces the lines of a song in the owner's library, in one transaction, with everything that
// belongs to them: tokens, words, word times, sung readings, and line cards. The song keeps its ID, and with it its
// libraries, offsets, and matched tracks and videos. durationMS 0 leaves the length unknown. fromRomaji says whether
// the new lines were turned into Japanese from romaji.
func (s *SQLite) ReplaceLines(ctx context.Context, songID, durationMS int64, fromRomaji bool, lines []Line) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	return s.db.WithTx(ctx, func(q store.Querier) error {
		res, err := q.ExecContext(ctx,
			`UPDATE songs SET duration_ms = ?, from_romaji = ?, updated_at = max(updated_at, ?)
			 WHERE id = ? AND EXISTS (SELECT 1 FROM library_songs WHERE owner = ? AND song_id = ? AND deleted_at IS NULL)`,
			nullPositive(durationMS), fromRomaji, time.Now().UnixMilli(), songID, owner, songID)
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
		if _, err := q.ExecContext(ctx, `DELETE FROM lyric_lines WHERE song_id = ?`, songID); err != nil {
			return store.Translate(err)
		}
		// The parts were the old lines'; they're worked out again from the new ones when the song is next read.
		if _, err := q.ExecContext(ctx, `DELETE FROM song_sections WHERE song_id = ?`, songID); err != nil {
			return store.Translate(err)
		}
		return insertLines(ctx, q, songID, lines)
	})
}

// ClearWordTimes removes the owner's word times for every line of the song. A song outside the owner's library is
// fault.ErrNotFound.
func (s *SQLite) ClearWordTimes(ctx context.Context, songID int64) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	return s.db.WithTx(ctx, func(q store.Querier) error {
		var in int
		err := q.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM library_songs WHERE owner = ? AND song_id = ? AND deleted_at IS NULL`, owner, songID).Scan(&in)
		if err != nil {
			return store.Translate(err)
		}
		if in == 0 {
			return fault.ErrNotFound
		}
		_, err = q.ExecContext(ctx,
			`DELETE FROM word_times WHERE owner = ?
			   AND line_id IN (SELECT id FROM lyric_lines WHERE song_id = ?)`, owner, songID)
		return store.Translate(err)
	})
}

// addSungReadings reads the owner's sung readings for the song's lines.
func (s *SQLite) addSungReadings(ctx context.Context, song *Song, owner int64) error {
	rows, err := s.db.Querier().QueryContext(ctx,
		`SELECT l.position, r.first_token, r.last_token, r.surface, r.reading
		 FROM sung_readings r JOIN lyric_lines l ON l.id = r.line_id
		 WHERE l.song_id = ? AND r.owner = ?
		 ORDER BY l.position, r.first_token`, song.ID, owner)
	if err != nil {
		return store.Translate(err)
	}
	defer rows.Close()

	byPosition := make(map[int]int, len(song.Lines))
	for i, line := range song.Lines {
		byPosition[line.Position] = i
	}
	for rows.Next() {
		var r SungReading
		if err := rows.Scan(&r.Line, &r.FirstToken, &r.LastToken, &r.Surface, &r.Reading); err != nil {
			return store.Translate(err)
		}
		if i, ok := byPosition[r.Line]; ok {
			song.Lines[i].Sung = append(song.Lines[i].Sung, r)
		}
	}
	return store.Translate(rows.Err())
}

// SetSungReading saves the owner's reading for a word of a line, replacing theirs for the same word, or removes it
// when the reading is empty. A song outside the owner's library, or a line it doesn't have, is fault.ErrNotFound.
func (s *SQLite) SetSungReading(ctx context.Context, songID int64, r SungReading) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	return s.db.WithTx(ctx, func(q store.Querier) error {
		var lineID int64
		err := q.QueryRowContext(ctx,
			`SELECT l.id FROM lyric_lines l
			 WHERE l.song_id = ? AND l.position = ?
			   AND EXISTS (SELECT 1 FROM library_songs b WHERE b.owner = ? AND b.song_id = l.song_id AND b.deleted_at IS NULL)`,
			songID, r.Line, owner,
		).Scan(&lineID)
		if err != nil {
			return store.Translate(err)
		}
		if r.Reading == "" {
			_, err := q.ExecContext(ctx, `DELETE FROM sung_readings WHERE owner = ? AND line_id = ? AND first_token = ?`,
				owner, lineID, r.FirstToken)
			return store.Translate(err)
		}
		_, err = q.ExecContext(ctx,
			`INSERT INTO sung_readings (owner, line_id, first_token, last_token, surface, reading)
			 VALUES (?, ?, ?, ?, ?, ?)
			 ON CONFLICT (owner, line_id, first_token)
			 DO UPDATE SET last_token = excluded.last_token, surface = excluded.surface, reading = excluded.reading`,
			owner, lineID, r.FirstToken, r.LastToken, r.Surface, r.Reading)
		return store.Translate(err)
	})
}

// addWords reads the words of a song's lines, with their conjugation steps in order. A line with no words keeps a
// nil Analysis.
func (s *SQLite) addWords(ctx context.Context, song *Song) error {
	rows, err := s.db.Querier().QueryContext(ctx,
		`SELECT l.position, w.id, w.first_token, w.last_token, w.kind, w.lemma, w.lemma_reading, w.conj_class,
		        w.entry_id, w.sense_index, w.grammar_point_id, w.analysis_source, i.grammar_point_id
		 FROM lyric_lines l
		 JOIN line_words w ON w.line_id = l.id
		 LEFT JOIN word_inflections i ON i.word_id = w.id
		 WHERE l.song_id = ?
		 ORDER BY l.position, w.first_token, i.step`, song.ID)
	if err != nil {
		return store.Translate(err)
	}
	defer rows.Close()

	byPosition := make(map[int]int, len(song.Lines))
	for i, line := range song.Lines {
		byPosition[line.Position] = i
	}
	for rows.Next() {
		var (
			position                      int
			w                             WordAnalysis
			kind                          string
			reading, class, grammar, step sql.NullString
			entry, sense                  sql.NullInt64
		)
		err := rows.Scan(&position, &w.ID, &w.FirstToken, &w.LastToken, &kind, &w.Lemma, &reading, &class,
			&entry, &sense, &grammar, &w.Source, &step)
		if err != nil {
			return store.Translate(err)
		}
		i, ok := byPosition[position]
		if !ok {
			continue
		}
		line := &song.Lines[i]
		if n := len(line.Analysis); n == 0 || line.Analysis[n-1].ID != w.ID {
			w.Kind, w.LemmaReading, w.ConjClass, w.GrammarPointID = WordKind(kind), reading.String, class.String,
				grammar.String
			w.EntryID, w.SenseIndex, w.head = entry.Int64, int(sense.Int64), -1
			line.Analysis = append(line.Analysis, w)
		}
		if step.Valid {
			last := &line.Analysis[len(line.Analysis)-1]
			last.Steps = append(last.Steps, step.String)
		}
	}
	return store.Translate(rows.Err())
}

// SaveAnalysis stores the tokens and words of each of lines that has none yet, matching lines by position, in one
// transaction. Lines that already have tokens keep them, and lines that already have words keep them, so two calls
// at once, a reading you corrected, or a word you corrected, are never overwritten. It returns fault.ErrNotFound if
// a line isn't there.
func (s *SQLite) SaveAnalysis(ctx context.Context, songID int64, lines []Line) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	return s.db.WithTx(ctx, func(q store.Querier) error {
		var mine bool
		if err := q.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM library_songs WHERE owner = ? AND song_id = ? AND deleted_at IS NULL)`, owner, songID,
		).Scan(&mine); err != nil {
			return store.Translate(err)
		}
		if !mine {
			return fault.ErrNotFound
		}
		for _, line := range lines {
			if len(line.Tokens) == 0 {
				continue
			}
			var lineID int64
			var hasTokens, hasWords bool
			err := q.QueryRowContext(ctx,
				`SELECT l.id, EXISTS (SELECT 1 FROM line_tokens t WHERE t.line_id = l.id),
				        EXISTS (SELECT 1 FROM line_words w WHERE w.line_id = l.id)
				 FROM lyric_lines l WHERE l.song_id = ? AND l.position = ?`,
				songID, line.Position,
			).Scan(&lineID, &hasTokens, &hasWords)
			if err != nil {
				return store.Translate(err)
			}
			if !hasTokens {
				if err := insertTokens(ctx, q, lineID, line.Tokens); err != nil {
					return err
				}
			}
			if !hasWords {
				if err := insertWords(ctx, q, lineID, line.Analysis); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func insertWords(ctx context.Context, q store.Querier, lineID int64, words []WordAnalysis) error {
	for _, w := range words {
		var entry, sense sql.NullInt64
		if w.EntryID != 0 {
			entry = sql.NullInt64{Int64: w.EntryID, Valid: true}
			sense = sql.NullInt64{Int64: int64(w.SenseIndex), Valid: true}
		}
		source := w.Source
		if source == "" {
			source = AnalysisAuto
		}
		var wordID int64
		err := q.QueryRowContext(ctx,
			`INSERT INTO line_words (line_id, first_token, last_token, kind, lemma, lemma_reading, conj_class,
			                         entry_id, sense_index, grammar_point_id, analysis_source)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
			lineID, w.FirstToken, w.LastToken, string(w.Kind), w.Lemma, nullString(w.LemmaReading),
			nullString(w.ConjClass), entry, sense, nullString(w.GrammarPointID), source,
		).Scan(&wordID)
		if err != nil {
			return store.Translate(err)
		}
		for step, id := range w.Steps {
			_, err := q.ExecContext(ctx,
				`INSERT INTO word_inflections (word_id, step, grammar_point_id) VALUES (?, ?, ?)`, wordID, step, id)
			if err != nil {
				return store.Translate(err)
			}
		}
	}
	return nil
}

// SaveMeanings sets the entry, sense, and conjugation class of each of words, by ID, in one transaction. Only words
// the analyzer made that still have no entry change, so a meaning you chose is never overwritten.
func (s *SQLite) SaveMeanings(ctx context.Context, words []WordAnalysis) error {
	return s.db.WithTx(ctx, func(q store.Querier) error {
		for _, w := range words {
			if w.EntryID == 0 {
				continue
			}
			_, err := q.ExecContext(ctx,
				`UPDATE line_words SET entry_id = ?, sense_index = ?, conj_class = coalesce(?, conj_class)
				 WHERE id = ? AND entry_id IS NULL AND analysis_source = 'auto'`,
				w.EntryID, w.SenseIndex, nullString(w.ConjClass), w.ID)
			if err != nil {
				return store.Translate(err)
			}
		}
		return nil
	})
}

func insertTokens(ctx context.Context, q store.Querier, lineID int64, tokens []Token) error {
	for i, t := range tokens {
		_, err := q.ExecContext(ctx,
			`INSERT INTO line_tokens (line_id, position, surface, reading, reading_source, pos)
			 VALUES (?, ?, ?, ?, 'auto', ?)`,
			lineID, i, t.Surface, nullString(t.Reading), nullString(string(t.POS)),
		)
		if err != nil {
			return store.Translate(err)
		}
	}
	return nil
}

// SongIDsBySource returns the caller's song ID for each of refs already in their library from source.
func (s *SQLite) SongIDsBySource(ctx context.Context, source string, refs []string) (map[string]int64, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return nil, err
	}
	found := map[string]int64{}
	if len(refs) == 0 {
		return found, nil
	}
	args := make([]any, 0, len(refs)+2)
	args = append(args, owner, source)
	for _, ref := range refs {
		args = append(args, ref)
	}
	placeholders := strings.Repeat(", ?", len(refs))[2:]
	rows, err := s.db.Querier().QueryContext(ctx,
		`SELECT s.source_ref, s.id FROM songs s JOIN library_songs l ON l.song_id = s.id
		 WHERE l.owner = ? AND l.deleted_at IS NULL AND s.source = ? AND s.source_ref IN (`+placeholders+`)`,
		args...)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()

	for rows.Next() {
		var ref string
		var id int64
		if err := rows.Scan(&ref, &id); err != nil {
			return nil, store.Translate(err)
		}
		found[ref] = id
	}
	if err := rows.Err(); err != nil {
		return nil, store.Translate(err)
	}
	return found, nil
}

// AddSavedSong adds a song someone else already saved from source to the caller's library, so its lyrics aren't
// fetched again, and returns its ID. ok is false when no one has saved it.
func (s *SQLite) AddSavedSong(ctx context.Context, source, ref string) (int64, bool, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return 0, false, err
	}
	var id int64
	err = s.db.Querier().QueryRowContext(ctx,
		`INSERT INTO library_songs (owner, song_id, added_at)
		 SELECT ?, id, ? FROM songs WHERE source = ? AND source_ref = ?
		 ON CONFLICT (owner, song_id) DO UPDATE
		   SET added_at = CASE WHEN deleted_at IS NULL THEN added_at ELSE excluded.added_at END, deleted_at = NULL
		 RETURNING song_id`,
		owner, time.Now().UnixMilli(), source, ref,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, store.Translate(err)
	}
	return id, true, nil
}

// SetFavourite marks the song as one of the caller's favourites, keeping when it was first marked, or unmarks it.
func (s *SQLite) SetFavourite(ctx context.Context, id int64, favourite bool) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	var at any
	if favourite {
		at = time.Now().UnixMilli()
	}
	res, err := s.db.Querier().ExecContext(ctx,
		`UPDATE library_songs SET favourited_at = CASE WHEN ?1 IS NULL THEN NULL ELSE coalesce(favourited_at, ?1) END
		 WHERE owner = ?2 AND song_id = ?3 AND deleted_at IS NULL`, at, owner, id)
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

// SetPlayed saves when the caller played the song, and the line they were on. A song with no lines takes line 0.
func (s *SQLite) SetPlayed(ctx context.Context, id int64, line int, at time.Time) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	res, err := s.db.Querier().ExecContext(ctx,
		`UPDATE library_songs SET played_at = ?1, played_line = ?2
		 WHERE owner = ?3 AND song_id = ?4 AND deleted_at IS NULL
		   AND (EXISTS (SELECT 1 FROM lyric_lines x WHERE x.song_id = ?4 AND x.position = ?2)
		     OR (?2 = 0 AND NOT EXISTS (SELECT 1 FROM lyric_lines x WHERE x.song_id = ?4)))`,
		at.UnixMilli(), line, owner, id)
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

// LastPlayed returns the song the caller played last, with the line they were on and how many it has, or nil.
func (s *SQLite) LastPlayed(ctx context.Context) (*Continue, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return nil, err
	}
	var c Continue
	err = s.db.Querier().QueryRowContext(ctx,
		`SELECT s.id, s.title, s.artist, coalesce(l.played_line, 0), l.played_at,
		   (SELECT count(*) FROM lyric_lines x WHERE x.song_id = s.id)
		 FROM library_songs l JOIN songs s ON s.id = l.song_id
		 WHERE l.owner = ? AND l.deleted_at IS NULL AND l.played_at IS NOT NULL
		 ORDER BY coalesce(l.played_at, 0) DESC, l.song_id DESC
		 LIMIT 1`, owner,
	).Scan(&c.ID, &c.Title, &c.Artist, &c.Line, &c.PlayedAt, &c.Lines)
	if err != nil {
		err = store.Translate(err)
		if errors.Is(err, fault.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

// DeleteSongs hides songs of the caller's library, deleted at at, all of them or, with fault.ErrNotFound, none, and
// lets go for good of the caller's songs deleted before purge. Letting one go takes everything of theirs that hangs
// off it, and the song itself, its lines, and the analysis when no other library holds it (the triggers do that).
func (s *SQLite) DeleteSongs(ctx context.Context, ids []int64, at, purge time.Time) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	return s.db.WithTx(ctx, func(q store.Querier) error {
		marks, args := placeholders(ids)
		res, err := q.ExecContext(ctx,
			`UPDATE library_songs SET deleted_at = ?
			 WHERE owner = ? AND deleted_at IS NULL AND song_id IN (`+marks+`)`,
			append([]any{at.UnixMilli(), owner}, args...)...)
		if err := affectedAll(res, err, len(ids)); err != nil {
			return err
		}
		_, err = q.ExecContext(ctx, `DELETE FROM library_songs WHERE owner = ? AND deleted_at < ?`, owner,
			purge.UnixMilli())
		return store.Translate(err)
	})
}

// RestoreSongs brings back songs the caller deleted that are still kept, all of them or, with fault.ErrNotFound, none.
func (s *SQLite) RestoreSongs(ctx context.Context, ids []int64) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	return s.db.WithTx(ctx, func(q store.Querier) error {
		marks, args := placeholders(ids)
		res, err := q.ExecContext(ctx,
			`UPDATE library_songs SET deleted_at = NULL
			 WHERE owner = ? AND deleted_at IS NOT NULL AND song_id IN (`+marks+`)`,
			append([]any{owner}, args...)...)
		return affectedAll(res, err, len(ids))
	})
}

// affectedAll returns fault.ErrNotFound unless an update changed want rows.
func affectedAll(res sql.Result, err error, want int) error {
	if err != nil {
		return store.Translate(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return store.Translate(err)
	}
	if n != int64(want) {
		return fault.ErrNotFound
	}
	return nil
}

func nullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

func nullPositive(n int64) sql.NullInt64 {
	return sql.NullInt64{Int64: n, Valid: n > 0}
}

// playlistStep is how far apart a playlist's positions are when it's numbered afresh or a song goes on its end, which
// leaves room to put songs between two without numbering it again.
const playlistStep = 1024

// playlistColumns are what a Playlist is read from, for the playlists p; the one argument is the song HasSong asks
// about, or 0.
const playlistColumns = `p.id, p.name,
	(SELECT count(*) FROM playlist_songs e JOIN library_songs b ON b.owner = e.owner AND b.song_id = e.song_id
	  WHERE e.playlist_id = p.id AND b.deleted_at IS NULL),
	p.created_at, p.updated_at,
	EXISTS (SELECT 1 FROM playlist_songs e WHERE e.playlist_id = p.id AND e.song_id = ?)`

func scanPlaylist(row interface{ Scan(dest ...any) error }) (Playlist, error) {
	var pl Playlist
	err := row.Scan(&pl.ID, &pl.Name, &pl.Songs, &pl.CreatedAt, &pl.UpdatedAt, &pl.HasSong)
	return pl, store.Translate(err)
}

// playlistSort is a sort of the playlists list, as songSort is of the songs list.
type playlistSort struct {
	order, after string
	position     func(pl Playlist) page.Position
	args         func(p page.Position) []any
}

var playlistSorts = map[string]playlistSort{
	PlaylistSortName: {
		order:    `p.name COLLATE NOCASE, p.id`,
		after:    `(p.name COLLATE NOCASE, p.id) > (?, ?)`,
		position: func(pl Playlist) page.Position { return page.Position{Text: pl.Name, ID: pl.ID} },
		args:     func(p page.Position) []any { return []any{p.Text, p.ID} },
	},
	PlaylistSortUpdated: {
		order:    `p.updated_at DESC, p.id DESC`,
		after:    `(p.updated_at, p.id) < (?, ?)`,
		position: func(pl Playlist) page.Position { return page.Position{Number: pl.UpdatedAt, ID: pl.ID} },
		args:     func(p page.Position) []any { return []any{p.Number, p.ID} },
	},
	PlaylistSortCreated: {
		order:    `p.created_at DESC, p.id DESC`,
		after:    `(p.created_at, p.id) < (?, ?)`,
		position: func(pl Playlist) page.Position { return page.Position{Number: pl.CreatedAt, ID: pl.ID} },
		args:     func(p page.Position) []any { return []any{p.Number, p.ID} },
	},
}

// PlaylistPage returns one page of the caller's playlists for q, with how many they have and how many match.
func (s *SQLite) PlaylistPage(ctx context.Context, q PlaylistQuery) (page.Page[Playlist], error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return page.Page[Playlist]{}, err
	}
	sorting, ok := playlistSorts[q.Sort]
	if !ok {
		return page.Page[Playlist]{}, fault.Invalid("sort", "is not a playlists sort")
	}
	match, matchArgs := `1`, []any(nil)
	if terms := page.Terms(q.Text); len(terms) > 0 {
		ors := make([]string, 0, len(terms))
		for _, term := range terms {
			ors = append(ors, `p.name LIKE ? ESCAPE '\'`)
			matchArgs = append(matchArgs, page.Pattern(term))
		}
		match = `(` + strings.Join(ors, ` OR `) + `)`
	}

	result := page.Page[Playlist]{Items: []Playlist{}}
	err = s.db.Querier().QueryRowContext(ctx,
		`SELECT COUNT(*), COALESCE(SUM(`+match+`), 0) FROM playlists p WHERE p.owner = ? AND p.deleted_at IS NULL`,
		append(append([]any{}, matchArgs...), owner)...,
	).Scan(&result.Total, &result.Matched)
	if err != nil {
		return page.Page[Playlist]{}, store.Translate(err)
	}

	where := `p.owner = ? AND p.deleted_at IS NULL AND ` + match
	args := append([]any{q.SongID, owner}, matchArgs...)
	if q.After != nil {
		where += ` AND ` + sorting.after
		args = append(args, sorting.args(*q.After)...)
	}
	rows, err := s.db.Querier().QueryContext(ctx,
		`SELECT `+playlistColumns+` FROM playlists p WHERE `+where+` ORDER BY `+sorting.order+` LIMIT ?`,
		append(args, q.Limit+1)...)
	if err != nil {
		return page.Page[Playlist]{}, store.Translate(err)
	}
	defer rows.Close()
	for rows.Next() {
		pl, err := scanPlaylist(rows)
		if err != nil {
			return page.Page[Playlist]{}, err
		}
		if len(result.Items) == q.Limit {
			result.Next = q.Next(sorting.position(result.Items[len(result.Items)-1]))
			break
		}
		result.Items = append(result.Items, pl)
	}
	if err := rows.Err(); err != nil {
		return page.Page[Playlist]{}, store.Translate(err)
	}
	return result, nil
}

// PlaylistByID returns one of the caller's playlists, or fault.ErrNotFound.
func (s *SQLite) PlaylistByID(ctx context.Context, id int64) (Playlist, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return Playlist{}, err
	}
	return playlistByID(ctx, s.db.Querier(), owner, id)
}

func playlistByID(ctx context.Context, q store.Querier, owner, id int64) (Playlist, error) {
	return scanPlaylist(q.QueryRowContext(ctx,
		`SELECT `+playlistColumns+` FROM playlists p WHERE p.id = ? AND p.owner = ? AND p.deleted_at IS NULL`,
		0, id, owner))
}

// playlistExists returns fault.ErrNotFound unless the playlist is the owner's, and not deleted.
func playlistExists(ctx context.Context, q store.Querier, owner, id int64) error {
	var one int
	err := q.QueryRowContext(ctx,
		`SELECT 1 FROM playlists WHERE id = ? AND owner = ? AND deleted_at IS NULL`, id, owner).Scan(&one)
	return store.Translate(err)
}

// CreatePlaylist makes a playlist of the caller's, holding songIDs in order, all of which must be in their library.
func (s *SQLite) CreatePlaylist(ctx context.Context, name string, songIDs []int64, at time.Time) (Playlist, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return Playlist{}, err
	}
	now := at.UnixMilli()
	var pl Playlist
	err = s.db.WithTx(ctx, func(q store.Querier) error {
		if err := inLibrary(ctx, q, owner, songIDs); err != nil {
			return err
		}
		var id int64
		err := q.QueryRowContext(ctx,
			`INSERT INTO playlists (owner, name, created_at, updated_at) VALUES (?, ?, ?, ?) RETURNING id`,
			owner, name, now, now).Scan(&id)
		if err != nil {
			return store.Translate(err)
		}
		for i, songID := range songIDs {
			if err := insertPlaylistSong(ctx, q, id, owner, songID, playlistStep*int64(i+1), now); err != nil {
				return err
			}
		}
		pl, err = playlistByID(ctx, q, owner, id)
		return err
	})
	return pl, err
}

// RenamePlaylist renames one of the caller's playlists.
func (s *SQLite) RenamePlaylist(ctx context.Context, id int64, name string, at time.Time) (Playlist, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return Playlist{}, err
	}
	var pl Playlist
	err = s.db.WithTx(ctx, func(q store.Querier) error {
		res, err := q.ExecContext(ctx,
			`UPDATE playlists SET name = ?, updated_at = max(updated_at, ?)
			 WHERE id = ? AND owner = ? AND deleted_at IS NULL`, name, at.UnixMilli(), id, owner)
		if err := affected(res, err); err != nil {
			return err
		}
		pl, err = playlistByID(ctx, q, owner, id)
		return err
	})
	return pl, err
}

// DeletePlaylist hides one of the caller's playlists, deleted at at, and lets go of theirs deleted before purge.
func (s *SQLite) DeletePlaylist(ctx context.Context, id int64, at, purge time.Time) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	return s.db.WithTx(ctx, func(q store.Querier) error {
		res, err := q.ExecContext(ctx,
			`UPDATE playlists SET deleted_at = ? WHERE id = ? AND owner = ? AND deleted_at IS NULL`,
			at.UnixMilli(), id, owner)
		if err := affected(res, err); err != nil {
			return err
		}
		_, err = q.ExecContext(ctx, `DELETE FROM playlists WHERE owner = ? AND deleted_at < ?`, owner,
			purge.UnixMilli())
		return store.Translate(err)
	})
}

// RestorePlaylist brings back one of the caller's playlists that was deleted and is still kept.
func (s *SQLite) RestorePlaylist(ctx context.Context, id int64) (Playlist, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return Playlist{}, err
	}
	var pl Playlist
	err = s.db.WithTx(ctx, func(q store.Querier) error {
		res, err := q.ExecContext(ctx,
			`UPDATE playlists SET deleted_at = NULL WHERE id = ? AND owner = ? AND deleted_at IS NOT NULL`, id, owner)
		if err := affected(res, err); err != nil {
			return err
		}
		pl, err = playlistByID(ctx, q, owner, id)
		return err
	})
	return pl, err
}

// AddToPlaylist puts those of c's songs not yet in the playlist at c's place, in order.
func (s *SQLite) AddToPlaylist(ctx context.Context, c PlaylistChange, at time.Time) ([]int64, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return nil, err
	}
	added := []int64{}
	err = s.db.WithTx(ctx, func(q store.Querier) error {
		if err := playlistExists(ctx, q, owner, c.PlaylistID); err != nil {
			return err
		}
		if err := inLibrary(ctx, q, owner, c.SongIDs); err != nil {
			return err
		}
		there, err := inPlaylist(ctx, q, c.PlaylistID, c.SongIDs)
		if err != nil {
			return err
		}
		fresh := []int64{}
		for _, id := range c.SongIDs {
			if !there[id] {
				fresh = append(fresh, id)
			}
		}
		if len(fresh) == 0 {
			return nil
		}
		now := at.UnixMilli()
		slots, err := playlistSlots(ctx, q, c.PlaylistID, c.Before, len(fresh))
		if err != nil {
			return err
		}
		for i, id := range fresh {
			if err := insertPlaylistSong(ctx, q, c.PlaylistID, owner, id, slots[i], now); err != nil {
				return err
			}
		}
		added = fresh
		return touchPlaylist(ctx, q, c.PlaylistID, now)
	})
	return added, err
}

// MoveInPlaylist moves c's songs, all in the playlist, to c's place, in order, keeping when each was added.
func (s *SQLite) MoveInPlaylist(ctx context.Context, c PlaylistChange, at time.Time) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	return s.db.WithTx(ctx, func(q store.Querier) error {
		if err := playlistExists(ctx, q, owner, c.PlaylistID); err != nil {
			return err
		}
		addedAt, err := playlistAddedAt(ctx, q, c.PlaylistID, c.SongIDs)
		if err != nil {
			return err
		}
		if len(addedAt) != len(c.SongIDs) {
			return fault.ErrNotFound
		}
		marks, args := placeholders(c.SongIDs)
		if _, err := q.ExecContext(ctx,
			`DELETE FROM playlist_songs WHERE playlist_id = ? AND song_id IN (`+marks+`)`,
			append([]any{c.PlaylistID}, args...)...); err != nil {
			return store.Translate(err)
		}
		slots, err := playlistSlots(ctx, q, c.PlaylistID, c.Before, len(c.SongIDs))
		if err != nil {
			return err
		}
		for i, id := range c.SongIDs {
			if err := insertPlaylistSong(ctx, q, c.PlaylistID, owner, id, slots[i], addedAt[id]); err != nil {
				return err
			}
		}
		return touchPlaylist(ctx, q, c.PlaylistID, at.UnixMilli())
	})
}

// RemoveFromPlaylist takes songs out of one of the caller's playlists, and says how many were in it.
func (s *SQLite) RemoveFromPlaylist(ctx context.Context, id int64, songIDs []int64, at time.Time) (int, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return 0, err
	}
	removed := 0
	err = s.db.WithTx(ctx, func(q store.Querier) error {
		if err := playlistExists(ctx, q, owner, id); err != nil {
			return err
		}
		marks, args := placeholders(songIDs)
		res, err := q.ExecContext(ctx, `DELETE FROM playlist_songs WHERE playlist_id = ? AND song_id IN (`+marks+`)`,
			append([]any{id}, args...)...)
		if err != nil {
			return store.Translate(err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return store.Translate(err)
		}
		removed = int(n)
		if n == 0 {
			return nil
		}
		return touchPlaylist(ctx, q, id, at.UnixMilli())
	})
	return removed, err
}

// inLibrary returns fault.ErrNotFound unless every one of ids, which are distinct, is a song in the owner's library.
func inLibrary(ctx context.Context, q store.Querier, owner int64, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	marks, args := placeholders(ids)
	var n int
	err := q.QueryRowContext(ctx,
		`SELECT count(*) FROM library_songs WHERE owner = ? AND deleted_at IS NULL AND song_id IN (`+marks+`)`,
		append([]any{owner}, args...)...).Scan(&n)
	if err != nil {
		return store.Translate(err)
	}
	if n != len(ids) {
		return fault.ErrNotFound
	}
	return nil
}

// inPlaylist says which of ids the playlist already holds.
func inPlaylist(ctx context.Context, q store.Querier, playlistID int64, ids []int64) (map[int64]bool, error) {
	added, err := playlistAddedAt(ctx, q, playlistID, ids)
	if err != nil {
		return nil, err
	}
	there := make(map[int64]bool, len(added))
	for id := range added {
		there[id] = true
	}
	return there, nil
}

// playlistAddedAt returns when each of ids that the playlist holds was added to it.
func playlistAddedAt(ctx context.Context, q store.Querier, playlistID int64, ids []int64) (map[int64]int64, error) {
	marks, args := placeholders(ids)
	rows, err := q.QueryContext(ctx,
		`SELECT song_id, added_at FROM playlist_songs WHERE playlist_id = ? AND song_id IN (`+marks+`)`,
		append([]any{playlistID}, args...)...)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()
	added := make(map[int64]int64, len(ids))
	for rows.Next() {
		var id, at int64
		if err := rows.Scan(&id, &at); err != nil {
			return nil, store.Translate(err)
		}
		added[id] = at
	}
	if err := rows.Err(); err != nil {
		return nil, store.Translate(err)
	}
	return added, nil
}

func insertPlaylistSong(ctx context.Context, q store.Querier, playlistID, owner, songID, position, at int64) error {
	_, err := q.ExecContext(ctx,
		`INSERT INTO playlist_songs (playlist_id, owner, song_id, position, added_at) VALUES (?, ?, ?, ?, ?)`,
		playlistID, owner, songID, position, at)
	return store.Translate(err)
}

func touchPlaylist(ctx context.Context, q store.Querier, id, at int64) error {
	_, err := q.ExecContext(ctx, `UPDATE playlists SET updated_at = max(updated_at, ?) WHERE id = ?`, at, id)
	return store.Translate(err)
}

// playlistSlots returns n free positions, in order, just before the song before in the playlist, or after its last
// song when before is 0. When two songs are too close to fit n between them, it numbers the playlist afresh first.
func playlistSlots(ctx context.Context, q store.Querier, playlistID, before int64, n int) ([]int64, error) {
	slots := make([]int64, n)
	for renumbered := false; ; renumbered = true {
		var lo, hi int64
		if before != 0 {
			err := q.QueryRowContext(ctx,
				`SELECT position FROM playlist_songs WHERE playlist_id = ? AND song_id = ?`, playlistID, before,
			).Scan(&hi)
			if err != nil {
				return nil, store.Translate(err)
			}
		}
		err := q.QueryRowContext(ctx,
			`SELECT coalesce(max(position), 0) FROM playlist_songs WHERE playlist_id = ?1 AND (?2 = 0 OR position < ?2)`,
			playlistID, hi).Scan(&lo)
		if err != nil {
			return nil, store.Translate(err)
		}
		step := int64(playlistStep)
		if hi != 0 {
			step = (hi - lo) / int64(n+1)
		}
		if step >= 1 {
			for i := range slots {
				slots[i] = lo + step*int64(i+1)
			}
			return slots, nil
		}
		if renumbered {
			return nil, errors.New("songs: no room in the playlist after numbering it afresh")
		}
		if err := renumberPlaylist(ctx, q, playlistID); err != nil {
			return nil, err
		}
	}
}

// renumberPlaylist spaces the playlist's positions playlistStep apart, in the order they're in. Every position first
// moves past the highest new one, so no two songs share one on the way.
func renumberPlaylist(ctx context.Context, q store.Querier, playlistID int64) error {
	var highest, count int64
	err := q.QueryRowContext(ctx,
		`SELECT coalesce(max(position), 0), count(*) FROM playlist_songs WHERE playlist_id = ?`, playlistID,
	).Scan(&highest, &count)
	if err != nil {
		return store.Translate(err)
	}
	if _, err := q.ExecContext(ctx, `UPDATE playlist_songs SET position = position + ? WHERE playlist_id = ?`,
		highest+count*playlistStep, playlistID); err != nil {
		return store.Translate(err)
	}
	_, err = q.ExecContext(ctx,
		`UPDATE playlist_songs SET position = r.n * ?1
		 FROM (SELECT song_id, row_number() OVER (ORDER BY position) AS n FROM playlist_songs WHERE playlist_id = ?2) r
		 WHERE playlist_songs.playlist_id = ?2 AND playlist_songs.song_id = r.song_id`, playlistStep, playlistID)
	return store.Translate(err)
}

// placeholders returns "?, ?, ?" for ids, and ids as arguments.
func placeholders(ids []int64) (string, []any) {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return strings.TrimSuffix(strings.Repeat("?, ", len(ids)), ", "), args
}

// affected returns fault.ErrNotFound when an update or delete changed no row.
func affected(res sql.Result, err error) error {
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
