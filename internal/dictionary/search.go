package dictionary

import (
	"strings"
	"unicode"

	"github.com/JasonPKnoll/utanabi/internal/common/jtext"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

// How a search ranks what it finds (searchSQL), best first: 0, the word itself, written or read as typed; 1, words
// that start with it; then meanings that are it ("sky", or "to eat" for eat), 2; that have it as a word of their own
// ("the sky"), 3; that have a word starting with it ("skyscraper"), 4; and that have it anywhere, 5. Within each,
// common words come first. A rank packs this into one number, which the page's cursor keeps: the tier times 10^8, 10^7
// for a word that isn't common, then for a word its length times 1000 and the spelling's place in the entry, and for a
// meaning the sense's place times 1000 and the gloss's place in it.

// minMeaningLength is how long text must be before meanings are searched: one letter is in nearly every gloss.
const minMeaningLength = 2

// searchTerms are the forms of a search's text that each part of the search looks for.
type searchTerms struct {
	// form is the text as typed, found as a spelling (空, 光る, スカイ) or the start of one.
	form string
	// kana is the text as hiragana, for a reading, when it's kana or reads as romaji (sora is そら): readings are
	// stored in hiragana, so this finds a katakana word too.
	kana string
	// meaning is the text in lower case, for an English meaning, when it has a Latin letter and is long enough.
	meaning string
}

// termsOf works out what to look for. text is a page.Query's Text, already normalized.
func termsOf(text string) searchTerms {
	t := searchTerms{form: text}
	for _, term := range page.Terms(text) {
		if hira := jtext.ToHiragana(term); jtext.IsHiragana(hira) {
			t.kana = hira
			break
		}
	}
	if strings.ContainsFunc(text, isLatinLetter) && len([]rune(text)) >= minMeaningLength {
		t.meaning = strings.ToLower(text)
	}
	return t
}

func isLatinLetter(r rune) bool {
	return r < unicode.MaxASCII && unicode.IsLetter(r)
}

// upTo is the smallest string greater than every string that starts with s, for a range on an index: s followed by
// the highest code point.
func upTo(s string) string {
	return s + string(unicode.MaxRune)
}

// likeEscaper escapes a term for LIKE ... ESCAPE '\'.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
