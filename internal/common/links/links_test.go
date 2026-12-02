package links

import (
	"strings"
	"testing"
)

func TestSpotifyTrack(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, link, want string
		ok               bool
	}{
		{"share link", "https://open.spotify.com/track/4uLU6hMCjMI75M1A2tKUQC?si=abc", "4uLU6hMCjMI75M1A2tKUQC", true},
		{"language part", "https://open.spotify.com/intl-ja/track/4uLU6hMCjMI75M1A2tKUQC", "4uLU6hMCjMI75M1A2tKUQC", true},
		{"no scheme", "open.spotify.com/track/4uLU6hMCjMI75M1A2tKUQC", "4uLU6hMCjMI75M1A2tKUQC", true},
		{"uri", "spotify:track:4uLU6hMCjMI75M1A2tKUQC", "4uLU6hMCjMI75M1A2tKUQC", true},
		{"an album", "https://open.spotify.com/album/4uLU6hMCjMI75M1A2tKUQC", "", false},
		{"another site", "https://example.com/track/4uLU6hMCjMI75M1A2tKUQC", "", false},
		{"a short id", "spotify:track:abc", "", false},
		{"words", "夜に駆ける", "", false},
		{"too long", "https://open.spotify.com/track/" + strings.Repeat("a", MaxLen), "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := SpotifyTrack(tt.link)
			if ok != tt.ok || (ok && got != tt.want) {
				t.Errorf("SpotifyTrack(%q) = %q, %v; want %q, %v", tt.link, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestYouTubeVideo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, link, want string
		ok               bool
	}{
		{"watch", "https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=10", "dQw4w9WgXcQ", true},
		{"short link", "https://youtu.be/dQw4w9WgXcQ?si=x", "dQw4w9WgXcQ", true},
		{"music", "music.youtube.com/watch?v=dQw4w9WgXcQ", "dQw4w9WgXcQ", true},
		{"shorts", "https://youtube.com/shorts/dQw4w9WgXcQ", "dQw4w9WgXcQ", true},
		{"a bare id is no link", "dQw4w9WgXcQ", "", false},
		{"a channel", "https://www.youtube.com/@someone", "", false},
		{"another site", "https://example.com/watch?v=dQw4w9WgXcQ", "", false},
		{"not http", "ftp://youtu.be/dQw4w9WgXcQ", "", false},
		{"empty", "  ", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := YouTubeVideo(tt.link)
			if ok != tt.ok || (ok && got != tt.want) {
				t.Errorf("YouTubeVideo(%q) = %q, %v; want %q, %v", tt.link, got, ok, tt.want, tt.ok)
			}
		})
	}
}
