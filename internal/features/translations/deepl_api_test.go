package translations

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/common/redact"
)

type deeplRequest struct {
	Text       []string `json:"text"`
	SourceLang string   `json:"source_lang"`
	TargetLang string   `json:"target_lang"`
	Context    string   `json:"context"`
}

func deeplServer(t *testing.T, status int) (*httptest.Server, *[]deeplRequest, *[]string) {
	t.Helper()
	var mu sync.Mutex
	var reqs []deeplRequest
	var auth []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/translate" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		var req deeplRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		mu.Lock()
		reqs = append(reqs, req)
		auth = append(auth, r.Header.Get("Authorization"))
		mu.Unlock()
		if status != http.StatusOK {
			http.Error(w, `{"message":"no"}`, status)
			return
		}
		out := make([]map[string]string, len(req.Text))
		for i, l := range req.Text {
			out[i] = map[string]string{"detected_source_language": "JA", "text": "EN:" + l}
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{"translations": out}); err != nil {
			t.Errorf("encode: %v", err)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &reqs, &auth
}

func TestDeepLTranslatesFiftyLinesAtATimeWithTheSongAsContext(t *testing.T) {
	t.Parallel()

	srv, reqs, auth := deeplServer(t, http.StatusOK)
	lines := make([]string, 60)
	for i := range lines {
		lines[i] = "行" + strings.Repeat("あ", i%3)
	}
	d := &DeepL{key: redact.New("k-test:fx"), client: srv.Client(), base: srv.URL}
	got, err := d.Translate(t.Context(), lines)
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if len(got) != 60 || got[59] != (English{Natural: "EN:" + lines[59]}) {
		t.Errorf("Translate gave %d lines, the last %+v", len(got), got[len(got)-1])
	}
	if len(*reqs) != 2 || len((*reqs)[0].Text) != 50 || len((*reqs)[1].Text) != 10 {
		t.Fatalf("requests %+v, want 50 lines then 10", *reqs)
	}
	first := (*reqs)[0]
	if first.SourceLang != "JA" || first.TargetLang != "EN-US" || first.Context != strings.Join(lines, "\n") {
		t.Errorf("request = %+v, want Japanese into American English, with the song as context", first)
	}
	if (*auth)[0] != "DeepL-Auth-Key k-test:fx" {
		t.Errorf("Authorization = %q, want the key", (*auth)[0])
	}
}

func TestDeepLSaysWhyItWasRefused(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status int
		want   error
	}{
		{"a wrong key", http.StatusForbidden, errKey},
		{"the month's characters used up", 456, errBusy},
		{"too many requests", http.StatusTooManyRequests, errBusy},
		{"something else", http.StatusInternalServerError, errServer},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv, _, _ := deeplServer(t, tt.status)
			_, err := (&DeepL{key: redact.New("k"), client: srv.Client(), base: srv.URL}).Translate(t.Context(), []string{"空"})
			if !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestDeepLAsksTheAPIForItsKey(t *testing.T) {
	t.Parallel()

	free := &DeepL{key: redact.New("abc:fx")}
	paid := &DeepL{key: redact.New("abc")}
	if free.address() != "https://api-free.deepl.com" || paid.address() != "https://api.deepl.com" {
		t.Errorf("free %s, paid %s, want the free API for a :fx key and the paid one otherwise", free.address(),
			paid.address())
	}
}

func TestChatModelsListsOnlyChatModels(t *testing.T) {
	t.Parallel()

	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		gotAuth = r.Header.Get("Authorization")
		if gotAuth != "Bearer sk-good" {
			http.Error(w, `{"error":{"message":"Incorrect API key provided: sk-ba***ad"}}`, http.StatusUnauthorized)
			return
		}
		_, err := w.Write([]byte(`{"data":[{"id":"gpt-test"},{"id":"text-embedding-3"},{"id":"models/gemini-test"},` +
			`{"id":"tts-1"},{"id":""}]}`))
		if err != nil {
			t.Errorf("write: %v", err)
		}
	}))
	t.Cleanup(srv.Close)

	got, err := chatModels(t.Context(), srv.Client(), srv.URL+"/v1", redact.New("sk-good"))
	if err != nil || !reflect.DeepEqual(got, []string{"gpt-test", "gemini-test"}) {
		t.Errorf("chatModels = %v, %v, want the chat models alone", got, err)
	}
	_, err = chatModels(t.Context(), srv.Client(), srv.URL+"/v1", redact.New("sk-bad"))
	if !errors.Is(err, errKey) || strings.Contains(err.Error(), "sk-ba") {
		t.Errorf("err = %v, want the key refused, without the service's words about it", err)
	}
}

func TestRemotesAskEachServiceItsOwnWay(t *testing.T) {
	t.Parallel()

	r := NewRemotes(http.DefaultClient)
	tests := []struct {
		name string
		s    Settings
		want any
	}{
		{"DeepL", Settings{Engine: EngineService, Service: ServiceDeepL}, &DeepL{}},
		{"Claude", Settings{Engine: EngineService, Service: ServiceAnthropic, Model: "c"}, &Claude{}},
		{"Groq", Settings{Engine: EngineService, Service: ServiceGroq, Model: "g"}, &ChatServer{}},
		{"a model server", Settings{Engine: EngineServer, URL: "http://x/v1", Model: "m", Mode: ModeLine}, &ChatServer{}},
		{"a service the app no longer has", Settings{Engine: EngineService, Service: "gone"}, unknownService{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := r.Model(tt.s); reflect.TypeOf(got) != reflect.TypeOf(tt.want) {
				t.Errorf("Model = %T, want %T", got, tt.want)
			}
		})
	}
	groq, ok := r.Model(Settings{Engine: EngineService, Service: ServiceGroq, Model: "g"}).(*ChatServer)
	if !ok || groq.base != "https://api.groq.com/openai/v1" || groq.mode != ModeSong {
		t.Errorf("Groq asked at %s a %s at a time, want its API a song at a time", groq.base, groq.mode)
	}
}
