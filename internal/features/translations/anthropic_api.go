package translations

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/JasonPKnoll/utanabi/internal/common/redact"
)

// claudeMaxTokens leaves room for the model's thinking and two translations of each line of a long song.
const claudeMaxTokens = 32000

// Claude translates with Anthropic's Claude models, through Anthropic's SDK, with the key's own account. It's asked
// the whole song at once, like a chat model on a model server, with low effort: translating lyrics needs little
// thinking, and it keeps the cost down.
type Claude struct {
	client anthropic.Client
	model  string
}

// newClaude makes a Claude that asks model with key. base is where the API is, or empty for Anthropic's own. The
// SDK's environment defaults are left out, so only this key is ever sent, never one from the server's environment.
func newClaude(model string, key redact.Secret, client *http.Client, base string) *Claude {
	opts := []option.RequestOption{
		option.WithoutEnvironmentDefaults(),
		option.WithAPIKey(key.Reveal()),
		option.WithHTTPClient(client),
		option.WithMaxRetries(2),
	}
	if base != "" {
		opts = append(opts, option.WithBaseURL(base))
	}
	return &Claude{client: anthropic.NewClient(opts...), model: model}
}

func (c *Claude) Name() string { return c.model }

func (c *Claude) Translate(ctx context.Context, lines []string) ([]English, error) {
	ctx, cancel := context.WithTimeout(ctx, songTimeout)
	defer cancel()
	// Streamed, so a long song's answer isn't cut off by a request timeout on the way.
	stream := c.client.Messages.NewStreaming(ctx, anthropic.MessageNewParams{
		Model:        c.model,
		MaxTokens:    claudeMaxTokens,
		System:       []anthropic.TextBlockParam{{Text: songSystem}},
		OutputConfig: anthropic.OutputConfigParam{Effort: anthropic.OutputConfigEffortLow},
		Messages:     []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(songPrompt(lines)))},
	})
	message := anthropic.Message{}
	for stream.Next() {
		if err := message.Accumulate(stream.Current()); err != nil {
			return nil, fmt.Errorf("translations: answer not read (%v); %w", err, errServer)
		}
	}
	if err := stream.Err(); err != nil {
		return nil, claudeError(ctx, err)
	}
	if message.StopReason == anthropic.StopReasonRefusal || message.StopReason == anthropic.StopReasonMaxTokens {
		return nil, errModel
	}
	var answer strings.Builder
	for _, block := range message.Content {
		if text, ok := block.AsAny().(anthropic.TextBlock); ok {
			answer.WriteString(text.Text)
		}
	}
	return songAnswer(answer.String(), len(lines))
}

// models lists the Claude models the key can use.
func (c *Claude) models(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, lineTimeout)
	defer cancel()
	var out []string
	pages := c.client.Models.ListAutoPaging(ctx, anthropic.ModelListParams{})
	for pages.Next() {
		out = append(out, pages.Current().ID)
	}
	if err := pages.Err(); err != nil {
		return nil, claudeError(ctx, err)
	}
	return out, nil
}

// claudeError is the error for a failed request to Claude: the key refused, turned away for now, or something else.
func claudeError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var apiErr *anthropic.Error
	if errors.As(err, &apiErr) {
		return refused(apiErr.StatusCode, nil)
	}
	return fmt.Errorf("translations: Claude not reached (%v); %w", err, errServer)
}
