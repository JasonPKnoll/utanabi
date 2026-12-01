package app

import (
	"context"
	"log/slog"
)

// atLeastInfo drops Wails's debug lines, whatever the app's log level: Wails logs every call's arguments at debug,
// and an argument can be a secret, such as a translation service's key or the YouTube key pasted in Settings.
type atLeastInfo struct {
	slog.Handler
}

func (h atLeastInfo) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= slog.LevelInfo && h.Handler.Enabled(ctx, level)
}

func (h atLeastInfo) Handle(ctx context.Context, r slog.Record) error {
	if r.Level < slog.LevelInfo {
		return nil
	}
	return h.Handler.Handle(ctx, r)
}

func (h atLeastInfo) WithAttrs(attrs []slog.Attr) slog.Handler {
	return atLeastInfo{h.Handler.WithAttrs(attrs)}
}

func (h atLeastInfo) WithGroup(name string) slog.Handler {
	return atLeastInfo{h.Handler.WithGroup(name)}
}
