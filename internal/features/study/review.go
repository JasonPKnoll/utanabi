package study

import "time"

// How long a learned card waits before it's asked again, a little spaced repetition: a day after it's learned, then
// longer with each right answer after that. A wrong answer ends the streak, so the card is learned over again.
var reviewGaps = []time.Duration{
	24 * time.Hour,
	3 * 24 * time.Hour,
	7 * 24 * time.Hour,
	14 * 24 * time.Hour,
	30 * 24 * time.Hour,
	90 * 24 * time.Hour,
}

// schedule works out from a card's streak and its last answer whether it's learned, when it's next asked, and whether
// that's now. A card still being learned is always due.
func schedule(p Progress, goal int, now time.Time) Progress {
	p.Learned = p.Streak >= goal
	p.DueAt = 0
	p.Due = true
	if !p.Learned || p.ReviewedAt.IsZero() {
		return p
	}
	gap := reviewGaps[min(p.Streak-goal, len(reviewGaps)-1)]
	due := p.ReviewedAt.Add(gap)
	p.DueAt = due.UnixMilli()
	p.Due = !now.Before(due)
	return p
}
