package study

import (
	"context"
	"reflect"
	"testing"
	"time"
)

// fakeToday is what's due in memory, over the words, pins, and days fakes.
type fakeToday struct {
	*fakeWords
	*fakePins
	*fakeDays
	due      int
	cards    []DueCard
	songs    []StudiedSong
	studying int
	limits   []int
}

func (f *fakeToday) DueWords(context.Context, int, time.Time) (int, error) { return f.due, nil }

func (f *fakeToday) DueCards(_ context.Context, _ int, _ time.Time, limit int) ([]DueCard, error) {
	f.limits = append(f.limits, limit)
	return f.cards, nil
}

func (f *fakeToday) StudiedSongs(_ context.Context, _ int, _ time.Time, limit int) ([]StudiedSong, int, error) {
	f.limits = append(f.limits, limit)
	return f.songs, f.studying, nil
}

var todayNow = time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)

// pinsDueOne is two pinned lines: one learned and not due yet, one still being learned, so due.
func pinsDueOne() *fakePins {
	return &fakePins{stored: []StoredPhrase{
		{ID: 1, Progress: Progress{Streak: 3, ReviewedAt: todayNow.Add(-time.Hour)}},
		{ID: 2, Progress: Progress{Streak: 1, ReviewedAt: todayNow.Add(-time.Hour)}},
	}}
}

func TestTodaysReviewAsksTheDueCardsWithTheirLines(t *testing.T) {
	t.Parallel()

	repo := &fakeToday{fakeWords: &fakeWords{}, fakePins: pinsDueOne(), due: 12, cards: []DueCard{{
		Card: StoredCard{ID: 7, EntryID: 1001, SenseIndex: 0, Label: "光る", LabelReading: "ひかる",
			Progress: Progress{Streak: 1, Right: 1, ReviewedAt: todayNow.Add(-time.Hour)}},
		Word: SongWord{EntryID: 1001, Lemma: "光る", LineID: 10, LinePosition: 4, LineText: "星が光る",
			WordStart: 2, WordText: "光る"},
		SongID: 3, Title: "星の歌",
		Tokens: []SpanToken{{Surface: "星", Reading: "ほし"}, {Surface: "が"}, {Surface: "光る", Reading: "ひかる"}},
	}}}
	dict := fakeDict{entries: []Entry{{ID: 1001, Senses: []Sense{{Index: 0, Glosses: []string{"to shine"}}}}}}

	got, err := TodaysReview(t.Context(), repo, dict, 3, todayNow)
	if err != nil {
		t.Fatalf("TodaysReview: %v", err)
	}
	if got.Goal != 3 || !got.Installed || got.WordsDue != 12 || got.PinsDue != 1 {
		t.Errorf("review = goal %d, installed %v, %d words and %d pins due; want 3, true, 12, 1", got.Goal,
			got.Installed, got.WordsDue, got.PinsDue)
	}
	if !reflect.DeepEqual(repo.limits, []int{reviewLimit}) {
		t.Errorf("asked for %v cards, want %d", repo.limits, reviewLimit)
	}
	if len(got.Cards) != 1 {
		t.Fatalf("cards = %+v, want one", got.Cards)
	}
	c := got.Cards[0]
	if c.SongID != 3 || c.Title != "星の歌" {
		t.Errorf("song = %d %q, want 3 星の歌", c.SongID, c.Title)
	}
	if c.Card.ID != 7 || c.Card.Line != "星が光る" || c.Card.WordStart != 2 || c.Card.WordText != "光る" ||
		c.Card.LinePosition != 4 {
		t.Errorf("card = %+v, want card 7 in its line", c.Card)
	}
	if !reflect.DeepEqual(c.Card.Readings, []string{"ひかる"}) || c.Card.Meaning != "to shine" || !c.Card.AskReading {
		t.Errorf("card asks %v and %q (reading asked %v), want ひかる and to shine", c.Card.Readings, c.Card.Meaning,
			c.Card.AskReading)
	}
	if !c.Card.Progress.Due || c.Card.Progress.Learned {
		t.Errorf("progress = %+v, want due and still being learned", c.Card.Progress)
	}
	wantRuby := []RubyPart{{Text: "星", Reading: "ほし"}, {Text: "が"}, {Text: "光", Reading: "ひか"}, {Text: "る"}}
	if !reflect.DeepEqual(c.Ruby, wantRuby) {
		t.Errorf("ruby = %+v, want %+v", c.Ruby, wantRuby)
	}
}

func TestTodaysReviewWithoutTheDictionary(t *testing.T) {
	t.Parallel()

	repo := &fakeToday{fakeWords: &fakeWords{}, fakePins: &fakePins{}, due: 1, cards: []DueCard{{
		Card: StoredCard{ID: 7, EntryID: 1001, Label: "光る", LabelReading: "ひかる", Progress: Progress{Streak: 1}},
	}}}
	got, err := TodaysReview(t.Context(), repo, fakeDict{err: ErrNoMeanings}, 3, todayNow)
	if err != nil {
		t.Fatalf("TodaysReview: %v", err)
	}
	if got.Installed {
		t.Error("installed = true, want false without the dictionary")
	}
	if len(got.Cards) != 1 || got.Cards[0].Ruby == nil || len(got.Cards[0].Ruby) != 0 {
		t.Errorf("cards = %+v, want the one card, with no line and no furigana", got.Cards)
	}
}

func TestCountDueAddsThePinnedLines(t *testing.T) {
	t.Parallel()

	repo := &fakeToday{fakeWords: &fakeWords{}, fakePins: pinsDueOne(), due: 5}
	got, err := CountDue(t.Context(), repo, repo, 3, todayNow)
	if err != nil {
		t.Fatalf("CountDue: %v", err)
	}
	if want := (DueCount{Words: 5, Pins: 1}); got != want {
		t.Errorf("CountDue = %+v, want %+v", got, want)
	}
}

func TestLearnOverview(t *testing.T) {
	t.Parallel()

	counts := WordCounts{New: 4, Learning: 2, Learned: 9, Due: 3}
	songs := []StudiedSong{{SongID: 2, Title: "空の歌", Words: 10, WordsLearned: 4, WordsDue: 1}}
	// Thursday 3 December in Tokyo: this week started on Monday 30 November.
	days := &fakeDays{settings: DaySettings{TimeZone: "Asia/Tokyo"}, days: []StudyDay{
		{Date: "2026-12-03", Answered: 9, Learned: 2},
		{Date: "2026-11-30", Answered: 4, Learned: 1},
		{Date: "2026-11-29", Answered: 7, Learned: 5},
	}}
	repo := &fakeToday{fakeWords: &fakeWords{page: WordPage{Counts: counts}}, fakePins: pinsDueOne(), fakeDays: days,
		songs: songs, studying: 7}
	got, err := LearnOverview(t.Context(), repo, 3, todayNow)
	if err != nil {
		t.Fatalf("LearnOverview: %v", err)
	}
	weeks := []WeekCount{{Week: "2026-10-12"}, {Week: "2026-10-19"}, {Week: "2026-10-26"}, {Week: "2026-11-02"},
		{Week: "2026-11-09"}, {Week: "2026-11-16"}, {Week: "2026-11-23", Learned: 5}, {Week: "2026-11-30", Learned: 3}}
	want := Overview{Words: counts, Pins: PinCount{Pinned: 2, Due: 1}, Songs: songs, Studying: 7, Weeks: weeks}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("LearnOverview = %+v, want %+v", got, want)
	}
	if len(repo.asked) != 1 || repo.asked[0].Limit != 1 || repo.asked[0].Filters != (WordFilters{}) ||
		repo.asked[0].Goal != 3 || !repo.asked[0].Now.Equal(todayNow) {
		t.Errorf("asked the words list %+v, want one word, unfiltered, for the counts", repo.asked)
	}
	if !reflect.DeepEqual(repo.limits, []int{overviewSongs}) {
		t.Errorf("asked for %v songs, want %d", repo.limits, overviewSongs)
	}
}

func TestLearnOverviewWithNothingStudied(t *testing.T) {
	t.Parallel()

	repo := &fakeToday{fakeWords: &fakeWords{}, fakePins: &fakePins{}, fakeDays: &fakeDays{}}
	got, err := LearnOverview(t.Context(), repo, 3, todayNow)
	if err != nil {
		t.Fatalf("LearnOverview: %v", err)
	}
	if got.Songs == nil || len(got.Songs) != 0 {
		t.Errorf("songs = %#v, want an empty list, not null", got.Songs)
	}
}

func TestLearnedWeeks(t *testing.T) {
	t.Parallel()

	days := []StudyDay{
		{Date: "2026-12-07", Learned: 9}, // tomorrow, in another zone's reckoning: not yet
		{Date: "2026-12-06", Learned: 4}, // Sunday, this week
		{Date: "2026-11-30", Learned: 1}, // Monday, this week
		{Date: "2026-11-29", Learned: 2}, // Sunday, last week
		{Date: "2026-11-23", Learned: 3}, // Monday, last week
		{Date: "2026-11-20", Answered: 5},
		{Date: "2026-11-16", Learned: 8}, // three weeks ago: before the weeks asked for
	}
	tests := []struct {
		name  string
		today string
		n     int
		want  []WeekCount
	}{
		{name: "on a Sunday", today: "2026-12-06", n: 2,
			want: []WeekCount{{Week: "2026-11-23", Learned: 5}, {Week: "2026-11-30", Learned: 5}}},
		{name: "on a Monday", today: "2026-11-30", n: 2,
			want: []WeekCount{{Week: "2026-11-23", Learned: 5}, {Week: "2026-11-30", Learned: 1}}},
		{name: "one week", today: "2026-12-02", n: 1, want: []WeekCount{{Week: "2026-11-30", Learned: 1}}},
		{name: "a day that isn't a date", today: "today", n: 2, want: []WeekCount{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := learnedWeeks(tt.today, days, tt.n); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("learnedWeeks(%s, %d) = %+v, want %+v", tt.today, tt.n, got, tt.want)
			}
		})
	}
}
