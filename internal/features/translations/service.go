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

// NewService returns the service over repo, translating with local, or a model server or a service reached by remote.
// accounts is true in server mode, where only an admin changes what translates for everyone, and each account can
// choose a service of its own.
func NewService(repo Repository, local LocalModel, remote Remote, accounts bool) *Service {
	return &Service{t: NewTranslator(repo, local, remote, accounts, time.Now)}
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

// UseService translates with a translation service, with a key, for everyone, once it answers.
func (s *Service) UseService(ctx context.Context, service ServiceSettings) error {
	return app.Fail(ctx, s.t.UseService(ctx, service))
}

// ChooseOwn translates your songs with a translation service and your own key, once it answers. Your key is never
// given back, to you or anyone else.
func (s *Service) ChooseOwn(ctx context.Context, service ServiceSettings) error {
	return app.Fail(ctx, s.t.ChooseOwn(ctx, service))
}

// ForgetOwn deletes your own service and its key.
func (s *Service) ForgetOwn(ctx context.Context) error {
	return app.Fail(ctx, s.t.ForgetOwn(ctx))
}

// ServiceModels lists a service's models.
func (s *Service) ServiceModels(ctx context.Context, query ModelsQuery) ([]string, error) {
	models, err := s.t.ServiceModels(ctx, query)
	return models, app.Fail(ctx, err)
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
