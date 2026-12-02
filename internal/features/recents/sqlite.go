package recents

import (
	"context"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/identity"
	"github.com/JasonPKnoll/utanabi/internal/store"
)

// SQLite is the Repository backed by the app's database, keeping each owner's recent searches and songs apart:
// owners says whose a call reads and changes.
type SQLite struct {
	db     *store.DB
	owners identity.Owners
}

// NewSQLite returns a Repository that keeps recents in db, for the owners owners picks.
func NewSQLite(db *store.DB, owners identity.Owners) *SQLite {
	return &SQLite{db: db, owners: owners}
}

// Searches returns the caller's newest keep searches, newest first.
func (s *SQLite) Searches(ctx context.Context, keep int) ([]Search, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Querier().QueryContext(ctx,
		`SELECT query, used_at FROM recent_searches WHERE owner = ? ORDER BY used_at DESC, query LIMIT ?`, owner, keep)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()

	list := []Search{}
	for rows.Next() {
		var r Search
		if err := rows.Scan(&r.Query, &r.UsedAt); err != nil {
			return nil, store.Translate(err)
		}
		list = append(list, r)
	}
	if err := rows.Err(); err != nil {
		return nil, store.Translate(err)
	}
	return list, nil
}

// SaveSearch adds query at the top of the caller's recent searches, and lets all but the newest keep go. Its time is
// at, or just after the newest one kept when that's later, so the newest search is always first, however close
// together two come.
func (s *SQLite) SaveSearch(ctx context.Context, query string, at time.Time, keep int) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	return s.db.WithTx(ctx, func(q store.Querier) error {
		_, err := q.ExecContext(ctx,
			`INSERT INTO recent_searches (owner, query, used_at)
			 VALUES (?, ?, MAX(?, COALESCE((SELECT MAX(used_at) + 1 FROM recent_searches WHERE owner = ?), 1)))
			 ON CONFLICT (owner, query) DO UPDATE SET used_at = excluded.used_at`,
			owner, query, at.UnixMilli(), owner)
		if err != nil {
			return store.Translate(err)
		}
		_, err = q.ExecContext(ctx,
			`DELETE FROM recent_searches WHERE owner = ? AND query NOT IN
			   (SELECT query FROM recent_searches WHERE owner = ? ORDER BY used_at DESC, query LIMIT ?)`,
			owner, owner, keep)
		return store.Translate(err)
	})
}

// ClearSearches removes every one of the caller's recent searches.
func (s *SQLite) ClearSearches(ctx context.Context) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	_, err = s.db.Querier().ExecContext(ctx, `DELETE FROM recent_searches WHERE owner = ?`, owner)
	return store.Translate(err)
}

// Songs returns the caller's newest keep songs opened, newest first, with their titles and artists.
func (s *SQLite) Songs(ctx context.Context, keep int) ([]Song, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Querier().QueryContext(ctx,
		`SELECT s.id, s.title, s.artist, r.opened_at
		 FROM recent_songs r JOIN songs s ON s.id = r.song_id
		 JOIN library_songs l ON l.owner = r.owner AND l.song_id = r.song_id AND l.deleted_at IS NULL
		 WHERE r.owner = ?
		 ORDER BY r.opened_at DESC, s.id DESC
		 LIMIT ?`, owner, keep)
	if err != nil {
		return nil, store.Translate(err)
	}
	defer rows.Close()

	list := []Song{}
	for rows.Next() {
		var r Song
		if err := rows.Scan(&r.ID, &r.Title, &r.Artist, &r.OpenedAt); err != nil {
			return nil, store.Translate(err)
		}
		list = append(list, r)
	}
	if err := rows.Err(); err != nil {
		return nil, store.Translate(err)
	}
	return list, nil
}

// SaveSong adds a song of the caller's library at the top of their recent songs, timed as SaveSearch times a search,
// and lets all but the newest keep go. It returns fault.ErrNotFound when the song isn't in the caller's library.
func (s *SQLite) SaveSong(ctx context.Context, songID int64, at time.Time, keep int) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	return s.db.WithTx(ctx, func(q store.Querier) error {
		res, err := q.ExecContext(ctx,
			`INSERT INTO recent_songs (owner, song_id, opened_at)
			 SELECT owner, song_id, MAX(?, COALESCE((SELECT MAX(opened_at) + 1 FROM recent_songs WHERE owner = ?), 1))
			 FROM library_songs WHERE owner = ? AND song_id = ? AND deleted_at IS NULL
			 ON CONFLICT (owner, song_id) DO UPDATE SET opened_at = excluded.opened_at`,
			at.UnixMilli(), owner, owner, songID)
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
		_, err = q.ExecContext(ctx,
			`DELETE FROM recent_songs WHERE owner = ? AND song_id NOT IN
			   (SELECT song_id FROM recent_songs WHERE owner = ? ORDER BY opened_at DESC, song_id DESC LIMIT ?)`,
			owner, owner, keep)
		return store.Translate(err)
	})
}
