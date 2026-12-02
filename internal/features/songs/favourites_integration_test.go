//go:build integration

package songs

import (
	"errors"
	"reflect"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

func favouritedAt(t *testing.T, repo *SQLite, owner, songID int64) *int64 {
	t.Helper()
	var at *int64
	err := repo.db.Querier().QueryRowContext(t.Context(),
		`SELECT favourited_at FROM library_songs WHERE owner = ? AND song_id = ?`, owner, songID).Scan(&at)
	if err != nil {
		t.Fatalf("favourited_at: %v", err)
	}
	return at
}

func TestSQLiteSetFavourite(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	loved := addBy(t, ctx, repo, "夜に駆ける", "YOASOBI")
	other := addBy(t, ctx, repo, "群青", "YOASOBI")

	if err := repo.SetFavourite(ctx, loved, true); err != nil {
		t.Fatalf("SetFavourite: %v", err)
	}
	first := favouritedAt(t, repo, 0, loved)
	if first == nil || *first <= 0 {
		t.Fatalf("favourited_at = %v, want a time", first)
	}
	exec(t, repo, `UPDATE library_songs SET favourited_at = 5 WHERE song_id = ?`, loved)
	if err := repo.SetFavourite(ctx, loved, true); err != nil {
		t.Fatalf("SetFavourite again: %v", err)
	}
	if at := favouritedAt(t, repo, 0, loved); at == nil || *at != 5 {
		t.Errorf("marked again: favourited_at = %v, want 5, when it was first marked", at)
	}

	song, err := repo.SongByID(ctx, loved)
	if err != nil || !song.Favourite {
		t.Errorf("SongByID = favourite %v, %v; want a favourite", song.Favourite, err)
	}
	if song, err := repo.SongByID(ctx, other); err != nil || song.Favourite {
		t.Errorf("the other song = favourite %v, %v; want none", song.Favourite, err)
	}
	list, err := repo.Songs(ctx)
	if err != nil {
		t.Fatalf("Songs: %v", err)
	}
	if want := []Summary{
		{ID: other, Title: "群青", Artist: "YOASOBI"},
		{ID: loved, Title: "夜に駆ける", Artist: "YOASOBI", Favourite: true},
	}; !reflect.DeepEqual(withoutTimes(t, list), want) {
		t.Errorf("Songs = %+v, want %+v", list, want)
	}

	if err := repo.SetFavourite(ctx, loved, false); err != nil {
		t.Fatalf("SetFavourite off: %v", err)
	}
	if at := favouritedAt(t, repo, 0, loved); at != nil {
		t.Errorf("unmarked: favourited_at = %v, want none", *at)
	}
}

func TestSQLiteSetFavouriteOutsideTheLibrary(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	hers := addBy(t, hana, repo, "花の歌", "")
	for _, id := range []int64{hers, 999} {
		if err := repo.SetFavourite(kaze, id, true); !errors.Is(err, fault.ErrNotFound) {
			t.Errorf("kaze marking %d = %v, want not found", id, err)
		}
	}
	if at := favouritedAt(t, repo, 1, hers); at != nil {
		t.Errorf("hana's song marked by kaze: favourited_at = %v", *at)
	}
}

func TestSQLiteFavouritesAreEachOwnersOwn(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	shared := addBy(t, hana, repo, "風の歌", "")
	exec(t, repo, `INSERT INTO library_songs (owner, song_id, added_at) VALUES (2, ?, 1)`, shared)

	if err := repo.SetFavourite(hana, shared, true); err != nil {
		t.Fatalf("SetFavourite: %v", err)
	}
	if song, err := repo.SongByID(kaze, shared); err != nil || song.Favourite {
		t.Errorf("kaze's copy = favourite %v, %v; want his own, unmarked", song.Favourite, err)
	}
	got, p := pageIDs(t, kaze, repo, page.Request{}, Filters{Favourites: true})
	if len(got) != 0 || p.Total != 1 {
		t.Errorf("kaze's favourites = %v of %d, want none of 1", got, p.Total)
	}
	got, _ = pageIDs(t, hana, repo, page.Request{}, Filters{Favourites: true})
	if !reflect.DeepEqual(got, []int64{shared}) {
		t.Errorf("hana's favourites = %v, want %v", got, []int64{shared})
	}
}

func TestSongPageFavouritesFilter(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	var want []int64
	for i, title := range []string{"一", "二", "三", "四", "五"} {
		id := addBy(t, ctx, repo, title, "")
		if i%2 == 0 {
			if err := repo.SetFavourite(ctx, id, true); err != nil {
				t.Fatalf("SetFavourite: %v", err)
			}
			want = append([]int64{id}, want...)
		}
	}

	got, last := allPages(t, ctx, repo, page.Request{Limit: 1}, Filters{Favourites: true})
	if !reflect.DeepEqual(got, want) || last.Matched != 3 || last.Total != 5 {
		t.Errorf("favourites = %v, %d of %d; want %v, 3 of 5", got, last.Matched, last.Total, want)
	}
	p, err := ListSongPage(ctx, repo, page.Request{Limit: 1}, Filters{Favourites: true})
	if err != nil {
		t.Fatalf("ListSongPage: %v", err)
	}
	if len(p.Items) != 1 || !p.Items[0].Favourite {
		t.Errorf("a favourites page = %+v, want one favourite", p.Items)
	}
}
