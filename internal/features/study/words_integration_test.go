//go:build integration

package study

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
	"github.com/JasonPKnoll/utanabi/internal/identity"
	"github.com/JasonPKnoll/utanabi/internal/store"
	"github.com/JasonPKnoll/utanabi/internal/store/storetest"
)

// Two songs in the library and one deleted from it, each line one word: 光る (a verb), 心 (in both songs), 静か (a
// na-adjective, which the analyzer calls a noun), ゆっくり (an adverb), and 空's second meaning; then 星, practised in
// the song since deleted, and 夢, in it but never practised. Song 4 is in no one's library.
const wordsFixture = `
INSERT INTO songs (id, title, source, created_at, updated_at) VALUES
    (1, '星の歌', 'user', 1, 1), (2, '空の歌', 'user', 1, 1), (3, '消えた歌', 'user', 1, 1), (4, '誰かの歌', 'user', 1, 1);
INSERT INTO library_songs (owner, song_id, added_at, deleted_at) VALUES (0, 1, 1, NULL), (0, 2, 1, NULL), (0, 3, 1, 5);
INSERT INTO lyric_lines (id, song_id, position, stanza, text) VALUES
    (10, 1, 0, 0, '光る'), (11, 1, 1, 0, '心'), (12, 1, 2, 0, '静か'), (13, 1, 3, 0, 'ゆっくり'),
    (20, 2, 0, 0, '心'), (21, 2, 1, 0, '空'),
    (30, 3, 0, 0, '星'), (31, 3, 1, 0, '夢'),
    (40, 4, 0, 0, '海');
INSERT INTO line_tokens (line_id, position, surface, reading, pos) VALUES
    (10, 0, '光る', 'ひかる', 'verb'), (11, 0, '心', 'こころ', 'noun'), (12, 0, '静か', 'しずか', 'noun'),
    (13, 0, 'ゆっくり', 'ゆっくり', 'adverb'), (20, 0, '心', 'こころ', 'noun'), (21, 0, '空', 'そら', 'noun'),
    (30, 0, '星', 'ほし', 'noun'), (31, 0, '夢', 'ゆめ', 'noun'), (40, 0, '海', 'うみ', 'noun');
INSERT INTO line_words (line_id, first_token, last_token, kind, lemma, lemma_reading, conj_class, entry_id, sense_index) VALUES
    (10, 0, 0, 'content', '光る', 'ひかる', 'v5r', 1001, 0),
    (11, 0, 0, 'content', '心', 'こころ', NULL, 1002, 0),
    (12, 0, 0, 'content', '静か', 'しずか', 'adj-na', 1003, 0),
    (13, 0, 0, 'content', 'ゆっくり', 'ゆっくり', NULL, 1004, 0),
    (20, 0, 0, 'content', '心', 'こころ', NULL, 1002, 0),
    (21, 0, 0, 'content', '空', 'そら', NULL, 1005, 1),
    (30, 0, 0, 'content', '星', 'ほし', NULL, 1006, 0),
    (31, 0, 0, 'content', '夢', 'ゆめ', NULL, 1007, 0),
    (40, 0, 0, 'content', '海', 'うみ', NULL, 1008, 0);
INSERT INTO cards (id, kind, owner, entry_id, sense_index, context_line_id, label, label_reading, created_at) VALUES
    (1, 'word', 0, 1001, 0, 10, '光る', 'ひかる', 1),
    (2, 'word', 0, 1002, 0, 11, '心', 'こころ', 1),
    (3, 'word', 0, 1003, 0, 12, '静か', 'しずか', 1),
    (5, 'word', 0, 1005, 1, 21, '空', 'そら', 1),
    (6, 'word', 0, 1006, 0, 30, '星', 'ほし', 1),
    (7, 'word', 0, 1007, 0, 31, '夢', 'ゆめ', 1);
`

// wordsNow is when the fixture's words are read. With a goal of 3: 光る is learning, answered 3 hours ago; 心 was
// learned 2 days ago and came due a day later; 静か was learned an hour ago, due in 3 days; 星 is learning, last
// answered 5 days ago; ゆっくり, 空 (its card never answered), and 夢's card aside, nothing else has progress.
var wordsNow = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

const wordsGoal = 3

func newWordsRepo(t *testing.T) *SQLite {
	t.Helper()
	db := storetest.New(t)
	if err := db.Migrate(t.Context(), store.Migrations()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if _, err := db.Querier().ExecContext(t.Context(), wordsFixture); err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	progress := []struct {
		card   int64
		streak int
		ago    time.Duration
	}{
		{card: 1, streak: 1, ago: 3 * time.Hour},
		{card: 2, streak: 3, ago: 48 * time.Hour},
		{card: 3, streak: 4, ago: time.Hour},
		{card: 6, streak: 2, ago: 5 * 24 * time.Hour},
	}
	for _, p := range progress {
		_, err := db.Querier().ExecContext(t.Context(), `INSERT INTO card_progress
			(card_id, streak, right_count, wrong_count, reviewed_at) VALUES (?, ?, ?, 1, ?)`,
			p.card, p.streak, p.streak, wordsNow.Add(-p.ago).UnixMilli())
		if err != nil {
			t.Fatalf("add progress: %v", err)
		}
	}
	return NewSQLite(db, identity.OnDevice())
}

func wordPage(t *testing.T, repo *SQLite, req page.Request, filters WordFilters) WordPage {
	t.Helper()
	p, err := ListWordPage(t.Context(), repo, wordsDict, req, filters, wordsGoal, wordsNow)
	if err != nil {
		t.Fatalf("ListWordPage(%+v, %+v): %v", req, filters, err)
	}
	return p
}

func labels(words []ListedWord) []string {
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = w.Label
	}
	return out
}

// allWords pages through every word for req and filters, a word at a time, and returns their labels in order.
func allWords(t *testing.T, repo *SQLite, req page.Request, filters WordFilters) []string {
	t.Helper()
	req.Limit = 1
	var got []string
	for range 20 {
		p := wordPage(t, repo, req, filters)
		got = append(got, labels(p.Items)...)
		if p.Next == "" {
			return got
		}
		req.Cursor = p.Next
	}
	t.Fatalf("still more words after 20 pages: %v", got)
	return nil
}

var wordsDict = fakeDict{entries: []Entry{
	{ID: 1001, Senses: []Sense{{Index: 0, Glosses: []string{"to shine"}}}},
	{ID: 1002, Senses: []Sense{{Index: 0, Glosses: []string{"heart", "mind"}}}},
	{ID: 1005, Senses: []Sense{{Index: 0, Glosses: []string{"sky"}}, {Index: 1, Glosses: []string{"empty"}}}},
}}

func TestWordPageCountsByStatus(t *testing.T) {
	t.Parallel()

	p := wordPage(t, newWordsRepo(t), page.Request{}, WordFilters{})
	if p.Total != 6 || p.Matched != 6 {
		t.Errorf("total %d, matched %d, want 6 and 6: five words in the library and 星, practised", p.Total, p.Matched)
	}
	want := WordCounts{New: 2, Learning: 2, Learned: 2, Due: 3}
	if p.Counts != want {
		t.Errorf("counts = %+v, want %+v", p.Counts, want)
	}
}

func TestWordPageDueFirstThroughPages(t *testing.T) {
	t.Parallel()

	got := allWords(t, newWordsRepo(t), page.Request{}, WordFilters{})
	want := []string{"星", "心", "光る", "静か", "ゆっくり", "空"}
	if !slices.Equal(got, want) {
		t.Errorf("due first = %v, want %v: due longest ago, then the next due, then new words", got, want)
	}
}

func TestWordPageByReading(t *testing.T) {
	t.Parallel()

	got := allWords(t, newWordsRepo(t), page.Request{Sort: WordSortWord}, WordFilters{})
	want := []string{"心", "静か", "空", "光る", "星", "ゆっくり"}
	if !slices.Equal(got, want) {
		t.Errorf("by reading = %v, want %v, in kana order", got, want)
	}
}

func TestWordPageItems(t *testing.T) {
	t.Parallel()

	p := wordPage(t, newWordsRepo(t), page.Request{Sort: WordSortWord, Limit: 2}, WordFilters{})
	heart := p.Items[0]
	if heart.Key != 1002*senseSpan || heart.EntryID != 1002 || heart.CardID != 2 || heart.Reading != "こころ" ||
		heart.Meaning != "heart; mind" || heart.PartOfSpeech != PartNoun || heart.Status != StatusLearned {
		t.Errorf("心 = %+v, want its card, reading, meaning, noun, and learned", heart)
	}
	if !heart.Progress.Learned || !heart.Progress.Due || heart.Progress.Streak != 3 ||
		heart.Progress.DueAt != wordsNow.Add(-24*time.Hour).UnixMilli() {
		t.Errorf("心 progress = %+v, want learned and due since a day ago", heart.Progress)
	}
	quiet := p.Items[1]
	if quiet.Progress.Due || quiet.Progress.DueAt != wordsNow.Add(-time.Hour+72*time.Hour).UnixMilli() {
		t.Errorf("静か progress = %+v, want due 3 days after it was learned", quiet.Progress)
	}
	if p.Next == "" || p.Matched != 6 {
		t.Errorf("next %q, matched %d, want more to come of 6", p.Next, p.Matched)
	}
}

func TestWordPageNewWordWithoutACard(t *testing.T) {
	t.Parallel()

	p := wordPage(t, newWordsRepo(t), page.Request{Query: "ゆっくり"}, WordFilters{})
	if len(p.Items) != 1 {
		t.Fatalf("items = %v, want ゆっくり", labels(p.Items))
	}
	w := p.Items[0]
	if w.CardID != 0 || w.Status != StatusNew || w.PartOfSpeech != PartAdverb || w.Progress.Due || w.Meaning != "" {
		t.Errorf("ゆっくり = %+v, want new, no card, an adverb, not due, and no meaning in the dictionary", w)
	}
}

func TestWordPageStatusFilters(t *testing.T) {
	t.Parallel()

	repo := newWordsRepo(t)
	tests := []struct {
		status string
		want   []string
	}{
		{status: StatusNew, want: []string{"ゆっくり", "空"}},
		{status: StatusLearning, want: []string{"星", "光る"}},
		{status: StatusLearned, want: []string{"心", "静か"}},
		{status: StatusDue, want: []string{"星", "心", "光る"}},
	}
	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			t.Parallel()

			got := allWords(t, repo, page.Request{}, WordFilters{Status: tt.status})
			if !slices.Equal(got, tt.want) {
				t.Errorf("%s = %v, want %v", tt.status, got, tt.want)
			}
			p := wordPage(t, repo, page.Request{}, WordFilters{Status: tt.status})
			if p.Total != 6 || p.Matched != len(tt.want) || p.Counts.Due != 3 {
				t.Errorf("total %d, matched %d, counts %+v: want 6, %d, and the counts unfiltered by status",
					p.Total, p.Matched, p.Counts, len(tt.want))
			}
		})
	}
}

func TestWordPageSearch(t *testing.T) {
	t.Parallel()

	repo := newWordsRepo(t)
	tests := []struct {
		name  string
		query string
		want  []string
	}{
		{name: "the word", query: "心", want: []string{"心"}},
		{name: "its reading", query: "ひか", want: []string{"光る"}},
		{name: "its reading in katakana", query: "ヒカル", want: []string{"光る"}},
		{name: "its reading in romaji", query: "hikaru", want: []string{"光る"}},
		{name: "its meaning", query: "heart", want: []string{"心"}},
		{name: "the meaning it has in the songs only", query: "sky", want: nil},
		{name: "another meaning of a word in the songs", query: "empty", want: []string{"空"}},
		{name: "a percent sign is only itself", query: "%", want: nil},
		{name: "an underscore is only itself", query: "_", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := wordPage(t, repo, page.Request{Query: tt.query}, WordFilters{})
			if got := labels(p.Items); !slices.Equal(got, tt.want) && (len(got) != 0 || len(tt.want) != 0) {
				t.Errorf("search %q = %v, want %v", tt.query, got, tt.want)
			}
			if p.Total != 6 || p.Matched != len(tt.want) {
				t.Errorf("total %d, matched %d, want 6 and %d", p.Total, p.Matched, len(tt.want))
			}
		})
	}
}

func TestWordPageSearchWithoutTheDictionary(t *testing.T) {
	t.Parallel()

	p, err := ListWordPage(t.Context(), newWordsRepo(t), fakeDict{err: ErrNoMeanings}, page.Request{Query: "こころ"},
		WordFilters{}, wordsGoal, wordsNow)
	if err != nil {
		t.Fatalf("ListWordPage: %v", err)
	}
	if got := labels(p.Items); !slices.Equal(got, []string{"心"}) || p.Items[0].Meaning != "" {
		t.Errorf("search without meanings = %+v, want 心 with no meaning", p.Items)
	}
}

func TestWordPageOfASong(t *testing.T) {
	t.Parallel()

	repo := newWordsRepo(t)
	p := wordPage(t, repo, page.Request{}, WordFilters{SongID: 2})
	if got := labels(p.Items); !slices.Equal(got, []string{"心", "空"}) {
		t.Errorf("song 2's words = %v, want 心 and 空", got)
	}
	if want := (WordCounts{New: 1, Learned: 1, Due: 1}); p.Counts != want || p.Total != 6 || p.Matched != 2 {
		t.Errorf("counts %+v, total %d, matched %d, want %+v of the song's words, 6, and 2", p.Counts, p.Total,
			p.Matched, want)
	}

	for _, song := range []int64{3, 4, 99} {
		_, err := ListWordPage(t.Context(), repo, wordsDict, page.Request{}, WordFilters{SongID: song}, wordsGoal,
			wordsNow)
		if !errors.Is(err, fault.ErrNotFound) {
			t.Errorf("song %d's words: err = %v, want not found, as it isn't in the library", song, err)
		}
	}
}

func TestWordPageByPartOfSpeech(t *testing.T) {
	t.Parallel()

	repo := newWordsRepo(t)
	tests := []struct {
		part string
		want []string
	}{
		{part: PartVerb, want: []string{"光る"}},
		{part: PartAdjective, want: []string{"静か"}},
		{part: PartAdverb, want: []string{"ゆっくり"}},
		{part: PartNoun, want: []string{"星", "心", "空"}},
		{part: PartOther, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.part, func(t *testing.T) {
			t.Parallel()

			got := allWords(t, repo, page.Request{}, WordFilters{PartOfSpeech: tt.part})
			if !slices.Equal(got, tt.want) {
				t.Errorf("%s = %v, want %v", tt.part, got, tt.want)
			}
		})
	}
}

func TestWordPageCursorKeepsToItsFilters(t *testing.T) {
	t.Parallel()

	repo := newWordsRepo(t)
	p := wordPage(t, repo, page.Request{Limit: 1}, WordFilters{Status: StatusDue})
	_, err := ListWordPage(t.Context(), repo, wordsDict, page.Request{Limit: 1, Cursor: p.Next},
		WordFilters{Status: StatusNew}, wordsGoal, wordsNow)
	var invalid *fault.InvalidError
	if !errors.As(err, &invalid) || invalid.Field != "cursor" {
		t.Errorf("cursor with another filter: err = %v, want an invalid cursor", err)
	}
}

func TestWordEntries(t *testing.T) {
	t.Parallel()

	repo := newWordsRepo(t)
	all, err := repo.WordEntries(t.Context(), 0)
	if err != nil {
		t.Fatalf("WordEntries: %v", err)
	}
	if want := []int64{1001, 1002, 1003, 1004, 1005, 1006}; !slices.Equal(all, want) {
		t.Errorf("WordEntries = %v, want %v", all, want)
	}
	song, err := repo.WordEntries(t.Context(), 2)
	if err != nil {
		t.Fatalf("WordEntries(2): %v", err)
	}
	if want := []int64{1002, 1005}; !slices.Equal(song, want) {
		t.Errorf("WordEntries(2) = %v, want %v", song, want)
	}
}

func TestWordsAreTheirOwnersOnly(t *testing.T) {
	t.Parallel()

	db := storetest.New(t)
	if err := db.Migrate(t.Context(), store.Migrations()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if _, err := db.Querier().ExecContext(t.Context(), `
		INSERT INTO users (id, handle, name, created_at) VALUES (1, randomblob(32), 'hana', 1), (2, randomblob(32), 'kaze', 1);
		INSERT INTO songs (id, title, source, created_at, updated_at) VALUES (1, '星の歌', 'user', 1, 1);
		INSERT INTO library_songs (owner, song_id, added_at) VALUES (1, 1, 1);
		INSERT INTO lyric_lines (id, song_id, position, stanza, text) VALUES (10, 1, 0, 0, '光る');
		INSERT INTO line_tokens (line_id, position, surface, reading, pos) VALUES (10, 0, '光る', 'ひかる', 'verb');
		INSERT INTO line_words (line_id, first_token, last_token, kind, lemma, lemma_reading, entry_id, sense_index)
			VALUES (10, 0, 0, 'content', '光る', 'ひかる', 1001, 0);
		INSERT INTO cards (id, kind, owner, entry_id, sense_index, context_line_id, label, created_at)
			VALUES (1, 'word', 1, 1001, 0, 10, '光る', 1);
		INSERT INTO card_progress (card_id, streak, right_count, wrong_count, reviewed_at) VALUES (1, 1, 1, 0, 1);`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	repo := NewSQLite(db, identity.Accounts())
	hana := identity.Into(t.Context(), identity.User{ID: 1, Name: "hana"})
	kaze := identity.Into(t.Context(), identity.User{ID: 2, Name: "kaze"})

	mine, err := ListWordPage(hana, repo, wordsDict, page.Request{}, WordFilters{}, wordsGoal, wordsNow)
	if err != nil || mine.Total != 1 || mine.Items[0].CardID != 1 || mine.Counts.Learning != 1 {
		t.Errorf("hana's words = %+v, %v, want 光る, learning", mine, err)
	}
	theirs, err := ListWordPage(kaze, repo, wordsDict, page.Request{Query: "shine"}, WordFilters{}, wordsGoal,
		wordsNow)
	if err != nil || theirs.Total != 0 || len(theirs.Items) != 0 {
		t.Errorf("kaze's words = %+v, %v, want none", theirs, err)
	}
	if _, err := ListWordPage(kaze, repo, wordsDict, page.Request{}, WordFilters{SongID: 1}, wordsGoal,
		wordsNow); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("kaze's words of hana's song: err = %v, want not found", err)
	}
}
