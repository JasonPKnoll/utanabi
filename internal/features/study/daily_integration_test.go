//go:build integration

package study

import (
	"reflect"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/identity"
	"github.com/JasonPKnoll/utanabi/internal/store"
	"github.com/JasonPKnoll/utanabi/internal/store/storetest"
)

// someDay is the day the other tests' answers count toward.
var someDay = Day{Date: "2026-12-01", Goal: 30}

func TestDaySettingsDefaultsAndSaves(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	ctx := t.Context()
	got, err := repo.DaySettings(ctx)
	if err != nil || got != (DaySettings{DailyGoal: DefaultDailyGoal}) {
		t.Fatalf("DaySettings = %+v, %v, want the default goal and no zone", got, err)
	}

	if err := repo.SetTimeZone(ctx, "Asia/Tokyo"); err != nil {
		t.Fatalf("SetTimeZone: %v", err)
	}
	if got, _ := repo.DaySettings(ctx); got != (DaySettings{DailyGoal: DefaultDailyGoal, TimeZone: "Asia/Tokyo"}) {
		t.Errorf("after the zone, DaySettings = %+v, want the default goal in Tokyo", got)
	}
	if err := repo.SetDailyGoal(ctx, 50); err != nil {
		t.Fatalf("SetDailyGoal: %v", err)
	}
	if err := repo.SetTimeZone(ctx, "Asia/Tokyo"); err != nil {
		t.Fatalf("SetTimeZone again: %v", err)
	}
	if got, _ := repo.DaySettings(ctx); got != (DaySettings{DailyGoal: 50, TimeZone: "Asia/Tokyo"}) {
		t.Errorf("DaySettings = %+v, want 50 in Tokyo", got)
	}
	if err := repo.SetTimeZone(ctx, "Europe/Paris"); err != nil {
		t.Fatalf("SetTimeZone: %v", err)
	}
	if got, _ := repo.DaySettings(ctx); got != (DaySettings{DailyGoal: 50, TimeZone: "Europe/Paris"}) {
		t.Errorf("DaySettings = %+v, want 50 in Paris", got)
	}
}

func TestAnswersAreCountedByDay(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	ctx := t.Context()
	cards, err := repo.WordCards(ctx, []SongWord{{EntryID: 1, LineID: 10, Lemma: "光る"}}, time.UnixMilli(1))
	if err != nil {
		t.Fatalf("WordCards: %v", err)
	}
	id, err := repo.SavePhrase(ctx, NewPhrase{SongID: 1, LastLine: 0, EndChar: 1, Text: "星"}, time.UnixMilli(1))
	if err != nil {
		t.Fatalf("SavePhrase: %v", err)
	}

	first, second := Day{Date: "2026-12-01", Goal: 3}, Day{Date: "2026-12-02", Goal: 2}
	answer := func(day Day, right bool) {
		t.Helper()
		if _, err := repo.RecordAnswer(ctx, cards[0].ID, right, time.UnixMilli(2), day); err != nil {
			t.Fatalf("RecordAnswer: %v", err)
		}
	}
	answer(first, true)
	answer(first, false)
	if _, err := repo.AnswerPhrase(ctx, id, true, time.UnixMilli(3), first); err != nil {
		t.Fatalf("AnswerPhrase: %v", err)
	}
	answer(second, true)
	// The goal raised after it was met doesn't undo the day.
	answer(first, true)
	answer(Day{Date: first.Date, Goal: 10}, true)

	got, err := repo.StudyDays(ctx)
	if err != nil {
		t.Fatalf("StudyDays: %v", err)
	}
	want := []StudyDay{{Date: "2026-12-02", Answered: 1}, {Date: "2026-12-01", Answered: 5, Met: true}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("StudyDays = %+v, want %+v, newest first", got, want)
	}
}

func TestAnAnswerRefusedIsNotCounted(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	ctx := t.Context()
	if _, err := repo.RecordAnswer(ctx, 9999, true, time.UnixMilli(1), someDay); err == nil {
		t.Fatal("RecordAnswer of no card succeeded")
	}
	if _, err := repo.AnswerPhrase(ctx, 9999, true, time.UnixMilli(1), someDay); err == nil {
		t.Fatal("AnswerPhrase of no phrase succeeded")
	}
	if days, err := repo.StudyDays(ctx); err != nil || len(days) != 0 {
		t.Errorf("StudyDays = %+v, %v, want none", days, err)
	}
}

func TestStudyTodayFromTheDatabase(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	ctx := t.Context()
	cards, err := repo.WordCards(ctx, []SongWord{{EntryID: 1, LineID: 10, Lemma: "光る"}}, time.UnixMilli(1))
	if err != nil {
		t.Fatalf("WordCards: %v", err)
	}
	if err := SetTimeZone(ctx, repo, "Asia/Tokyo"); err != nil {
		t.Fatalf("SetTimeZone: %v", err)
	}
	if err := SetDailyGoal(ctx, repo, 2); err != nil {
		t.Fatalf("SetDailyGoal: %v", err)
	}
	// Two answers yesterday evening in Tokyo, and one this morning.
	yesterday := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	now := time.Date(2026, 12, 1, 16, 0, 0, 0, time.UTC)
	for _, at := range []time.Time{yesterday, yesterday, now} {
		if _, err := Answer(ctx, repo, repo, cards[0].ID, true, 3, at); err != nil {
			t.Fatalf("Answer: %v", err)
		}
	}
	got, err := StudyToday(ctx, repo, now)
	if err != nil {
		t.Fatalf("StudyToday: %v", err)
	}
	if want := (Today{Goal: 2, DoneToday: 1, Streak: 1, BestStreak: 1}); got != want {
		t.Errorf("StudyToday = %+v, want %+v", got, want)
	}
}

func TestStudyDaysAreEachOwnersOwn(t *testing.T) {
	t.Parallel()

	db := storetest.New(t)
	if err := db.Migrate(t.Context(), store.Migrations()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if _, err := db.Querier().ExecContext(t.Context(), fixture+`
		INSERT INTO users (id, handle, name, created_at) VALUES (1, randomblob(32), 'hana', 1), (2, randomblob(32), 'kaze', 1);
		INSERT INTO library_songs (owner, song_id, added_at) VALUES (1, 1, 1);`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	repo := NewSQLite(db, identity.Accounts())
	hana := identity.Into(t.Context(), identity.User{ID: 1, Name: "hana"})
	kaze := identity.Into(t.Context(), identity.User{ID: 2, Name: "kaze"})

	cards, err := repo.WordCards(hana, []SongWord{{EntryID: 1, LineID: 10, Lemma: "光る"}}, time.UnixMilli(1))
	if err != nil {
		t.Fatalf("WordCards: %v", err)
	}
	if _, err := repo.RecordAnswer(hana, cards[0].ID, true, time.UnixMilli(2), someDay); err != nil {
		t.Fatalf("RecordAnswer: %v", err)
	}
	if err := repo.SetDailyGoal(hana, 5); err != nil {
		t.Fatalf("SetDailyGoal: %v", err)
	}
	if days, err := repo.StudyDays(kaze); err != nil || len(days) != 0 {
		t.Errorf("kaze's days = %+v, %v, want none", days, err)
	}
	if s, err := repo.DaySettings(kaze); err != nil || s.DailyGoal != DefaultDailyGoal {
		t.Errorf("kaze's settings = %+v, %v, want the default goal", s, err)
	}
	if _, err := db.Querier().ExecContext(t.Context(), `DELETE FROM users WHERE id = 1`); err != nil {
		t.Fatalf("delete hana: %v", err)
	}
	var left int
	if err := db.Querier().QueryRowContext(t.Context(),
		`SELECT (SELECT count(*) FROM study_days) + (SELECT count(*) FROM study_settings)`).Scan(&left); err != nil {
		t.Fatalf("count: %v", err)
	}
	if left != 0 {
		t.Errorf("%d day rows left after hana's account went, want none", left)
	}
}

func TestWordsLearnedAreCountedByDay(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	ctx := t.Context()
	words, err := repo.WordCards(ctx, []SongWord{{EntryID: 1, LineID: 10, Lemma: "光る"}}, time.UnixMilli(1))
	if err != nil {
		t.Fatalf("WordCards: %v", err)
	}
	lines, err := repo.LineCards(ctx, []LineRef{{LineID: 10, Label: "光る"}}, time.UnixMilli(1))
	if err != nil {
		t.Fatalf("LineCards: %v", err)
	}
	first, second := Day{Date: "2026-12-01", Goal: 30, Learns: 2}, Day{Date: "2026-12-02", Goal: 30, Learns: 2}
	answer := func(id int64, day Day, right bool) {
		t.Helper()
		if _, err := repo.RecordAnswer(ctx, id, right, time.UnixMilli(2), day); err != nil {
			t.Fatalf("RecordAnswer: %v", err)
		}
	}
	// The word is learned on the first day and reviewed past it, then forgotten and learned again the next.
	answer(words[0].ID, first, true)
	answer(words[0].ID, first, true)
	answer(words[0].ID, first, true)
	answer(words[0].ID, second, false)
	answer(words[0].ID, second, true)
	answer(words[0].ID, second, true)
	// A line card learned is no word.
	answer(lines[0].ID, second, true)
	answer(lines[0].ID, second, true)
	// Nor is a word answered with no streak to learn it at.
	answer(words[0].ID, Day{Date: "2026-12-03", Goal: 30}, true)

	got, err := repo.StudyDays(ctx)
	if err != nil {
		t.Fatalf("StudyDays: %v", err)
	}
	want := []StudyDay{
		{Date: "2026-12-03", Answered: 1},
		{Date: "2026-12-02", Answered: 5, Learned: 1},
		{Date: "2026-12-01", Answered: 3, Learned: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("StudyDays = %+v, want %+v", got, want)
	}
}
