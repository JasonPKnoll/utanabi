//go:build integration

package songs

import (
	"context"
	"reflect"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

func addBy(t *testing.T, ctx context.Context, repo *SQLite, title, artist string) int64 {
	t.Helper()
	song, err := repo.AddSong(ctx, Song{Title: title, Artist: artist, Source: SourceUser, Lines: sampleLines()})
	if err != nil {
		t.Fatalf("AddSong(%s): %v", title, err)
	}
	return song.ID
}

// setAddedAt makes songs added in the same millisecond, the ties a page must neither skip nor repeat.
func setAddedAt(t *testing.T, repo *SQLite, at int64, ids ...int64) {
	t.Helper()
	for _, id := range ids {
		if _, err := repo.db.Querier().ExecContext(t.Context(),
			`UPDATE library_songs SET added_at = ? WHERE song_id = ?`, at, id); err != nil {
			t.Fatalf("set added_at: %v", err)
		}
	}
}

// allPages reads every page of req's list, limit songs at a time, with the filters when they're given, and returns the
// IDs in order and the last page.
func allPages(
	t *testing.T, ctx context.Context, repo *SQLite, req page.Request, filters ...Filters,
) ([]int64, page.Page[Summary]) {
	t.Helper()
	var filter Filters
	if len(filters) > 0 {
		filter = filters[0]
	}
	var ids []int64
	var last page.Page[Summary]
	for range 100 {
		p, err := ListSongPage(ctx, repo, req, filter)
		if err != nil {
			t.Fatalf("ListSongPage(%+v): %v", req, err)
		}
		if len(p.Items) > req.Limit {
			t.Fatalf("page of %d, want at most %d", len(p.Items), req.Limit)
		}
		for _, s := range p.Items {
			ids = append(ids, s.ID)
		}
		last = p
		if p.Next == "" {
			return ids, last
		}
		req.Cursor = p.Next
	}
	t.Fatal("still paging after 100 pages")
	return nil, last
}

func TestSongPageNewestFirstThroughTies(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	var ids []int64
	for _, title := range []string{"一", "二", "三", "四", "五", "六", "七"} {
		ids = append(ids, addBy(t, ctx, repo, title, "Demo Artist"))
	}
	setAddedAt(t, repo, 1000, ids[0], ids[1])
	setAddedAt(t, repo, 2000, ids[2], ids[3], ids[4], ids[5])
	setAddedAt(t, repo, 3000, ids[6])

	got, last := allPages(t, ctx, repo, page.Request{Limit: 2})
	want := []int64{ids[6], ids[5], ids[4], ids[3], ids[2], ids[1], ids[0]}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("IDs = %v, want %v", got, want)
	}
	if last.Total != 7 || last.Matched != 7 {
		t.Errorf("total %d matched %d, want 7 and 7", last.Total, last.Matched)
	}
}

func TestSongPageByTitleThroughTies(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	b := addBy(t, ctx, repo, "b", "")
	upperA := addBy(t, ctx, repo, "A", "")
	lowerA := addBy(t, ctx, repo, "a", "")
	upperB := addBy(t, ctx, repo, "B", "")
	c := addBy(t, ctx, repo, "c", "")
	againA := addBy(t, ctx, repo, "a", "")
	kana := addBy(t, ctx, repo, "あ", "")

	got, _ := allPages(t, ctx, repo, page.Request{Sort: SortTitle, Limit: 2})
	want := []int64{upperA, lowerA, againA, b, upperB, c, kana}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("IDs = %v, want %v", got, want)
	}
}

func TestSongPageSearch(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	percent := addBy(t, ctx, repo, "100% Love", "")
	underscore := addBy(t, ctx, repo, "a_b", "")
	addBy(t, ctx, repo, "aXb", "")
	yoru := addBy(t, ctx, repo, "夜に駆ける", "YOASOBI")
	hira := addBy(t, ctx, repo, "さくら", "")
	kata := addBy(t, ctx, repo, "サクラ色", "")
	backslash := addBy(t, ctx, repo, `C:\songs`, "")

	tests := []struct {
		name  string
		query string
		want  []int64
	}{
		{name: "percent is only a percent", query: "100%", want: []int64{percent}},
		{name: "underscore is only an underscore", query: "a_b", want: []int64{underscore}},
		{name: "backslash is only a backslash", query: `C:\`, want: []int64{backslash}},
		{name: "artist, in any case", query: "yoasobi", want: []int64{yoru}},
		{name: "kanji", query: "駆け", want: []int64{yoru}},
		{name: "hiragana finds both scripts", query: "さくら", want: []int64{kata, hira}},
		{name: "half-width katakana", query: "ｻｸﾗ", want: []int64{kata, hira}},
		{name: "romaji finds kana", query: "Sakura", want: []int64{kata, hira}},
		{name: "nothing", query: "雨", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p, err := ListSongPage(t.Context(), repo, page.Request{Query: tt.query}, Filters{})
			if err != nil {
				t.Fatalf("ListSongPage: %v", err)
			}
			var got []int64
			for _, s := range p.Items {
				got = append(got, s.ID)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("IDs = %v, want %v", got, tt.want)
			}
			if p.Total != 7 || p.Matched != len(tt.want) || p.Next != "" {
				t.Errorf("total %d matched %d next %q, want 7, %d, none", p.Total, p.Matched, p.Next, len(tt.want))
			}
		})
	}
}

func TestSongPageSearchPagesThroughMatches(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	var want []int64
	for _, title := range []string{"夜の一", "昼", "夜の二", "夜の三", "朝", "夜の四", "夜の五"} {
		id := addBy(t, ctx, repo, title, "")
		if title != "昼" && title != "朝" {
			want = append([]int64{id}, want...)
		}
	}

	got, last := allPages(t, ctx, repo, page.Request{Query: "夜", Limit: 2})
	if !reflect.DeepEqual(got, want) {
		t.Errorf("IDs = %v, want %v", got, want)
	}
	if last.Total != 7 || last.Matched != 5 {
		t.Errorf("total %d matched %d, want 7 and 5", last.Total, last.Matched)
	}
}

func TestSongPageSyncedSongs(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	lines := sampleLines()
	start := int64(4200)
	lines[1].StartMS = &start
	synced, err := repo.AddSong(t.Context(), Song{Title: "春の手紙", Source: SourceUser, Lines: lines})
	if err != nil {
		t.Fatalf("AddSong: %v", err)
	}
	plain := addBy(t, t.Context(), repo, "星の歌", "Demo Artist")

	p, err := ListSongPage(t.Context(), repo, page.Request{}, Filters{})
	if err != nil {
		t.Fatalf("ListSongPage: %v", err)
	}
	want := []Summary{
		{ID: plain, Title: "星の歌", Artist: "Demo Artist"},
		{ID: synced.ID, Title: "春の手紙", Synced: true},
	}
	if !reflect.DeepEqual(withoutTimes(t, p.Items), want) {
		t.Errorf("items = %+v, want %+v", p.Items, want)
	}
}

func TestSongPageEmptyLibrary(t *testing.T) {
	t.Parallel()

	p, err := ListSongPage(t.Context(), newSQLite(t), page.Request{Query: "夜"}, Filters{})
	if err != nil {
		t.Fatalf("ListSongPage: %v", err)
	}
	if p.Items == nil || len(p.Items) != 0 || p.Total != 0 || p.Matched != 0 || p.Next != "" {
		t.Errorf("got %#v, want an empty, non-nil page with no counts and no next", p)
	}
}

func TestSongPageLength(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	timed, err := repo.AddSong(ctx, Song{Title: "長さ", Source: "lrclib", SourceRef: "length-1", DurationMS: 238_000,
		Lines: sampleLines()})
	if err != nil {
		t.Fatalf("AddSong: %v", err)
	}
	own := addBy(t, ctx, repo, "自分の歌", "")

	p, err := ListSongPage(ctx, repo, page.Request{}, Filters{})
	if err != nil {
		t.Fatalf("ListSongPage: %v", err)
	}
	got := map[int64]int64{}
	for _, s := range p.Items {
		got[s.ID] = s.DurationMS
	}
	if want := map[int64]int64{timed.ID: 238_000, own: 0}; !reflect.DeepEqual(got, want) {
		t.Errorf("lengths = %v, want %v", got, want)
	}
}

func TestSongPageByLengthThroughTies(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	timed := func(title string, ms int64) int64 {
		t.Helper()
		song, err := repo.AddSong(ctx, Song{Title: title, Source: "lrclib", SourceRef: title, DurationMS: ms,
			Lines: sampleLines()})
		if err != nil {
			t.Fatalf("AddSong(%s): %v", title, err)
		}
		return song.ID
	}
	unknownA := addBy(t, ctx, repo, "長さ不明一", "")
	long := timed("長い", 300_000)
	short := timed("短い", 120_000)
	sameA := timed("同じ一", 200_000)
	unknownB := addBy(t, ctx, repo, "長さ不明二", "")
	sameB := timed("同じ二", 200_000)

	got, last := allPages(t, ctx, repo, page.Request{Sort: SortLength, Limit: 2})
	want := []int64{short, sameA, sameB, long, unknownA, unknownB}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("IDs by length = %v, want %v", got, want)
	}
	if last.Total != 6 || last.Matched != 6 {
		t.Errorf("total %d matched %d, want 6 and 6", last.Total, last.Matched)
	}
}

func TestSongPageShowsOnlyTheCallersSongs(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	for _, title := range []string{"夜の一", "夜の二", "夜の三"} {
		addBy(t, hana, repo, title, "")
	}
	mine := []int64{addBy(t, kaze, repo, "夜の歌", ""), addBy(t, kaze, repo, "朝の歌", "")}

	wants := map[string][]int64{SortAdded: {mine[1], mine[0]}, SortTitle: {mine[0], mine[1]}}
	for sort, want := range wants {
		got, last := allPages(t, kaze, repo, page.Request{Sort: sort, Limit: 1})
		if !reflect.DeepEqual(got, want) {
			t.Errorf("kaze's songs by %s = %v, want only %v", sort, got, want)
		}
		if last.Total != 2 || last.Matched != 2 {
			t.Errorf("kaze's counts by %s = %d and %d, want 2 and 2", sort, last.Total, last.Matched)
		}
	}
	p, err := ListSongPage(kaze, repo, page.Request{Query: "夜"}, Filters{})
	if err != nil {
		t.Fatalf("ListSongPage: %v", err)
	}
	if len(p.Items) != 1 || p.Items[0].ID != mine[0] || p.Total != 2 || p.Matched != 1 {
		t.Errorf("kaze searching 夜 = %+v, want only their own 夜の歌, of 2", p)
	}
}
