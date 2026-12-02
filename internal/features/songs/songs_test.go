package songs

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/morph"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

type fakeRepo struct {
	added        []Song
	songs        map[int64]Song
	deleted      []int64
	tokenSaves   int
	meaningSaves []WordAnalysis
	timeSaves    []timeSave
	cleared      []int64
	replaced     []int64
	sectionSaves int
	pageQueries  []SongQuery
	played       []played
}

type timeSave struct {
	songID int64
	source string
	lines  []LineTimes
}

// SetWordTimes keeps the times on the fake's song, as the database would: found times never replace yours.
func (f *fakeRepo) SetWordTimes(_ context.Context, songID int64, source string, lines []LineTimes) error {
	song, ok := f.songs[songID]
	if !ok {
		return fault.ErrNotFound
	}
	f.timeSaves = append(f.timeSaves, timeSave{songID: songID, source: source, lines: lines})
	for _, lt := range lines {
		for i := range song.Lines {
			if song.Lines[i].Position != lt.Line || (source != TimesByUser && song.Lines[i].TimesBy == TimesByUser) {
				continue
			}
			song.Lines[i].Times, song.Lines[i].TimesBy = lt.Times, source
			if len(lt.Times) == 0 {
				song.Lines[i].TimesBy = ""
			}
		}
	}
	return nil
}

func (f *fakeRepo) SaveSections(_ context.Context, songID int64, sections []Section) error {
	song, ok := f.songs[songID]
	if !ok {
		return fault.ErrNotFound
	}
	song.Sections = sections
	f.songs[songID] = song
	f.sectionSaves++
	return nil
}

func (f *fakeRepo) ReplaceLines(_ context.Context, songID, durationMS int64, fromRomaji bool, lines []Line) error {
	song, ok := f.songs[songID]
	if !ok {
		return fault.ErrNotFound
	}
	song.Lines, song.DurationMS, song.FromRomaji = lines, durationMS, fromRomaji
	f.songs[songID] = song
	f.replaced = append(f.replaced, songID)
	return nil
}

func (f *fakeRepo) ClearWordTimes(_ context.Context, songID int64) error {
	if _, ok := f.songs[songID]; !ok {
		return fault.ErrNotFound
	}
	f.cleared = append(f.cleared, songID)
	return nil
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{songs: map[int64]Song{}}
}

func (f *fakeRepo) AddSong(_ context.Context, song Song) (Song, error) {
	song.ID = int64(len(f.added) + 1)
	f.added = append(f.added, song)
	f.songs[song.ID] = song
	return song, nil
}

func (f *fakeRepo) Songs(context.Context) ([]Summary, error) {
	list := []Summary{}
	for _, s := range f.songs {
		synced := slices.ContainsFunc(s.Lines, func(l Line) bool { return l.StartMS != nil })
		list = append(list, Summary{ID: s.ID, Title: s.Title, Artist: s.Artist, Synced: synced})
	}
	return list, nil
}

// SongPage keeps the query it was asked, for a test to check what the use case made of the request.
func (f *fakeRepo) SongPage(_ context.Context, q SongQuery) (page.Page[Summary], error) {
	f.pageQueries = append(f.pageQueries, q)
	return page.Page[Summary]{Items: []Summary{}}, nil
}

func (f *fakeRepo) SongByID(_ context.Context, id int64) (Song, error) {
	song, ok := f.songs[id]
	if !ok {
		return Song{}, fault.ErrNotFound
	}
	return song, nil
}

func (f *fakeRepo) DeleteSongs(_ context.Context, ids []int64, _, _ time.Time) error {
	f.deleted = append(f.deleted, ids...)
	return nil
}

func (f *fakeRepo) RestoreSongs(context.Context, []int64) error {
	return nil
}

func (f *fakeRepo) SetPlayed(_ context.Context, id int64, line int, at time.Time) error {
	f.played = append(f.played, played{id: id, line: line, at: at})
	return nil
}

func (f *fakeRepo) LastPlayed(context.Context) (*Continue, error) {
	return nil, nil
}

type played struct {
	id   int64
	line int
	at   time.Time
}

func (f *fakeRepo) SetFavourite(_ context.Context, id int64, favourite bool) error {
	song, ok := f.songs[id]
	if !ok {
		return fault.ErrNotFound
	}
	song.Favourite = favourite
	f.songs[id] = song
	return nil
}

func (f *fakeRepo) SaveAnalysis(_ context.Context, songID int64, lines []Line) error {
	f.tokenSaves++
	song, ok := f.songs[songID]
	if !ok {
		return fault.ErrNotFound
	}
	saved := make([]Line, len(song.Lines))
	copy(saved, song.Lines)
	for _, line := range lines {
		for i := range saved {
			if saved[i].Position != line.Position {
				continue
			}
			if saved[i].Tokens == nil {
				saved[i].Tokens = line.Tokens
			}
			if saved[i].Analysis == nil {
				saved[i].Analysis = line.Analysis
			}
		}
	}
	song.Lines = saved
	f.songs[songID] = song
	return nil
}

func (f *fakeRepo) SetSungReading(_ context.Context, songID int64, r SungReading) error {
	song, ok := f.songs[songID]
	if !ok {
		return fault.ErrNotFound
	}
	for i := range song.Lines {
		line := &song.Lines[i]
		if line.Position != r.Line {
			continue
		}
		line.Sung = slices.DeleteFunc(slices.Clone(line.Sung), func(s SungReading) bool { return s.FirstToken == r.FirstToken })
		if r.Reading != "" {
			line.Sung = append(line.Sung, r)
		}
		f.songs[songID] = song
		return nil
	}
	return fault.ErrNotFound
}

func (f *fakeRepo) SaveMeanings(_ context.Context, words []WordAnalysis) error {
	f.meaningSaves = append(f.meaningSaves, words...)
	return nil
}

// noMeanings is the real dictionary adapter with no dictionary.db: grammar points work, meanings aren't installed.
func noMeanings(t *testing.T) Dictionary {
	t.Helper()
	d, err := NewJMdict(nil)
	if err != nil {
		t.Fatalf("NewJMdict: %v", err)
	}
	return d
}

// fakeAnalyzer returns the tokens set for a text, or the whole text as one token without a reading.
type fakeAnalyzer struct {
	tokens map[string][]Token
	// kanji is how ToKanji writes each phrase; a phrase not in it stays as it is.
	kanji map[string]string
	err   error
}

func (f fakeAnalyzer) ToKanji(_ context.Context, phrases []string, _ map[string]morph.Spelling) ([]string, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := make([]string, len(phrases))
	for i, p := range phrases {
		out[i] = p
		if k, ok := f.kanji[p]; ok {
			out[i] = k
		}
	}
	return out, nil
}

func (f fakeAnalyzer) Analyze(_ context.Context, text string) ([]Token, error) {
	if f.err != nil {
		return nil, f.err
	}
	if tokens, ok := f.tokens[text]; ok {
		return tokens, nil
	}
	return []Token{{Surface: text, POS: morph.Noun}}, nil
}

// withoutAnalysis drops what analysis adds to a song's lines, for tests about the rest of it.
func withoutAnalysis(song Song) Song {
	lines := make([]Line, len(song.Lines))
	for i, l := range song.Lines {
		lines[i] = Line{Position: l.Position, Stanza: l.Stanza, Text: l.Text, StartMS: l.StartMS}
	}
	song.Lines = lines
	return song
}

func (f *fakeRepo) AddSavedSong(context.Context, string, string) (int64, bool, error) {
	return 0, false, nil
}

func (f *fakeRepo) SongIDsBySource(_ context.Context, source string, refs []string) (map[string]int64, error) {
	found := map[string]int64{}
	for _, ref := range refs {
		for id, s := range f.songs {
			if s.Source == source && s.SourceRef == ref {
				found[ref] = id
			}
		}
	}
	return found, nil
}

func TestAddSongRejectsBadInput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		in        NewSong
		wantField string
	}{
		{name: "missing title", in: NewSong{Lyrics: "星が光る"}, wantField: "title"},
		{name: "title of only spaces", in: NewSong{Title: " 　 ", Lyrics: "星が光る"}, wantField: "title"},
		{name: "title on two lines", in: NewSong{Title: "星の\n歌", Lyrics: "星が光る"}, wantField: "title"},
		{name: "title too long", in: NewSong{Title: strings.Repeat("歌", 201), Lyrics: "星"}, wantField: "title"},
		{name: "artist too long", in: NewSong{Title: "星の歌", Artist: strings.Repeat("a", 201), Lyrics: "星"},
			wantField: "artist"},
		{name: "missing lyrics", in: NewSong{Title: "星の歌"}, wantField: "lyrics"},
		{name: "lyrics of only blank lines", in: NewSong{Title: "星の歌", Lyrics: "\n  \r\n　\n"}, wantField: "lyrics"},
		{name: "lyrics too long", in: NewSong{Title: "星の歌", Lyrics: strings.Repeat("あ\n", 10001)}, wantField: "lyrics"},
		{name: "one line too long", in: NewSong{Title: "星の歌", Lyrics: "星\n" + strings.Repeat("あ", 501)},
			wantField: "lyrics"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeRepo()
			_, err := AddSong(t.Context(), repo, fakeAnalyzer{}, noMeanings(t), tt.in)

			var invalid *fault.InvalidError
			if !errors.As(err, &invalid) {
				t.Fatalf("err = %v, want *fault.InvalidError", err)
			}
			if got, want := invalid.Field, tt.wantField; got != want {
				t.Errorf("field = %q, want %q", got, want)
			}
			if len(repo.added) != 0 {
				t.Errorf("saved %d songs, want none", len(repo.added))
			}
		})
	}
}

func TestAddSongSplitsLyricsIntoLinesAndStanzas(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		lyrics string
		want   []Line
	}{
		{name: "one verse", lyrics: "夜の空に\n星が光る", want: []Line{
			{Position: 0, Stanza: 0, Text: "夜の空に"},
			{Position: 1, Stanza: 0, Text: "星が光る"},
		}},
		{name: "a blank line starts a new stanza", lyrics: "夜の空に\n\n星が光る", want: []Line{
			{Position: 0, Stanza: 0, Text: "夜の空に"},
			{Position: 1, Stanza: 1, Text: "星が光る"},
		}},
		{name: "several blank lines start only one new stanza", lyrics: "一\n\n\n\n二\n三\n\n四", want: []Line{
			{Position: 0, Stanza: 0, Text: "一"},
			{Position: 1, Stanza: 1, Text: "二"},
			{Position: 2, Stanza: 1, Text: "三"},
			{Position: 3, Stanza: 2, Text: "四"},
		}},
		{name: "blank lines at the start and end are dropped", lyrics: "\n\r\n星\n\n", want: []Line{
			{Position: 0, Stanza: 0, Text: "星"},
		}},
		{name: "spaces at either end of a line are dropped", lyrics: "  夜の 空に　\t\r\n", want: []Line{
			{Position: 0, Stanza: 0, Text: "夜の 空に"},
		}},
		{name: "half-width katakana is made full-width", lyrics: "ﾗｲﾌﾞ", want: []Line{
			{Position: 0, Stanza: 0, Text: "ライブ"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := AddSong(t.Context(), newFakeRepo(), fakeAnalyzer{}, noMeanings(t), NewSong{Title: "星の歌", Lyrics: tt.lyrics})
			if err != nil {
				t.Fatalf("AddSong: %v", err)
			}
			if got := withoutAnalysis(got).Lines; !reflect.DeepEqual(got, tt.want) {
				t.Errorf("lines = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestAddSongCleansTitleAndMarksUserSource(t *testing.T) {
	t.Parallel()

	got, err := AddSong(t.Context(), newFakeRepo(), fakeAnalyzer{}, noMeanings(t), NewSong{Title: "  ﾗｲﾌﾞの歌 ", Artist: " Demo Artist ", Lyrics: "星"})
	if err != nil {
		t.Fatalf("AddSong: %v", err)
	}
	if got.Title != "ライブの歌" || got.Artist != "Demo Artist" || got.Source != SourceUser || got.ID != 1 {
		t.Errorf("song = %+v, want title ライブの歌, artist Demo Artist, source user, ID 1", got)
	}
}

func TestAddSongAllowsNoArtist(t *testing.T) {
	t.Parallel()

	got, err := AddSong(t.Context(), newFakeRepo(), fakeAnalyzer{}, noMeanings(t), NewSong{Title: "春の手紙", Lyrics: "春が来た"})
	if err != nil {
		t.Fatalf("AddSong: %v", err)
	}
	if got.Artist != "" {
		t.Errorf("artist = %q, want empty", got.Artist)
	}
}

func TestGetAndDeleteRejectBadID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		call  func(repo *fakeRepo) error
		field string
	}{
		{name: "get zero", field: "id", call: func(repo *fakeRepo) error {
			_, err := GetSong(t.Context(), repo, fakeAnalyzer{}, noMeanings(t), 0)
			return err
		}},
		{name: "get negative", field: "id", call: func(repo *fakeRepo) error {
			_, err := GetSong(t.Context(), repo, fakeAnalyzer{}, noMeanings(t), -3)
			return err
		}},
		{name: "delete zero", field: "songIds", call: func(repo *fakeRepo) error {
			return DeleteSongs(t.Context(), repo, []int64{3, 0}, time.Now())
		}},
		{name: "delete none", field: "songIds", call: func(repo *fakeRepo) error { return DeleteSongs(t.Context(), repo, nil, time.Now()) }},
		{name: "restore a negative", field: "songIds", call: func(repo *fakeRepo) error { return RestoreSongs(t.Context(), repo, []int64{-1}) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeRepo()
			err := tt.call(repo)

			var invalid *fault.InvalidError
			if !errors.As(err, &invalid) || invalid.Field != tt.field {
				t.Fatalf("err = %v, want invalid %s", err, tt.field)
			}
			if len(repo.deleted) != 0 {
				t.Errorf("deleted %v, want nothing", repo.deleted)
			}
		})
	}
}

func TestGetSongPassesNotFoundThrough(t *testing.T) {
	t.Parallel()

	_, err := GetSong(t.Context(), newFakeRepo(), fakeAnalyzer{}, noMeanings(t), 42)
	if !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("err = %v, want fault.ErrNotFound", err)
	}
}

func TestListSongPageAsksForTheRequestedPage(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	if _, err := ListSongPage(t.Context(), repo, page.Request{}, Filters{}); err != nil {
		t.Fatalf("ListSongPage: %v", err)
	}
	if _, err := ListSongPage(t.Context(), repo, page.Request{Query: " ﾖﾙ ", Sort: SortTitle, Limit: 20}, Filters{}); err != nil {
		t.Fatalf("ListSongPage: %v", err)
	}
	if len(repo.pageQueries) != 2 {
		t.Fatalf("asked %d times, want 2", len(repo.pageQueries))
	}
	if q := repo.pageQueries[0]; q.Sort != SortAdded || q.Limit != 50 || q.Text != "" {
		t.Errorf("defaults = %+v, want newest first, 50 a page, no search", q)
	}
	if q := repo.pageQueries[1]; q.Sort != SortTitle || q.Limit != 20 || q.Text != "ヨル" {
		t.Errorf("query = %+v, want by title, 20 a page, search ヨル", q)
	}
}

func TestListSongPageRefusesAnUnknownSort(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	_, err := ListSongPage(t.Context(), repo, page.Request{Sort: "plays"}, Filters{})
	var invalid *fault.InvalidError
	if !errors.As(err, &invalid) || invalid.Field != "sort" {
		t.Errorf("err = %v, want invalid sort", err)
	}
	if len(repo.pageQueries) != 0 {
		t.Errorf("asked the repository %d times, want none", len(repo.pageQueries))
	}
}

func TestSetPlayed(t *testing.T) {
	t.Parallel()

	now := time.UnixMilli(1_700_000_000_000)
	tests := []struct {
		name  string
		id    int64
		line  int
		field string
	}{
		{name: "a line", id: 3, line: 12},
		{name: "the first line", id: 3, line: 0},
		{name: "no song", id: 0, line: 1, field: "id"},
		{name: "a line before the first", id: 3, line: -1, field: "line"},
		{name: "a line past any song's", id: 3, line: maxLinePosition + 1, field: "line"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := newFakeRepo()
			err := SetPlayed(t.Context(), repo, tt.id, tt.line, now)
			if tt.field == "" {
				want := []played{{id: tt.id, line: tt.line, at: now}}
				if err != nil || !reflect.DeepEqual(repo.played, want) {
					t.Errorf("SetPlayed = %v, saved %+v; want %+v", err, repo.played, want)
				}
				return
			}
			var invalid *fault.InvalidError
			if !errors.As(err, &invalid) || invalid.Field != tt.field || len(repo.played) != 0 {
				t.Errorf("SetPlayed = %v, saved %+v; want invalid %s, nothing saved", err, repo.played, tt.field)
			}
		})
	}
}

func TestSetFavouriteRefusesABadID(t *testing.T) {
	t.Parallel()

	for _, id := range []int64{0, -3} {
		err := SetFavourite(t.Context(), newFakeRepo(), id, true)
		var invalid *fault.InvalidError
		if !errors.As(err, &invalid) || invalid.Field != "id" {
			t.Errorf("SetFavourite(%d) = %v, want invalid id", id, err)
		}
	}
}

func TestListSongPageRefusesBadFilters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		filters Filters
		sort    string
		field   string
	}{
		{name: "unknown progress", filters: Filters{Progress: "done"}, field: "progress"},
		{name: "artist on two lines", filters: Filters{Artist: "a\nb"}, field: "artist"},
		{name: "artist too long", filters: Filters{Artist: strings.Repeat("あ", maxArtistLen+1)}, field: "artist"},
		{name: "negative from", filters: Filters{AddedFrom: -1}, field: "addedFrom"},
		{name: "negative to", filters: Filters{AddedTo: -1}, field: "addedTo"},
		{name: "to before from", filters: Filters{AddedFrom: 2000, AddedTo: 1000}, field: "addedTo"},
		{name: "to at from", filters: Filters{AddedFrom: 2000, AddedTo: 2000}, field: "addedTo"},
		{name: "negative playlist", filters: Filters{Playlist: -1}, field: "playlist"},
		{name: "a playlist's order with no playlist", filters: Filters{}, sort: SortPlaylist, field: "sort"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := newFakeRepo()
			_, err := ListSongPage(t.Context(), repo, page.Request{Sort: tt.sort}, tt.filters)
			var invalid *fault.InvalidError
			if !errors.As(err, &invalid) || invalid.Field != tt.field {
				t.Errorf("err = %v, want invalid %s", err, tt.field)
			}
			if len(repo.pageQueries) != 0 {
				t.Errorf("asked the repository %d times, want none", len(repo.pageQueries))
			}
		})
	}
}

func TestListSongPagePassesCleanFilters(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	in := Filters{Progress: ProgressStudying, Synced: true, Artist: "  ﾖﾙ  ", AddedFrom: 1000, AddedTo: 2000}
	if _, err := ListSongPage(t.Context(), repo, page.Request{Sort: SortArtist}, in); err != nil {
		t.Fatalf("ListSongPage: %v", err)
	}
	want := Filters{Progress: ProgressStudying, Synced: true, Artist: "ヨル", AddedFrom: 1000, AddedTo: 2000}
	if got := repo.pageQueries[0]; got.Filters != want || got.Sort != SortArtist {
		t.Errorf("query = %+v, want filters %+v by artist", got, want)
	}
}

func TestListSongPageReadsALink(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, query, track, video string
	}{
		{name: "spotify", query: "https://open.spotify.com/track/4uLU6hMCjMI75M1A2tKUQC?si=x", track: "4uLU6hMCjMI75M1A2tKUQC"},
		{name: "youtube", query: "https://youtu.be/dQw4w9WgXcQ", video: "dQw4w9WgXcQ"},
		{name: "words", query: "夜に駆ける"},
		{name: "a bare video id is words", query: "dQw4w9WgXcQ"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := newFakeRepo()
			if _, err := ListSongPage(t.Context(), repo, page.Request{Query: tt.query}, Filters{}); err != nil {
				t.Fatalf("ListSongPage: %v", err)
			}
			if q := repo.pageQueries[0]; q.SpotifyTrack != tt.track || q.YouTubeVideo != tt.video {
				t.Errorf("track %q video %q, want %q and %q", q.SpotifyTrack, q.YouTubeVideo, tt.track, tt.video)
			}
		})
	}
}

func TestListSongPageCursorBelongsToItsFilters(t *testing.T) {
	t.Parallel()

	q, err := songList.Parse(page.Request{}, Filters{Synced: true}.scope())
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	cursor := q.Next(page.Position{Number: 5, ID: 5})
	repo := newFakeRepo()
	_, err = ListSongPage(t.Context(), repo, page.Request{Cursor: cursor}, Filters{})
	var invalid *fault.InvalidError
	if !errors.As(err, &invalid) || invalid.Field != "cursor" {
		t.Errorf("err = %v, want invalid cursor", err)
	}
	if _, err := ListSongPage(t.Context(), repo, page.Request{Cursor: cursor}, Filters{Synced: true}); err != nil {
		t.Errorf("with its own filters: %v", err)
	}
}
