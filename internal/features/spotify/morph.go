package spotify

import (
	"context"
	"slices"
	"strings"
	"unicode"

	"github.com/JasonPKnoll/utanabi/internal/common/jtext"
	"github.com/JasonPKnoll/utanabi/internal/common/morph"
	"github.com/JasonPKnoll/utanabi/internal/dictionary"
)

// A name's other readings are bounded, so a long title with many kanji doesn't make hundreds: at most this many
// readings of a name, and of a word.
const (
	maxReadings     = 8
	maxWordReadings = 3
)

// Morph is the Romanizer backed by the kagome analyzer in internal/common/morph, and JMdict for a kanji word's other
// readings.
type Morph struct {
	analyzer *morph.Analyzer
	words    words
}

// words finds a word's entries in JMdict, as internal/dictionary does.
type words interface {
	Lookup(ctx context.Context, form, reading string) ([]dictionary.Entry, error)
}

// NewMorph returns a Romanizer that uses a, and dict for other readings when it isn't nil. The analyzer's dictionary
// loads on first use, not here.
func NewMorph(a *morph.Analyzer, dict *dictionary.Dictionary) *Morph {
	m := &Morph{analyzer: a}
	if dict != nil {
		m.words = dict
	}
	return m
}

// Romaji writes text in romaji, word by word: 私生活 is shiseikatsu, and 東京事変 is toukyou jihen. Latin text stays as
// written. A kanji word JMdict gives other readings for is read those ways too, after the analyzer's: 隙 is hima,
// then suki.
func (m *Morph) Romaji(ctx context.Context, text string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	tokens, err := m.analyzer.Analyze(text)
	if err != nil {
		return nil, err
	}
	first := make([]jtext.RomajiToken, len(tokens))
	for i, t := range tokens {
		first[i] = jtext.RomajiToken{Surface: t.Surface, Reading: t.Reading, Particle: t.POS == morph.Particle}
	}
	ways := [][]jtext.RomajiToken{first}
	for i, t := range first {
		if len(ways) >= maxReadings {
			break
		}
		others, err := m.otherReadings(ctx, t)
		if err != nil {
			return nil, err
		}
		n := len(ways)
		for _, r := range others {
			for _, w := range ways[:n] {
				if len(ways) >= maxReadings {
					break
				}
				other := append([]jtext.RomajiToken(nil), w...)
				other[i].Reading = r
				ways = append(ways, other)
			}
		}
	}
	out := make([]string, 0, len(ways))
	for _, w := range ways {
		out = append(out, jtext.RomajiLine(w))
	}
	return out, nil
}

// otherReadings are the readings JMdict gives a word written in kanji, besides the one it has, most common first.
func (m *Morph) otherReadings(ctx context.Context, t jtext.RomajiToken) ([]string, error) {
	if m.words == nil || t.Reading == "" || !strings.ContainsFunc(t.Surface, func(r rune) bool {
		return unicode.Is(unicode.Han, r)
	}) {
		return nil, nil
	}
	entries, err := m.words.Lookup(ctx, t.Surface, "")
	if err != nil {
		return nil, err
	}
	have := jtext.ToHiragana(t.Reading)
	var out []string
	for _, e := range entries {
		for _, f := range e.Forms {
			if f.Kanji && f.Text == t.Surface && f.Reading != have && f.Reading != "" && !slices.Contains(out, f.Reading) &&
				len(out) < maxWordReadings {
				out = append(out, f.Reading)
			}
		}
	}
	return out, nil
}
