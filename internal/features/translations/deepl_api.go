package translations

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/JasonPKnoll/utanabi/internal/common/redact"
)

// DeepL limits each request to 50 lines; the context, the rest of the song, isn't translated or charged for.
const (
	deeplLinesAtOnce = 50
	deeplContextMax  = 5000
)

// DeepL translates with DeepL's API, with the key's own account: a free one's key ends in :fx and is answered at
// api-free.deepl.com, a paid one's at api.deepl.com. It gives one translation of each line, so a line's English is
// Natural only.
type DeepL struct {
	key    redact.Secret
	client *http.Client
	// base is where its API is, or empty for the one the key is for.
	base string
}

func (d *DeepL) Name() string { return "DeepL" }

func (d *DeepL) Translate(ctx context.Context, lines []string) ([]English, error) {
	ctx, cancel := context.WithTimeout(ctx, songTimeout)
	defer cancel()
	song := []rune(strings.Join(lines, "\n"))
	if len(song) > deeplContextMax {
		song = song[:deeplContextMax]
	}
	out := make([]English, 0, len(lines))
	for start := 0; start < len(lines); start += deeplLinesAtOnce {
		chunk := lines[start:min(len(lines), start+deeplLinesAtOnce)]
		got, err := d.translate(ctx, chunk, string(song))
		if err != nil {
			return nil, err
		}
		out = append(out, got...)
	}
	return out, nil
}

func (d *DeepL) translate(ctx context.Context, lines []string, context string) ([]English, error) {
	body, err := json.Marshal(map[string]any{
		"text":        lines,
		"source_lang": "JA",
		"target_lang": "EN-US",
		"context":     context,
	})
	if err != nil {
		return nil, fmt.Errorf("translations: request not made (%v); %w", err, errServer)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.address()+"/v2/translate", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("translations: request not made (%v); %w", err, errServer)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "DeepL-Auth-Key "+d.key.Reveal())
	res, err := d.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("translations: DeepL not reached (%v); %w", err, errServer)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, answerMax))
	if err != nil {
		return nil, fmt.Errorf("translations: answer not read (%v); %w", err, errServer)
	}
	if res.StatusCode != http.StatusOK {
		return nil, refused(res.StatusCode, raw)
	}
	var answer struct {
		Translations []struct {
			Text string `json:"text"`
		} `json:"translations"`
	}
	if err := json.Unmarshal(raw, &answer); err != nil || len(answer.Translations) != len(lines) {
		return nil, errModel
	}
	out := make([]English, len(lines))
	for i, t := range answer.Translations {
		out[i] = English{Natural: t.Text}
	}
	return out, nil
}

func (d *DeepL) address() string {
	switch {
	case d.base != "":
		return d.base
	case strings.HasSuffix(d.key.Reveal(), ":fx"):
		return "https://api-free.deepl.com"
	}
	return "https://api.deepl.com"
}
