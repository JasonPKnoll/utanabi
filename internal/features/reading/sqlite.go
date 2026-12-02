package reading

import (
	"context"
	"errors"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/identity"
	"github.com/JasonPKnoll/utanabi/internal/store"
)

// SQLite is the Repository backed by the app's database, one row of settings per owner: owners says whose a call
// reads and changes.
type SQLite struct {
	db     *store.DB
	owners identity.Owners
}

// NewSQLite returns a Repository that keeps reading settings in db, for the owners owners picks.
func NewSQLite(db *store.DB, owners identity.Owners) *SQLite {
	return &SQLite{db: db, owners: owners}
}

// Settings returns the caller's saved settings, and false when they have none.
func (s *SQLite) Settings(ctx context.Context) (Settings, bool, error) {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return Settings{}, false, err
	}
	var r Settings
	err = store.Translate(s.db.Querier().QueryRowContext(ctx,
		`SELECT japanese, english, romaji, romaji_style FROM reading_settings WHERE owner = ?`, owner).
		Scan(&r.Japanese, &r.English, &r.Romaji, &r.RomajiStyle))
	switch {
	case errors.Is(err, fault.ErrNotFound):
		return Settings{}, false, nil
	case err != nil:
		return Settings{}, false, err
	}
	return r, true, nil
}

// SaveSettings keeps the caller's settings, in place of any saved before.
func (s *SQLite) SaveSettings(ctx context.Context, r Settings) error {
	owner, err := s.owners.Of(ctx)
	if err != nil {
		return err
	}
	_, err = s.db.Querier().ExecContext(ctx,
		`INSERT INTO reading_settings (owner, japanese, english, romaji, romaji_style) VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT (owner) DO UPDATE SET japanese = excluded.japanese, english = excluded.english,
		   romaji = excluded.romaji, romaji_style = excluded.romaji_style`,
		owner, r.Japanese, r.English, r.Romaji, r.RomajiStyle)
	return store.Translate(err)
}
