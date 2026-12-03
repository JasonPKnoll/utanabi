//go:build integration

package songs

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

// withoutTimes checks every song has a time it was added, and returns the list without it and the time it was played,
// to compare with a want written by hand.
func withoutTimes(t *testing.T, list []Summary) []Summary {
	t.Helper()
	out := make([]Summary, len(list))
	for i, s := range list {
		if s.AddedAt <= 0 {
			t.Errorf("song %d added at %d, want a time", s.ID, s.AddedAt)
		}
		s.AddedAt, s.PlayedAt = 0, 0
		out[i] = s
	}
	return out
}

// exec runs a statement the test needs to set the scene, such as a card the study slice would have saved.
func exec(t *testing.T, repo *SQLite, query string, args ...any) {
	t.Helper()
	if _, err := repo.db.Querier().ExecContext(t.Context(), query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func firstLineID(t *testing.T, repo *SQLite, songID int64) int64 {
	t.Helper()
	var id int64
	err := repo.db.Querier().QueryRowContext(t.Context(),
		`SELECT id FROM lyric_lines WHERE song_id = ? ORDER BY position LIMIT 1`, songID).Scan(&id)
	if err != nil {
		t.Fatalf("first line of %d: %v", songID, err)
	}
	return id
}

// withWord gives the song's first line a word with the dictionary entry entryID, its first meaning.
func withWord(t *testing.T, repo *SQLite, songID, entryID int64) {
	t.Helper()
	line := firstLineID(t, repo, songID)
	exec(t, repo, `INSERT INTO line_tokens (line_id, position, surface) VALUES (?, 0, '夜')`, line)
	exec(t, repo, `INSERT INTO line_words (line_id, first_token, last_token, kind, lemma, entry_id, sense_index)
		VALUES (?, 0, 0, 'content', '夜', ?, 0)`, line, entryID)
}

// wordCard saves owner's card for entryID's first meaning, answered once when answered is true.
func wordCard(t *testing.T, repo *SQLite, owner, entryID int64, answered bool) {
	t.Helper()
	var card int64
	err := repo.db.Querier().QueryRowContext(t.Context(), `INSERT INTO cards
		(kind, owner, entry_id, sense_index, label, created_at) VALUES ('word', ?, ?, 0, '夜', 1) RETURNING id`,
		owner, entryID).Scan(&card)
	if err != nil {
		t.Fatalf("insert card: %v", err)
	}
	if answered {
		exec(t, repo, `INSERT INTO card_progress (card_id, streak, right_count, wrong_count, reviewed_at)
			VALUES (?, 1, 1, 0, 1)`, card)
	}
}

func pageIDs(t *testing.T, ctx context.Context, repo *SQLite, req page.Request, f Filters) ([]int64, page.Page[Summary]) {
	t.Helper()
	p, err := ListSongPage(ctx, repo, req, f)
	if err != nil {
		t.Fatalf("ListSongPage(%+v, %+v): %v", req, f, err)
	}
	ids := []int64{}
	for _, s := range p.Items {
		ids = append(ids, s.ID)
	}
	return ids, p
}

func TestSongPageByArtistThroughTies(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	none := addBy(t, ctx, repo, "a", "")
	bSecond := addBy(t, ctx, repo, "2", "b")
	upperA := addBy(t, ctx, repo, "x", "A")
	lowerA := addBy(t, ctx, repo, "w", "a")
	againA := addBy(t, ctx, repo, "x", "a")
	bFirst := addBy(t, ctx, repo, "1", "B")
	kana := addBy(t, ctx, repo, "a", "あ")

	got, last := allPages(t, ctx, repo, page.Request{Sort: SortArtist, Limit: 2})
	want := []int64{lowerA, upperA, againA, bFirst, bSecond, kana, none}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("IDs = %v, want %v", got, want)
	}
	if last.Total != 7 || last.Matched != 7 {
		t.Errorf("total %d matched %d, want 7 and 7", last.Total, last.Matched)
	}
}

func TestSongPageSyncedFilter(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	lines := sampleLines()
	start := int64(1000)
	lines[0].StartMS = &start
	synced, err := repo.AddSong(ctx, Song{Title: "春", Source: SourceUser, Lines: lines})
	if err != nil {
		t.Fatalf("AddSong: %v", err)
	}
	addBy(t, ctx, repo, "夏", "")

	got, p := pageIDs(t, ctx, repo, page.Request{}, Filters{Synced: true})
	if !reflect.DeepEqual(got, []int64{synced.ID}) || p.Total != 2 || p.Matched != 1 {
		t.Errorf("synced = %v of %d, %d matched; want only %d, of 2, 1 matched", got, p.Total, p.Matched, synced.ID)
	}
}

func TestSongPageArtistFilter(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	first := addBy(t, ctx, repo, "夜に駆ける", "YOASOBI")
	second := addBy(t, ctx, repo, "群青", "yoasobi")
	addBy(t, ctx, repo, "Lemon", "米津玄師")
	addBy(t, ctx, repo, "Idol", "YOASOBI feat. someone")

	got, p := pageIDs(t, ctx, repo, page.Request{}, Filters{Artist: "Yoasobi"})
	if !reflect.DeepEqual(got, []int64{second, first}) || p.Matched != 2 || p.Total != 4 {
		t.Errorf("YOASOBI's = %v, %d of %d; want %v, 2 of 4", got, p.Matched, p.Total, []int64{second, first})
	}
	got, _ = pageIDs(t, ctx, repo, page.Request{Query: "群"}, Filters{Artist: "YOASOBI"})
	if !reflect.DeepEqual(got, []int64{second}) {
		t.Errorf("YOASOBI's searched 群 = %v, want %v", got, []int64{second})
	}
}

func TestSongPageAddedFilter(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	early := addBy(t, ctx, repo, "一", "")
	middle := addBy(t, ctx, repo, "二", "")
	late := addBy(t, ctx, repo, "三", "")
	setAddedAt(t, repo, 1000, early)
	setAddedAt(t, repo, 2000, middle)
	setAddedAt(t, repo, 3000, late)

	tests := []struct {
		name    string
		filters Filters
		want    []int64
	}{
		{name: "from, inclusive", filters: Filters{AddedFrom: 2000}, want: []int64{late, middle}},
		{name: "to, exclusive", filters: Filters{AddedTo: 2000}, want: []int64{early}},
		{name: "between", filters: Filters{AddedFrom: 1500, AddedTo: 2500}, want: []int64{middle}},
		{name: "none in it", filters: Filters{AddedFrom: 4000}, want: []int64{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, p := pageIDs(t, ctx, repo, page.Request{}, tt.filters)
			if !reflect.DeepEqual(got, tt.want) || p.Matched != len(tt.want) || p.Total != 3 {
				t.Errorf("got %v, %d of %d; want %v, %d of 3", got, p.Matched, p.Total, tt.want, len(tt.want))
			}
		})
	}
}

func TestSongPageProgressFilter(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	byWord := addBy(t, ctx, repo, "単語", "")
	sharedWord := addBy(t, ctx, repo, "同じ単語", "")
	byLine := addBy(t, ctx, repo, "行", "")
	byPin := addBy(t, ctx, repo, "ピン", "")
	unanswered := addBy(t, ctx, repo, "未回答", "")
	untouched := addBy(t, ctx, repo, "手つかず", "")

	withWord(t, repo, byWord, 1001)
	withWord(t, repo, sharedWord, 1001)
	wordCard(t, repo, 0, 1001, true)
	withWord(t, repo, unanswered, 1002)
	wordCard(t, repo, 0, 1002, false)

	var lineCard int64
	err := repo.db.Querier().QueryRowContext(ctx, `INSERT INTO cards (kind, owner, line_id, label, created_at)
		VALUES ('line', 0, ?, '行', 1) RETURNING id`, firstLineID(t, repo, byLine)).Scan(&lineCard)
	if err != nil {
		t.Fatalf("insert line card: %v", err)
	}
	exec(t, repo, `INSERT INTO card_progress (card_id, streak, right_count, wrong_count, reviewed_at)
		VALUES (?, 0, 0, 1, 1)`, lineCard)
	exec(t, repo, `INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text,
		right_count, streak, reviewed_at, created_at) VALUES (0, ?, 0, 0, 0, 2, '夜の', 1, 1, 1, 1)`, byPin)
	exec(t, repo, `INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text,
		created_at) VALUES (0, ?, 0, 0, 0, 2, '夜の', 1)`, untouched)
	// A pin practised and then unpinned, kept only for Undo, isn't studying either.
	exec(t, repo, `INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text,
		right_count, streak, reviewed_at, created_at, unpinned_at) VALUES (0, ?, 0, 0, 0, 1, '夜', 1, 1, 1, 1, 2)`,
		untouched)

	studying := []int64{byPin, byLine, sharedWord, byWord}
	got, p := pageIDs(t, ctx, repo, page.Request{}, Filters{Progress: ProgressStudying})
	if !reflect.DeepEqual(got, studying) || p.Matched != 4 || p.Total != 6 {
		t.Errorf("studying = %v, %d of %d; want %v, 4 of 6", got, p.Matched, p.Total, studying)
	}
	got, p = pageIDs(t, ctx, repo, page.Request{}, Filters{Progress: ProgressNotStarted})
	if want := []int64{untouched, unanswered}; !reflect.DeepEqual(got, want) || p.Matched != 2 {
		t.Errorf("not started = %v, %d matched; want %v, 2", got, p.Matched, want)
	}
}

func TestSongPageProgressIsEachOwnersOwn(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	hers := addBy(t, hana, repo, "花の歌", "")
	his := addBy(t, kaze, repo, "風の歌", "")
	withWord(t, repo, hers, 1001)
	withWord(t, repo, his, 1001)
	wordCard(t, repo, 1, 1001, true)

	if got, _ := pageIDs(t, hana, repo, page.Request{}, Filters{Progress: ProgressStudying}); !slices.Equal(got,
		[]int64{hers}) {
		t.Errorf("hana studying = %v, want %v", got, []int64{hers})
	}
	if got, _ := pageIDs(t, kaze, repo, page.Request{}, Filters{Progress: ProgressStudying}); len(got) != 0 {
		t.Errorf("kaze studying = %v, want none: hana's card isn't his", got)
	}
	if got, _ := pageIDs(t, kaze, repo, page.Request{}, Filters{Progress: ProgressNotStarted}); !slices.Equal(got,
		[]int64{his}) {
		t.Errorf("kaze not started = %v, want %v", got, []int64{his})
	}
}

func TestSongPageSearchByLink(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	onSpotify := addBy(t, hana, repo, "夜に駆ける", "")
	onYouTube := addBy(t, hana, repo, "群青", "")
	kazes := addBy(t, kaze, repo, "風", "")
	exec(t, repo, `INSERT INTO spotify_tracks (song_id, track_id, matched_at) VALUES (?, '4uLU6hMCjMI75M1A2tKUQC', 1)`,
		onSpotify)
	exec(t, repo, `INSERT INTO youtube_videos (owner, song_id, video_id, matched_at) VALUES (1, ?, 'dQw4w9WgXcQ', 1)`,
		onYouTube)
	exec(t, repo, `INSERT INTO youtube_videos (owner, song_id, video_id, matched_at) VALUES (2, ?, 'aaaaaaaaaaa', 1)`,
		kazes)

	tests := []struct {
		name  string
		ctx   context.Context
		query string
		want  []int64
	}{
		{"a spotify link", hana, "https://open.spotify.com/intl-ja/track/4uLU6hMCjMI75M1A2tKUQC?si=1", []int64{onSpotify}},
		{"a youtube link", hana, "https://www.youtube.com/watch?v=dQw4w9WgXcQ", []int64{onYouTube}},
		{"a youtube music link", hana, "music.youtube.com/watch?v=dQw4w9WgXcQ&feature=share", []int64{onYouTube}},
		{"someone else's video", hana, "https://youtu.be/aaaaaaaaaaa", []int64{}},
		{"a link to nothing here", hana, "https://youtu.be/bbbbbbbbbbb", []int64{}},
		{"their own video", kaze, "https://youtu.be/aaaaaaaaaaa", []int64{kazes}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, p := pageIDs(t, tt.ctx, repo, page.Request{Query: tt.query}, Filters{})
			if !reflect.DeepEqual(got, tt.want) || p.Matched != len(tt.want) {
				t.Errorf("got %v, %d matched; want %v", got, p.Matched, tt.want)
			}
		})
	}
}

func TestSongPageFiltersPageThroughMatches(t *testing.T) {
	t.Parallel()

	repo := newSQLite(t)
	ctx := t.Context()
	var want []int64
	for i, title := range []string{"一", "二", "三", "四", "五", "六", "七"} {
		artist := "Other"
		if i%2 == 0 {
			artist = "Mine"
		}
		id := addBy(t, ctx, repo, title, artist)
		if artist == "Mine" {
			want = append(want, id)
		}
	}
	for _, sort := range []string{SortAdded, SortTitle, SortArtist} {
		got, last := allPages(t, ctx, repo, page.Request{Sort: sort, Limit: 1}, Filters{Artist: "mine"})
		if len(got) != len(want) || last.Matched != len(want) || last.Total != 7 {
			t.Errorf("by %s: %v, %d of %d; want %d songs of 7", sort, got, last.Matched, last.Total, len(want))
		}
		for _, id := range want {
			if !slices.Contains(got, id) {
				t.Errorf("by %s: %v lacks %d", sort, got, id)
			}
		}
	}

	first, err := ListSongPage(ctx, repo, page.Request{Limit: 1}, Filters{Artist: "mine"})
	if err != nil {
		t.Fatalf("ListSongPage: %v", err)
	}
	_, err = ListSongPage(ctx, repo, page.Request{Limit: 1, Cursor: first.Next}, Filters{Artist: "other"})
	var invalid *fault.InvalidError
	if !errors.As(err, &invalid) || invalid.Field != "cursor" {
		t.Errorf("a cursor with other filters: err = %v, want invalid cursor", err)
	}
}
