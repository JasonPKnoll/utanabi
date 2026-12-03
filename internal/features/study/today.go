package study

import (
	"context"
	"errors"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

// Learn's today, across every song: what's due now, the review that goes over it, and the songs you're studying.
// Today's review is the word cards due (those being learned, and those learned whose review has come; a word never
// answered is new, not due) and then the pinned lines due, the same cards and lines each song's quiz and the Pinned
// lines screen ask, so an answer in one counts in all.

// DueCount is what's due to study now: word cards to review and pinned lines to practise.
type DueCount struct {
	Words int `json:"words"`
	Pins  int `json:"pins"`
}

// Overview is Learn's summary: your words by status, your pinned lines, the songs you're studying, the most recently
// studied first, with how many you're studying in all, and the words you learned each week of the last few, oldest
// first, this week last.
type Overview struct {
	Words    WordCounts    `json:"words"`
	Pins     PinCount      `json:"pins"`
	Songs    []StudiedSong `json:"songs"`
	Studying int           `json:"studying"`
	Weeks    []WeekCount   `json:"weeks"`
}

// StudiedSong is a song in your library you're studying, as the songs list's Studying filter has it: you've answered
// a card for one of its words or lines, or practised a line pinned from it. Words are its word meanings the dictionary
// has, as its deck counts them, with how many you've learned and how many are due now. NextDueAt is when the next of
// its words comes up for review (Unix milliseconds) when one is learned and not due yet, else 0.
type StudiedSong struct {
	SongID       int64  `json:"songId"`
	Title        string `json:"title"`
	Artist       string `json:"artist"`
	Words        int    `json:"words"`
	WordsLearned int    `json:"wordsLearned"`
	WordsDue     int    `json:"wordsDue"`
	NextDueAt    int64  `json:"nextDueAt"`
}

// Review is today's review: the word cards due, the longest due first, as many as one sitting takes, with how many
// are due in all, and how many pinned lines are due to practise after them. Goal is how many right answers in a row
// learn a card; Installed is false without the dictionary, when the cards have no meanings to ask for.
type Review struct {
	Goal      int          `json:"goal"`
	Installed bool         `json:"installed"`
	Cards     []ReviewCard `json:"cards"`
	WordsDue  int          `json:"wordsDue"`
	PinsDue   int          `json:"pinsDue"`
}

// ReviewCard is a word card in today's review, with the song its line is from and the line's furigana. A word whose
// every line has gone has no line, song, or furigana.
type ReviewCard struct {
	Card   Card       `json:"card"`
	SongID int64      `json:"songId"`
	Title  string     `json:"title"`
	Ruby   []RubyPart `json:"ruby"`
}

// DueCard is a word card due now, as saved, with a line it's sung in (its first in the library, or for a word whose
// songs have left it, the line its card was made from), that line's song and tokens.
type DueCard struct {
	Card   StoredCard
	Word   SongWord
	SongID int64
	Title  string
	Tokens []SpanToken
}

// TodayRepository reads what's due across the caller's songs, and the songs they're studying.
type TodayRepository interface {
	// DueWords counts the caller's word cards due now, as the words list counts them.
	DueWords(ctx context.Context, goal int, now time.Time) (int, error)
	// DueCards returns up to limit of the caller's word cards due now, the longest due first.
	DueCards(ctx context.Context, goal int, now time.Time, limit int) ([]DueCard, error)
	// StudiedSongs returns up to limit of the songs in the caller's library they're studying, the most recently
	// studied first, and how many they're studying in all.
	StudiedSongs(ctx context.Context, goal int, now time.Time, limit int) ([]StudiedSong, int, error)
}

// reviewLimit is the most word cards a review reads at once: ten sessions of ten.
const reviewLimit = 100

// overviewSongs is how many of the songs you're studying Learn shows, and overviewWeeks how many weeks of words
// learned.
const (
	overviewSongs = 5
	overviewWeeks = 8
)

// CountDue says how many word cards and pinned lines are due now.
func CountDue(ctx context.Context, repo TodayRepository, pins PhraseRepository, goal int, now time.Time) (
	DueCount, error,
) {
	words, err := repo.DueWords(ctx, goal, now)
	if err != nil {
		return DueCount{}, err
	}
	p, err := CountPins(ctx, pins, goal, now)
	if err != nil {
		return DueCount{}, err
	}
	return DueCount{Words: words, Pins: p.Due}, nil
}

// OverviewRepository is what Learn's summary reads.
type OverviewRepository interface {
	TodayRepository
	WordRepository
	PhraseRepository
	DayRepository
}

// ReviewRepository is what today's review reads.
type ReviewRepository interface {
	TodayRepository
	PhraseRepository
}

// LearnOverview returns Learn's summary: your words counted by status, your pinned lines, the songs you're studying,
// and the words you learned each week.
func LearnOverview(ctx context.Context, repo OverviewRepository, goal int, now time.Time) (Overview, error) {
	q, err := wordList.Parse(page.Request{Limit: 1}, WordFilters{}.scope())
	if err != nil {
		return Overview{}, err
	}
	words, err := repo.WordPage(ctx, WordQuery{Query: q, Goal: goal, Now: now})
	if err != nil {
		return Overview{}, err
	}
	pins, err := CountPins(ctx, repo, goal, now)
	if err != nil {
		return Overview{}, err
	}
	songs, studying, err := repo.StudiedSongs(ctx, goal, now, overviewSongs)
	if err != nil {
		return Overview{}, err
	}
	if songs == nil {
		songs = []StudiedSong{}
	}
	settings, err := repo.DaySettings(ctx)
	if err != nil {
		return Overview{}, err
	}
	days, err := repo.StudyDays(ctx)
	if err != nil {
		return Overview{}, err
	}
	weeks := learnedWeeks(today(settings, now).Date, days, overviewWeeks)
	return Overview{Words: words.Counts, Pins: pins, Songs: songs, Studying: studying, Weeks: weeks}, nil
}

// TodaysReview returns the word cards due now, the longest due first, ready to ask, with what else is due.
func TodaysReview(ctx context.Context, repo ReviewRepository, dict Dictionary, goal int, now time.Time) (
	Review, error,
) {
	due, err := CountDue(ctx, repo, repo, goal, now)
	if err != nil {
		return Review{}, err
	}
	stored, err := repo.DueCards(ctx, goal, now, reviewLimit)
	if err != nil {
		return Review{}, err
	}
	review := Review{Goal: goal, Installed: true, Cards: []ReviewCard{}, WordsDue: due.Words, PinsDue: due.Pins}

	ids := make([]int64, 0, len(stored))
	for _, c := range stored {
		if !slices.Contains(ids, c.Card.EntryID) {
			ids = append(ids, c.Card.EntryID)
		}
	}
	found, err := dict.Entries(ctx, ids)
	if errors.Is(err, ErrNoMeanings) {
		review.Installed = false
	} else if err != nil {
		return Review{}, err
	}
	byID := make(map[int64]Entry, len(found))
	for _, e := range found {
		byID[e.ID] = e
	}

	for _, c := range stored {
		card := newCard(c.Card, c.Word, byID[c.Card.EntryID])
		card.Progress = schedule(card.Progress, goal, now)
		line := SpanLine{Text: c.Word.LineText, Tokens: c.Tokens}
		ruby := lineRuby(line, 0, utf8.RuneCountInString(line.Text))
		if ruby == nil {
			ruby = []RubyPart{}
		}
		review.Cards = append(review.Cards, ReviewCard{Card: card, SongID: c.SongID, Title: c.Title, Ruby: ruby})
	}
	return review, nil
}
