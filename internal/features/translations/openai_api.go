package translations

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/JasonPKnoll/utanabi/internal/common/redact"
)

// A song in one request can take a chat model a few minutes on a slow machine; a line takes seconds.
const (
	songTimeout  = 5 * time.Minute
	lineTimeout  = time.Minute
	answerMax    = 4 << 20
	linesAtATime = 4
)

// ChatServer is a model server that answers OpenAI-style chat requests at base, the address up to and including /v1:
// Ollama (http://localhost:11434/v1), LM Studio (http://localhost:1234/v1), llama.cpp's server, vLLM, or a hosted
// one with an API key.
type ChatServer struct {
	base   string
	model  string
	mode   string
	key    redact.Secret
	client *http.Client
	// extra is sent with every request, for settings only some servers know, such as llama.cpp's sampling.
	extra map[string]any
	// name is what the translations are kept under, the model's name when empty.
	name string
}

func (c *ChatServer) Name() string {
	if c.name != "" {
		return c.name
	}
	return c.model
}

func (c *ChatServer) Translate(ctx context.Context, lines []string) ([]English, error) {
	if c.mode == ModeSong {
		ctx, cancel := context.WithTimeout(ctx, songTimeout)
		defer cancel()
		answer, err := c.chat(ctx, songSystem, songPrompt(lines), 0.2)
		if err != nil {
			return nil, err
		}
		return songAnswer(answer, len(lines))
	}
	out := make([]English, len(lines))
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(linesAtATime)
	for i, line := range lines {
		g.Go(func() error {
			ctx, cancel := context.WithTimeout(ctx, lineTimeout)
			defer cancel()
			answer, err := c.chat(ctx, lineSystem, line, 0.5)
			if err != nil {
				return err
			}
			out[i] = English{Natural: firstLine(answer)}
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return out, nil
}

// chat asks the model one question and returns its answer.
func (c *ChatServer) chat(ctx context.Context, system, user string, temperature float64) (string, error) {
	body := map[string]any{
		"model": c.model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
		"temperature": temperature,
		"stream":      false,
	}
	for k, v := range c.extra {
		body[k] = v
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("translations: request not made (%v); %w", err, errServer)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("translations: request not made (%v); %w", err, errServer)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if !c.key.IsZero() {
		req.Header.Set("Authorization", "Bearer "+c.key.Reveal())
	}
	res, err := c.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("translations: model server not reached (%v); %w", err, errServer)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, answerMax))
	if err != nil {
		return "", fmt.Errorf("translations: answer not read (%v); %w", err, errServer)
	}
	if res.StatusCode != http.StatusOK {
		return "", refused(res.StatusCode, raw)
	}
	var answer struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &answer); err != nil || len(answer.Choices) == 0 {
		return "", errModel
	}
	return answer.Choices[0].Message.Content, nil
}

// firstLine is a line's translation from a model's answer, which some models follow with notes on new lines.
func firstLine(answer string) string {
	answer = strings.TrimSpace(answer)
	if i := strings.IndexByte(answer, '\n'); i >= 0 {
		answer = answer[:i]
	}
	return answer
}

// chatModels lists the models of the OpenAI-style API at base, leaving out those that don't chat, such as embeddings
// and speech.
func chatModels(ctx context.Context, client *http.Client, base string, key redact.Secret) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, lineTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/models", nil)
	if err != nil {
		return nil, fmt.Errorf("translations: request not made (%v); %w", err, errServer)
	}
	req.Header.Set("Accept", "application/json")
	if !key.IsZero() {
		req.Header.Set("Authorization", "Bearer "+key.Reveal())
	}
	res, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("translations: service not reached (%v); %w", err, errServer)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, answerMax))
	if err != nil {
		return nil, fmt.Errorf("translations: answer not read (%v); %w", err, errServer)
	}
	if res.StatusCode != http.StatusOK {
		return nil, refused(res.StatusCode, raw)
	}
	var list struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("translations: model list not read (%v); %w", err, errServer)
	}
	models := make([]string, 0, len(list.Data))
	for _, m := range list.Data {
		// Gemini names its models as models/gemini-…, and takes them without the prefix too.
		id := strings.TrimPrefix(strings.TrimSpace(m.ID), "models/")
		if id != "" && len(id) <= 100 && chats(id) {
			models = append(models, id)
		}
	}
	return models, nil
}

// chats is false for a model that's plainly not a chat model, by the words in its name.
func chats(id string) bool {
	id = strings.ToLower(id)
	for _, not := range []string{"embed", "tts", "whisper", "dall-e", "moderation", "transcribe", "audio", "realtime",
		"image", "imagen", "veo", "aqa", "rerank", "guard", "sora"} {
		if strings.Contains(id, not) {
			return false
		}
	}
	return true
}

// refused is the error for a model server's or a service's answer other than OK: the key refused, turned away for
// now, or something else, with what it said. The body of a refused key is left out, since some services quote part
// of the key in it.
func refused(status int, body []byte) error {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return errKey
	case http.StatusPaymentRequired, http.StatusTooManyRequests, 456, 529:
		return errBusy
	}
	return fmt.Errorf("translations: model server answered %d (%s); %w", status,
		strings.TrimSpace(string(body[:min(len(body), 300)])), errServer)
}
