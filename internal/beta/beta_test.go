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
		{"an account on the beta", Gate{features: []Feature{testFeature}}, onBeta, true},
		{"an account off it", Gate{features: []Feature{testFeature}}, off, false},
		{"an account off it, on a device that's on it", Gate{device: true, features: []Feature{testFeature}}, off, false},
		{"the device on the beta", Gate{device: true, features: []Feature{testFeature}}, t.Context(), true},
		{"the device off it", Gate{features: []Feature{testFeature}}, t.Context(), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.gate.On(tt.ctx, testFeature); got != tt.want {
				t.Errorf("On = %v, want %v", got, tt.want)
			}
			err := tt.gate.Require(tt.ctx, testFeature)
			if tt.want != (err == nil) || (err != nil && !errors.Is(err, fault.ErrNotFound)) {
				t.Errorf("Require = %v, want nil when on and not found when off", err)
			}
			want := []Feature{}
			if tt.want {
				want = []Feature{testFeature}
			}
			if got := tt.gate.Features(tt.ctx); !reflect.DeepEqual(got, want) {
				t.Errorf("Features = %v, want %v", got, want)
			}
		})
	}
}

func TestAFeatureThatIsReadyIsOnForEveryone(t *testing.T) {
	t.Parallel()

	if !(Gate{features: []Feature{testFeature}}).On(t.Context(), Feature("lyrics")) {
		t.Error("a feature not in development is off")
	}
}

// testFeature stands for a feature in development: the gate is given it, as NewGate gives it the list.
const testFeature Feature = "test-feature"

func TestNoFeatureIsInDevelopmentNow(t *testing.T) {
	t.Parallel()

	if got := NewGate(false).Features(t.Context()); len(got) != 0 {
		t.Errorf("Features = %v, want none: pinned lines are on for everyone", got)
	}
}
