package app

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

const songJSON = `{"lines":[{"text":"愛しか感じたくもない","reading":"あいしかかんじたくもない"},` +
	`{"text":"愛しか感じたくもない","reading":"あいしかかんじたくもない"},` +
	`{"text":"愛しか感じたくもない","reading":"あいしかかんじたくもない"},` +
	`{"text":"愛しか感じたくもない","reading":"あいしかかんじたくもない"},` +
	`{"text":"愛しか感じたくもない","reading":"あいしかかんじたくもない"},` +
	`{"text":"愛しか感じたくもない","reading":"あいしかかんじたくもない"},` +
	`{"text":"愛しか感じたくもない","reading":"あいしかかんじたくもない"},` +
	`{"text":"愛しか感じたくもない","reading":"あいしかかんじたくもない"},` +
	`{"text":"愛しか感じたくもない","reading":"あいしかかんじたくもない"},` +
	`{"text":"愛しか感じたくもない","reading":"あいしかかんじたくもない"},` +
	`{"text":"愛しか感じたくもない","reading":"あいしかかんじたくもない"},` +
	`{"text":"愛しか感じたくもない","reading":"あいしかかんじたくもない"},` +
	`{"text":"愛しか感じたくもない","reading":"あいしかかんじたくもない"},` +
	`{"text":"愛しか感じたくもない","reading":"あいしかかんじたくもない"},` +
	`{"text":"end"}]}`

// write writes to a ResponseRecorder, which never fails.
func write(t *testing.T, w io.Writer, s string) {
	t.Helper()
	if _, err := io.WriteString(w, s); err != nil {
		t.Errorf("write: %v", err)
	}
}

func serveJSON(t *testing.T, body string) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.WriteHeader(http.StatusOK)
		write(t, w, body)
	}
}

func get(t *testing.T, h http.Handler, path string, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, nil)
	for k, v := range header {
		req.Header[k] = v
	}
	rec := httptest.NewRecorder()
	compressResponses(h).ServeHTTP(rec, req)
	return rec
}

func gunzip(t *testing.T, body io.Reader) string {
	t.Helper()
	zr, err := gzip.NewReader(body)
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	b, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("reading the gzipped body: %v", err)
	}
	return string(b)
}

func TestCompressResponsesGzipsALargeJSONResponse(t *testing.T) {
	t.Parallel()

	rec := get(t, serveJSON(t, songJSON), "/wails/runtime", http.Header{"Accept-Encoding": {"gzip, deflate, br"}})
	if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("Content-Encoding = %q, want gzip", got)
	}
	if got := rec.Header().Get("Vary"); got != "Accept-Encoding" {
		t.Errorf("Vary = %q, want Accept-Encoding", got)
	}
	if got := rec.Header().Get("Content-Length"); got != "" {
		t.Errorf("Content-Length = %q, want none", got)
	}
	if rec.Body.Len() >= len(songJSON)/4 {
		t.Errorf("compressed to %d bytes from %d, want under a quarter", rec.Body.Len(), len(songJSON))
	}
	if got := gunzip(t, rec.Body); got != songJSON {
		t.Errorf("unpacked body differs from what was written")
	}
}

func TestCompressResponsesSendsTheRestAsItIs(t *testing.T) {
	t.Parallel()

	gzipOK := http.Header{"Accept-Encoding": {"gzip"}}
	tests := []struct {
		name     string
		path     string
		header   http.Header
		handler  http.HandlerFunc
		wantVary bool
	}{
		{name: "the browser takes no gzip", path: "/wails/runtime", handler: serveJSON(t, songJSON), wantVary: true},
		{name: "the browser refuses gzip", path: "/wails/runtime", header: http.Header{"Accept-Encoding": {"gzip;q=0"}},
			handler: serveJSON(t, songJSON), wantVary: true},
		{name: "a small response", path: "/wails/runtime", header: gzipOK, handler: serveJSON(t, `{"ok":true}`),
			wantVary: true},
		{name: "the sign-in", path: "/auth/signin/begin", header: gzipOK, handler: serveJSON(t, songJSON), wantVary: true},
		{name: "a range of a file", path: "/assets/a.js", header: http.Header{"Accept-Encoding": {"gzip"},
			"Range": {"bytes=0-99"}}, handler: serveJSON(t, songJSON), wantVary: true},
		{name: "a call marked uncompressed", path: "/wails/runtime", header: gzipOK, wantVary: true,
			handler: func(w http.ResponseWriter, r *http.Request) {
				Uncompressed(r.Context())
				serveJSON(t, songJSON)(w, r)
			}},
		{name: "a response that sets a cookie", path: "/wails/runtime", header: gzipOK, wantVary: true,
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.SetCookie(w, &http.Cookie{Name: "a", Value: "b", Secure: true, HttpOnly: true,
					SameSite: http.SameSiteLaxMode})
				serveJSON(t, songJSON)(w, r)
			}},
		{name: "a response compressed already", path: "/wails/runtime", header: gzipOK, wantVary: true,
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Encoding", "br")
				serveJSON(t, songJSON)(w, r)
			}},
		{name: "an image", path: "/assets/cover.png", header: gzipOK,
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "image/png")
				write(t, w, songJSON)
			}},
		{name: "an event stream", path: "/wails/events", header: gzipOK,
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				write(t, w, songJSON)
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := get(t, tt.handler, tt.path, tt.header)
			if got := rec.Header().Get("Content-Encoding"); got == "gzip" {
				t.Fatalf("Content-Encoding = gzip, want the response as it is")
			}
			if got := rec.Header().Get("Vary") == "Accept-Encoding"; got != tt.wantVary {
				t.Errorf("Vary: Accept-Encoding = %v, want %v", got, tt.wantVary)
			}
			if rec.Code != http.StatusOK {
				t.Errorf("status = %d, want 200", rec.Code)
			}
		})
	}
}

func TestCompressResponsesKeepsTheStatusOfAResponseWithNoBody(t *testing.T) {
	t.Parallel()

	rec := get(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotModified)
	}), "/", http.Header{"Accept-Encoding": {"gzip"}})
	if rec.Code != http.StatusNotModified {
		t.Errorf("status = %d, want 304", rec.Code)
	}
	if got := rec.Header().Get("Content-Encoding"); got != "" {
		t.Errorf("Content-Encoding = %q, want none", got)
	}
}

func TestCompressResponsesGzipsManySmallWritesAndSniffsTheirType(t *testing.T) {
	t.Parallel()

	page := "<!doctype html><html><body>" + strings.Repeat("<p>歌</p>", 400) + "</body></html>"
	rec := get(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("ETag", `"abc"`)
		for i := 0; i < len(page); i += 100 {
			write(t, w, page[i:min(i+100, len(page))])
		}
	}), "/", http.Header{"Accept-Encoding": {"gzip"}})
	if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("Content-Encoding = %q, want gzip", got)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", got)
	}
	if got := rec.Header().Get("ETag"); got != `W/"abc"` {
		t.Errorf("ETag = %q, want W/\"abc\"", got)
	}
	if got := gunzip(t, rec.Body); got != page {
		t.Errorf("unpacked body differs from what was written")
	}
}

func TestCompressResponsesFlushesWhatsWritten(t *testing.T) {
	t.Parallel()

	var flushed int
	rec := get(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		write(t, w, "first")
		f, ok := w.(http.Flusher)
		if !ok {
			t.Fatalf("the handler's writer %T can't flush", w)
		}
		f.Flush()
		inner, ok := w.(interface{ Unwrap() http.ResponseWriter }).Unwrap().(*httptest.ResponseRecorder)
		if !ok {
			t.Fatalf("the writer under %T isn't the recorder", w)
		}
		flushed = inner.Body.Len()
	}), "/", http.Header{"Accept-Encoding": {"gzip"}})
	if flushed != len("first") {
		t.Errorf("flushed %d bytes, want %d", flushed, len("first"))
	}
	if got := rec.Body.String(); got != "first" {
		t.Errorf("body = %q, want first", got)
	}
}

func TestCompressResponsesLeavesAnUpgradeAlone(t *testing.T) {
	t.Parallel()

	rec := get(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if _, ok := w.(*httptest.ResponseRecorder); !ok {
			t.Errorf("the handler got %T, want the server's own writer", w)
		}
	}), "/wails/ws", http.Header{"Accept-Encoding": {"gzip"}, "Upgrade": {"websocket"}})
	if got := rec.Header().Get("Vary"); got != "" {
		t.Errorf("Vary = %q, want none", got)
	}
}

func TestAcceptsGzip(t *testing.T) {
	t.Parallel()

	tests := []struct {
		header []string
		want   bool
	}{
		{nil, false},
		{[]string{"gzip"}, true},
		{[]string{"gzip, deflate, br"}, true},
		{[]string{"br", "GZIP"}, true},
		{[]string{"br;q=1.0, gzip;q=0.8"}, true},
		{[]string{"gzip;q=0"}, false},
		{[]string{"gzip; q=0.000"}, false},
		{[]string{"deflate, br"}, false},
		{[]string{"x-gzip"}, false},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.header, "|"), func(t *testing.T) {
			t.Parallel()
			if got := acceptsGzip(tt.header); got != tt.want {
				t.Errorf("acceptsGzip(%q) = %v, want %v", tt.header, got, tt.want)
			}
		})
	}
}
