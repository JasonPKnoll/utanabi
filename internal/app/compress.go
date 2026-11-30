package app

import (
	"compress/gzip"
	"context"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/JasonPKnoll/utanabi/internal/logger"
)

// Below this a response is sent as it is: gzip would save a few bytes at best.
const compressMin = 1024

// compressible reports whether a kind of response is worth compressing: text and JSON. Images and fonts are compressed
// already. An event stream is left alone, since each event has to reach the browser as soon as it's written.
func compressible(media string) bool {
	switch media {
	case "application/javascript", "application/json", "application/manifest+json", "application/xml",
		"image/svg+xml", "text/css", "text/html", "text/javascript", "text/plain", "text/xml":
		return true
	}
	return false
}

type uncompressedKey struct{}

// Uncompressed sends the response to this call as it is, for a call whose answer is a secret. A compressed response's
// size can give away what's in it when it also repeats text someone else chose (BREACH), so a secret is never
// compressed, whatever else is in its response.
func Uncompressed(ctx context.Context) {
	if off, ok := ctx.Value(uncompressedKey{}).(*atomic.Bool); ok {
		off.Store(true)
	}
}

// compressResponses gzips what the server sends, for a browser that takes it, which is most of a song's time on a
// slow connection: its lines and words are JSON that shrinks about eight times. It leaves alone the sign-in's
// responses under /auth/, a response that sets a cookie, one a call marked Uncompressed, and a small one. Only
// responses are compressed; the server never unpacks a compressed request.
func compressResponses(next http.Handler) http.Handler {
	pool := &sync.Pool{}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Upgrade") != "" {
			next.ServeHTTP(w, r)
			return
		}
		off := &atomic.Bool{}
		cw := &compressWriter{
			ResponseWriter: w,
			pool:           pool,
			off:            off,
			accepts: acceptsGzip(r.Header.Values("Accept-Encoding")) && r.Header.Get("Range") == "" &&
				!strings.HasPrefix(r.URL.Path, "/auth/"),
		}
		ctx := context.WithValue(r.Context(), uncompressedKey{}, off)
		next.ServeHTTP(cw, r.WithContext(ctx))
		if err := cw.finish(); err != nil {
			logger.From(ctx).DebugContext(ctx, "response cut short", logger.Err(err))
		}
	})
}

// acceptsGzip reports whether a request's Accept-Encoding takes gzip: listed, and not with q=0.
func acceptsGzip(values []string) bool {
	for _, value := range values {
		for part := range strings.SplitSeq(value, ",") {
			name, params, _ := strings.Cut(part, ";")
			if !strings.EqualFold(strings.TrimSpace(name), "gzip") {
				continue
			}
			key, q, found := strings.Cut(strings.TrimSpace(params), "=")
			if !found || !strings.EqualFold(strings.TrimSpace(key), "q") {
				return true
			}
			weight, err := strconv.ParseFloat(strings.TrimSpace(q), 64)
			return err == nil && weight > 0
		}
	}
	return false
}

// compressWriter holds back the start of a response until it knows whether to compress it: by its headers once the
// handler has set them, and by its size once the handler has written compressMin bytes or finished.
type compressWriter struct {
	http.ResponseWriter
	pool    *sync.Pool
	off     *atomic.Bool
	accepts bool
	status  int
	held    []byte
	started bool
	gz      *gzip.Writer
	// The first failure to write, from a flush, which can't return it, for finish to report.
	err error
}

func (w *compressWriter) WriteHeader(code int) {
	if w.started || code < http.StatusOK {
		w.ResponseWriter.WriteHeader(code)
		return
	}
	if w.status == 0 {
		w.status = code
	}
}

func (w *compressWriter) Write(p []byte) (int, error) {
	if !w.started {
		if len(w.held)+len(p) < compressMin {
			w.held = append(w.held, p...)
			return len(p), nil
		}
		if err := w.start(true, p); err != nil {
			return 0, err
		}
	}
	if w.gz != nil {
		return w.gz.Write(p)
	}
	return w.ResponseWriter.Write(p)
}

// Flush sends what's been written so far, so a response that flushes is never held back.
func (w *compressWriter) Flush() {
	if !w.started {
		if err := w.start(false, nil); err != nil {
			w.err = err
			return
		}
	}
	if w.gz != nil {
		if err := w.gz.Flush(); err != nil {
			w.err = err
			return
		}
	}
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *compressWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// start decides whether to compress, sends the headers, and then what was held back. big is whether the response
// has reached compressMin; next is what's about to be written, to sniff its type when the handler set none.
func (w *compressWriter) start(big bool, next []byte) error {
	w.started = true
	if w.status == 0 {
		w.status = http.StatusOK
	}
	h := w.Header()
	kind := h.Get("Content-Type")
	if kind == "" && len(w.held)+len(next) > 0 {
		// Sniffing reads only the first 512 bytes.
		sniff := w.held[:len(w.held):len(w.held)]
		if len(sniff) < 512 {
			sniff = append(sniff, next[:min(len(next), 512-len(sniff))]...)
		}
		kind = http.DetectContentType(sniff)
		h.Set("Content-Type", kind)
	}
	media, _, err := mime.ParseMediaType(kind)
	if err == nil && compressible(media) {
		h.Add("Vary", "Accept-Encoding")
		if big && w.accepts && !w.off.Load() && w.status != http.StatusNoContent &&
			w.status != http.StatusNotModified && w.status != http.StatusPartialContent &&
			h.Get("Content-Encoding") == "" && len(h.Values("Set-Cookie")) == 0 {
			h.Del("Content-Length")
			h.Set("Content-Encoding", "gzip")
			// The compressed bytes differ from the file's, so its tag can only say they mean the same.
			if tag := h.Get("ETag"); strings.HasPrefix(tag, `"`) {
				h.Set("ETag", "W/"+tag)
			}
			w.gz = w.writer()
		}
	}
	w.ResponseWriter.WriteHeader(w.status)
	held := w.held
	w.held = nil
	if len(held) == 0 {
		return nil
	}
	if w.gz != nil {
		_, err = w.gz.Write(held)
	} else {
		_, err = w.ResponseWriter.Write(held)
	}
	return err
}

func (w *compressWriter) writer() *gzip.Writer {
	if gz, ok := w.pool.Get().(*gzip.Writer); ok {
		gz.Reset(w.ResponseWriter)
		return gz
	}
	return gzip.NewWriter(w.ResponseWriter)
}

// finish sends a response too small to have started, and ends a compressed one.
func (w *compressWriter) finish() error {
	if w.err != nil {
		return w.err
	}
	if !w.started {
		if w.status == 0 && len(w.held) == 0 {
			return nil
		}
		return w.start(false, nil)
	}
	if w.gz == nil {
		return nil
	}
	err := w.gz.Close()
	w.pool.Put(w.gz)
	w.gz = nil
	return err
}
