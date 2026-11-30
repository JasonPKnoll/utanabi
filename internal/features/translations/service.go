package translations

import (
	"context"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/app"
)

// Service is the bound Wails service for translations. Every exported method here is callable by the frontend.
type Service struct {
	t *Translator
}

// NewService returns the service over repo, translating with local or a model server made by servers. accounts is
// true in server mode, where only an admin changes what translates.
func NewService(repo Repository, local LocalModel, servers ServerModels, accounts bool) *Service {
	return &Service{t: NewTranslator(repo, local, servers, accounts, time.Now)}
}

// Status says whether songs can be translated now, with what, and how far the local model's install is.
func (s *Service) Status(ctx context.Context) (Status, error) {
	status, err := s.t.Status(ctx)
	return status, app.Fail(ctx, err)
}

// SongEnglish is the song's English as kept, with no lines for a song not translated yet.
func (s *Service) SongEnglish(ctx context.Context, songID int64) (SongEnglish, error) {
	english, err := s.t.SongEnglish(ctx, songID)
	return english, app.Fail(ctx, err)
}

// Translate translates the song and keeps it, or returns it as kept when it's been translated before, unless again.
func (s *Service) Translate(ctx context.Context, songID int64, again bool) (SongEnglish, error) {
	english, err := s.t.Translate(ctx, songID, again)
	return english, app.Fail(ctx, err)
}

// UseLocal translates with the model installed on this machine.
func (s *Service) UseLocal(ctx context.Context) error {
	return app.Fail(ctx, s.t.UseLocal(ctx))
}

// UseServer translates with a model server of your own, once it answers.
func (s *Service) UseServer(ctx context.Context, server ServerSettings) error {
	return app.Fail(ctx, s.t.UseServer(ctx, server))
}

// TurnOff stops translating songs.
func (s *Service) TurnOff(ctx context.Context) error {
	return app.Fail(ctx, s.t.TurnOff(ctx))
}

// InstallLocal starts downloading the local model. Status shows how far it is.
func (s *Service) InstallLocal(ctx context.Context) error {
	return app.Fail(ctx, s.t.InstallLocal(ctx))
}

// RemoveLocal deletes the local model.
func (s *Service) RemoveLocal(ctx context.Context) error {
	return app.Fail(ctx, s.t.RemoveLocal(ctx))
}
