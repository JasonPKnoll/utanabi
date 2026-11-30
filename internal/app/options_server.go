//go:build server

package app

import (
	"net/http"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// platformOptions compresses what the server sends. The desktop and phone apps serve their window from inside the
// app, where there's nothing to save.
func platformOptions(opts *application.Options) {
	inner := opts.Assets.Middleware
	opts.Assets.Middleware = func(next http.Handler) http.Handler {
		if inner != nil {
			next = inner(next)
		}
		return compressResponses(next)
	}
}
