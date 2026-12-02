package page

import (
	"slices"
	"strings"

	"github.com/JasonPKnoll/utanabi/internal/common/jtext"
)

// Pattern is a LIKE pattern for text that contains term anywhere. %, _, and \ in term match only themselves, so the
// SQL must say ESCAPE '\'. SQLite's LIKE ignores case for ASCII letters, which covers romaji and English titles;
// Japanese has no case.
func Pattern(term string) string {
	return "%" + likeEscaper.Replace(term) + "%"
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// Terms are the forms of a search worth looking for, where they're cheap to find: the text itself, the same text
// with hiragana as katakana and katakana as hiragana (よる finds ヨル), and romaji read as kana in both scripts
// (sakura finds さくら and サクラ). Romaji doesn't find kanji: that would need each title's reading stored. Each term
// is distinct, and there are none for empty text. text is a Query's Text, already normalized.
func Terms(text string) []string {
	if text == "" {
		return nil
	}
	terms := []string{text}
	add := func(t string) {
		if t != "" && !slices.Contains(terms, t) {
			terms = append(terms, t)
		}
	}
	add(jtext.ToHiragana(text))
	add(jtext.ToKatakana(text))
	if kana, ok := romajiAsKana(text); ok {
		add(kana)
		add(jtext.ToKatakana(kana))
	}
	return terms
}

// romajiAsKana reads text as romaji, word by word, joined with no spaces as Japanese is written. One letter is too
// little to be sure of (a, i), and every word must read as romaji.
func romajiAsKana(text string) (string, bool) {
	if len(text) < 2 {
		return "", false
	}
	var b strings.Builder
	for word := range strings.FieldsSeq(text) {
		kana, ok := jtext.KanaFromRomaji(word)
		if !ok {
			return "", false
		}
		b.WriteString(kana)
	}
	return b.String(), true
}
