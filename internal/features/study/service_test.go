package study

import (
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/identity"
)

// pinsRepo is the pins in memory; the path methods are never reached by these tests.
type pinsRepo struct {
	*fakePins
	PathRepository
	ProgressRepository
	WordRepository
	DayRepository
	TodayRepository
}

func TestPinnedPhrasesAreForEveryone(t *testing.T) {
	t.Parallel()

	pins := &fakePins{lines: pinLines()}
	s := NewService(pinsRepo{fakePins: pins}, dict, 3)
	anyone := identity.Into(t.Context(), identity.User{ID: 2, Name: "kaze"})
	if _, err := s.Pin(anyone, PinRequest{SongID: 1, LastLine: 0, EndChar: 1}); err != nil {
		t.Errorf("Pin off the beta = %v, want it pinned", err)
	}
	if len(pins.saved) != 1 {
		t.Errorf("saved %+v, want the pinned line", pins.saved)
	}
}
