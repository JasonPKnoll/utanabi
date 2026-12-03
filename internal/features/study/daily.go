package study

import (
	"context"
	"time"
	_ "time/tzdata" // Windows and the phones may have no zone database of their own for the zone a device sends.

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
)

// The daily goal is how many cards you mean to answer a day (a pinned line practised counts as one), 30 unless you
// choose another. Your streak is how many days in a row you've met it, today counted once it's met.
const (
	DefaultDailyGoal = 30
	MaxDailyGoal     = 500
	maxZoneLen       = 64
	dayLayout        = time.DateOnly
)

// DaySettings are your daily goal and the time zone your days run in: an IANA name such as Asia/Tokyo, as your device
// reports it, or empty for the server's own.
type DaySettings struct {
	DailyGoal int
	TimeZone  string
}

// Day is the day an answer counts toward, as its date in your time zone, and the goal that day. Learns is the streak
// that learns a word card, so an answer that brings one up to it counts a word learned that day; 0 counts none.
type Day struct {
	Date   string
	Goal   int
	Learns int
}

// StudyDay is a day you answered cards on: how many, whether you met the goal that day, and how many words you
// learned.
type StudyDay struct {
	Date     string
	Answered int
	Met      bool
	Learned  int
}

// Today is how today's studying stands: the daily goal, the cards answered today, whether that meets the goal, and
// the streak of days in a row the goal was met (today's counted once it's met, and yesterday's run still counts
// until today is over), with the longest there has been.
type Today struct {
	Goal       int  `json:"goal"`
	DoneToday  int  `json:"doneToday"`
	Met        bool `json:"met"`
	Streak     int  `json:"streak"`
	BestStreak int  `json:"bestStreak"`
}

// DayRepository keeps the daily goal, the time zone, and the cards answered each day.
type DayRepository interface {
	// DaySettings returns the caller's daily goal and time zone, with the defaults where they've set none.
	DaySettings(ctx context.Context) (DaySettings, error)
	SetDailyGoal(ctx context.Context, goal int) error
	SetTimeZone(ctx context.Context, zone string) error
	// StudyDays returns the caller's days with an answer, newest first.
	StudyDays(ctx context.Context) ([]StudyDay, error)
}

// SetDailyGoal sets how many cards you mean to answer a day.
func SetDailyGoal(ctx context.Context, repo DayRepository, goal int) error {
	if goal < 1 || goal > MaxDailyGoal {
		return fault.Invalid("goal", "must be from 1 to 500 cards")
	}
	return repo.SetDailyGoal(ctx, goal)
}

// SetTimeZone sets the time zone your days run in, an IANA name such as Asia/Tokyo, from your device.
func SetTimeZone(ctx context.Context, repo DayRepository, zone string) error {
	if _, err := location(zone); err != nil || zone == "" {
		return fault.Invalid("zone", "must be a time zone name such as Asia/Tokyo")
	}
	return repo.SetTimeZone(ctx, zone)
}

// location is the time zone named zone, or the server's own for none. "Local" isn't a name a device sends.
func location(zone string) (*time.Location, error) {
	if zone == "" {
		return time.Local, nil
	}
	if len(zone) > maxZoneLen || zone == "Local" {
		return nil, fault.Invalid("zone", "is not a time zone name")
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return nil, fault.Invalid("zone", "is not a time zone name")
	}
	return loc, nil
}

// today is the day it is now in your time zone, with your goal. A zone saved that this build can't find falls back to
// the server's own.
func today(s DaySettings, now time.Time) Day {
	loc, err := location(s.TimeZone)
	if err != nil {
		loc = time.Local
	}
	return Day{Date: now.In(loc).Format(dayLayout), Goal: s.DailyGoal}
}

// answerDay is the day an answer now counts toward, with the goal it counts toward.
func answerDay(ctx context.Context, repo DayRepository, now time.Time) (Day, error) {
	s, err := repo.DaySettings(ctx)
	if err != nil {
		return Day{}, err
	}
	return today(s, now), nil
}

// StudyToday returns your daily goal, today's cards, and your streak.
func StudyToday(ctx context.Context, repo DayRepository, now time.Time) (Today, error) {
	s, err := repo.DaySettings(ctx)
	if err != nil {
		return Today{}, err
	}
	days, err := repo.StudyDays(ctx)
	if err != nil {
		return Today{}, err
	}
	return tally(today(s, now), days), nil
}

// tally works out today and the streaks from the days with answers, newest first. Today is met once its cards reach
// the goal now, even if the goal was lowered after; an earlier day counts as it stood that day.
func tally(day Day, days []StudyDay) Today {
	t := Today{Goal: day.Goal}
	met := make([]string, 0, len(days))
	for _, d := range days {
		if d.Date == day.Date {
			t.DoneToday = d.Answered
			t.Met = d.Met || d.Answered >= day.Goal
			if t.Met {
				met = append(met, d.Date)
			}
			continue
		}
		if d.Met && d.Date < day.Date {
			met = append(met, d.Date)
		}
	}

	yesterday := shift(day.Date, -1)
	run, prev := 0, ""
	for i, date := range met {
		if i > 0 && date != shift(prev, -1) {
			run = 0
		}
		run++
		prev = date
		t.BestStreak = max(t.BestStreak, run)
		// The current streak is the run that reaches today, or yesterday while today isn't met yet.
		if run == i+1 && (met[0] == day.Date || met[0] == yesterday) {
			t.Streak = run
		}
	}
	return t
}

// shift is the date days after date, both as YYYY-MM-DD.
func shift(date string, days int) string {
	d, err := time.Parse(dayLayout, date)
	if err != nil {
		return ""
	}
	return d.AddDate(0, 0, days).Format(dayLayout)
}

// WeekCount is how many words you learned in one week, Monday to Sunday in your time zone, named by its Monday's
// date (YYYY-MM-DD).
type WeekCount struct {
	Week    string `json:"week"`
	Learned int    `json:"learned"`
}

// learnedWeeks adds up the words learned each week for the n weeks up to and including today's, oldest first, from
// the days with answers.
func learnedWeeks(today string, days []StudyDay, n int) []WeekCount {
	d, err := time.Parse(dayLayout, today)
	if err != nil || n <= 0 {
		return []WeekCount{}
	}
	monday := d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7))
	weeks := make([]WeekCount, n)
	for i := range weeks {
		weeks[i].Week = monday.AddDate(0, 0, -7*(n-1-i)).Format(dayLayout)
	}
	for _, day := range days {
		if day.Learned == 0 || day.Date < weeks[0].Week || day.Date > today {
			continue
		}
		// Dates in this layout sort as they come, so a day's week is the last that starts on or before it.
		for i := n - 1; i >= 0; i-- {
			if day.Date >= weeks[i].Week {
				weeks[i].Learned += day.Learned
				break
			}
		}
	}
	return weeks
}
