//go:build integration

package songs

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

// forget deletes a song and lets it go for good at once, as an hour after a delete does.
func forget(ctx context.Context, repo *SQLite, id int64) error {
	now := time.Now()
	return repo.DeleteSongs(ctx, []int64{id}, now, now.Add(time.Second))
}

func deleteNow(t *testing.T, ctx context.Context, repo *SQLite, ids ...int64) {
	t.Helper()
	now := time.Now()
	if err := repo.DeleteSongs(ctx, ids, now, now.Add(-keepDeleted)); err != nil {
		t.Fatalf("DeleteSongs(%v): %v", ids, err)
	}
}

func count(t *testing.T, repo *SQLite, query string, args ...any) int {
	t.Helper()
	var n int
	if err := repo.db.Querier().QueryRowContext(t.Context(), query, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

func TestSQLiteDeletedSongIsHiddenEverywhere(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	gone := addBy(t, ctx, repo, "夜に駆ける", "YOASOBI")
	kept := addBy(t, ctx, repo, "群青", "YOASOBI")
	if err := repo.SetPlayed(ctx, gone, 1, time.Now()); err != nil {
		t.Fatalf("SetPlayed: %v", err)
	}
	pl := newPlaylist(t, ctx, repo, "Mix", gone, kept)
	deleteNow(t, ctx, repo, gone)

	if _, err := repo.SongByID(ctx, gone); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("SongByID = %v, want not found", err)
	}
	list, err := repo.Songs(ctx)
	if err != nil || len(list) != 1 || list[0].ID != kept {
		t.Errorf("Songs = %+v, %v; want only %d", list, err, kept)
	}
	got, p := pageIDs(t, ctx, repo, page.Request{}, Filters{})
	if !reflect.DeepEqual(got, []int64{kept}) || p.Total != 1 {
		t.Errorf("ListSongPage = %v of %d, want only %d of 1", got, p.Total, kept)
	}
	if got := inOrder(t, ctx, repo, pl.ID, 0); !reflect.DeepEqual(got, []int64{kept}) {
		t.Errorf("the playlist's songs = %v, want only %d", got, kept)
	}
	if got, _ := repo.PlaylistByID(ctx, pl.ID); got.Songs != 1 {
		t.Errorf("the playlist's count = %d, want 1", got.Songs)
	}
	if c, err := repo.LastPlayed(ctx); err != nil || c != nil {
		t.Errorf("LastPlayed = %+v, %v; want none, the song played is deleted", c, err)
	}
	if err := repo.SetFavourite(ctx, gone, true); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("SetFavourite = %v, want not found", err)
	}
	if err := repo.SetPlayed(ctx, gone, 0, time.Now()); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("SetPlayed = %v, want not found", err)
	}
	if err := repo.ClearWordTimes(ctx, gone); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("ClearWordTimes = %v, want not found", err)
	}
	if _, err := repo.AddToPlaylist(ctx, PlaylistChange{PlaylistID: pl.ID, SongIDs: []int64{gone}}, time.Now()); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("AddToPlaylist = %v, want not found", err)
	}
	if err := repo.DeleteSongs(ctx, []int64{gone}, time.Now(), time.Now().Add(-keepDeleted)); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("deleting it again = %v, want not found", err)
	}
}

func TestSQLiteRestoreBringsBackEverything(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	a, b, c := addBy(t, ctx, repo, "a", ""), addBy(t, ctx, repo, "b", ""), addBy(t, ctx, repo, "c", "")
	if err := repo.SetFavourite(ctx, b, true); err != nil {
		t.Fatalf("SetFavourite: %v", err)
	}
	if err := repo.SetPlayed(ctx, b, 2, time.Now()); err != nil {
		t.Fatalf("SetPlayed: %v", err)
	}
	line := firstLineID(t, repo, b)
	exec(t, repo, `INSERT INTO word_times (owner, line_id, at, start_ms, source) VALUES (0, ?, 0, 1000, 'user')`, line)
	exec(t, repo, `INSERT INTO lyric_offsets (owner, song_id, offset_ms) VALUES (0, ?, 250)`, b)
	exec(t, repo, `INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text, created_at)
		VALUES (0, ?, 0, 0, 0, 1, '夜', 1)`, b)
	exec(t, repo, `INSERT INTO recent_songs (owner, song_id, opened_at) VALUES (0, ?, 5)`, b)
	pl := newPlaylist(t, ctx, repo, "Mix", a, b, c)
	before, err := repo.SongByID(ctx, b)
	if err != nil {
		t.Fatalf("SongByID: %v", err)
	}

	deleteNow(t, ctx, repo, b)
	if err := repo.RestoreSongs(ctx, []int64{b}); err != nil {
		t.Fatalf("RestoreSongs: %v", err)
	}

	after, err := repo.SongByID(ctx, b)
	if err != nil || !reflect.DeepEqual(after, before) {
		t.Errorf("restored song = %+v, %v; want it as it was", after, err)
	}
	if got := inOrder(t, ctx, repo, pl.ID, 0); !reflect.DeepEqual(got, []int64{a, b, c}) {
		t.Errorf("the playlist = %v, want %v, back in its place", got, []int64{a, b, c})
	}
	if cont, err := repo.LastPlayed(ctx); err != nil || cont == nil || cont.ID != b || cont.Line != 2 {
		t.Errorf("LastPlayed = %+v, %v; want song %d at line 2", cont, err, b)
	}
	for what, query := range map[string]string{
		"word times":    `SELECT count(*) FROM word_times WHERE owner = 0 AND line_id = ?`,
		"offset":        `SELECT count(*) FROM lyric_offsets WHERE owner = 0 AND song_id = ?`,
		"pinned line":   `SELECT count(*) FROM pinned_phrases WHERE owner = 0 AND song_id = ?`,
		"recent opened": `SELECT count(*) FROM recent_songs WHERE owner = 0 AND song_id = ?`,
	} {
		arg := b
		if what == "word times" {
			arg = line
		}
		if got := count(t, repo, query, arg); got != 1 {
			t.Errorf("%s after Undo = %d, want 1", what, got)
		}
	}
	if err := repo.RestoreSongs(ctx, []int64{b}); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("restoring one not deleted = %v, want not found", err)
	}
}

func TestSQLiteDeleteSongsIsAllOrNone(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	mine := addBy(t, hana, repo, "花", "")
	his := addBy(t, kaze, repo, "風", "")
	now := time.Now()
	if err := repo.DeleteSongs(hana, []int64{mine, his}, now, now.Add(-keepDeleted)); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("deleting one of kaze's with hers = %v, want not found", err)
	}
	if _, err := repo.SongByID(hana, mine); err != nil {
		t.Errorf("hana's song after the refused delete = %v, want it still there", err)
	}
	deleteNow(t, kaze, repo, his)
	if err := repo.RestoreSongs(hana, []int64{his}); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("hana restoring kaze's = %v, want not found", err)
	}
}

func TestSQLiteDeletedSongsGoForGoodAnHourOn(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	old, recent, next := addBy(t, ctx, repo, "old", ""), addBy(t, ctx, repo, "recent", ""),
		addBy(t, ctx, repo, "next", "")
	exec(t, repo, `INSERT INTO recent_songs (owner, song_id, opened_at) VALUES (0, ?, 5)`, old)
	now := time.UnixMilli(1_800_000_000_000)
	for _, step := range []struct {
		id int64
		at time.Time
	}{{old, now.Add(-2 * time.Hour)}, {recent, now.Add(-time.Minute)}, {next, now}} {
		if err := repo.DeleteSongs(ctx, []int64{step.id}, step.at, step.at.Add(-keepDeleted)); err != nil {
			t.Fatalf("DeleteSongs(%d): %v", step.id, err)
		}
	}
	if err := repo.RestoreSongs(ctx, []int64{old}); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("restoring one deleted two hours ago = %v, want not found, let go", err)
	}
	if got := count(t, repo, `SELECT count(*) FROM songs WHERE id = ?`, old); got != 0 {
		t.Errorf("the song let go is still saved: %d", got)
	}
	if got := count(t, repo, `SELECT count(*) FROM recent_songs WHERE song_id = ?`, old); got != 0 {
		t.Errorf("the song let go is still a recent song: %d", got)
	}
	if err := repo.RestoreSongs(ctx, []int64{recent}); err != nil {
		t.Errorf("restoring one deleted a minute ago = %v, want it back", err)
	}
}

func TestSQLiteAddingADeletedSongAgainBringsItBack(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	saved, err := repo.AddSong(hana, Song{Title: "Online", Source: "lrclib", SourceRef: "42", Lines: sampleLines()})
	if err != nil {
		t.Fatalf("AddSong: %v", err)
	}
	if _, ok, err := repo.AddSavedSong(kaze, "lrclib", "42"); err != nil || !ok {
		t.Fatalf("AddSavedSong: %v, %v", ok, err)
	}
	if err := repo.SetFavourite(kaze, saved.ID, true); err != nil {
		t.Fatalf("SetFavourite: %v", err)
	}
	deleteNow(t, kaze, repo, saved.ID)
	if found, err := repo.SongIDsBySource(kaze, "lrclib", []string{"42"}); err != nil || len(found) != 0 {
		t.Errorf("kaze's saved songs after deleting = %v, %v; want none", found, err)
	}
	if id, ok, err := repo.AddSavedSong(kaze, "lrclib", "42"); err != nil || !ok || id != saved.ID {
		t.Fatalf("AddSavedSong again = %d, %v, %v", id, ok, err)
	}
	song, err := repo.SongByID(kaze, saved.ID)
	if err != nil || !song.Favourite {
		t.Errorf("the song added again = favourite %v, %v; want it back as it was", song.Favourite, err)
	}
}
