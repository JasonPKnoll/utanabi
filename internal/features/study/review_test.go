package study

import (
	"testing"
	"time"
)

func TestSchedule(t *testing.T) {
	t.Parallel()

	last := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	tests := []struct {
		name      string
		streak    int
		now       time.Time
		wantDue   bool
		wantDueAt time.Time
	}{
		{"still being learned", 2, last, true, time.Time{}},
		{"just learned waits a day", 3, last.Add(time.Hour), false, last.Add(day)},
		{"a day after it's learned", 3, last.Add(day), true, last.Add(day)},
		{"right once more waits three days", 4, last.Add(2 * day), false, last.Add(3 * day)},
		{"a long streak waits the longest gap", 40, last.Add(89 * day), false, last.Add(90 * day)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := schedule(Progress{Streak: tt.streak, Right: tt.streak, ReviewedAt: last}, 3, tt.now)
			wantAt := int64(0)
			if !tt.wantDueAt.IsZero() {
				wantAt = tt.wantDueAt.UnixMilli()
			}
			if got.Due != tt.wantDue || got.DueAt != wantAt || got.Learned != (tt.streak >= 3) {
				t.Errorf("due = %v at %d, learned %v; want due %v at %d", got.Due, got.DueAt, got.Learned, tt.wantDue,
					wantAt)
			}
		})
	}
}

func TestScheduleOfACardNeverAnswered(t *testing.T) {
	t.Parallel()

	if got := schedule(Progress{}, 3, time.Now()); !got.Due || got.Learned || got.DueAt != 0 {
		t.Errorf("a new card = %+v, want due and not learned", got)
	}
}
