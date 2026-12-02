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

// inOrder returns the playlist's songs in its own order, read a page of limit at a time.
func inOrder(t *testing.T, ctx context.Context, repo *SQLite, playlistID int64, limit int) []int64 {
	t.Helper()
	ids := []int64{}
	req := page.Request{Sort: SortPlaylist, Limit: limit}
	for {
		got, p := pageIDs(t, ctx, repo, req, Filters{Playlist: playlistID})
		ids = append(ids, got...)
		if p.Next == "" {
			return ids
		}
		req.Cursor = p.Next
	}
}

func newPlaylist(t *testing.T, ctx context.Context, repo *SQLite, name string, songIDs ...int64) Playlist {
	t.Helper()
	pl, err := repo.CreatePlaylist(ctx, name, songIDs, time.Now())
	if err != nil {
		t.Fatalf("CreatePlaylist(%s): %v", name, err)
	}
	return pl
}

func playlistIDs(t *testing.T, ctx context.Context, repo *SQLite, req page.Request, songID int64) (
	[]int64, page.Page[Playlist],
) {
	t.Helper()
	p, err := ListPlaylists(ctx, repo, req, songID)
	if err != nil {
		t.Fatalf("ListPlaylists(%+v): %v", req, err)
	}
	ids := []int64{}
	for _, pl := range p.Items {
		ids = append(ids, pl.ID)
	}
	return ids, p
}

func TestSQLiteCreatePlaylist(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	a, b := addBy(t, ctx, repo, "一", ""), addBy(t, ctx, repo, "二", "")
	at := time.UnixMilli(1_700_000_000_000)

	pl, err := repo.CreatePlaylist(ctx, "Drive", []int64{b, a}, at)
	if err != nil {
		t.Fatalf("CreatePlaylist: %v", err)
	}
	want := Playlist{ID: pl.ID, Name: "Drive", Songs: 2, CreatedAt: at.UnixMilli(), UpdatedAt: at.UnixMilli()}
	if pl != want {
		t.Errorf("created %+v, want %+v", pl, want)
	}
	if got, err := repo.PlaylistByID(ctx, pl.ID); err != nil || got != want {
		t.Errorf("PlaylistByID = %+v, %v; want %+v", got, err, want)
	}
	if got := inOrder(t, ctx, repo, pl.ID, 0); !reflect.DeepEqual(got, []int64{b, a}) {
		t.Errorf("songs = %v, want %v, in the order given", got, []int64{b, a})
	}

	empty, err := repo.CreatePlaylist(ctx, "Empty", nil, at)
	if err != nil || empty.Songs != 0 {
		t.Errorf("an empty playlist = %+v, %v; want no songs", empty, err)
	}
	if _, err := repo.CreatePlaylist(ctx, "Lost", []int64{a, 999}, at); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("a playlist with a song outside the library = %v, want not found", err)
	}
	if _, p := playlistIDs(t, ctx, repo, page.Request{}, 0); p.Total != 2 {
		t.Errorf("playlists after the refused one = %d, want 2, the refused one never made", p.Total)
	}
}

func TestSQLiteRenamePlaylist(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	pl := newPlaylist(t, hana, repo, "Drive")
	later := time.UnixMilli(pl.CreatedAt + 5000)

	got, err := repo.RenamePlaylist(hana, pl.ID, "Night drive", later)
	if err != nil {
		t.Fatalf("RenamePlaylist: %v", err)
	}
	if got.Name != "Night drive" || got.UpdatedAt != later.UnixMilli() || got.CreatedAt != pl.CreatedAt {
		t.Errorf("renamed = %+v, want Night drive, updated at %d", got, later.UnixMilli())
	}
	if _, err := repo.RenamePlaylist(kaze, pl.ID, "Mine now", later); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("kaze renaming hana's playlist = %v, want not found", err)
	}
	if _, err := repo.PlaylistByID(kaze, pl.ID); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("kaze reading hana's playlist = %v, want not found", err)
	}
}

func TestSQLiteAddToPlaylist(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	a, b, c, d := addBy(t, ctx, repo, "a", ""), addBy(t, ctx, repo, "b", ""), addBy(t, ctx, repo, "c", ""),
		addBy(t, ctx, repo, "d", "")
	pl := newPlaylist(t, ctx, repo, "Mix", a)
	at := time.UnixMilli(pl.UpdatedAt + 1000)

	added, err := repo.AddToPlaylist(ctx, PlaylistChange{PlaylistID: pl.ID, SongIDs: []int64{c, d}}, at)
	if err != nil || !reflect.DeepEqual(added, []int64{c, d}) {
		t.Fatalf("AddToPlaylist at the end = %v, %v; want %v", added, err, []int64{c, d})
	}
	added, err = repo.AddToPlaylist(ctx, PlaylistChange{PlaylistID: pl.ID, SongIDs: []int64{b, a}, Before: c}, at)
	if err != nil || !reflect.DeepEqual(added, []int64{b}) {
		t.Fatalf("AddToPlaylist before c = %v, %v; want only b, a already there", added, err)
	}
	added, err = repo.AddToPlaylist(ctx, PlaylistChange{PlaylistID: pl.ID, SongIDs: []int64{a}}, at)
	if err != nil || len(added) != 0 {
		t.Errorf("adding a song already there = %v, %v; want none added", added, err)
	}
	if got, want := inOrder(t, ctx, repo, pl.ID, 0), []int64{a, b, c, d}; !reflect.DeepEqual(got, want) {
		t.Errorf("songs = %v, want %v", got, want)
	}
	if got, _ := repo.PlaylistByID(ctx, pl.ID); got.Songs != 4 || got.UpdatedAt != at.UnixMilli() {
		t.Errorf("playlist = %+v, want 4 songs, updated at %d", got, at.UnixMilli())
	}

	other := newPlaylist(t, ctx, repo, "Other")
	tests := []struct {
		name   string
		change PlaylistChange
	}{
		{name: "a song outside the library", change: PlaylistChange{PlaylistID: other.ID, SongIDs: []int64{a, 999}}},
		{name: "before a song not in it", change: PlaylistChange{PlaylistID: other.ID, SongIDs: []int64{a}, Before: b}},
		{name: "no such playlist", change: PlaylistChange{PlaylistID: 999, SongIDs: []int64{a}}},
	}
	for _, tt := range tests {
		if _, err := repo.AddToPlaylist(ctx, tt.change, at); !errors.Is(err, fault.ErrNotFound) {
			t.Errorf("%s: err = %v, want not found", tt.name, err)
		}
	}
	if got := inOrder(t, ctx, repo, other.ID, 0); len(got) != 0 {
		t.Errorf("the other playlist after refused adds = %v, want empty", got)
	}
}

func TestSQLiteMoveInPlaylist(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	var ids []int64
	for _, title := range []string{"a", "b", "c", "d", "e"} {
		ids = append(ids, addBy(t, ctx, repo, title, ""))
	}
	a, b, c, d, e := ids[0], ids[1], ids[2], ids[3], ids[4]
	pl := newPlaylist(t, ctx, repo, "Mix", ids...)
	addedAt := func() map[int64]int64 {
		t.Helper()
		got, err := playlistAddedAt(ctx, repo.db.Querier(), pl.ID, ids)
		if err != nil {
			t.Fatalf("added at: %v", err)
		}
		return got
	}
	before := addedAt()

	steps := []struct {
		name   string
		change PlaylistChange
		want   []int64
	}{
		{name: "one up", change: PlaylistChange{SongIDs: []int64{c}, Before: b}, want: []int64{a, c, b, d, e}},
		{name: "one down", change: PlaylistChange{SongIDs: []int64{a}, Before: b}, want: []int64{c, a, b, d, e}},
		{name: "to the end", change: PlaylistChange{SongIDs: []int64{c}}, want: []int64{a, b, d, e, c}},
		{name: "two to the top, in the order given", change: PlaylistChange{SongIDs: []int64{e, d}, Before: a},
			want: []int64{e, d, a, b, c}},
	}
	for _, step := range steps {
		step.change.PlaylistID = pl.ID
		if err := repo.MoveInPlaylist(ctx, step.change, time.Now()); err != nil {
			t.Fatalf("%s: MoveInPlaylist: %v", step.name, err)
		}
		if got := inOrder(t, ctx, repo, pl.ID, 2); !reflect.DeepEqual(got, step.want) {
			t.Errorf("%s: songs = %v, want %v", step.name, got, step.want)
		}
	}
	if after := addedAt(); !reflect.DeepEqual(after, before) {
		t.Errorf("added at after moving = %v, want %v, as they were", after, before)
	}

	err := repo.MoveInPlaylist(ctx, PlaylistChange{PlaylistID: pl.ID, SongIDs: []int64{a, 999}}, time.Now())
	if !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("moving a song not in it = %v, want not found", err)
	}
	if got, want := inOrder(t, ctx, repo, pl.ID, 0), []int64{e, d, a, b, c}; !reflect.DeepEqual(got, want) {
		t.Errorf("songs after a refused move = %v, want %v", got, want)
	}
}

func TestSQLitePlaylistNumbersItselfAfreshWhenThereIsNoRoom(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	a, b, c := addBy(t, ctx, repo, "a", ""), addBy(t, ctx, repo, "b", ""), addBy(t, ctx, repo, "c", "")
	pl := newPlaylist(t, ctx, repo, "Tight", a, b)
	// Songs a and b side by side, with no number between them.
	exec(t, repo, `UPDATE playlist_songs SET position = position / ? WHERE playlist_id = ?`, playlistStep, pl.ID)

	if _, err := repo.AddToPlaylist(ctx, PlaylistChange{PlaylistID: pl.ID, SongIDs: []int64{c}, Before: b}, time.Now()); err != nil {
		t.Fatalf("AddToPlaylist: %v", err)
	}
	if got, want := inOrder(t, ctx, repo, pl.ID, 0), []int64{a, c, b}; !reflect.DeepEqual(got, want) {
		t.Errorf("songs = %v, want %v", got, want)
	}
	// Moving back and forth between two neighbours halves the gap each time, until it runs out and is made afresh.
	for i := range 40 {
		song, before := c, a
		if i%2 == 1 {
			song, before = a, c
		}
		if err := repo.MoveInPlaylist(ctx, PlaylistChange{PlaylistID: pl.ID, SongIDs: []int64{song}, Before: before}, time.Now()); err != nil {
			t.Fatalf("move %d: %v", i, err)
		}
	}
	if got, want := inOrder(t, ctx, repo, pl.ID, 0), []int64{a, c, b}; !reflect.DeepEqual(got, want) {
		t.Errorf("songs after 40 moves = %v, want %v", got, want)
	}
}

func TestSQLiteRemoveFromPlaylist(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	a, b, c := addBy(t, ctx, repo, "a", ""), addBy(t, ctx, repo, "b", ""), addBy(t, ctx, repo, "c", "")
	pl := newPlaylist(t, ctx, repo, "Mix", a, b, c)

	n, err := repo.RemoveFromPlaylist(ctx, pl.ID, []int64{a, c, 999}, time.Now())
	if err != nil || n != 2 {
		t.Fatalf("RemoveFromPlaylist = %d, %v; want 2", n, err)
	}
	if got := inOrder(t, ctx, repo, pl.ID, 0); !reflect.DeepEqual(got, []int64{b}) {
		t.Errorf("songs = %v, want %v", got, []int64{b})
	}
	if _, p := pageIDs(t, ctx, repo, page.Request{}, Filters{}); p.Total != 3 {
		t.Errorf("library = %d songs, want 3, the removed ones kept", p.Total)
	}
	if _, err := repo.RemoveFromPlaylist(ctx, 999, []int64{b}, time.Now()); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("removing from no playlist = %v, want not found", err)
	}
}

func TestSQLiteDeleteAndRestorePlaylist(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	a, b := addBy(t, hana, repo, "a", ""), addBy(t, hana, repo, "b", "")
	pl := newPlaylist(t, hana, repo, "Mix", b, a)
	now := time.Now()

	if err := repo.DeletePlaylist(kaze, pl.ID, now, now.Add(-time.Hour)); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("kaze deleting hana's playlist = %v, want not found", err)
	}
	if err := repo.DeletePlaylist(hana, pl.ID, now, now.Add(-time.Hour)); err != nil {
		t.Fatalf("DeletePlaylist: %v", err)
	}
	if ids, p := playlistIDs(t, hana, repo, page.Request{}, 0); len(ids) != 0 || p.Total != 0 {
		t.Errorf("playlists after deleting = %v of %d, want none", ids, p.Total)
	}
	if _, err := repo.PlaylistByID(hana, pl.ID); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("reading a deleted playlist = %v, want not found", err)
	}
	if _, err := ListSongPage(hana, repo, page.Request{Sort: SortPlaylist}, Filters{Playlist: pl.ID}); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("a deleted playlist's songs = %v, want not found", err)
	}
	if _, err := repo.AddToPlaylist(hana, PlaylistChange{PlaylistID: pl.ID, SongIDs: []int64{a}}, now); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("adding to a deleted playlist = %v, want not found", err)
	}
	if err := repo.DeletePlaylist(hana, pl.ID, now, now.Add(-time.Hour)); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("deleting it again = %v, want not found", err)
	}
	if _, err := repo.RestorePlaylist(kaze, pl.ID); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("kaze restoring hana's playlist = %v, want not found", err)
	}

	back, err := repo.RestorePlaylist(hana, pl.ID)
	if err != nil {
		t.Fatalf("RestorePlaylist: %v", err)
	}
	if back != pl {
		t.Errorf("restored %+v, want %+v, as it was", back, pl)
	}
	if got := inOrder(t, hana, repo, pl.ID, 0); !reflect.DeepEqual(got, []int64{b, a}) {
		t.Errorf("restored songs = %v, want %v", got, []int64{b, a})
	}
	if _, err := repo.RestorePlaylist(hana, pl.ID); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("restoring one not deleted = %v, want not found", err)
	}
}

func TestSQLiteDeletePlaylistLetsOldOnesGo(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	old, recent, next := newPlaylist(t, hana, repo, "Old"), newPlaylist(t, hana, repo, "Recent"),
		newPlaylist(t, hana, repo, "Next")
	theirs := newPlaylist(t, kaze, repo, "Kaze's")
	now := time.UnixMilli(1_800_000_000_000)
	for _, step := range []struct {
		ctx context.Context
		id  int64
		at  time.Time
	}{
		{ctx: hana, id: old.ID, at: now.Add(-2 * time.Hour)},
		{ctx: kaze, id: theirs.ID, at: now.Add(-2 * time.Hour)},
		{ctx: hana, id: recent.ID, at: now.Add(-time.Minute)},
		{ctx: hana, id: next.ID, at: now},
	} {
		if err := repo.DeletePlaylist(step.ctx, step.id, step.at, step.at.Add(-keepDeleted)); err != nil {
			t.Fatalf("DeletePlaylist(%d): %v", step.id, err)
		}
	}

	if _, err := repo.RestorePlaylist(hana, old.ID); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("restoring one deleted two hours ago = %v, want not found, let go", err)
	}
	if _, err := repo.RestorePlaylist(hana, recent.ID); err != nil {
		t.Errorf("restoring one deleted a minute ago = %v, want it back", err)
	}
	if _, err := repo.RestorePlaylist(kaze, theirs.ID); err != nil {
		t.Errorf("restoring kaze's, deleted long ago but kept till his own next delete = %v, want it back", err)
	}
}

func TestSQLitePlaylistPage(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	song := addBy(t, hana, repo, "夜に駆ける", "YOASOBI")
	base := time.UnixMilli(1_700_000_000_000)
	var made []Playlist
	for i, name := range []string{"drive", "Chill", "よる", "ambient", "Bright"} {
		pl, err := repo.CreatePlaylist(hana, name, nil, base.Add(time.Duration(i)*time.Second))
		if err != nil {
			t.Fatalf("CreatePlaylist: %v", err)
		}
		made = append(made, pl)
	}
	newPlaylist(t, kaze, repo, "kaze's")
	drive, chill, night, ambient, bright := made[0].ID, made[1].ID, made[2].ID, made[3].ID, made[4].ID
	if _, err := repo.AddToPlaylist(hana, PlaylistChange{PlaylistID: chill, SongIDs: []int64{song}}, base.Add(time.Minute)); err != nil {
		t.Fatalf("AddToPlaylist: %v", err)
	}

	tests := []struct {
		name  string
		req   page.Request
		want  []int64
		match int
	}{
		{name: "by name, ignoring case", req: page.Request{Limit: 2},
			want: []int64{ambient, bright, chill, drive, night}, match: 5},
		{name: "latest changed first", req: page.Request{Sort: PlaylistSortUpdated, Limit: 2},
			want: []int64{chill, bright, ambient, night, drive}, match: 5},
		{name: "newest first", req: page.Request{Sort: PlaylistSortCreated, Limit: 2},
			want: []int64{bright, ambient, night, chill, drive}, match: 5},
		{name: "searched by name", req: page.Request{Query: "R", Limit: 1}, want: []int64{bright, drive}, match: 2},
		{name: "searched in romaji", req: page.Request{Query: "yoru"}, want: []int64{night}, match: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got []int64
			req := tt.req
			for {
				ids, p := playlistIDs(t, hana, repo, req, 0)
				got = append(got, ids...)
				if p.Total != 5 || p.Matched != tt.match {
					t.Errorf("counts = %d of %d, want %d of 5", p.Matched, p.Total, tt.match)
				}
				if p.Next == "" {
					break
				}
				req.Cursor = p.Next
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}

	_, p := playlistIDs(t, hana, repo, page.Request{}, song)
	for _, pl := range p.Items {
		if pl.HasSong != (pl.ID == chill) {
			t.Errorf("playlist %s hasSong = %v, want %v", pl.Name, pl.HasSong, pl.ID == chill)
		}
		if want := map[bool]int{true: 1, false: 0}[pl.ID == chill]; pl.Songs != want {
			t.Errorf("playlist %s songs = %d, want %d", pl.Name, pl.Songs, want)
		}
	}
	if ids, p := playlistIDs(t, kaze, repo, page.Request{}, 0); len(ids) != 1 || p.Total != 1 {
		t.Errorf("kaze's playlists = %v of %d, want his one", ids, p.Total)
	}
}

func TestSongPageOfAPlaylist(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	var ids []int64
	for _, title := range []string{"夜に駆ける", "群青", "アイドル", "夜空", "怪物"} {
		ids = append(ids, addBy(t, hana, repo, title, "YOASOBI"))
	}
	outside := addBy(t, hana, repo, "夜の外", "")
	order := []int64{ids[3], ids[0], ids[4], ids[1], ids[2]}
	pl := newPlaylist(t, hana, repo, "Mix", order...)

	if got := inOrder(t, hana, repo, pl.ID, 2); !reflect.DeepEqual(got, order) {
		t.Errorf("in the playlist's order = %v, want %v", got, order)
	}
	got, p := pageIDs(t, hana, repo, page.Request{Query: "夜", Sort: SortPlaylist}, Filters{Playlist: pl.ID})
	if want := []int64{ids[3], ids[0]}; !reflect.DeepEqual(got, want) || p.Total != 5 || p.Matched != 2 {
		t.Errorf("searched = %v, %d of %d; want %v, 2 of 5, without %d outside it", got, p.Matched, p.Total, want,
			outside)
	}
	got, _ = pageIDs(t, hana, repo, page.Request{Sort: SortTitle}, Filters{Playlist: pl.ID})
	if len(got) != 5 {
		t.Errorf("in another sort = %v, want its 5 songs", got)
	}
	if _, err := ListSongPage(kaze, repo, page.Request{Sort: SortPlaylist}, Filters{Playlist: pl.ID}); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("kaze reading hana's playlist = %v, want not found", err)
	}

	if err := repo.DeleteSong(hana, ids[0]); err != nil {
		t.Fatalf("DeleteSong: %v", err)
	}
	if got, want := inOrder(t, hana, repo, pl.ID, 0), []int64{ids[3], ids[4], ids[1], ids[2]}; !reflect.DeepEqual(got, want) {
		t.Errorf("after letting a song go = %v, want %v", got, want)
	}
	if got, _ := repo.PlaylistByID(hana, pl.ID); got.Songs != 4 {
		t.Errorf("playlist songs = %d, want 4", got.Songs)
	}
}
