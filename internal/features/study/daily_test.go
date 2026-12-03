package study

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
)

// fakeDays keeps the day settings and days in memory. A zero goal reads as the default.
type fakeDays struct {
	settings DaySettings
	days     []StudyDay
	goals    []int
	zones    []string
}

func (f *fakeDays) DaySettings(context.Context) (DaySettings, error) {
	s := f.settings
	if s.DailyGoal == 0 {
		s.DailyGoal = DefaultDailyGoal
	}
	return s, nil
}

func (f *fakeDays) SetDailyGoal(_ context.Context, goal int) error {
	f.goals = append(f.goals, goal)
	return nil
}

func (f *fakeDays) SetTimeZone(_ context.Context, zone string) error {
	f.zones = append(f.zones, zone)
	return nil
}

func (f *fakeDays) StudyDays(context.Context) ([]StudyDay, error) {
	return f.days, nil
}

func TestTally(t *testing.T) {
	t.Parallel()

	today := Day{Date: "2026-12-10", Goal: 30}
	tests := []struct {
		name string
		days []StudyDay
		want Today
	}{
		{name: "nothing yet", want: Today{Goal: 30}},
		{name: "today under way, no streak", days: []StudyDay{{Date: "2026-12-10", Answered: 12}},
			want: Today{Goal: 30, DoneToday: 12}},
		{name: "today met", days: []StudyDay{{Date: "2026-12-10", Answered: 31, Met: true}},
			want: Today{Goal: 30, DoneToday: 31, Met: true, Streak: 1, BestStreak: 1}},
		{name: "yesterday's run still counts while today isn't met", days: []StudyDay{
			{Date: "2026-12-10", Answered: 4},
			{Date: "2026-12-09", Answered: 30, Met: true},
			{Date: "2026-12-08", Answered: 40, Met: true},
		}, want: Today{Goal: 30, DoneToday: 4, Streak: 2, BestStreak: 2}},
		{name: "today met adds to the run", days: []StudyDay{
			{Date: "2026-12-10", Answered: 30, Met: true},
			{Date: "2026-12-09", Answered: 30, Met: true},
		}, want: Today{Goal: 30, DoneToday: 30, Met: true, Streak: 2, BestStreak: 2}},
		{name: "a day missed ends the run", days: []StudyDay{
			{Date: "2026-12-10", Answered: 30, Met: true},
			{Date: "2026-12-08", Answered: 30, Met: true},
			{Date: "2026-12-07", Answered: 30, Met: true},
			{Date: "2026-12-06", Answered: 30, Met: true},
		}, want: Today{Goal: 30, DoneToday: 30, Met: true, Streak: 1, BestStreak: 3}},
		{name: "a day short of the goal ends the run", days: []StudyDay{
			{Date: "2026-12-09", Answered: 30, Met: true},
			{Date: "2026-12-08", Answered: 29},
			{Date: "2026-12-07", Answered: 30, Met: true},
		}, want: Today{Goal: 30, Streak: 1, BestStreak: 1}},
		{name: "a run that ended before yesterday is only the best", days: []StudyDay{
			{Date: "2026-12-08", Answered: 30, Met: true},
			{Date: "2026-12-07", Answered: 30, Met: true},
		}, want: Today{Goal: 30, BestStreak: 2}},
		{name: "today met under a goal lowered since", days: []StudyDay{{Date: "2026-12-10", Answered: 30}},
			want: Today{Goal: 30, DoneToday: 30, Met: true, Streak: 1, BestStreak: 1}},
		{name: "across the end of a month", days: []StudyDay{
			{Date: "2026-12-01", Answered: 30, Met: true},
			{Date: "2026-11-30", Answered: 30, Met: true},
		}, want: Today{Goal: 30, BestStreak: 2}},
		{name: "a day ahead, from another time zone, is left out", days: []StudyDay{
			{Date: "2026-12-11", Answered: 30, Met: true},
			{Date: "2026-12-09", Answered: 30, Met: true},
		}, want: Today{Goal: 30, Streak: 1, BestStreak: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tally(today, tt.days); got != tt.want {
				t.Errorf("tally = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestStudyTodayRunsInTheOwnersTimeZone(t *testing.T) {
	t.Parallel()

	// 23:30 on 9 December in New York is already the 10th in UTC.
	now := time.Date(2026, 12, 10, 4, 30, 0, 0, time.UTC)
	days := &fakeDays{settings: DaySettings{DailyGoal: 10, TimeZone: "America/New_York"}, days: []StudyDay{
		{Date: "2026-12-10", Answered: 3},
		{Date: "2026-12-09", Answered: 12, Met: true},
	}}
	got, err := StudyToday(t.Context(), days, now)
	if err != nil {
		t.Fatalf("StudyToday: %v", err)
	}
	if want := (Today{Goal: 10, DoneToday: 12, Met: true, Streak: 1, BestStreak: 1}); got != want {
		t.Errorf("StudyToday = %+v, want %+v: still the 9th in New York", got, want)
	}
}

func TestTodayFallsBackToTheServersZone(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	want := now.In(time.Local).Format(time.DateOnly)
	for _, zone := range []string{"", "Not/AZone"} {
		if got := today(DaySettings{DailyGoal: 5, TimeZone: zone}, now); got != (Day{Date: want, Goal: 5}) {
			t.Errorf("today with zone %q = %+v, want %s, the server's own", zone, got, want)
		}
	}
}

func TestSetDailyGoal(t *testing.T) {
	t.Parallel()

	days := &fakeDays{}
	for _, goal := range []int{1, 30, 500} {
		if err := SetDailyGoal(t.Context(), days, goal); err != nil {
			t.Errorf("SetDailyGoal(%d): %v", goal, err)
		}
	}
	for _, goal := range []int{0, -3, 501} {
		var invalid *fault.InvalidError
		if err := SetDailyGoal(t.Context(), days, goal); !errors.As(err, &invalid) || invalid.Field != "goal" {
			t.Errorf("SetDailyGoal(%d) = %v, want invalid goal", goal, err)
		}
	}
	if len(days.goals) != 3 {
		t.Errorf("saved %v, want only the three good goals", days.goals)
	}
}

func TestSetTimeZone(t *testing.T) {
	t.Parallel()

	days := &fakeDays{}
	for _, zone := range []string{"Asia/Tokyo", "America/Argentina/Buenos_Aires", "UTC", "Etc/GMT+5"} {
		if err := SetTimeZone(t.Context(), days, zone); err != nil {
			t.Errorf("SetTimeZone(%q): %v", zone, err)
		}
	}
	for _, zone := range []string{"", "Local", "Mars/Olympus", "../../etc/passwd", "+09:00"} {
		var invalid *fault.InvalidError
		if err := SetTimeZone(t.Context(), days, zone); !errors.As(err, &invalid) || invalid.Field != "zone" {
			t.Errorf("SetTimeZone(%q) = %v, want invalid zone", zone, err)
		}
	}
	if len(days.zones) != 4 {
		t.Errorf("saved %v, want only the four good zones", days.zones)
	}
}
