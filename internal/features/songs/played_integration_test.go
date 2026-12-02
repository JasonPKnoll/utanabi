//go:build integration

package songs

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

func setPlayedAt(t *testing.T, repo *SQLite, at int64, ids ...int64) {
	t.Helper()
	for _, id := range ids {
		exec(t, repo, `UPDATE library_songs SET played_at = ?, played_line = 0 WHERE song_id = ?`, at, id)
	}
}

func TestSQLiteSetPlayedAndLastPlayed(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	if c, err := repo.LastPlayed(ctx); err != nil || c != nil {
		t.Fatalf("LastPlayed with nothing played = %+v, %v; want none", c, err)
	}
	first := addBy(t, ctx, repo, "夜に駆ける", "YOASOBI")
	second := addBy(t, ctx, repo, "群青", "YOASOBI")

	if err := repo.SetPlayed(ctx, first, 2, time.UnixMilli(1000)); err != nil {
		t.Fatalf("SetPlayed: %v", err)
	}
	if err := repo.SetPlayed(ctx, second, 1, time.UnixMilli(2000)); err != nil {
		t.Fatalf("SetPlayed: %v", err)
	}
	c, err := repo.LastPlayed(ctx)
	want := &Continue{ID: second, Title: "群青", Artist: "YOASOBI", Line: 1, Lines: 3, PlayedAt: 2000}
	if err != nil || !reflect.DeepEqual(c, want) {
		t.Errorf("LastPlayed = %+v, %v; want %+v", c, err, want)
	}

	if err := repo.SetPlayed(ctx, first, 0, time.UnixMilli(3000)); err != nil {
		t.Fatalf("SetPlayed again: %v", err)
	}
	if c, err := repo.LastPlayed(ctx); err != nil || c == nil || c.ID != first || c.Line != 0 || c.PlayedAt != 3000 {
		t.Errorf("LastPlayed after playing the first again = %+v, %v; want it, at line 0", c, err)
	}

	list, err := repo.Songs(ctx)
	if err != nil {
		t.Fatalf("Songs: %v", err)
	}
	got := map[int64]int64{}
	for _, s := range list {
		got[s.ID] = s.PlayedAt
	}
	if want := map[int64]int64{first: 3000, second: 2000}; !reflect.DeepEqual(got, want) {
		t.Errorf("Songs' played times = %v, want %v", got, want)
	}
}

func TestSQLiteSetPlayedRefusesWhatIsNotThere(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	hers := addBy(t, hana, repo, "花の歌", "")
	tests := []struct {
		name string
		id   int64
		line int
	}{
		{name: "a line the song doesn't have", id: hers, line: 3},
		{name: "no such song", id: 999, line: 0},
	}
	for _, tt := range tests {
		if err := repo.SetPlayed(hana, tt.id, tt.line, time.UnixMilli(5)); !errors.Is(err, fault.ErrNotFound) {
			t.Errorf("%s: err = %v, want not found", tt.name, err)
		}
	}
	if err := repo.SetPlayed(kaze, hers, 0, time.UnixMilli(5)); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("kaze playing hana's song: err = %v, want not found", err)
	}
	if c, err := repo.LastPlayed(hana); err != nil || c != nil {
		t.Errorf("hana's last played = %+v, %v; want none", c, err)
	}
}

func TestSQLiteSetPlayedASongWithNoLines(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	var id int64
	err := repo.db.Querier().QueryRowContext(t.Context(), `INSERT INTO songs (title, source, created_at, updated_at)
		VALUES ('空', 'user', 1, 1) RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatalf("insert song: %v", err)
	}
	exec(t, repo, `INSERT INTO library_songs (owner, song_id, added_at) VALUES (0, ?, 1)`, id)
	if err := repo.SetPlayed(t.Context(), id, 0, time.UnixMilli(7)); err != nil {
		t.Errorf("SetPlayed at line 0 = %v, want it saved", err)
	}
	if err := repo.SetPlayed(t.Context(), id, 1, time.UnixMilli(8)); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("SetPlayed at line 1 = %v, want not found", err)
	}
	if c, err := repo.LastPlayed(t.Context()); err != nil || c == nil || c.Lines != 0 || c.PlayedAt != 7 {
		t.Errorf("LastPlayed = %+v, %v; want it, with no lines, at 7", c, err)
	}
}

func TestSQLiteLastPlayedIsEachOwnersOwn(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	shared := addBy(t, hana, repo, "風の歌", "")
	exec(t, repo, `INSERT INTO library_songs (owner, song_id, added_at) VALUES (2, ?, 1)`, shared)
	if err := repo.SetPlayed(hana, shared, 2, time.UnixMilli(9)); err != nil {
		t.Fatalf("SetPlayed: %v", err)
	}
	if c, err := repo.LastPlayed(kaze); err != nil || c != nil {
		t.Errorf("kaze's last played = %+v, %v; want none: hana played it", c, err)
	}
	got, _ := pageIDs(t, kaze, repo, page.Request{}, Filters{Played: true})
	if len(got) != 0 {
		t.Errorf("kaze's played songs = %v, want none", got)
	}
}

func TestSongPageRecentlyPlayedThroughTies(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	var ids []int64
	for _, title := range []string{"一", "二", "三", "四", "五", "六"} {
		ids = append(ids, addBy(t, ctx, repo, title, ""))
	}
	setPlayedAt(t, repo, 1000, ids[0], ids[3])
	setPlayedAt(t, repo, 2000, ids[1])
	// ids[2], ids[4], and ids[5] are never played: after the rest, newest first.

	got, last := allPages(t, ctx, repo, page.Request{Sort: SortPlayed, Limit: 1})
	want := []int64{ids[1], ids[3], ids[0], ids[5], ids[4], ids[2]}
	if !reflect.DeepEqual(got, want) || last.Total != 6 || last.Matched != 6 {
		t.Errorf("by played = %v, %d of %d; want %v, 6 of 6", got, last.Matched, last.Total, want)
	}

	got, last = allPages(t, ctx, repo, page.Request{Sort: SortPlayed, Limit: 2}, Filters{Played: true})
	want = []int64{ids[1], ids[3], ids[0]}
	if !reflect.DeepEqual(got, want) || last.Matched != 3 {
		t.Errorf("played only = %v, %d matched; want %v, 3", got, last.Matched, want)
	}
}
