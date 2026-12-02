// Package links reads which Spotify track or YouTube video a pasted link is to, as their apps' Share buttons write
// them. It's shared by the slices that take such links: spotify and youtube to play one, and songs to find the song
// in your library that one is of.
package links

import (
	"net/url"
	"regexp"
	"strings"
)

// MaxLen is the longest link worth reading; no real share link comes near it.
const MaxLen = 500

var (
	trackID = regexp.MustCompile(`^[0-9A-Za-z]{22}$`)
	videoID = regexp.MustCompile(`^[0-9A-Za-z_-]{11}$`)
)

// SpotifyTrack reads a track's ID from a link to it, as Spotify's Share, then Copy Song Link, writes it
// (open.spotify.com/track/…, with or without a language part such as /intl-ja/ and ?si=…), or from a spotify:track:
// URI. ok is false for anything else.
func SpotifyTrack(link string) (id string, ok bool) {
	link = strings.TrimSpace(link)
	if len(link) > MaxLen {
		return "", false
	}
	if id, found := strings.CutPrefix(link, "spotify:track:"); found {
		return id, trackID.MatchString(id)
	}
	u, ok := parse(link)
	if !ok || strings.ToLower(u.Hostname()) != "open.spotify.com" {
		return "", false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) > 0 && strings.HasPrefix(parts[0], "intl-") {
		parts = parts[1:]
	}
	if len(parts) != 2 || parts[0] != "track" || !trackID.MatchString(parts[1]) {
		return "", false
	}
	return parts[1], true
}

// YouTubeVideo reads a video's ID from a link to it, as YouTube, YouTube Music, and their share buttons write them
// (youtube.com/watch?v=…, youtu.be/…, music.youtube.com/watch?v=…, /shorts/…, /embed/…, /live/…). A bare ID isn't a
// link: ok is false for it, as for anything else.
func YouTubeVideo(link string) (id string, ok bool) {
	link = strings.TrimSpace(link)
	if link == "" || len(link) > MaxLen {
		return "", false
	}
	u, ok := parse(link)
	if !ok {
		return "", false
	}
	switch strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") {
	case "youtu.be":
		id = strings.Trim(u.Path, "/")
	case "youtube.com", "m.youtube.com", "music.youtube.com", "youtube-nocookie.com":
		if u.Path == "/watch" {
			id = u.Query().Get("v")
			break
		}
		for _, prefix := range []string{"/shorts/", "/embed/", "/live/", "/v/"} {
			if rest, found := strings.CutPrefix(u.Path, prefix); found {
				id = strings.Trim(rest, "/")
			}
		}
	}
	return id, videoID.MatchString(id)
}

// IsYouTubeID reports whether s is a YouTube video ID on its own.
func IsYouTubeID(s string) bool {
	return videoID.MatchString(s)
}

// parse reads an http or https link, with or without its scheme.
func parse(link string) (*url.URL, bool) {
	if !strings.Contains(link, "://") {
		link = "https://" + link
	}
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, false
	}
	return u, true
}
