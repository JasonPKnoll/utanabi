package app

import (
	"reflect"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/beta"
	"github.com/JasonPKnoll/utanabi/internal/config"
)

func TestAboutServiceInfo(t *testing.T) {
	t.Parallel()

	credit := Credit{Name: "JMdict", Text: "Word meanings come from JMdict."}
	s := NewAboutService(config.Config{AppName: "Utanabi", Version: "1.2.3", Platform: "desktop"}, beta.NewGate(false),
		credit)
	want := About{Name: "Utanabi", Version: "1.2.3", Platform: "desktop", Credits: []Credit{credit}}
	got := s.Info()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Info() = %+v, want %+v", got, want)
	}

	got.Credits[0].Name = "changed"
	if again := s.Info(); again.Credits[0].Name != "JMdict" {
		t.Error("changing the returned credits changed the service's own")
	}
}

func TestAboutServiceWithoutCreditsHasAnEmptyList(t *testing.T) {
	t.Parallel()

	got := NewAboutService(config.Config{AppName: "Utanabi"}, beta.NewGate(false)).Info()
	if got.Credits == nil || len(got.Credits) != 0 {
		t.Errorf("Credits = %#v, want an empty list, so the frontend never gets null", got.Credits)
	}
}

func TestFeaturesAreTheBetasOnly(t *testing.T) {
	t.Parallel()

	if got := NewAboutService(config.Config{}, beta.NewGate(true)).Features(t.Context()); len(got) == 0 {
		t.Error("Features on the beta = none, want the features in development")
	}
	if got := NewAboutService(config.Config{}, beta.NewGate(false)).Features(t.Context()); len(got) != 0 {
		t.Errorf("Features off the beta = %v, want none", got)
	}
}
