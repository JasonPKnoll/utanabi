package config_test

import (
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/config"
)

func platform(t *testing.T, name string, env map[string]string) config.Platform {
	t.Helper()
	dir := t.TempDir()
	return config.Platform{
		Name:   name,
		Dirs:   config.Dirs{Config: dir, Data: dir, Log: dir},
		Getenv: func(k string) string { return env[k] },
	}
}

func writeSettings(t *testing.T, p config.Platform, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(p.Dirs.Config, config.SettingsFile), []byte(body), 0o600); err != nil {
		t.Fatalf("write settings: %v", err)
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Parallel()

	p := platform(t, "desktop", nil)
	cfg, err := config.Load(p)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := cfg.LogLevel, slog.LevelInfo; got != want {
		t.Errorf("LogLevel = %v, want %v", got, want)
	}
	if got, want := cfg.DBPath, filepath.Join(p.Dirs.Data, "utanabi.db"); got != want {
		t.Errorf("DBPath = %q, want %q", got, want)
	}
	if got, want := cfg.DBBusyTimeout, 5*time.Second; got != want {
		t.Errorf("DBBusyTimeout = %v, want %v", got, want)
	}
	if got, want := cfg.DictionaryPath, filepath.Join(p.Dirs.Data, "dictionary.db"); got != want {
		t.Errorf("DictionaryPath = %q, want %q", got, want)
	}
	if got, want := cfg.Platform, "desktop"; got != want {
		t.Errorf("Platform = %q, want %q", got, want)
	}
	if got, want := cfg.StudyStreak, 3; got != want {
		t.Errorf("StudyStreak = %d, want %d", got, want)
	}
}

func TestLoadReadsSettingsFile(t *testing.T) {
	t.Parallel()

	p := platform(t, "desktop", nil)
	writeSettings(t, p, `{"log_level":"debug","db_busy_timeout":"2s"}`)

	cfg, err := config.Load(p)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := cfg.LogLevel, slog.LevelDebug; got != want {
		t.Errorf("LogLevel = %v, want %v", got, want)
	}
	if got, want := cfg.DBBusyTimeout, 2*time.Second; got != want {
		t.Errorf("DBBusyTimeout = %v, want %v", got, want)
	}
}

func TestLoadServerReadsEnv(t *testing.T) {
	t.Parallel()

	p := platform(t, "server", map[string]string{
		"UTANABI_LOG_LEVEL":       "warn",
		"UTANABI_ALLOWED_ORIGINS": "https://utanabi.example.com, https://*.example.com",
		"WAILS_SERVER_PORT":       "9000",
	})
	cfg, err := config.Load(p)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := cfg.LogLevel, slog.LevelWarn; got != want {
		t.Errorf("LogLevel = %v, want %v", got, want)
	}
	want := []string{"https://utanabi.example.com", "https://*.example.com"}
	if got := cfg.Server.AllowedOrigins; !slices.Equal(got, want) {
		t.Errorf("AllowedOrigins = %q, want %q", got, want)
	}
}

func TestLoadDesktopIgnoresEnv(t *testing.T) {
	t.Parallel()

	p := platform(t, "desktop", nil)
	p.Getenv = nil

	cfg, err := config.Load(p)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := cfg.LogLevel, slog.LevelInfo; got != want {
		t.Errorf("LogLevel = %v, want %v", got, want)
	}
}

func TestLoadRejectsInvalidConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		platform string
		settings string
		env      map[string]string
		wantName string
	}{
		{name: "unknown log level", platform: "desktop", settings: `{"log_level":"loud"}`, wantName: "log_level"},
		{name: "bad busy timeout", platform: "desktop", settings: `{"db_busy_timeout":"soon"}`, wantName: "db_busy_timeout"},
		{name: "negative busy timeout", platform: "desktop", settings: `{"db_busy_timeout":"-1s"}`, wantName: "db_busy_timeout"},
		{name: "unknown setting", platform: "desktop", settings: `{"colour":"blue"}`, wantName: "colour"},
		{name: "study streak of zero", platform: "desktop", settings: `{"study_streak":0}`, wantName: "study_streak"},
		{name: "study streak too long", platform: "desktop", settings: `{"study_streak":11}`, wantName: "study_streak"},
		{name: "study streak not a number", platform: "desktop", settings: `{"study_streak":"three"}`,
			wantName: "study_streak"},
		{name: "short sign-up code", platform: "server", env: map[string]string{"UTANABI_SIGNUP_CODE": "abc"},
			wantName: "UTANABI_SIGNUP_CODE"},
		{name: "no sign-ups an hour", platform: "server", env: map[string]string{"UTANABI_SIGNUPS_PER_HOUR": "0"},
			wantName: "UTANABI_SIGNUPS_PER_HOUR"},
		{name: "sign-ups an hour not a number", platform: "server",
			env: map[string]string{"UTANABI_SIGNUPS_PER_HOUR": "lots"}, wantName: "UTANABI_SIGNUPS_PER_HOUR"},
		{name: "Spotify client ID that isn't one", platform: "server",
			env: map[string]string{"UTANABI_SPOTIFY_CLIENT_ID": "not-a-client-id"}, wantName: "UTANABI_SPOTIFY_CLIENT_ID"},
		{name: "YouTube API key that isn't one", platform: "server",
			env: map[string]string{"UTANABI_YOUTUBE_API_KEY": "short key"}, wantName: "UTANABI_YOUTUBE_API_KEY"},
		{name: "shortcut link that isn't an iCloud shortcut", platform: "server",
			env:      map[string]string{"UTANABI_SHORTCUT_LINK": "https://example.com/shortcuts/abc"},
			wantName: "UTANABI_SHORTCUT_LINK"},
		{name: "song tools neither on nor off", platform: "server", env: map[string]string{"UTANABI_SONG_TOOLS": "maybe"},
			wantName: "UTANABI_SONG_TOOLS"},
		{name: "bad env study streak", platform: "server", env: map[string]string{"UTANABI_STUDY_STREAK": "lots"},
			wantName: "study_streak"},
		{
			name: "dictionary path names a folder", platform: "desktop",
			settings: `{"dictionary_path":"reference/"}`, wantName: "dictionary_path",
		},
		{
			name: "dictionary path with spaces around it", platform: "desktop",
			settings: `{"dictionary_path":" dictionary.db"}`, wantName: "dictionary_path",
		},
		{
			name: "secret key path names a folder", platform: "desktop",
			settings: `{"secret_key_path":"keys/"}`, wantName: "secret_key_path",
		},
		{
			name: "bad env secret key path", platform: "server",
			env: map[string]string{"UTANABI_SECRET_KEY_PATH": "key\x00"}, wantName: "secret_key_path",
		},
		{
			name: "bad env dictionary path", platform: "server",
			env: map[string]string{"UTANABI_DICTIONARY_PATH": "dict\x00.db"}, wantName: "dictionary_path",
		},
		{name: "bad env log level", platform: "server", env: map[string]string{"UTANABI_LOG_LEVEL": "loud"}, wantName: "log_level"},
		{name: "bad port", platform: "server", env: map[string]string{"WAILS_SERVER_PORT": "http"}, wantName: "WAILS_SERVER_PORT"},
		{name: "port out of range", platform: "server", env: map[string]string{"WAILS_SERVER_PORT": "70000"}, wantName: "WAILS_SERVER_PORT"},
		{
			name: "wildcard origin", platform: "server",
			env:      map[string]string{"UTANABI_ALLOWED_ORIGINS": "*"},
			wantName: "UTANABI_ALLOWED_ORIGINS",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := platform(t, tt.platform, tt.env)
			if tt.settings != "" {
				writeSettings(t, p, tt.settings)
			}
			_, err := config.Load(p)
			if err == nil {
				t.Fatal("Load() error = nil, want an error")
			}
			if !strings.Contains(err.Error(), tt.wantName) {
				t.Errorf("Load() error = %q, want it to name %q", err, tt.wantName)
			}
		})
	}
}

func TestLoadSecretKeyPath(t *testing.T) {
	t.Parallel()

	abs := filepath.Join(t.TempDir(), "keys", "utanabi.key")
	tests := []struct {
		name     string
		platform string
		settings string
		env      map[string]string
		want     func(data string) string
		moved    bool
	}{
		{name: "in the data folder by default", platform: "server",
			want: func(data string) string { return filepath.Join(data, "secret.key") }},
		{name: "an absolute path from the settings file", platform: "desktop",
			settings: `{"secret_key_path":` + strconv.Quote(abs) + `}`,
			want:     func(string) string { return abs }, moved: true},
		{name: "the env var in server mode", platform: "server",
			env:  map[string]string{"UTANABI_SECRET_KEY_PATH": abs},
			want: func(string) string { return abs }, moved: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := platform(t, tt.platform, tt.env)
			if tt.settings != "" {
				writeSettings(t, p, tt.settings)
			}
			cfg, err := config.Load(p)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if got, want := cfg.SecretKeyPath, tt.want(p.Dirs.Data); got != want {
				t.Errorf("SecretKeyPath = %q, want %q", got, want)
			}
			wantOld := ""
			if tt.moved {
				wantOld = filepath.Join(p.Dirs.Data, "secret.key")
			}
			if cfg.OldSecretKeyPath != wantOld {
				t.Errorf("OldSecretKeyPath = %q, want %q", cfg.OldSecretKeyPath, wantOld)
			}
		})
	}
}

func TestLoadDictionaryPath(t *testing.T) {
	t.Parallel()

	abs := filepath.Join(t.TempDir(), "reference", "dictionary.db")
	tests := []struct {
		name     string
		platform string
		settings string
		env      map[string]string
		want     func(data string) string
	}{
		{
			name: "absolute path from the settings file", platform: "desktop",
			settings: `{"dictionary_path":` + strconv.Quote(abs) + `}`,
			want:     func(string) string { return abs },
		},
		{
			name: "relative path is taken from the data folder", platform: "desktop",
			settings: `{"dictionary_path":"reference/dictionary.db"}`,
			want:     func(data string) string { return filepath.Join(data, "reference", "dictionary.db") },
		},
		{
			name: "env var overrides the settings file in server mode", platform: "server",
			settings: `{"dictionary_path":"ignored.db"}`,
			env:      map[string]string{"UTANABI_DICTIONARY_PATH": "server.db"},
			want:     func(data string) string { return filepath.Join(data, "server.db") },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := platform(t, tt.platform, tt.env)
			writeSettings(t, p, tt.settings)
			cfg, err := config.Load(p)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if got, want := cfg.DictionaryPath, tt.want(p.Dirs.Data); got != want {
				t.Errorf("DictionaryPath = %q, want %q", got, want)
			}
		})
	}
}

func TestLoadRequiresDataFolder(t *testing.T) {
	t.Parallel()

	_, err := config.Load(config.Platform{Name: "desktop"})
	if err == nil {
		t.Fatal("Load() error = nil, want an error")
	}
}

func TestLoadLyricsSources(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		platform string
		settings string
		env      map[string]string
		want     []string
	}{
		{name: "on by default", platform: "desktop", want: []string{"lrclib", "amll"}},
		{name: "the timing database alone", platform: "desktop", settings: `{"lyrics_sources":["amll"]}`,
			want: []string{"amll"}},
		{name: "an empty list turns them off", platform: "desktop", settings: `{"lyrics_sources":[]}`, want: []string{}},
		{name: "none turns them off", platform: "desktop", settings: `{"lyrics_sources":["none"]}`, want: []string{}},
		{name: "named sources are on", platform: "desktop", settings: `{"lyrics_sources":["lrclib"]}`,
			want: []string{"lrclib"}},
		{name: "none written twice still turns them off", platform: "desktop",
			settings: `{"lyrics_sources":["none","none"]}`, want: []string{}},
		{name: "none with a blank entry still turns them off", platform: "desktop",
			settings: `{"lyrics_sources":["none",""]}`, want: []string{}},
		{name: "server env none, padded, turns them off", platform: "server",
			env: map[string]string{"UTANABI_LYRICS_SOURCES": " none , none "}, want: []string{}},
		{name: "names are trimmed, lowercased, and deduplicated", platform: "desktop",
			settings: `{"lyrics_sources":[" LRCLIB ","lrclib"]}`, want: []string{"lrclib"}},
		{name: "server env none turns them off", platform: "server",
			env: map[string]string{"UTANABI_LYRICS_SOURCES": "none"}, want: []string{}},
		{name: "server env overrides the settings file", platform: "server", settings: `{"lyrics_sources":[]}`,
			env: map[string]string{"UTANABI_LYRICS_SOURCES": "lrclib"}, want: []string{"lrclib"}},
		{name: "an empty server env var leaves the settings file in charge", platform: "server",
			settings: `{"lyrics_sources":[]}`, env: map[string]string{"UTANABI_LYRICS_SOURCES": ""}, want: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := platform(t, tt.platform, tt.env)
			if tt.settings != "" {
				writeSettings(t, p, tt.settings)
			}
			cfg, err := config.Load(p)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if !slices.Equal(cfg.LyricsSources, tt.want) || cfg.LyricsSources == nil {
				t.Errorf("LyricsSources = %#v, want %#v", cfg.LyricsSources, tt.want)
			}
		})
	}
}

func TestLoadRejectsBadLyricsSources(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		platform string
		settings string
		env      map[string]string
	}{
		{name: "a source this build doesn't have", platform: "desktop", settings: `{"lyrics_sources":["spotify"]}`},
		{name: "none with a source", platform: "desktop", settings: `{"lyrics_sources":["none","lrclib"]}`},
		{name: "not a list", platform: "desktop", settings: `{"lyrics_sources":"lrclib"}`},
		{name: "bad server env", platform: "server", env: map[string]string{"UTANABI_LYRICS_SOURCES": "lrclib,genius"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := platform(t, tt.platform, tt.env)
			if tt.settings != "" {
				writeSettings(t, p, tt.settings)
			}
			_, err := config.Load(p)
			if err == nil || !strings.Contains(err.Error(), "lyrics_sources") {
				t.Errorf("err = %v, want an error naming lyrics_sources", err)
			}
		})
	}
}

func TestLoadStudyStreak(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		platform string
		settings string
		env      map[string]string
		want     int
	}{
		{name: "from the settings file", platform: "desktop", settings: `{"study_streak":5}`, want: 5},
		{name: "env var in server mode", platform: "server", settings: `{"study_streak":5}`,
			env: map[string]string{"UTANABI_STUDY_STREAK": "2"}, want: 2},
		{name: "the default", platform: "server", want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := platform(t, tt.platform, tt.env)
			if tt.settings != "" {
				writeSettings(t, p, tt.settings)
			}
			cfg, err := config.Load(p)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.StudyStreak != tt.want {
				t.Errorf("StudyStreak = %d, want %d", cfg.StudyStreak, tt.want)
			}
		})
	}
}

func TestLoadServerAccounts(t *testing.T) {
	t.Parallel()

	cfg, err := config.Load(platform(t, "server", map[string]string{
		"WAILS_SERVER_PORT": "18080", "UTANABI_SIGNUP_CODE": "a long sign-up code", "UTANABI_SIGNUPS_PER_HOUR": "500",
	}))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Server.Port != 18080 || cfg.Server.SignupCode.Reveal() != "a long sign-up code" ||
		cfg.Server.SignupsPerHour != 500 {
		t.Errorf("Server = %+v, want port 18080, the sign-up code, and 500 sign-ups an hour", cfg.Server)
	}
	closed, err := config.Load(platform(t, "server", nil))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if closed.Server.Port != 8080 || !closed.Server.SignupCode.IsZero() || closed.Server.SignupsPerHour != 30 {
		t.Errorf("Server = %+v, want port 8080, sign-up closed, and 30 sign-ups an hour", closed.Server)
	}
}

func TestLoadServerSpotify(t *testing.T) {
	t.Parallel()

	cfg, err := config.Load(platform(t, "server", map[string]string{
		"UTANABI_SPOTIFY_CLIENT_ID": "9c5b5e6198d34e34825de3ff7b7ae015",
	}))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Server.SpotifyClientID != "9c5b5e6198d34e34825de3ff7b7ae015" {
		t.Errorf("SpotifyClientID = %q, want the one set", cfg.Server.SpotifyClientID)
	}
	off, err := config.Load(platform(t, "server", nil))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if off.Server.SpotifyClientID != "" {
		t.Errorf("SpotifyClientID = %q, want Spotify off", off.Server.SpotifyClientID)
	}
}

func TestLoadServerYouTube(t *testing.T) {
	t.Parallel()

	cfg, err := config.Load(platform(t, "server", map[string]string{
		"UTANABI_YOUTUBE_API_KEY": "AIzaTestKeyTestKeyTestKeyTestKey123",
	}))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Server.YouTubeAPIKey.Reveal() != "AIzaTestKeyTestKeyTestKeyTestKey123" {
		t.Error("YouTubeAPIKey isn't the one set")
	}
	off, err := config.Load(platform(t, "server", nil))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !off.Server.YouTubeAPIKey.IsZero() {
		t.Error("YouTubeAPIKey is set, want search off")
	}
}

func TestLoadServerSongTools(t *testing.T) {
	t.Parallel()

	for _, v := range []string{"on", "ON", "true", "1"} {
		cfg, err := config.Load(platform(t, "server", map[string]string{"UTANABI_SONG_TOOLS": v}))
		if err != nil || !cfg.Server.SongTools {
			t.Errorf("UTANABI_SONG_TOOLS=%q: SongTools = %v, %v; want on", v, cfg.Server.SongTools, err)
		}
	}
	for _, v := range []string{"", "off", "false", "0"} {
		cfg, err := config.Load(platform(t, "server", map[string]string{"UTANABI_SONG_TOOLS": v}))
		if err != nil || cfg.Server.SongTools {
			t.Errorf("UTANABI_SONG_TOOLS=%q: SongTools = %v, %v; want off", v, cfg.Server.SongTools, err)
		}
	}
}

func TestLoadBundledDictionary(t *testing.T) {
	t.Parallel()

	p := platform(t, "desktop", nil)
	p.Dirs.Bundled = filepath.Join(p.Dirs.Data, "Resources")
	cfg, err := config.Load(p)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if want := filepath.Join(p.Dirs.Bundled, "dictionary.db"); cfg.BundledDictionaryPath != want {
		t.Errorf("BundledDictionaryPath = %q, want %q", cfg.BundledDictionaryPath, want)
	}

	// A dictionary_path you set is the one used, with no bundled one to fall back on.
	chosen := platform(t, "desktop", nil)
	chosen.Dirs.Bundled = filepath.Join(chosen.Dirs.Data, "Resources")
	writeSettings(t, chosen, `{"dictionary_path":"mine.db"}`)
	cfg, err = config.Load(chosen)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.BundledDictionaryPath != "" {
		t.Errorf("BundledDictionaryPath = %q, want none with dictionary_path set", cfg.BundledDictionaryPath)
	}
}

func TestBetaIsTheDevicesOnlyOnTheDesktopAndPhoneApps(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		platform string
		settings string
		want     bool
	}{
		{"desktop, on", "desktop", `{"beta":true}`, true},
		{"desktop, not set", "desktop", `{}`, false},
		{"server, set in the file", "server", `{"beta":true}`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := platform(t, tt.platform, nil)
			writeSettings(t, p, tt.settings)
			cfg, err := config.Load(p)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.Beta != tt.want {
				t.Errorf("Beta = %v, want %v", cfg.Beta, tt.want)
			}
		})
	}
}

func TestLoadShortcutLink(t *testing.T) {
	t.Parallel()

	link := "https://www.icloud.com/shortcuts/0123456789abcdef0123456789abcdef"
	p := platform(t, "server", map[string]string{"UTANABI_SHORTCUT_LINK": " " + link + " "})
	cfg, err := config.Load(p)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Server.ShortcutLink != link {
		t.Errorf("ShortcutLink = %q, want %q", cfg.Server.ShortcutLink, link)
	}
}
