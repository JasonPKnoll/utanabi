//go:build server

package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestServerOptionsCompressAndKeepTheAppsMiddleware(t *testing.T) {
	t.Parallel()

	ran := false
	opts := application.Options{Assets: application.AssetOptions{Middleware: func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ran = true
			next.ServeHTTP(w, r)
		})
	}}}
	platformOptions(&opts)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/wails/runtime", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	opts.Assets.Middleware(serveJSON(t, songJSON)).ServeHTTP(rec, req)
	if !ran {
		t.Error("the app's middleware didn't run")
	}
	if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
		t.Errorf("Content-Encoding = %q, want gzip", got)
	}
}
