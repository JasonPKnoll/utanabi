package youtube

import (
	"context"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/app"
	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/redact"
)

// Service is the bound Wails service for YouTube. Every exported method here is callable by the frontend. Off (not
// server mode), Status says so and the rest refuse.
type Service struct {
	finder  *Finder
	enabled bool
}

var errNotSetUp = fault.Invalid("youtube", "isn't set up on this server")

// NewService returns the service over repo, searching with the key an admin enters (kept in keys) or else serverKey,
// which is empty when the server has none.
func NewService(repo Repository, keys Keys, serverKey redact.Secret, search Search, enabled bool) *Service {
	return &Service{finder: NewFinder(repo, keys, serverKey, search, time.Now), enabled: enabled}
}

// Status says whether YouTube can be used here, whether it can search for videos, and with which key.
func (s *Service) Status(ctx context.Context) (Status, error) {
	if !s.enabled {
		return Status{}, nil
	}
	status, err := s.finder.Status(ctx)
	return status, app.Fail(ctx, err)
}

// SetAPIKey checks a YouTube Data API key with Google and keeps it, sealed, for everyone's searches. Admins only.
func (s *Service) SetAPIKey(ctx context.Context, key string) error {
	if !s.enabled {
		return app.Fail(ctx, errNotSetUp)
	}
	return app.Fail(ctx, s.finder.SetAPIKey(ctx, key))
}

// ClearAPIKey forgets the key an admin entered. Admins only.
func (s *Service) ClearAPIKey(ctx context.Context) error {
	if !s.enabled {
		return app.Fail(ctx, errNotSetUp)
	}
	return app.Fail(ctx, s.finder.ClearAPIKey(ctx))
}

// Video is your video for the song: the one you chose or search found before, or else one search finds now. Its ID
// is empty when there's none.
func (s *Service) Video(ctx context.Context, songID int64) (Video, error) {
	if !s.enabled {
		return Video{}, app.Fail(ctx, errNotSetUp)
	}
	video, err := s.finder.Video(ctx, songID)
	return video, app.Fail(ctx, err)
}

// SetVideo makes the video at link, a YouTube or YouTube Music link, your video for the song.
func (s *Service) SetVideo(ctx context.Context, songID int64, link string) (Video, error) {
	if !s.enabled {
		return Video{}, app.Fail(ctx, errNotSetUp)
	}
	video, err := s.finder.SetVideo(ctx, songID, link)
	return video, app.Fail(ctx, err)
}

// FromLink reads the song a pasted YouTube or YouTube Music link is of, to search lyrics for it.
func (s *Service) FromLink(ctx context.Context, link string) (Linked, error) {
	if !s.enabled {
		return Linked{}, app.Fail(ctx, errNotSetUp)
	}
	linked, err := s.finder.FromLink(ctx, link)
	return linked, app.Fail(ctx, err)
}

// ForgetVideo drops your video for the song, so the next look searches again.
func (s *Service) ForgetVideo(ctx context.Context, songID int64) error {
	if !s.enabled {
		return app.Fail(ctx, errNotSetUp)
	}
	return app.Fail(ctx, s.finder.ForgetVideo(ctx, songID))
}

// SetOffset shifts the song's lyrics by offsetMs, yours alone, to line them up with your video.
func (s *Service) SetOffset(ctx context.Context, songID, offsetMs int64) error {
	if !s.enabled {
		return app.Fail(ctx, errNotSetUp)
	}
	return app.Fail(ctx, s.finder.SetOffset(ctx, songID, offsetMs))
}
