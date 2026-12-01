package translations

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/redact"
)

type chatRequest struct {
	Model    string `json:"model"`
	Messages []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
	MinP float64 `json:"min_p"`
}

// chatServer answers chat requests with answer(req), and keeps each request and its Authorization header.
func chatServer(t *testing.T, answer func(chatRequest) string) (*httptest.Server, *[]chatRequest, *[]string) {
	t.Helper()
	var mu sync.Mutex
	var reqs []chatRequest
	var auth []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		var req chatRequest
		body, err := io.ReadAll(r.Body)
		if err == nil {
			err = json.Unmarshal(body, &req)
		}
		if err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		mu.Lock()
		reqs = append(reqs, req)
		auth = append(auth, r.Header.Get("Authorization"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": answer(req)}}},
		}); err != nil {
			t.Errorf("encode: %v", err)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &reqs, &auth
}

func TestChatServerAsksTheWholeSongInOneRequest(t *testing.T) {
	t.Parallel()

	srv, reqs, auth := chatServer(t, func(chatRequest) string {
		return `Here you go: [{"n":1,"literal":"sky blue","natural":"The sky is blue"},` +
			`{"n":2,"literal":"sea to go","natural":"Let's go to the sea"}]`
	})
	m := NewRemotes(srv.Client()).Model(Settings{Engine: EngineServer, URL: srv.URL + "/v1", Model: "qwen", Mode: ModeSong,
		Key: redact.New("sk-test")})
	got, err := m.Translate(t.Context(), []string{"空が青い", "海へ行こう"})
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	want := []English{{Natural: "The sky is blue", Literal: "sky blue"}, {Natural: "Let's go to the sea", Literal: "sea to go"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Translate = %+v, want %+v", got, want)
	}
	if len(*reqs) != 1 {
		t.Fatalf("made %d requests, want 1", len(*reqs))
	}
	req := (*reqs)[0]
	if req.Model != "qwen" || req.Messages[0].Content != songSystem || req.Messages[1].Content != "1. 空が青い\n2. 海へ行こう\n" {
		t.Errorf("request = %+v, want the song prompt for qwen", req)
	}
	if (*auth)[0] != "Bearer sk-test" {
		t.Errorf("Authorization = %q, want the key as a bearer token", (*auth)[0])
	}
}

func TestChatServerAsksALineAtATimeInLineMode(t *testing.T) {
	t.Parallel()

	srv, reqs, auth := chatServer(t, func(req chatRequest) string {
		return "EN " + req.Messages[1].Content + "\n(a note the model added)"
	})
	m := NewRemotes(srv.Client()).Model(Settings{Engine: EngineServer, URL: srv.URL + "/v1", Model: "lfm2", Mode: ModeLine})
	got, err := m.Translate(t.Context(), []string{"一", "二", "三", "四", "五"})
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	want := []English{{Natural: "EN 一"}, {Natural: "EN 二"}, {Natural: "EN 三"}, {Natural: "EN 四"}, {Natural: "EN 五"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Translate = %+v, want %+v, in the lines' order and without the notes", got, want)
	}
	if len(*reqs) != 5 || (*reqs)[0].Messages[0].Content != lineSystem {
		t.Errorf("made %d requests (%+v), want one a line with the line instruction", len(*reqs), (*reqs)[0])
	}
	if (*auth)[0] != "" {
		t.Errorf("Authorization = %q, want none without a key", (*auth)[0])
	}
}

func TestChatServerFailsAsTheServerWhenItAnswersWithAnError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"model not found"}`, http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	_, err := NewRemotes(srv.Client()).Model(Settings{Engine: EngineServer, URL: srv.URL + "/v1", Model: "nope", Mode: ModeSong}).
		Translate(t.Context(), []string{"一"})
	var invalid *fault.InvalidError
	if !errors.As(err, &invalid) || invalid.Field != "server" {
		t.Fatalf("err = %v, want invalid server", err)
	}
	if !strings.Contains(err.Error(), "404") || !strings.Contains(err.Error(), "model not found") {
		t.Errorf("err = %v, want the status and the server's words kept for the log", err)
	}
}

func TestChatServerFailsAsTheModelWhenItsAnswerIsntATranslation(t *testing.T) {
	t.Parallel()

	srv, _, _ := chatServer(t, func(chatRequest) string { return "I would rather not." })
	_, err := NewRemotes(srv.Client()).Model(Settings{Engine: EngineServer, URL: srv.URL + "/v1", Model: "m", Mode: ModeSong}).
		Translate(t.Context(), []string{"一"})
	if !errors.Is(err, errModel) {
		t.Errorf("err = %v, want %v", err, errModel)
	}
}
