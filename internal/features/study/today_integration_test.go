//go:build integration

package study

import (
	"reflect"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/page"
	"github.com/JasonPKnoll/utanabi/internal/identity"
)

func TestDueWordsIsTheWordsListsDueCount(t *testing.T) {
	t.Parallel()

	repo := newWordsRepo(t)
	got, err := repo.DueWords(t.Context(), wordsGoal, wordsNow)
	if err != nil {
		t.Fatalf("DueWords: %v", err)
	}
	listed := wordPage(t, repo, page.Request{}, WordFilters{}).Counts.Due
	if got != 3 || got != listed {
		t.Errorf("DueWords = %d, words list's due = %d, want both 3: 光る and 星 learning, 心 due for review", got,
			listed)
	}
}

func TestDueWordsAreTheCallersOwn(t *testing.T) {
	t.Parallel()

	repo := newWordsRepo(t)
	someone := identity.Into(t.Context(), identity.User{ID: 5, Name: "kaze"})
	repo.owners = identity.Accounts()
	got, err := repo.DueWords(someone, wordsGoal, wordsNow)
	if err != nil {
		t.Fatalf("DueWords: %v", err)
	}
	if got != 0 {
		t.Errorf("DueWords for someone else = %d, want 0: the cards are the device's", got)
	}
}

func TestDueCardsLongestDueFirstWithTheirLines(t *testing.T) {
	t.Parallel()

	repo := newWordsRepo(t)
	got, err := repo.DueCards(t.Context(), wordsGoal, wordsNow, 10)
	if err != nil {
		t.Fatalf("DueCards: %v", err)
	}
	type card struct {
		id     int64
		label  string
		streak int
		line   int64
		song   int64
		title  string
		word   string
		tokens int
	}
	var cards []card
	for _, c := range got {
		cards = append(cards, card{c.Card.ID, c.Card.Label, c.Card.Progress.Streak, c.Word.LineID, c.SongID, c.Title,
			c.Word.WordText, len(c.Tokens)})
	}
	// 星 came due 5 days ago, 心 a day ago, 光る 3 hours ago. 星's songs have left the library, so its line is the one
	// its card was made from; 心 is first sung in song 1.
	want := []card{
		{id: 6, label: "星", streak: 2, line: 30, song: 3, title: "消えた歌", word: "星", tokens: 1},
		{id: 2, label: "心", streak: 3, line: 11, song: 1, title: "星の歌", word: "心", tokens: 1},
		{id: 1, label: "光る", streak: 1, line: 10, song: 1, title: "星の歌", word: "光る", tokens: 1},
	}
	if !reflect.DeepEqual(cards, want) {
		t.Errorf("DueCards = %+v, want %+v", cards, want)
	}
	if !got[1].Card.Progress.ReviewedAt.Equal(wordsNow.Add(-48 * time.Hour)) {
		t.Errorf("心 reviewed at %v, want two days before now", got[1].Card.Progress.ReviewedAt)
	}
	if got[1].Card.LabelReading != "こころ" || got[1].Word.EntryID != 1002 {
		t.Errorf("心 = %+v, want its reading and entry", got[1])
	}
}

func TestDueCardsStopsAtTheLimit(t *testing.T) {
	t.Parallel()

	got, err := newWordsRepo(t).DueCards(t.Context(), wordsGoal, wordsNow, 1)
	if err != nil {
		t.Fatalf("DueCards: %v", err)
	}
	if len(got) != 1 || got[0].Card.Label != "星" {
		t.Errorf("DueCards(limit 1) = %+v, want 星 alone", got)
	}
}

func TestStudiedSongsMostRecentFirst(t *testing.T) {
	t.Parallel()

	repo := newWordsRepo(t)
	got, studying, err := repo.StudiedSongs(t.Context(), wordsGoal, wordsNow, 5)
	if err != nil {
		t.Fatalf("StudiedSongs: %v", err)
	}
	// Song 1 was last studied an hour ago (静か), song 2 two days ago (心, sung in both); song 3 has left the library.
	// 静か, learned with a streak one past the goal, comes back 3 days after its answer an hour ago.
	want := []StudiedSong{
		{SongID: 1, Title: "星の歌", Words: 4, WordsLearned: 2, WordsDue: 2,
			NextDueAt: wordsNow.Add(-time.Hour + 3*24*time.Hour).UnixMilli()},
		{SongID: 2, Title: "空の歌", Words: 2, WordsLearned: 1, WordsDue: 1},
	}
	if !reflect.DeepEqual(got, want) || studying != 2 {
		t.Errorf("StudiedSongs = %+v, %d, want %+v, 2", got, studying, want)
	}

	top, studying, err := repo.StudiedSongs(t.Context(), wordsGoal, wordsNow, 1)
	if err != nil {
		t.Fatalf("StudiedSongs(limit 1): %v", err)
	}
	if len(top) != 1 || top[0].SongID != 1 || studying != 2 {
		t.Errorf("StudiedSongs(limit 1) = %+v, %d, want song 1 of 2", top, studying)
	}
}

func TestStudiedSongsCountsLinesAndPins(t *testing.T) {
	t.Parallel()

	repo := newWordsRepo(t)
	db := repo.db.Querier()
	// Song 2's own line card answered just now, and nothing else new: song 2 is now the most recently studied.
	_, err := db.ExecContext(t.Context(), `
		INSERT INTO cards (id, kind, owner, line_id, label, created_at) VALUES (20, 'line', 0, 21, '空', 1);
		INSERT INTO card_progress (card_id, streak, right_count, wrong_count, reviewed_at) VALUES (20, 1, 1, 0, ?);`,
		wordsNow.UnixMilli())
	if err != nil {
		t.Fatalf("answer a line card: %v", err)
	}
	got, _, err := repo.StudiedSongs(t.Context(), wordsGoal, wordsNow, 5)
	if err != nil {
		t.Fatalf("StudiedSongs: %v", err)
	}
	if len(got) != 2 || got[0].SongID != 2 {
		t.Errorf("StudiedSongs = %+v, want song 2 first, its line just practised", got)
	}
}

func TestStudiedSongsNoneStudied(t *testing.T) {
	t.Parallel()

	repo := newWordsRepo(t)
	if _, err := repo.db.Querier().ExecContext(t.Context(), `DELETE FROM card_progress`); err != nil {
		t.Fatalf("clear progress: %v", err)
	}
	got, studying, err := repo.StudiedSongs(t.Context(), wordsGoal, wordsNow, 5)
	if err != nil {
		t.Fatalf("StudiedSongs: %v", err)
	}
	if len(got) != 0 || studying != 0 {
		t.Errorf("StudiedSongs = %+v, %d, want none", got, studying)
	}
}

func TestTodaysReviewOnTheDatabase(t *testing.T) {
	t.Parallel()

	got, err := TodaysReview(t.Context(), newWordsRepo(t), wordsDict, wordsGoal, wordsNow)
	if err != nil {
		t.Fatalf("TodaysReview: %v", err)
	}
	if got.WordsDue != 3 || len(got.Cards) != 3 || got.PinsDue != 0 {
		t.Fatalf("review = %d of %d words due, %d pins, want 3 of 3 and none", len(got.Cards), got.WordsDue,
			got.PinsDue)
	}
	heart := got.Cards[1]
	if heart.Card.Meaning != "heart; mind" || heart.Card.Line != "心" ||
		!reflect.DeepEqual(heart.Ruby, []RubyPart{{Text: "心", Reading: "こころ"}}) {
		t.Errorf("心 = %+v, want its meaning, its line, and furigana", heart)
	}
}
