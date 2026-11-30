// Package beta is the features still being made, and who sees them: an account on the beta in server mode (set with
// the admin command), or, on the desktop and phone apps, the device, when its settings say so. A feature in
// development is hidden from everyone else, in the app and at the server, which refuses its calls as not found.
// Once a feature is ready, it comes off the list and is on for everyone.
package beta

import (
	"context"
	"slices"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/identity"
)

// Feature names a feature still being made. The frontend asks for them by these names.
type Feature string

const (
	// Pins is pinned lines: pinning a line in Learn line by line, the Pinned screen, and practising them.
	Pins Feature = "pins"
)

// inDevelopment are the features only the beta sees.
var inDevelopment = []Feature{Pins}

// Gate says whether a call sees a feature.
type Gate struct {
	device bool
}

// NewGate returns the gate. device is whether the device itself is on the beta, for calls with no signed-in user:
// true only on the desktop and phone apps whose settings turn it on, never in server mode.
func NewGate(device bool) Gate {
	return Gate{device: device}
}

// On reports whether the call sees the feature: always for one that's ready, and for one in development only on the
// beta.
func (g Gate) On(ctx context.Context, f Feature) bool {
	if !slices.Contains(inDevelopment, f) {
		return true
	}
	if u, ok := identity.From(ctx); ok {
		return u.Beta
	}
	return g.device
}

// Require returns fault.ErrNotFound when the call doesn't see the feature, so to anyone off the beta it isn't there.
func (g Gate) Require(ctx context.Context, f Feature) error {
	if g.On(ctx, f) {
		return nil
	}
	return fault.ErrNotFound
}

// Features returns the features in development that the call sees, for the app to show them.
func (g Gate) Features(ctx context.Context) []Feature {
	out := []Feature{}
	for _, f := range inDevelopment {
		if g.On(ctx, f) {
			out = append(out, f)
		}
	}
	return out
}
