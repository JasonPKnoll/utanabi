package translations

import (
	"context"
	"net/http"
)

// Remotes is the Remote that reaches model servers and translation services over HTTP.
type Remotes struct {
	client *http.Client
	// base is the address a service is reached at: its own, except in tests.
	base func(svc ServiceInfo) string
}

func NewRemotes(client *http.Client) *Remotes {
	return &Remotes{client: client, base: serviceBase}
}

// serviceBase is where a service's API is: an OpenAI-style one's chat API up to /v1, or empty for the SDK's own.
func serviceBase(svc ServiceInfo) string {
	return svc.chatURL
}

func (r *Remotes) Model(s Settings) Model {
	if s.Engine == EngineServer {
		return &ChatServer{base: s.URL, model: s.Model, mode: s.Mode, key: s.Key, client: r.client}
	}
	svc, ok := serviceByID(s.Service)
	if !ok {
		return unknownService{}
	}
	switch svc.ID {
	case ServiceDeepL:
		return &DeepL{key: s.Key, client: r.client, base: r.base(svc)}
	case ServiceAnthropic:
		return newClaude(s.Model, s.Key, r.client, r.base(svc))
	}
	return &ChatServer{base: r.base(svc), model: s.Model, mode: ModeSong, key: s.Key, client: r.client}
}

func (r *Remotes) Models(ctx context.Context, s Settings) ([]string, error) {
	svc, ok := serviceByID(s.Service)
	if !ok {
		return nil, errService
	}
	switch svc.ID {
	case ServiceDeepL:
		return []string{}, nil
	case ServiceAnthropic:
		return newClaude("", s.Key, r.client, r.base(svc)).models(ctx)
	}
	return chatModels(ctx, r.client, r.base(svc), s.Key)
}

// unknownService is a kept service the app no longer has: it can't translate.
type unknownService struct{}

func (unknownService) Name() string { return "an unknown service" }

func (unknownService) Translate(context.Context, []string) ([]English, error) { return nil, errService }
