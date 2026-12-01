package translations

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/common/redact"
)

// claudeAPI stands in for Anthropic's API: it streams answer to a message, lists one model, and refuses any key but
// sk-good. It keeps the last message request.
func claudeAPI(t *testing.T, answer string) (*httptest.Server, *map[string]any) {
	t.Helper()
	var last map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "sk-good" && r.Header.Get("Authorization") != "Bearer sk-good" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, err := w.Write([]byte(`{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`))
			if err != nil {
				t.Errorf("write: %v", err)
			}
			return
		}
		switch r.URL.Path {
		case "/v1/models":
			w.Header().Set("Content-Type", "application/json")
			_, err := w.Write([]byte(`{"data":[{"id":"claude-test","type":"model","display_name":"Claude Test",` +
				`"created_at":"2026-01-01T00:00:00Z"}],"has_more":false,"first_id":"claude-test","last_id":"claude-test"}`))
			if err != nil {
				t.Errorf("write: %v", err)
			}
		case "/v1/messages":
			raw, err := io.ReadAll(r.Body)
			if err == nil {
				err = json.Unmarshal(raw, &last)
			}
			if err != nil {
				http.Error(w, "bad request", http.StatusBadRequest)
				return
			}
			text, err := json.Marshal(answer)
			if err != nil {
				t.Errorf("marshal: %v", err)
			}
			w.Header().Set("Content-Type", "text/event-stream")
			events := []struct{ name, data string }{
				{`message_start`, `{"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant",` +
					`"model":"claude-test","content":[],"stop_reason":null,"stop_sequence":null,` +
					`"usage":{"input_tokens":10,"output_tokens":1}}}`},
				{`content_block_start`, `{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`},
				{`content_block_delta`, `{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":` +
					string(text) + `}}`},
				{`content_block_stop`, `{"type":"content_block_stop","index":0}`},
				{`message_delta`, `{"type":"message_delta","delta":{"stop_reason":"end_turn","stop_sequence":null},` +
					`"usage":{"output_tokens":20}}`},
				{`message_stop`, `{"type":"message_stop"}`},
			}
			for _, e := range events {
				if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e.name, e.data); err != nil {
					t.Errorf("write: %v", err)
				}
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &last
}

func TestClaudeTranslatesTheWholeSongAtLowEffort(t *testing.T) {
	t.Parallel()

	srv, last := claudeAPI(t, `[{"n":1,"literal":"sky blue","natural":"The sky is blue"},`+
		`{"n":2,"literal":"sea to go","natural":"Let's go to the sea"}]`)
	c := newClaude("claude-test", redact.New("sk-good"), srv.Client(), srv.URL+"/")
	got, err := c.Translate(t.Context(), []string{"空が青い", "海へ行こう"})
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	want := []English{{Natural: "The sky is blue", Literal: "sky blue"}, {Natural: "Let's go to the sea", Literal: "sea to go"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Translate = %+v, want %+v", got, want)
	}
	req := *last
	if req["model"] != "claude-test" || !reflect.DeepEqual(req["output_config"], map[string]any{"effort": "low"}) {
		t.Errorf("request model %v, output config %v, want claude-test at low effort", req["model"], req["output_config"])
	}
	messages, ok := req["messages"].([]any)
	if !ok || len(messages) != 1 || !strings.Contains(fmt.Sprint(messages[0]), "2. 海へ行こう") {
		t.Errorf("messages = %v, want the numbered song", req["messages"])
	}
	if c.Name() != "claude-test" {
		t.Errorf("Name = %q, want the model's", c.Name())
	}
}

func TestClaudeListsTheKeysModels(t *testing.T) {
	t.Parallel()

	srv, _ := claudeAPI(t, "")
	got, err := newClaude("", redact.New("sk-good"), srv.Client(), srv.URL+"/").models(t.Context())
	if err != nil || !reflect.DeepEqual(got, []string{"claude-test"}) {
		t.Errorf("models = %v, %v, want [claude-test]", got, err)
	}
}

func TestClaudeSaysWhenTheKeyIsRefused(t *testing.T) {
	t.Parallel()

	srv, _ := claudeAPI(t, "")
	c := newClaude("claude-test", redact.New("sk-bad"), srv.Client(), srv.URL+"/")
	if _, err := c.Translate(t.Context(), []string{"空"}); !errors.Is(err, errKey) {
		t.Errorf("Translate: %v, want the key refused", err)
	}
	if _, err := c.models(t.Context()); !errors.Is(err, errKey) {
		t.Errorf("models: %v, want the key refused", err)
	}
}
