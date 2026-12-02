//go:build integration

package reading

import (
	"context"
	"errors"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/identity"
	"github.com/JasonPKnoll/utanabi/internal/store"
	"github.com/JasonPKnoll/utanabi/internal/store/storetest"
)

// twoUsers is a repository in server mode with two users, hana and kaze.
func twoUsers(t *testing.T) (*SQLite, *store.DB, context.Context, context.Context) {
	t.Helper()
	db := storetest.New(t)
	if err := db.Migrate(t.Context(), store.Migrations()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	_, err := db.Querier().ExecContext(t.Context(),
		`INSERT INTO users (id, handle, name, created_at) VALUES (1, randomblob(32), 'hana', 1), (2, randomblob(32), 'kaze', 1)`)
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	hana := identity.Into(t.Context(), identity.User{ID: 1, Name: "hana"})
	kaze := identity.Into(t.Context(), identity.User{ID: 2, Name: "kaze"})
	return NewSQLite(db, identity.Accounts()), db, hana, kaze
}

func TestSQLiteHasNothingUntilSaved(t *testing.T) {
	t.Parallel()

	repo, _, hana, _ := twoUsers(t)
	got, ok, err := repo.Settings(hana)
	if err != nil || ok || got != (Settings{}) {
		t.Errorf("Settings = %+v, %v, %v, want nothing saved", got, ok, err)
	}
}

func TestSQLiteKeepsEachOwnersSettings(t *testing.T) {
	t.Parallel()

	repo, _, hana, kaze := twoUsers(t)
	first := Settings{Japanese: "kana", English: "lines", Romaji: true, RomajiStyle: "spelled"}
	if err := repo.SaveSettings(hana, first); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
	then := Settings{Japanese: "kanji", English: "words", Romaji: false, RomajiStyle: "spelled"}
	if err := repo.SaveSettings(hana, then); err != nil {
		t.Fatalf("SaveSettings again: %v", err)
	}

	got, ok, err := repo.Settings(hana)
	if err != nil || !ok || got != then {
		t.Errorf("hana's settings = %+v, %v, %v, want %+v", got, ok, err, then)
	}
	if got, ok, err := repo.Settings(kaze); err != nil || ok {
		t.Errorf("kaze's settings = %+v, %v, %v, want none", got, ok, err)
	}
}

func TestSQLiteKeepsTheDevicesSettings(t *testing.T) {
	t.Parallel()

	_, db, _, _ := twoUsers(t)
	repo := NewSQLite(db, identity.OnDevice())
	s := Settings{Japanese: "furigana", English: "off", Romaji: true, RomajiStyle: "macrons"}
	if err := repo.SaveSettings(t.Context(), s); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
	if got, ok, err := repo.Settings(t.Context()); err != nil || !ok || got != s {
		t.Errorf("the device's settings = %+v, %v, %v, want %+v", got, ok, err, s)
	}
}

func TestSQLiteRefusesSomeoneSignedOut(t *testing.T) {
	t.Parallel()

	repo, _, _, _ := twoUsers(t)
	if _, _, err := repo.Settings(t.Context()); !errors.Is(err, fault.ErrUnauthorized) {
		t.Errorf("Settings signed out = %v, want unauthorized", err)
	}
	if err := repo.SaveSettings(t.Context(), Defaults()); !errors.Is(err, fault.ErrUnauthorized) {
		t.Errorf("SaveSettings signed out = %v, want unauthorized", err)
	}
}
