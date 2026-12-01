package translations

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/redact"
	"github.com/JasonPKnoll/utanabi/internal/identity"
)

type fakeRepo struct {
	lines    []Line
	english  SongEnglish
	settings Settings
	own      Settings
	saved    []Saved
	model    string
	keepKey  bool
	notFound bool
}

func (f *fakeRepo) SongLines(context.Context, int64) ([]Line, error) {
	if f.notFound {
		return nil, fault.ErrNotFound
	}
	return f.lines, nil
}

func (f *fakeRepo) SongEnglish(_ context.Context, songID int64) (SongEnglish, error) {
	if f.notFound {
		return SongEnglish{}, fault.ErrNotFound
	}
	out := SongEnglish{SongID: songID, Model: f.model, Lines: []LineEnglish{}}
	for _, s := range f.saved {
		for _, l := range f.lines {
			if l.ID == s.LineID {
				out.Lines = append(out.Lines, LineEnglish{Position: l.Position, English: s.English})
			}
		}
	}
	if len(out.Lines) == 0 {
		return f.english, nil
	}
	return out, nil
}

func (f *fakeRepo) SaveEnglish(_ context.Context, model string, lines []Saved, _ time.Time) error {
	f.model, f.saved = model, lines
	return nil
}

func (f *fakeRepo) Settings(context.Context) (Settings, error) { return f.settings, nil }

func (f *fakeRepo) SaveSettings(_ context.Context, s Settings, keepKey bool, _ time.Time) error {
	f.settings, f.keepKey = s, keepKey
	return nil
}

func (f *fakeRepo) Own(context.Context) (Settings, error) { return f.own, nil }

func (f *fakeRepo) SaveOwn(_ context.Context, s Settings, keepKey bool, _ time.Time) error {
	if keepKey {
		s.Key = f.own.Key
	}
	f.own, f.keepKey = s, keepKey
	return nil
}

func (f *fakeRepo) ForgetOwn(context.Context) error {
	f.own = Settings{}
	return nil
}

// fakeRemote makes every remote model model, and keeps the settings it was last made with.
type fakeRemote struct {
	model  *fakeModel
	models []string
	made   []Settings
	listed []Settings
}

func (r *fakeRemote) Model(s Settings) Model {
	r.made = append(r.made, s)
	return r.model
}

func (r *fakeRemote) Models(_ context.Context, s Settings) ([]string, error) {
	r.listed = append(r.listed, s)
	return r.models, nil
}

type fakeModel struct {
	name   string
	answer []English
	err    error
	asked  [][]string
}

func (m *fakeModel) Name() string { return m.name }

func (m *fakeModel) Translate(_ context.Context, lines []string) ([]English, error) {
	m.asked = append(m.asked, lines)
	if m.err != nil {
		return nil, m.err
	}
	if m.answer != nil {
		return m.answer, nil
	}
	out := make([]English, len(lines))
	for i, l := range lines {
		out[i] = English{Natural: "EN:" + l}
	}
	return out, nil
}

type fakeLocal struct {
	fakeModel
	status    Local
	installed bool
	removed   bool
}

func (l *fakeLocal) Status() Local { return l.status }

func (l *fakeLocal) Install(context.Context) error {
	l.installed = true
	return nil
}

func (l *fakeLocal) Remove(context.Context) error {
	l.removed = true
	return nil
}

func newTranslator(repo *fakeRepo, local *fakeLocal, server *fakeModel, accounts bool) *Translator {
	return NewTranslator(repo, local, &fakeRemote{model: server}, accounts, func() time.Time { return time.UnixMilli(1000) })
}

func songLines() []Line {
	return []Line{{ID: 11, Position: 0, Text: "空が青い"}, {ID: 12, Position: 1, Text: ""}, {ID: 13, Position: 2, Text: "海へ行こう"}}
}

func TestTranslateAsksTheChosenEngineForTheSongsLinesAndKeepsThem(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		settings  Settings
		wantModel string
	}{
		{name: "the local model", settings: Settings{Engine: EngineLocal}, wantModel: "local-model"},
		{name: "a model server", settings: Settings{Engine: EngineServer, URL: "http://x/v1", Model: "qwen", Mode: ModeSong},
			wantModel: "server-model"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &fakeRepo{lines: songLines(), settings: tt.settings}
			local := &fakeLocal{fakeModel: fakeModel{name: "local-model"}, status: Local{Supported: true, Installed: true}}
			server := &fakeModel{name: "server-model"}
			got, err := newTranslator(repo, local, server, false).Translate(t.Context(), 1, false)
			if err != nil {
				t.Fatalf("Translate: %v", err)
			}
			if repo.model != tt.wantModel {
				t.Errorf("kept under %q, want %q", repo.model, tt.wantModel)
			}
			want := []LineEnglish{{Position: 0, English: English{Natural: "EN:空が青い"}},
				{Position: 2, English: English{Natural: "EN:海へ行こう"}}}
			if !reflect.DeepEqual(got.Lines, want) {
				t.Errorf("Lines = %+v, want %+v (the empty line is skipped)", got.Lines, want)
			}
		})
	}
}

func TestTranslateReturnsASongTranslatedBeforeUnlessAskedAgain(t *testing.T) {
	t.Parallel()

	kept := SongEnglish{SongID: 1, Model: "old", Lines: []LineEnglish{{Position: 0, English: English{Natural: "kept"}}}}
	repo := &fakeRepo{lines: songLines(), english: kept, settings: Settings{Engine: EngineLocal}}
	local := &fakeLocal{fakeModel: fakeModel{name: "local-model"}, status: Local{Supported: true, Installed: true}}
	tr := newTranslator(repo, local, &fakeModel{}, false)

	got, err := tr.Translate(t.Context(), 1, false)
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if !reflect.DeepEqual(got, kept) || len(local.asked) != 0 {
		t.Errorf("got %+v and asked the model %d times, want the kept English and no model", got, len(local.asked))
	}
	if _, err := tr.Translate(t.Context(), 1, true); err != nil {
		t.Fatalf("Translate again: %v", err)
	}
	if len(local.asked) != 1 {
		t.Errorf("asked the model %d times, want once when asked again", len(local.asked))
	}
}

func TestTranslateTidiesWhatTheModelWrites(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{lines: []Line{{ID: 1, Text: "一"}, {ID: 2, Text: "二"}, {ID: 3, Text: "三"}, {ID: 4, Text: "四"}},
		settings: Settings{Engine: EngineServer, URL: "http://x/v1", Model: "m", Mode: ModeSong}}
	server := &fakeModel{name: "m", answer: []English{
		{Natural: "- Come back soon!", Literal: "Come back soon!"},
		{Natural: `"See you tomorrow"`, Literal: "Tomorrow, meet again"},
		{Natural: "  "},
		{Natural: "and keep walking"},
	}}
	if _, err := newTranslator(repo, &fakeLocal{}, server, false).Translate(t.Context(), 1, false); err != nil {
		t.Fatalf("Translate: %v", err)
	}
	want := []Saved{
		{LineID: 1, English: English{Natural: "Come back soon!"}},
		{LineID: 2, English: English{Natural: "See you tomorrow", Literal: "Tomorrow, meet again"}},
		{LineID: 4, English: English{Natural: "And keep walking"}},
	}
	if !reflect.DeepEqual(repo.saved, want) {
		t.Errorf("saved %+v, want %+v: no speaker's dash or quotes, no literal the same as natural, no empty line, and a capital to start",
			repo.saved, want)
	}
}

func TestTranslateRefuses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		settings Settings
		local    Local
		server   *fakeModel
		want     error
	}{
		{name: "with translation off", want: errOff},
		{name: "with the local model not installed", settings: Settings{Engine: EngineLocal},
			local: Local{Supported: true}, want: errNotInstall},
		{name: "a model answer with the wrong number of lines",
			settings: Settings{Engine: EngineServer, URL: "http://x/v1", Model: "m", Mode: ModeSong},
			server:   &fakeModel{answer: []English{{Natural: "one"}}}, want: errModel},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &fakeRepo{lines: songLines(), settings: tt.settings}
			server := tt.server
			if server == nil {
				server = &fakeModel{}
			}
			_, err := newTranslator(repo, &fakeLocal{status: tt.local}, server, false).Translate(t.Context(), 1, false)
			if !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
			if repo.saved != nil {
				t.Errorf("saved %+v, want nothing", repo.saved)
			}
		})
	}
}

func TestUseServerChecksTheServerAnswersBeforeKeepingIt(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{}
	server := &fakeModel{name: "qwen"}
	err := newTranslator(repo, &fakeLocal{}, server, false).UseServer(t.Context(), ServerSettings{
		URL: " http://localhost:11434/v1/ ", Model: "qwen", Mode: ModeSong, Key: "sk-123"})
	if err != nil {
		t.Fatalf("UseServer: %v", err)
	}
	if len(server.asked) != 1 || server.asked[0][0] != checkLine {
		t.Errorf("asked %v, want one check line", server.asked)
	}
	want := Settings{Engine: EngineServer, URL: "http://localhost:11434/v1", Model: "qwen", Mode: ModeSong,
		Key: redact.New("sk-123")}
	if !reflect.DeepEqual(repo.settings, want) || repo.keepKey {
		t.Errorf("kept %+v (keep key %v), want %+v with the new key", repo.settings, repo.keepKey, want)
	}
}

func TestUseServerKeepsTheKeyOnlyForTheSameServer(t *testing.T) {
	t.Parallel()

	old := redact.New("sk-old")
	tests := []struct {
		name     string
		kept     Settings
		url      string
		wantKeep bool
	}{
		{name: "the same server", url: "http://a/v2",
			kept: Settings{Engine: EngineServer, URL: "http://a/v1", Model: "m", Mode: ModeLine, Key: old}, wantKeep: true},
		{name: "another server", url: "http://b/v1",
			kept: Settings{Engine: EngineServer, URL: "http://a/v1", Model: "m", Mode: ModeLine, Key: old}},
		{name: "a service's key", url: "http://a/v1",
			kept: Settings{Engine: EngineService, Service: ServiceOpenAI, Model: "m", Key: old}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &fakeRepo{settings: tt.kept}
			remote := &fakeRemote{model: &fakeModel{name: "m"}}
			tr := NewTranslator(repo, &fakeLocal{}, remote, false, time.Now)
			if err := tr.UseServer(t.Context(), ServerSettings{URL: tt.url, Model: "m2", Mode: ModeLine}); err != nil {
				t.Fatalf("UseServer: %v", err)
			}
			sent := remote.made[0].Key
			if tt.wantKeep {
				if !repo.keepKey || sent != old {
					t.Errorf("keep key %v, sent %v, want the old key kept and sent", repo.keepKey, sent)
				}
				return
			}
			if repo.keepKey || !sent.IsZero() || !repo.settings.Key.IsZero() {
				t.Errorf("keep key %v, sent %v, kept %v, want no key", repo.keepKey, sent, repo.settings.Key)
			}
		})
	}
}

func TestUseServerRefusesBadSettings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		in    ServerSettings
		field string
	}{
		{"no scheme", ServerSettings{URL: "localhost:11434", Model: "m", Mode: ModeSong}, "url"},
		{"another scheme", ServerSettings{URL: "file:///etc/passwd", Model: "m", Mode: ModeSong}, "url"},
		{"a name in the address", ServerSettings{URL: "http://me@x/v1", Model: "m", Mode: ModeSong}, "url"},
		{"a query", ServerSettings{URL: "http://x/v1?a=b", Model: "m", Mode: ModeSong}, "url"},
		{"no model", ServerSettings{URL: "http://x/v1", Mode: ModeSong}, "model"},
		{"an unknown mode", ServerSettings{URL: "http://x/v1", Model: "m", Mode: "poem"}, "mode"},
		{"a key with spaces", ServerSettings{URL: "http://x/v1", Model: "m", Mode: ModeSong, Key: "a b"}, "key"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server := &fakeModel{}
			err := newTranslator(&fakeRepo{}, &fakeLocal{}, server, false).UseServer(t.Context(), tt.in)
			var invalid *fault.InvalidError
			if !errors.As(err, &invalid) || invalid.Field != tt.field {
				t.Errorf("err = %v, want invalid %s", err, tt.field)
			}
			if len(server.asked) != 0 {
				t.Errorf("asked the server, want no request for bad settings")
			}
		})
	}
}

func TestOnlyAnAdminManagesTranslationOnAServer(t *testing.T) {
	t.Parallel()

	member := identity.Into(context.Background(), identity.User{ID: 2, Name: "hana"})
	admin := identity.Into(context.Background(), identity.User{ID: 1, Name: "ren", Admin: true})
	local := &fakeLocal{status: Local{Supported: true, Installed: true}}
	tr := newTranslator(&fakeRepo{}, local, &fakeModel{}, true)

	if err := tr.UseLocal(member); !errors.Is(err, fault.ErrForbidden) {
		t.Errorf("UseLocal as a member: err = %v, want forbidden", err)
	}
	if err := tr.InstallLocal(member); !errors.Is(err, fault.ErrForbidden) || local.installed {
		t.Errorf("InstallLocal as a member: err = %v, installed %v, want forbidden", err, local.installed)
	}
	if err := tr.UseLocal(admin); err != nil {
		t.Errorf("UseLocal as an admin: %v", err)
	}
	st, err := tr.Status(member)
	if err != nil || st.CanManage {
		t.Errorf("Status as a member: %+v, %v, want CanManage false", st, err)
	}
}

func TestUseLocalNeedsTheModelInstalledAndThisMachineToRunIt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		local Local
		want  error
	}{
		{"a phone", Local{}, errNotLocal},
		{"not installed", Local{Supported: true}, errNotInstall},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := newTranslator(&fakeRepo{}, &fakeLocal{status: tt.local}, &fakeModel{}, false).UseLocal(t.Context())
			if !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestRemoveLocalTurnsTranslationOffWhenItWasTheLocalModel(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{settings: Settings{Engine: EngineLocal}}
	local := &fakeLocal{status: Local{Supported: true, Installed: true}}
	if err := newTranslator(repo, local, &fakeModel{}, false).RemoveLocal(t.Context()); err != nil {
		t.Fatalf("RemoveLocal: %v", err)
	}
	if !local.removed || repo.settings.Engine != EngineOff {
		t.Errorf("removed %v, engine %q, want removed and off", local.removed, repo.settings.Engine)
	}
}

func TestStatusSaysWhatTranslates(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		settings Settings
		local    Local
		want     Status
	}{
		{name: "off", local: Local{Supported: true},
			want: Status{CanManage: true, Local: Local{Supported: true}}},
		{name: "the local model, installed", settings: Settings{Engine: EngineLocal},
			local: Local{Supported: true, Installed: true},
			want: Status{Available: true, Engine: EngineLocal, Model: "local-model", CanManage: true,
				Local: Local{Supported: true, Installed: true}, Shared: SharedSummary{Engine: EngineLocal}}},
		{name: "a model server with a key, which isn't shown",
			settings: Settings{Engine: EngineServer, URL: "http://x/v1", Model: "qwen", Mode: ModeSong, Key: redact.New("k")},
			want: Status{Available: true, Engine: EngineServer, Model: "qwen", CanManage: true,
				Shared: SharedSummary{Engine: EngineServer, URL: "http://x/v1", Model: "qwen", Mode: ModeSong, HasKey: true}}},
		{name: "a service with a key, which isn't shown",
			settings: Settings{Engine: EngineService, Service: ServiceDeepL, Key: redact.New("k")},
			want: Status{Available: true, Engine: EngineService, Model: "qwen", CanManage: true,
				Shared: SharedSummary{Engine: EngineService, Service: ServiceDeepL, HasKey: true}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			local := &fakeLocal{fakeModel: fakeModel{name: "local-model"}, status: tt.local}
			got, err := newTranslator(&fakeRepo{settings: tt.settings}, local, &fakeModel{name: "qwen"}, false).
				Status(t.Context())
			tt.want.Services = Services()
			if err != nil {
				t.Fatalf("Status: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Status = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestSongAnswer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		answer  string
		lines   int
		want    []English
		wantErr bool
	}{
		{name: "an array wrapped in a code block", lines: 2,
			answer: "```json\n[{\"n\":1,\"literal\":\"sky blue\",\"natural\":\"The sky is blue\"}," +
				"{\"n\":2,\"literal\":\"sea to go\",\"natural\":\"Let's go to the sea\"}]\n```",
			want: []English{{Natural: "The sky is blue", Literal: "sky blue"},
				{Natural: "Let's go to the sea", Literal: "sea to go"}}},
		{name: "lines out of order", lines: 2,
			answer: `[{"n":2,"literal":"b","natural":"B"},{"n":1,"literal":"a","natural":"A"}]`,
			want:   []English{{Natural: "A", Literal: "a"}, {Natural: "B", Literal: "b"}}},
		{name: "no JSON", lines: 1, answer: "Sorry, I can't.", wantErr: true},
		{name: "most lines missing", lines: 4, answer: `[{"n":1,"literal":"a","natural":"A"}]`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := songAnswer(tt.answer, tt.lines)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, want error %v", err, tt.wantErr)
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("songAnswer = %+v, want %+v", got, tt.want)
			}
		})
	}
}
