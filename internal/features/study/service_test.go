package study

import (
	"errors"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/app"
	"github.com/JasonPKnoll/utanabi/internal/beta"
	"github.com/JasonPKnoll/utanabi/internal/identity"
)

// gatedRepo is the pins in memory; the path methods are never reached by these tests.
type gatedRepo struct {
	*fakePins
	PathRepository
	ProgressRepository
}

func TestPinnedPhrasesAreOnlyTheBetas(t *testing.T) {
	t.Parallel()

	pins := &fakePins{lines: pinLines()}
	s := NewService(gatedRepo{fakePins: pins}, dict, 3, beta.NewGate(false))
	off := identity.Into(t.Context(), identity.User{ID: 2, Name: "kaze"})
	calls := map[string]error{
		"Pin": func() error {
			_, err := s.Pin(off, PinRequest{SongID: 1, LastLine: 0, EndChar: 1})
			return err
		}(),
		"Pinned":        func() error { _, err := s.Pinned(off); return err }(),
		"SongPinned":    func() error { _, err := s.SongPinned(off, 1); return err }(),
		"PinCount":      func() error { _, err := s.PinCount(off); return err }(),
		"SetPhraseNote": s.SetPhraseNote(off, 1, "x"),
		"Unpin":         s.Unpin(off, 1),
		"AnswerPhrase":  func() error { _, err := s.AnswerPhrase(off, 1, true); return err }(),
	}
	for name, err := range calls {
		var fe *app.Error
		if !errors.As(err, &fe) || fe.Code != "not_found" {
			t.Errorf("%s off the beta = %v, want not found", name, err)
		}
	}
	if len(pins.saved) != 0 {
		t.Errorf("saved %+v off the beta, want nothing", pins.saved)
	}

	on := identity.Into(t.Context(), identity.User{ID: 1, Name: "hana", Beta: true})
	if _, err := s.Pin(on, PinRequest{SongID: 1, LastLine: 0, EndChar: 1}); err != nil {
		t.Errorf("Pin on the beta = %v, want it pinned", err)
	}
}
