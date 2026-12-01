package spotify

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/redact"
)

// Linked is the song a pasted Spotify link is of: the track's name and artists, to search lyrics with, and its
// length, to pick the lyrics that fit it.
type Linked struct {
	TrackID    string `json:"trackId"`
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	DurationMS int64  `json:"durationMs"`
}

var (
	trackIDPattern = regexp.MustCompile(`^[0-9A-Za-z]{22}$`)
	errBadLink     = fault.Invalid("link", "isn't a link to a song on Spotify; use Share, then Copy Song Link")
	errNoTrack     = fault.Invalid("link", "is to a song Spotify can't find")
)

// ParseTrackLink reads a track's ID from a link to it, as Spotify's Share, then Copy Song Link, writes it
// (open.spotify.com/track/…, with or without a language part such as /intl-ja/ and ?si=…), or from a spotify:track: URI.
func ParseTrackLink(link string) (string, error) {
	link = strings.TrimSpace(link)
	if len(link) > 500 {
		return "", errBadLink
	}
	if id, ok := strings.CutPrefix(link, "spotify:track:"); ok {
		if trackIDPattern.MatchString(id) {
			return id, nil
		}
		return "", errBadLink
	}
	if !strings.Contains(link, "://") {
		link = "https://" + link
	}
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || strings.ToLower(u.Hostname()) != "open.spotify.com" {
		return "", errBadLink
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) > 0 && strings.HasPrefix(parts[0], "intl-") {
		parts = parts[1:]
	}
	if len(parts) != 2 || parts[0] != "track" || !trackIDPattern.MatchString(parts[1]) {
		return "", errBadLink
	}
	return parts[1], nil
}

// FromLink reads the song a Spotify link is of: with the owner's Spotify, its name, artists, and length; for someone
// who hasn't connected Spotify, or can't (Spotify lets an app in development mode have only a few people), its name
// alone, from Spotify's public oEmbed.
func (p *Player) FromLink(ctx context.Context, link string) (Linked, error) {
	id, err := ParseTrackLink(link)
	if err != nil {
		return Linked{}, err
	}
	track, err := p.linkedTrack(ctx, id)
	if withoutSpotify(err) {
		title, err := p.publicTitle(ctx, id)
		if err != nil {
			return Linked{}, err
		}
		return Linked{TrackID: id, Title: title}, nil
	}
	if err != nil {
		return Linked{}, err
	}
	return Linked{TrackID: track.ID, Title: track.Name, Artist: strings.Join(track.Artists, ", "),
		DurationMS: track.DurationMS}, nil
}

// SetTrack makes the track at link the song's Spotify track, for a song just added from that link.
func (p *Player) SetTrack(ctx context.Context, songID int64, link string) error {
	if songID <= 0 {
		return fault.Invalid("songId", "must be positive")
	}
	id, err := ParseTrackLink(link)
	if err != nil {
		return err
	}
	if _, err := p.repo.Song(ctx, songID); err != nil {
		return err
	}
	track, err := p.linkedTrack(ctx, id)
	if withoutSpotify(err) {
		// The track as far as Spotify's public oEmbed knows it: there, with its length to come once it plays.
		if _, err := p.publicTitle(ctx, id); err != nil {
			return err
		}
		track, err = Track{ID: id}, nil
	}
	if err != nil {
		return err
	}
	return p.repo.SaveTrack(ctx, songID, track, p.now())
}

// withoutSpotify reports whether err is the owner's Spotify not being there to ask: not connected, or disconnected.
func withoutSpotify(err error) bool {
	return errors.Is(err, errNotConnected) || errors.Is(err, errDisconnected)
}

func (p *Player) publicTitle(ctx context.Context, id string) (string, error) {
	title, err := p.api.PublicTitle(ctx, id)
	if errors.Is(err, fault.ErrNotFound) {
		return "", errNoTrack
	}
	return title, friendly(err)
}

func (p *Player) linkedTrack(ctx context.Context, id string) (Track, error) {
	var track Track
	err := p.withToken(ctx, func(access redact.Secret) error {
		var err error
		track, err = p.api.Track(ctx, access, id)
		return err
	})
	if errors.Is(err, fault.ErrNotFound) {
		return Track{}, errNoTrack
	}
	return track, err
}
