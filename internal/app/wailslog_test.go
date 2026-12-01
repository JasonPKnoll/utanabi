package app

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestWailsDebugLinesNeverReachTheLog(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	log := slog.New(atLeastInfo{slog.NewJSONHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug})}).
		With(slog.String("component", "wails"))
	log.Debug("Runtime call:", "method", "translations.Service.ChooseOwn", "args", `{"key":"sk-secret"}`)
	log.Info("WebSocket client connected")
	got := out.String()
	if strings.Contains(got, "sk-secret") || !strings.Contains(got, "WebSocket client connected") {
		t.Errorf("log = %q, want the info line and no debug line", got)
	}
}
