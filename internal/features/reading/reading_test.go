package reading

import (
	"context"
	"errors"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
)

type fakeRepo struct {
	saved   Settings
	has     bool
	readErr error
	wrote   int
}

func (f *fakeRepo) Settings(context.Context) (Settings, bool, error) {
	return f.saved, f.has, f.readErr
}

func (f *fakeRepo) SaveSettings(_ context.Context, s Settings) error {
	f.saved, f.has = s, true
	f.wrote++
	return nil
}

func TestGetGivesTheDefaultsUntilChosen(t *testing.T) {
	t.Parallel()

	got, err := Get(t.Context(), &fakeRepo{})
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	want := Saved{Settings: Settings{Japanese: "furigana", English: "off", Romaji: false, RomajiStyle: "macrons"}}
	if got != want {
		t.Errorf("Get = %+v, want %+v", got, want)
	}
}

func TestGetGivesWhatWasSaved(t *testing.T) {
	t.Parallel()

	mine := Settings{Japanese: "kana", English: "words", Romaji: true, RomajiStyle: "spelled"}
	got, err := Get(t.Context(), &fakeRepo{saved: mine, has: true})
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != (Saved{Settings: mine, Saved: true}) {
		t.Errorf("Get = %+v, want %+v saved", got, mine)
	}
}

func TestGetPassesOnAFailure(t *testing.T) {
	t.Parallel()

	if _, err := Get(t.Context(), &fakeRepo{readErr: fault.ErrTimeout}); !errors.Is(err, fault.ErrTimeout) {
		t.Errorf("Get = %v, want ErrTimeout", err)
	}
}

func TestSetKeepsEveryChoice(t *testing.T) {
	t.Parallel()

	for _, japanese := range []string{"furigana", "kanji", "kana"} {
		for _, english := range []string{"off", "lines", "words"} {
			for _, style := range []string{"macrons", "spelled"} {
				repo := &fakeRepo{}
				s := Settings{Japanese: japanese, English: english, Romaji: true, RomajiStyle: style}
				if err := Set(t.Context(), repo, s); err != nil {
					t.Fatalf("Set(%+v): %v", s, err)
				}
				if repo.saved != s {
					t.Errorf("saved %+v, want %+v", repo.saved, s)
				}
			}
		}
	}
}

func TestSetRefusesASettingThatIsNoChoice(t *testing.T) {
	t.Parallel()

	ok := Defaults()
	tests := []struct {
		name  string
		edit  func(*Settings)
		field string
	}{
		{name: "no Japanese", edit: func(s *Settings) { s.Japanese = "" }, field: "japanese"},
		{name: "romaji as the Japanese", edit: func(s *Settings) { s.Japanese = "romaji" }, field: "japanese"},
		{name: "English as a switch", edit: func(s *Settings) { s.English = "on" }, field: "english"},
		{name: "a style of its own", edit: func(s *Settings) { s.RomajiStyle = "kunrei" }, field: "romajiStyle"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := ok
			tt.edit(&s)
			repo := &fakeRepo{}
			err := Set(t.Context(), repo, s)
			var invalid *fault.InvalidError
			if !errors.As(err, &invalid) || invalid.Field != tt.field {
				t.Errorf("Set = %v, want invalid %s", err, tt.field)
			}
			if repo.wrote != 0 {
				t.Errorf("saved %d times, want none", repo.wrote)
			}
		})
	}
}
