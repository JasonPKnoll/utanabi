package beta

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/identity"
)

func TestTheBetaSeesFeaturesInDevelopment(t *testing.T) {
	t.Parallel()

	onBeta := identity.Into(t.Context(), identity.User{ID: 1, Name: "hana", Beta: true})
	off := identity.Into(t.Context(), identity.User{ID: 2, Name: "kaze"})
	tests := []struct {
		name string
		gate Gate
		ctx  context.Context
		want bool
	}{
		{"an account on the beta", NewGate(false), onBeta, true},
		{"an account off it", NewGate(false), off, false},
		{"an account off it, on a device that's on it", NewGate(true), off, false},
		{"the device on the beta", NewGate(true), t.Context(), true},
		{"the device off it", NewGate(false), t.Context(), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.gate.On(tt.ctx, Pins); got != tt.want {
				t.Errorf("On = %v, want %v", got, tt.want)
			}
			err := tt.gate.Require(tt.ctx, Pins)
			if tt.want != (err == nil) || (err != nil && !errors.Is(err, fault.ErrNotFound)) {
				t.Errorf("Require = %v, want nil when on and not found when off", err)
			}
			want := []Feature{}
			if tt.want {
				want = []Feature{Pins}
			}
			if got := tt.gate.Features(tt.ctx); !reflect.DeepEqual(got, want) {
				t.Errorf("Features = %v, want %v", got, want)
			}
		})
	}
}

func TestAFeatureThatIsReadyIsOnForEveryone(t *testing.T) {
	t.Parallel()

	if !NewGate(false).On(t.Context(), Feature("lyrics")) {
		t.Error("a feature not in development is off")
	}
}
