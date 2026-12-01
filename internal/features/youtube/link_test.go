package youtube

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/redact"
)

func TestSongOfReadsTheSongFromAVideo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		title, channel, wantTitle, wantArtist string
	}{
		{"YOASOBI「夜に駆ける」Official Music Video", "Ayase / YOASOBI", "夜に駆ける", "YOASOBI"},
		{"【MV】残響散歌 / Aimer", "Aimer Official YouTube Channel", "残響散歌", "Aimer"},
		{"Fujii Kaze - Shinunoga E-Wa (Official Video)", "Fujii Kaze", "Shinunoga E-Wa", "Fujii Kaze"},
		{"Shinunoga E-Wa", "Fujii Kaze - Topic", "Shinunoga E-Wa", "Fujii Kaze"},
		{"群青 - YOASOBI", "YOASOBI", "群青", "YOASOBI"},
		{"Lemon / 米津玄師", "Kenshi Yonezu 米津玄師", "Lemon", "米津玄師"},
		{"隙 MV", "yuri", "隙", "yuri"},
		{"『KICK BACK』", "米津玄師", "KICK BACK", "米津玄師"},
	}
	for _, tt := range tests {
		title, artist := songOf(tt.title, tt.channel)
		if title != tt.wantTitle || artist != tt.wantArtist {
			t.Errorf("songOf(%q, %q) = %q, %q; want %q, %q", tt.title, tt.channel, title, artist, tt.wantTitle,
				tt.wantArtist)
		}
	}
}

func TestFromLinkLooksTheVideoUp(t *testing.T) {
	t.Parallel()

	video := Video{ID: "dQw4w9WgXcQ", Title: "YOASOBI「夜に駆ける」Official Music Video", Channel: "Ayase / YOASOBI",
		DurationMS: 261000}
	tests := []struct {
		name   string
		key    string
		search *fakeSearch
		want   Linked
	}{
		{name: "with a key, its length too", key: "k", search: &fakeSearch{found: []Video{video}},
			want: Linked{VideoID: video.ID, Title: "夜に駆ける", Artist: "YOASOBI", DurationMS: 261000}},
		{name: "without a key, from oEmbed", search: &fakeSearch{titles: []Video{{ID: video.ID, Title: video.Title,
			Channel: video.Channel}}}, want: Linked{VideoID: video.ID, Title: "夜に駆ける", Artist: "YOASOBI"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := NewFinder(newFakeRepo(), &fakeKeys{key: tt.key}, redact.Secret{}, tt.search, time.Now)
			got, err := f.FromLink(t.Context(), "https://youtu.be/"+video.ID)
			if err != nil || got != tt.want {
				t.Errorf("FromLink = %+v, %v; want %+v", got, err, tt.want)
			}
		})
	}
	f := NewFinder(newFakeRepo(), &fakeKeys{}, redact.Secret{}, &fakeSearch{}, time.Now)
	if _, err := f.FromLink(t.Context(), "https://youtu.be/"+video.ID); !errors.Is(err, errNoVideo) {
		t.Errorf("a video that isn't there: %v, want %v", err, errNoVideo)
	}
	if _, err := f.FromLink(t.Context(), "https://example.com/video"); !errors.Is(err, errBadLink) {
		t.Errorf("not a YouTube link: %v, want %v", err, errBadLink)
	}
}

func TestOEmbedTitle(t *testing.T) {
	t.Parallel()

	var asked string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.Query().Get("url")
		if r.URL.Query().Get("url") != "https://www.youtube.com/watch?v=dQw4w9WgXcQ" {
			http.NotFound(w, r)
			return
		}
		if _, err := w.Write([]byte(`{"title":"群青","author_name":"YOASOBI"}`)); err != nil {
			t.Errorf("write: %v", err)
		}
	}))
	t.Cleanup(srv.Close)
	a := NewDataAPI(srv.URL)
	a.oembed = srv.URL
	got, err := a.Title(t.Context(), "dQw4w9WgXcQ")
	if err != nil || got != (Video{ID: "dQw4w9WgXcQ", Title: "群青", Channel: "YOASOBI"}) {
		t.Errorf("Title = %+v, %v (asked %q)", got, err, asked)
	}
	if _, err := a.Title(t.Context(), "aaaaaaaaaaa"); err == nil {
		t.Error("Title of a video that isn't there: no error")
	}
}
