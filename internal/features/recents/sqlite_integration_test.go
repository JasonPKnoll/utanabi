//go:build integration

package recents

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/identity"
	"github.com/JasonPKnoll/utanabi/internal/store"
	"github.com/JasonPKnoll/utanabi/internal/store/storetest"
)

// twoUsers is a repository in server mode with two users: hana has songs 10 and 11, kaze has song 10.
func twoUsers(t *testing.T) (*SQLite, *store.DB, context.Context, context.Context) {
	t.Helper()
	db := storetest.New(t)
	if err := db.Migrate(t.Context(), store.Migrations()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	_, err := db.Querier().ExecContext(t.Context(), `
		INSERT INTO users (id, handle, name, created_at) VALUES (1, randomblob(32), 'hana', 1), (2, randomblob(32), 'kaze', 1);
		INSERT INTO songs (id, title, artist, source, source_ref, created_at, updated_at)
			VALUES (10, 'Matsuri', 'Fujii Kaze', 'lrclib', '1', 1, 1),
			       (11, '夜に駆ける', 'YOASOBI', 'lrclib', '2', 1, 1);
		INSERT INTO library_songs (owner, song_id, added_at) VALUES (1, 10, 1), (1, 11, 1), (2, 10, 1);`)
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	hana := identity.Into(t.Context(), identity.User{ID: 1, Name: "hana"})
	kaze := identity.Into(t.Context(), identity.User{ID: 2, Name: "kaze"})
	return NewSQLite(db, identity.Accounts()), db, hana, kaze
}

func queries(list []Search) []string {
	out := make([]string, len(list))
	for i, s := range list {
		out[i] = s.Query
	}
	return out
}

func TestSQLiteKeepsEachOwnersSearchesNewestFirst(t *testing.T) {
	t.Parallel()

	repo, _, hana, kaze := twoUsers(t)
	at := time.UnixMilli(1000)
	for _, q := range []string{"matsuri", "yoru", "matsuri"} {
		if err := repo.SaveSearch(hana, q, at, Keep); err != nil {
			t.Fatalf("SaveSearch(%q): %v", q, err)
		}
	}
	if err := repo.SaveSearch(kaze, "hana", at, Keep); err != nil {
		t.Fatalf("SaveSearch: %v", err)
	}

	got, err := repo.Searches(hana, Keep)
	if err != nil {
		t.Fatalf("Searches: %v", err)
	}
	// All three at the same moment, yet the one searched last comes first, and a search again moves it up.
	if fmt.Sprint(queries(got)) != "[matsuri yoru]" {
		t.Errorf("hana's searches = %q, want [matsuri yoru]", queries(got))
	}
	if got[0].UsedAt <= got[1].UsedAt {
		t.Errorf("times %d and %d, want the newest later", got[0].UsedAt, got[1].UsedAt)
	}
	if got, err := repo.Searches(kaze, Keep); err != nil || fmt.Sprint(queries(got)) != "[hana]" {
		t.Errorf("kaze's searches = %q, %v", queries(got), err)
	}
	if got, err := repo.Searches(hana, 1); err != nil || fmt.Sprint(queries(got)) != "[matsuri]" {
		t.Errorf("one search = %q, %v", queries(got), err)
	}
}

func TestSQLiteLetsTheOldestSearchesGo(t *testing.T) {
	t.Parallel()

	repo, db, hana, _ := twoUsers(t)
	for i := range 5 {
		if err := repo.SaveSearch(hana, fmt.Sprintf("q%d", i), time.UnixMilli(int64(1000+i)), 3); err != nil {
			t.Fatalf("SaveSearch: %v", err)
		}
	}
	var n int
	if err := db.Querier().QueryRowContext(t.Context(), `SELECT count(*) FROM recent_searches`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Errorf("rows kept = %d, want 3", n)
	}
	if got, err := repo.Searches(hana, Keep); err != nil || fmt.Sprint(queries(got)) != "[q4 q3 q2]" {
		t.Errorf("searches = %q, %v; want [q4 q3 q2]", queries(got), err)
	}
}

func TestSQLiteClearsOnlyTheCallersSearches(t *testing.T) {
	t.Parallel()

	repo, _, hana, kaze := twoUsers(t)
	for _, ctx := range []context.Context{hana, kaze} {
		if err := repo.SaveSearch(ctx, "yoru", time.UnixMilli(1000), Keep); err != nil {
			t.Fatalf("SaveSearch: %v", err)
		}
	}
	if err := repo.ClearSearches(hana); err != nil {
		t.Fatalf("ClearSearches: %v", err)
	}
	if got, err := repo.Searches(hana, Keep); err != nil || len(got) != 0 {
		t.Errorf("hana's after clearing = %q, %v", queries(got), err)
	}
	if got, err := repo.Searches(kaze, Keep); err != nil || len(got) != 1 {
		t.Errorf("kaze's after hana cleared = %q, %v", queries(got), err)
	}
}

func TestSQLiteKeepsEachOwnersSongsNewestFirst(t *testing.T) {
	t.Parallel()

	repo, _, hana, kaze := twoUsers(t)
	at := time.UnixMilli(1000)
	for _, id := range []int64{10, 11, 10} {
		if err := repo.SaveSong(hana, id, at, Keep); err != nil {
			t.Fatalf("SaveSong(%d): %v", id, err)
		}
	}
	got, err := repo.Songs(hana, Keep)
	if err != nil {
		t.Fatalf("Songs: %v", err)
	}
	if len(got) != 2 || got[0].ID != 10 || got[0].Title != "Matsuri" || got[0].Artist != "Fujii Kaze" ||
		got[1].ID != 11 || got[1].Title != "夜に駆ける" || got[0].OpenedAt <= got[1].OpenedAt {
		t.Errorf("hana's songs = %+v", got)
	}
	if got, err := repo.Songs(kaze, Keep); err != nil || len(got) != 0 {
		t.Errorf("kaze's songs = %+v, %v; want none", got, err)
	}
	if got, err := repo.Songs(hana, 1); err != nil || len(got) != 1 || got[0].ID != 10 {
		t.Errorf("one song = %+v, %v", got, err)
	}
}

func TestSQLiteSavesOnlySongsInTheCallersLibrary(t *testing.T) {
	t.Parallel()

	repo, _, _, kaze := twoUsers(t)
	if err := repo.SaveSong(kaze, 11, time.UnixMilli(1000), Keep); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("kaze opening hana's song: %v, want not found", err)
	}
	if err := repo.SaveSong(kaze, 99, time.UnixMilli(1000), Keep); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("a song that doesn't exist: %v, want not found", err)
	}
}

func TestSQLiteLetsTheOldestSongsGo(t *testing.T) {
	t.Parallel()

	repo, _, hana, _ := twoUsers(t)
	if err := repo.SaveSong(hana, 10, time.UnixMilli(1000), 1); err != nil {
		t.Fatalf("SaveSong: %v", err)
	}
	if err := repo.SaveSong(hana, 11, time.UnixMilli(2000), 1); err != nil {
		t.Fatalf("SaveSong: %v", err)
	}
	if got, err := repo.Songs(hana, Keep); err != nil || len(got) != 1 || got[0].ID != 11 {
		t.Errorf("songs = %+v, %v; want only 11", got, err)
	}
}

func TestSQLiteForgetsASongLetGoFromTheLibrary(t *testing.T) {
	t.Parallel()

	repo, db, hana, _ := twoUsers(t)
	if err := repo.SaveSong(hana, 11, time.UnixMilli(1000), Keep); err != nil {
		t.Fatalf("SaveSong: %v", err)
	}
	if _, err := db.Querier().ExecContext(t.Context(),
		`DELETE FROM library_songs WHERE owner = 1 AND song_id = 11`); err != nil {
		t.Fatal(err)
	}
	if got, err := repo.Songs(hana, Keep); err != nil || len(got) != 0 {
		t.Errorf("songs = %+v, %v; want none", got, err)
	}
}

func TestSQLiteNeedsASignedInUser(t *testing.T) {
	t.Parallel()

	repo, _, _, _ := twoUsers(t)
	if _, err := repo.Searches(t.Context(), Keep); !errors.Is(err, fault.ErrUnauthorized) {
		t.Errorf("Searches without a user: %v, want unauthorized", err)
	}
	if err := repo.SaveSong(t.Context(), 10, time.UnixMilli(1), Keep); !errors.Is(err, fault.ErrUnauthorized) {
		t.Errorf("SaveSong without a user: %v, want unauthorized", err)
	}
}

func TestSQLiteHidesASongDeletedFromTheLibrary(t *testing.T) {
	t.Parallel()

	repo, db, hana, _ := twoUsers(t)
	for i, id := range []int64{10, 11} {
		if err := repo.SaveSong(hana, id, time.UnixMilli(int64(1000+i)), Keep); err != nil {
			t.Fatalf("SaveSong: %v", err)
		}
	}
	setDeleted := func(at any) {
		t.Helper()
		if _, err := db.Querier().ExecContext(t.Context(),
			`UPDATE library_songs SET deleted_at = ? WHERE owner = 1 AND song_id = 11`, at); err != nil {
			t.Fatal(err)
		}
	}
	setDeleted(5)
	if got, err := repo.Songs(hana, Keep); err != nil || len(got) != 1 || got[0].ID != 10 {
		t.Errorf("songs with 11 deleted = %+v, %v; want only 10", got, err)
	}
	if err := repo.SaveSong(hana, 11, time.UnixMilli(3000), Keep); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("opening a deleted song: %v, want not found", err)
	}
	setDeleted(nil)
	if got, err := repo.Songs(hana, Keep); err != nil || len(got) != 2 || got[0].ID != 11 {
		t.Errorf("songs after Undo = %+v, %v; want 11 back first", got, err)
	}
}
