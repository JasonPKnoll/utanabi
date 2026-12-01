package spotify

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/redact"
)

func TestParseTrackLink(t *testing.T) {
	t.Parallel()

	tests := []struct {
		link, want string
	}{
		{"https://open.spotify.com/track/" + kazeTrack + "?si=abc123", kazeTrack},
		{"https://open.spotify.com/intl-ja/track/" + kazeTrack, kazeTrack},
		{"open.spotify.com/track/" + kazeTrack, kazeTrack},
		{"spotify:track:" + kazeTrack, kazeTrack},
		{"https://open.spotify.com/album/" + kazeTrack, ""},
		{"https://example.com/track/" + kazeTrack, ""},
		{"https://open.spotify.com/track/short", ""},
	}
	for _, tt := range tests {
		got, err := ParseTrackLink(tt.link)
		if tt.want == "" {
			if !errors.Is(err, errBadLink) {
				t.Errorf("ParseTrackLink(%q) = %q, %v; want %v", tt.link, got, err, errBadLink)
			}
			continue
		}
		if err != nil || got != tt.want {
			t.Errorf("ParseTrackLink(%q) = %q, %v; want %q", tt.link, got, err, tt.want)
		}
	}
}

func TestFromLinkReadsTheTrack(t *testing.T) {
	t.Parallel()

	p := newTestPlayer(newFakeRepo(), newFakeAPI())
	got, err := p.FromLink(t.Context(), "https://open.spotify.com/track/"+kazeTrack+"?si=x")
	want := Linked{TrackID: kazeTrack, Title: "Shinunoga E-Wa", Artist: "Fujii Kaze", DurationMS: 185500}
	if err != nil || got != want {
		t.Errorf("FromLink = %+v, %v; want %+v", got, err, want)
	}
	if _, err := p.FromLink(t.Context(), "spotify:track:2222222222222222222222"); !errors.Is(err, errNoTrack) {
		t.Errorf("a track Spotify doesn't have: %v, want %v", err, errNoTrack)
	}
}

func TestFromLinkWithoutSpotifyConnectedNamesTheTrack(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	repo.link = nil
	p := newTestPlayer(repo, newFakeAPI())
	got, err := p.FromLink(t.Context(), "spotify:track:"+kazeTrack)
	if want := (Linked{TrackID: kazeTrack, Title: "Shinunoga E-Wa"}); err != nil || got != want {
		t.Errorf("FromLink without Spotify = %+v, %v; want %+v", got, err, want)
	}
	if _, err := p.FromLink(t.Context(), "spotify:track:2222222222222222222222"); !errors.Is(err, errNoTrack) {
		t.Errorf("a track Spotify doesn't have: %v, want %v", err, errNoTrack)
	}
	if err := p.SetTrack(t.Context(), 1, "spotify:track:"+kazeTrack); err != nil {
		t.Fatalf("SetTrack without Spotify: %v", err)
	}
	if got := repo.tracks[1]; got.ID != kazeTrack {
		t.Errorf("track = %+v, want the linked one", got)
	}
}

func TestSetTrackKeepsTheLinkedTrackForTheSong(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	p := newTestPlayer(repo, newFakeAPI())
	if err := p.SetTrack(t.Context(), 1, "spotify:track:"+kazeTrack); err != nil {
		t.Fatalf("SetTrack: %v", err)
	}
	if got := repo.tracks[1]; got.ID != kazeTrack || got.DurationMS != 185500 {
		t.Errorf("track = %+v, want the linked one", got)
	}
	if err := p.SetTrack(t.Context(), 9, "spotify:track:"+kazeTrack); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("a song not in the library: %v, want not found", err)
	}
}

func TestWebAPITrack(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/tracks/"+kazeTrack {
			w.WriteHeader(http.StatusNotFound)
			if _, err := w.Write([]byte(`{"error":{"status":404,"message":"Resource not found"}}`)); err != nil {
				t.Errorf("write: %v", err)
			}
			return
		}
		_, err := w.Write([]byte(`{"id":"` + kazeTrack + `","name":"Shinunoga E-Wa","duration_ms":185500,` +
			`"artists":[{"name":"Fujii Kaze"}]}`))
		if err != nil {
			t.Errorf("write: %v", err)
		}
	}))
	t.Cleanup(srv.Close)
	api := NewWebAPI(srv.URL, srv.URL, "client")
	got, err := api.Track(t.Context(), redact.New("a"), kazeTrack)
	if err != nil || got.Name != "Shinunoga E-Wa" || got.DurationMS != 185500 || len(got.Artists) != 1 {
		t.Errorf("Track = %+v, %v", got, err)
	}
	if _, err := api.Track(t.Context(), redact.New("a"), "2222222222222222222222"); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("a missing track: %v, want not found", err)
	}
}

func TestWebAPIPublicTitle(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("url") != "https://open.spotify.com/track/"+kazeTrack {
			http.NotFound(w, r)
			return
		}
		if _, err := w.Write([]byte(`{"title":"Shinunoga E-Wa","type":"rich"}`)); err != nil {
			t.Errorf("write: %v", err)
		}
	}))
	t.Cleanup(srv.Close)
	api := NewWebAPI(srv.URL, srv.URL, "client")
	api.oembed = srv.URL
	if got, err := api.PublicTitle(t.Context(), kazeTrack); err != nil || got != "Shinunoga E-Wa" {
		t.Errorf("PublicTitle = %q, %v", got, err)
	}
	if _, err := api.PublicTitle(t.Context(), "2222222222222222222222"); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("a missing track: %v, want not found", err)
	}
}
