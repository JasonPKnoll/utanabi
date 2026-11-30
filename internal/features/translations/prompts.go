package translations

import (
	"encoding/json"
	"fmt"
	"strings"
)

// lineSystem is the instruction for a model asked one line at a time. Liquid AI's LFM2-ENJP-MT needs exactly these
// words to translate into English, and a chat model takes them plainly too.
const lineSystem = "Translate to English."

// songSystem is the instruction for a chat model asked the whole song at once. Lyrics leave out who's speaking and run
// one line into the next, so the model reads the song first, and keeps each translation to its own line, so it can go
// under that line.
const songSystem = `You translate the lyrics of a Japanese song into English for someone learning Japanese.

Read the whole song first: lines often carry on from the line before, and leave out who is speaking or what is meant,
which the rest of the song makes clear. Keep each translation to the meaning of its own line.

For each numbered line write two translations:
- "literal": close to the Japanese words and their order, so a learner can match each word.
- "natural": fluent, everyday English that means what the line means in the song.

Answer with JSON only: an array with one object per line, in order, each {"n": the line's number, "literal": "...",
"natural": "..."}. A line that is already English, or only a sound such as "oh", is given as it is.`

// songPrompt numbers the song's lines for the model.
func songPrompt(lines []string) string {
	var b strings.Builder
	for i, l := range lines {
		fmt.Fprintf(&b, "%d. %s\n", i+1, l)
	}
	return b.String()
}

// songAnswer reads a chat model's answer to songPrompt: a JSON array of every line's two translations, which a model
// may wrap in a code block or put words around.
func songAnswer(answer string, lines int) ([]English, error) {
	start, end := strings.Index(answer, "["), strings.LastIndex(answer, "]")
	if start < 0 || end <= start {
		return nil, errModel
	}
	var rows []struct {
		N       int    `json:"n"`
		Literal string `json:"literal"`
		Natural string `json:"natural"`
	}
	if err := json.Unmarshal([]byte(answer[start:end+1]), &rows); err != nil {
		return nil, errModel
	}
	out := make([]English, lines)
	got := 0
	for _, r := range rows {
		if r.N < 1 || r.N > lines || out[r.N-1].Natural != "" {
			continue
		}
		out[r.N-1] = English{Natural: r.Natural, Literal: r.Literal}
		got++
	}
	// A model that skips a line now and then still gives the rest; one that skips most has gone wrong.
	if got*10 < lines*9 {
		return nil, errModel
	}
	return out, nil
}
