package translations

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/redact"
	"github.com/JasonPKnoll/utanabi/internal/identity"
)

func member() context.Context {
	return identity.Into(context.Background(), identity.User{ID: 2, Name: "hana"})
}

func admin() context.Context {
	return identity.Into(context.Background(), identity.User{ID: 1, Name: "ren", Admin: true})
}

func TestChooseOwnTranslatesTheCallersSongsWithTheirKeyAndNeverGivesItBack(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{lines: songLines(), settings: Settings{Engine: EngineLocal}}
	remote := &fakeRemote{model: &fakeModel{name: "claude-test"}}
	tr := NewTranslator(repo, &fakeLocal{status: Local{Supported: true, Installed: true}}, remote, true, time.Now)

	in := ServiceSettings{Service: ServiceAnthropic, Model: " claude-test ", Key: " sk-hana-secret "}
	if err := tr.ChooseOwn(member(), in); err != nil {
		t.Fatalf("ChooseOwn: %v", err)
	}
	want := Settings{Engine: EngineService, Service: ServiceAnthropic, Model: "claude-test", Key: redact.New("sk-hana-secret")}
	if !reflect.DeepEqual(repo.own, want) || repo.keepKey {
		t.Errorf("kept %+v (keep key %v), want %+v", repo.own, repo.keepKey, want)
	}
	if repo.settings.Engine != EngineLocal {
		t.Errorf("everyone's engine = %q, want it left as it was", repo.settings.Engine)
	}

	if _, err := tr.Translate(member(), 1, false); err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if last := remote.made[len(remote.made)-1]; !reflect.DeepEqual(last, want) {
		t.Errorf("translated with %+v, want the caller's own %+v", last, want)
	}

	st, err := tr.Status(member())
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if !st.Yours || st.Model != "claude-test" ||
		st.Own != (OwnSummary{Service: ServiceAnthropic, Model: "claude-test", HasKey: true}) {
		t.Errorf("Status = %+v, want the caller's own service, with a key", st)
	}
	raw, err := json.Marshal(st)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(raw), "sk-hana-secret") {
		t.Errorf("Status gives the key back: %s", raw)
	}
}

func TestForgetOwnGoesBackToWhatTranslatesForEveryone(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{lines: songLines(), settings: Settings{Engine: EngineLocal},
		own: Settings{Engine: EngineService, Service: ServiceDeepL, Key: redact.New("k")}}
	local := &fakeLocal{fakeModel: fakeModel{name: "local-model"}, status: Local{Supported: true, Installed: true}}
	tr := NewTranslator(repo, local, &fakeRemote{model: &fakeModel{name: "DeepL"}}, true, time.Now)
	if err := tr.ForgetOwn(member()); err != nil {
		t.Fatalf("ForgetOwn: %v", err)
	}
	got, err := tr.Translate(member(), 1, false)
	if err != nil || got.Model != "local-model" {
		t.Errorf("Translate = %+v, %v, want the local model's", got, err)
	}
}

func TestOwnServicesAreOnlyOnAServer(t *testing.T) {
	t.Parallel()

	tr := newTranslator(&fakeRepo{}, &fakeLocal{}, &fakeModel{}, false)
	in := ServiceSettings{Service: ServiceDeepL, Key: "k"}
	if err := tr.ChooseOwn(t.Context(), in); !errors.Is(err, errNoOwn) {
		t.Errorf("ChooseOwn on a device: %v, want %v", err, errNoOwn)
	}
	if err := tr.ForgetOwn(t.Context()); !errors.Is(err, errNoOwn) {
		t.Errorf("ForgetOwn on a device: %v, want %v", err, errNoOwn)
	}
	if _, err := tr.ServiceModels(t.Context(), ModelsQuery{Service: ServiceOpenAI, Key: "k", Own: true}); !errors.Is(err, errNoOwn) {
		t.Errorf("ServiceModels for your own on a device: %v, want %v", err, errNoOwn)
	}
}

func TestUseServiceIsForTheDeviceOrAnAdmin(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{}
	tr := newTranslator(repo, &fakeLocal{}, &fakeModel{name: "gpt-test"}, true)
	in := ServiceSettings{Service: ServiceOpenAI, Model: "gpt-test", Key: "sk-shared"}
	if err := tr.UseService(member(), in); !errors.Is(err, fault.ErrForbidden) {
		t.Errorf("UseService as a member: %v, want forbidden", err)
	}
	if err := tr.UseService(admin(), in); err != nil {
		t.Fatalf("UseService as an admin: %v", err)
	}
	want := Settings{Engine: EngineService, Service: ServiceOpenAI, Model: "gpt-test", Key: redact.New("sk-shared")}
	if !reflect.DeepEqual(repo.settings, want) {
		t.Errorf("kept %+v, want %+v", repo.settings, want)
	}
	if _, err := tr.ServiceModels(member(), ModelsQuery{Service: ServiceOpenAI}); !errors.Is(err, fault.ErrForbidden) {
		t.Errorf("ServiceModels with everyone's key as a member: %v, want forbidden", err)
	}
}

func TestStatusShowsMembersWhatTranslatesButNotWhereOrItsKey(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{settings: Settings{Engine: EngineServer, URL: "http://10.0.0.5:11434/v1", Model: "qwen",
		Mode: ModeSong, Key: redact.New("sk-admin")}}
	tr := newTranslator(repo, &fakeLocal{}, &fakeModel{name: "qwen"}, true)
	st, err := tr.Status(member())
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	want := SharedSummary{Engine: EngineServer, Model: "qwen"}
	if st.Shared != want || st.CanManage || !st.CanChoose || st.Yours {
		t.Errorf("Status = %+v, want shared %+v, choosing your own, managing nothing", st, want)
	}
	st, err = tr.Status(admin())
	if err != nil || !st.Shared.HasKey || st.Shared.URL == "" {
		t.Errorf("Status as an admin = %+v, %v, want the address and that there's a key", st, err)
	}
}

func TestServiceSettingsAreCheckedBeforeAnythingIsAsked(t *testing.T) {
	t.Parallel()

	openaiKept := Settings{Engine: EngineService, Service: ServiceOpenAI, Model: "m", Key: redact.New("sk-openai")}
	tests := []struct {
		name  string
		kept  Settings
		in    ServiceSettings
		field string
	}{
		{name: "an unknown service", in: ServiceSettings{Service: "babelfish", Key: "k"}, field: "service"},
		{name: "no model for a service with models", in: ServiceSettings{Service: ServiceGroq, Key: "k"}, field: "model"},
		{name: "a key with spaces", in: ServiceSettings{Service: ServiceDeepL, Key: "a b"}, field: "key"},
		{name: "no key and none kept", in: ServiceSettings{Service: ServiceDeepL}, field: "key"},
		{name: "no key, and the kept one is another service's", kept: openaiKept,
			in: ServiceSettings{Service: ServiceGemini, Model: "g"}, field: "key"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			model := &fakeModel{}
			tr := newTranslator(&fakeRepo{own: tt.kept}, &fakeLocal{}, model, true)
			err := tr.ChooseOwn(member(), tt.in)
			var invalid *fault.InvalidError
			if !errors.As(err, &invalid) || invalid.Field != tt.field {
				t.Errorf("err = %v, want invalid %s", err, tt.field)
			}
			if len(model.asked) != 0 {
				t.Errorf("asked the service, want nothing asked for bad settings")
			}
		})
	}
}

func TestChooseOwnKeepsTheKeyForTheSameService(t *testing.T) {
	t.Parallel()

	key := redact.New("sk-openai")
	repo := &fakeRepo{own: Settings{Engine: EngineService, Service: ServiceOpenAI, Model: "old", Key: key}}
	remote := &fakeRemote{model: &fakeModel{name: "new"}}
	tr := NewTranslator(repo, &fakeLocal{}, remote, true, time.Now)
	if err := tr.ChooseOwn(member(), ServiceSettings{Service: ServiceOpenAI, Model: "new"}); err != nil {
		t.Fatalf("ChooseOwn: %v", err)
	}
	if !repo.keepKey || repo.own.Model != "new" || repo.own.Key != key || remote.made[0].Key != key {
		t.Errorf("kept %+v (keep key %v), want the new model with the key kept", repo.own, repo.keepKey)
	}
}

func TestServiceModelsListsWithTheKeptKeySorted(t *testing.T) {
	t.Parallel()

	key := redact.New("sk-openai")
	repo := &fakeRepo{own: Settings{Engine: EngineService, Service: ServiceOpenAI, Model: "m", Key: key}}
	remote := &fakeRemote{models: []string{"b", "a", "b"}}
	tr := NewTranslator(repo, &fakeLocal{}, remote, true, time.Now)
	got, err := tr.ServiceModels(member(), ModelsQuery{Service: ServiceOpenAI, Own: true})
	if err != nil || !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("ServiceModels = %v, %v, want [a b]", got, err)
	}
	if len(remote.listed) != 1 || remote.listed[0].Key != key {
		t.Errorf("listed with %+v, want the kept key", remote.listed)
	}
	got, err = tr.ServiceModels(member(), ModelsQuery{Service: ServiceDeepL, Own: true})
	if err != nil || len(got) != 0 || len(remote.listed) != 1 {
		t.Errorf("DeepL's models = %v, %v, want none, without asking", got, err)
	}
}
