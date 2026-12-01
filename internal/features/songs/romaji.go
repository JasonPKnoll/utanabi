package songs

import (
	"context"
	"errors"
	"strings"
	"unicode"

	"github.com/JasonPKnoll/utanabi/internal/common/jtext"
)

// Lyrics are taken as romaji when they have no Japanese in them and at least this share of their words, and this many
// in all, read as romaji. English reads as romaji only now and then (go, no, same), well under half its words.
const (
	romajiShare = 0.7
	romajiWords = 8
)

// fromRomaji turns lyrics that came in romaji only into Japanese, line by line, and reports whether it did. Each run
// of romaji words becomes one phrase, written with the kanji and kana the analyzer thinks most likely; English stays
// as it is, and commas become spaces, as Japanese lyrics leave a space for a pause. Without the dictionary of meanings
// the analyzer's own costs choose the spellings.
func fromRomaji(ctx context.Context, analyzer Analyzer, dict Dictionary, lines []Line) (bool, error) {
	if !looksRomaji(lines) {
		return false, nil
	}
	spellings, err := dict.Spellings(ctx)
	if err != nil && !errors.Is(err, ErrNoMeanings) {
		return false, err
	}
	pieces := make([][]piece, len(lines))
	var phrases []string
	for i, l := range lines {
		pieces[i], phrases = romajiPieces(l.Text, phrases)
	}
	written, err := analyzer.ToKanji(ctx, phrases, spellings)
	if err != nil {
		return false, err
	}
	for i := range lines {
		if text := joinPieces(pieces[i], written); text != "" {
			lines[i].Text = text
		}
	}
	return true, nil
}

func looksRomaji(lines []Line) bool {
	words, romaji := 0, 0
	for _, l := range lines {
		if hasJapanese(l.Text) {
			return false
		}
		for _, w := range latinWords(l.Text) {
			words++
			if _, ok := jtext.KanaFromRomaji(w.text); ok && !english[strings.ToLower(w.text)] {
				romaji++
			}
		}
	}
	return romaji >= romajiWords && float64(romaji) >= romajiShare*float64(words)
}

// piece is part of a line: a phrase to write in Japanese (phrase is its index), or text kept as it is.
type piece struct {
	text   string
	phrase int
}

type latinWord struct {
	text       string
	start, end int
}

// latinWords returns the words of a line: runs of letters, with an apostrophe inside them (kan'i). A hyphen parts
// words, since lyrics use it for a stutter (ban-banzai) far more than for a long vowel.
func latinWords(text string) []latinWord {
	var words []latinWord
	start := -1
	runes := []rune(text)
	for i := 0; i <= len(runes); i++ {
		inWord := i < len(runes) && (unicode.IsLetter(runes[i]) ||
			(start >= 0 && runes[i] == '\'' && i+1 < len(runes) && unicode.IsLetter(runes[i+1])))
		switch {
		case inWord && start < 0:
			start = i
		case !inWord && start >= 0:
			words = append(words, latinWord{text: string(runes[start:i]), start: start, end: i})
			start = -1
		}
	}
	return words
}

// english are common English words that also read as romaji, but rarely stand alone as a Japanese word: one is
// almost never 尾根. Words that do stand alone in Japanese lyrics, such as are (あれ), made (まで), and make (負け),
// aren't here.
var english = map[string]bool{
	"one": true, "time": true, "home": true, "take": true, "name": true, "some": true, "done": true, "gone": true,
	"more": true, "hide": true, "side": true, "ride": true, "rose": true, "mine": true, "fine": true, "fire": true,
	"sure": true, "here": true, "were": true, "use": true, "fade": true, "game": true, "babe": true, "tune": true,
	"wine": true,
}

// particles are the particles romaji writes as they sound, as a word of their own: wa is the topic particle は, o is
// を, and e is へ.
var particles = map[string]string{"wa": "は", "o": "を", "e": "へ"}

// englishBesideEnglish are short English words that also read as romaji (me, so, no). Beside an English word they're
// English: love me, not love 目.
var englishBesideEnglish = map[string]bool{
	"a": true, "i": true, "me": true, "so": true, "to": true, "do": true, "be": true, "no": true, "go": true,
	"in": true, "on": true, "he": true, "she": true, "we": true, "oh": true,
}

// romajiPieces splits a line into pieces, adding each run of romaji words to phrases, in hiragana with a space
// between words.
func romajiPieces(text string, phrases []string) ([]piece, []string) {
	runes := []rune(text)
	words := latinWords(text)
	kana := make([]string, len(words))
	isEnglish := make([]bool, len(words))
	for i, w := range words {
		k, ok := jtext.KanaFromRomaji(w.text)
		if particle, ok := particles[strings.ToLower(w.text)]; ok {
			k = particle
		}
		kana[i], isEnglish[i] = k, !ok || english[strings.ToLower(w.text)]
	}
	for changed := true; changed; {
		changed = false
		for i, w := range words {
			if isEnglish[i] || !englishBesideEnglish[strings.ToLower(w.text)] {
				continue
			}
			if (i > 0 && isEnglish[i-1] && onlySpaces(runes[words[i-1].end:w.start])) ||
				(i+1 < len(words) && isEnglish[i+1] && onlySpaces(runes[w.end:words[i+1].start])) {
				isEnglish[i], changed = true, true
			}
		}
	}

	var out []piece
	at := 0
	for i, w := range words {
		between := string(runes[at:w.start])
		at = w.end
		if isEnglish[i] {
			out = append(out, piece{text: between + w.text, phrase: -1})
			continue
		}
		last := len(out) - 1
		if last >= 0 && out[last].phrase >= 0 && onlySpaces([]rune(between)) {
			phrases[out[last].phrase] += " " + kana[i]
			continue
		}
		out = append(out, piece{text: between, phrase: -1}, piece{phrase: len(phrases)})
		phrases = append(phrases, kana[i])
	}
	return append(out, piece{text: string(runes[at:]), phrase: -1}), phrases
}

func joinPieces(pieces []piece, written []string) string {
	var b strings.Builder
	for _, p := range pieces {
		if p.phrase >= 0 {
			b.WriteString(written[p.phrase])
			continue
		}
		b.WriteString(p.text)
	}
	return strings.Join(strings.Fields(strings.NewReplacer(",", " ", "、", " ").Replace(b.String())), " ")
}

func onlySpaces(rs []rune) bool {
	for _, r := range rs {
		if !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}
