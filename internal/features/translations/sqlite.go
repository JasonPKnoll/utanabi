package translations

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/redact"
	"github.com/JasonPKnoll/utanabi/internal/common/secretbox"
	"github.com/JasonPKnoll/utanabi/internal/identity"
	"github.com/JasonPKnoll/utanabi/internal/store"
)

// keyName is a model server's API key's row in server_secrets, and what it's sealed for.
const keyName = "translation_api_key"

// SQLite is the Repository backed by the app's database. A song's translations are read and written only for a song
// in the caller's library. The settings and the key are the whole app's, the key sealed with box.
type SQLite struct {
	db     *store.DB
	owners identity.Owners
	box    *secretbox.Box
}

func NewSQLite(db *store.DB, owners identity.Owners, box *secretbox.Box) *SQLite {
	return &SQLite{db: db, owners: owners, box: box}
}

// inLibrary checks that the song is in the owner's library, so someone else's song is not found.
func inLibrary(ctx context.Context, q store.Querier, owner, songID int64) error {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM library_songs WHERE owner = ? AND song_id = ?`, owner, songID).
		Scan(&n)
	if err != nil {
		return store.Translate(err)
	}
	if n == 0 {
		return fault.ErrNotFound
	}
	return nil
}

func (s *SQLite) SongLines(ctx context.Context, songID int64) ([]Line, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return nil, err
	}
	q := s.db.Querier()
	if err := inLibrary(ctx, q, owner, songID); err != nil {
		return nil, err
	}
	rows, err := q.QueryContext(ctx, `SELECT id, position, text FROM lyric_lines WHERE song_id = ? ORDER BY position`,
		songID)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()
	var lines []Line
	for rows.Next() {
		var l Line
		if err := rows.Scan(&l.ID, &l.Position, &l.Text); err != nil {
			return nil, store.Translate(err)
		}
		lines = append(lines, l)
	}
	return lines, store.Translate(rows.Err())
}

func (s *SQLite) SongEnglish(ctx context.Context, songID int64) (SongEnglish, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return SongEnglish{}, err
	}
	q := s.db.Querier()
	if err := inLibrary(ctx, q, owner, songID); err != nil {
		return SongEnglish{}, err
	}
	rows, err := q.QueryContext(ctx, `
		SELECT l.position, t.style, t.text, t.model
		FROM line_translations t JOIN lyric_lines l ON l.id = t.line_id
		WHERE l.song_id = ? AND t.lang = 'en' AND t.origin = 'ai'
		ORDER BY l.position, t.created_at`, songID)
	if err != nil {
		return SongEnglish{}, store.Translate(err)
	}
	defer rows.Close()
	out := SongEnglish{SongID: songID, Lines: []LineEnglish{}}
	for rows.Next() {
		var position int
		var style, text, model string
		if err := rows.Scan(&position, &style, &text, &model); err != nil {
			return SongEnglish{}, store.Translate(err)
		}
		if n := len(out.Lines); n == 0 || out.Lines[n-1].Position != position {
			out.Lines = append(out.Lines, LineEnglish{Position: position})
		}
		line := &out.Lines[len(out.Lines)-1]
		if style == "literal" {
			line.Literal = text
		} else {
			line.Natural = text
		}
		out.Model = model
	}
	return out, store.Translate(rows.Err())
}

func (s *SQLite) SaveEnglish(ctx context.Context, model string, lines []Saved, now time.Time) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	return s.db.WithTx(ctx, func(q store.Querier) error {
		for _, l := range lines {
			// Only a line of a song in the owner's library: anyone else's is not found.
			var n int
			err := q.QueryRowContext(ctx, `
				SELECT COUNT(*) FROM lyric_lines l JOIN library_songs b ON b.song_id = l.song_id
				WHERE l.id = ? AND b.owner = ?`, l.LineID, owner).Scan(&n)
			if err != nil {
				return store.Translate(err)
			}
			if n == 0 {
				return fault.ErrNotFound
			}
			if _, err := q.ExecContext(ctx,
				`DELETE FROM line_translations WHERE line_id = ? AND lang = 'en' AND origin = 'ai'`, l.LineID); err != nil {
				return store.Translate(err)
			}
			for _, row := range []struct{ style, text string }{{"natural", l.Natural}, {"literal", l.Literal}} {
				if row.text == "" {
					continue
				}
				if _, err := q.ExecContext(ctx, `
					INSERT INTO line_translations (line_id, lang, style, origin, model, text, created_at)
					VALUES (?, 'en', ?, 'ai', ?, ?, ?)`, l.LineID, row.style, model, row.text, now.UnixMilli()); err != nil {
					return store.Translate(err)
				}
			}
		}
		return nil
	})
}

func (s *SQLite) Settings(ctx context.Context) (Settings, error) {
	q := s.db.Querier()
	var out Settings
	var u, model, mode sql.NullString
	err := q.QueryRowContext(ctx, `SELECT engine, url, model, mode FROM translation_settings WHERE id = 1`).
		Scan(&out.Engine, &u, &model, &mode)
	if errors.Is(err, sql.ErrNoRows) {
		return Settings{Engine: EngineOff}, nil
	}
	if err != nil {
		return Settings{}, store.Translate(err)
	}
	out.URL, out.Model, out.Mode = u.String, model.String, mode.String
	var sealed []byte
	err = q.QueryRowContext(ctx, `SELECT sealed FROM server_secrets WHERE name = ?`, keyName).Scan(&sealed)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return out, nil
	case err != nil:
		return Settings{}, store.Translate(err)
	}
	// A key sealed with another server key, such as one lost or replaced, can't be opened: it's as good as none.
	if plain, openErr := s.box.Open(keyName, sealed); openErr == nil {
		out.Key = redact.New(string(plain))
	}
	return out, nil
}

func (s *SQLite) SaveSettings(ctx context.Context, set Settings, keepKey bool, now time.Time) error {
	var sealed []byte
	if !keepKey && !set.Key.IsZero() {
		var err error
		if sealed, err = s.box.Seal(keyName, []byte(set.Key.Reveal())); err != nil {
			return err
		}
	}
	return s.db.WithTx(ctx, func(q store.Querier) error {
		if set.Engine == EngineOff {
			if _, err := q.ExecContext(ctx, `DELETE FROM translation_settings`); err != nil {
				return store.Translate(err)
			}
			_, err := q.ExecContext(ctx, `DELETE FROM server_secrets WHERE name = ?`, keyName)
			return store.Translate(err)
		}
		var u, model, mode any
		if set.Engine == EngineServer {
			u, model, mode = set.URL, set.Model, set.Mode
		}
		if _, err := q.ExecContext(ctx, `
			INSERT INTO translation_settings (id, engine, url, model, mode, updated_at) VALUES (1, ?, ?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET engine = excluded.engine, url = excluded.url, model = excluded.model,
				mode = excluded.mode, updated_at = excluded.updated_at`,
			set.Engine, u, model, mode, now.UnixMilli()); err != nil {
			return store.Translate(err)
		}
		switch {
		case keepKey && set.Engine == EngineServer:
			return nil
		case sealed != nil && set.Engine == EngineServer:
			_, err := q.ExecContext(ctx, `
				INSERT INTO server_secrets (name, sealed, updated_at) VALUES (?, ?, ?)
				ON CONFLICT (name) DO UPDATE SET sealed = excluded.sealed, updated_at = excluded.updated_at`,
				keyName, sealed, now.UnixMilli())
			return store.Translate(err)
		}
		_, err := q.ExecContext(ctx, `DELETE FROM server_secrets WHERE name = ?`, keyName)
		return store.Translate(err)
	})
}
