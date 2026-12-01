package jtext

import (
	"strings"
	"unicode"
)

// KanaFromRomaji reads one word of romaji as hiragana: kokoro is こころ, shinjitte is しんじって, haato is はあと. It
// takes Hepburn and Kunrei spellings (shi and si, chi and ti, tsu and tu, fu and hu), n' and nn for ん, a doubled
// consonant or tch for っ, macrons or circumflexes for long vowels (tōkyō is とうきょう), and a hyphen for ー. It
// reports false when the word isn't romaji all the way through, as with most English words (love, the).
func KanaFromRomaji(word string) (string, bool) {
	w := []rune(longVowels.Replace(strings.ToLower(word)))
	var b strings.Builder
	for i := 0; i < len(w); {
		r := w[i]
		switch {
		case r == '-' && i > 0:
			b.WriteRune('ー')
			i++
			continue
		case r == 'n' && (i+1 == len(w) || !startsSyllable(w[i+1])):
			b.WriteRune('ん')
			i++
			if i < len(w) && w[i] == '\'' {
				i++
			}
			continue
		case i+1 < len(w) && r == w[i+1] && r != 'n' && !isRomajiVowel(r) && unicode.IsLetter(r),
			r == 't' && i+2 < len(w) && w[i+1] == 'c' && w[i+2] == 'h':
			b.WriteRune('っ')
			i++
			continue
		}
		matched := false
		for size := 3; size >= 1; size-- {
			if i+size > len(w) {
				continue
			}
			if kana, ok := romajiKana[string(w[i:i+size])]; ok {
				b.WriteString(kana)
				i += size
				matched = true
				break
			}
		}
		if !matched {
			return "", false
		}
	}
	if b.Len() == 0 {
		return "", false
	}
	return b.String(), true
}

func isRomajiVowel(r rune) bool {
	return strings.ContainsRune("aiueo", r)
}

// startsSyllable reports whether an n before r is the start of a syllable (na, nya), not ん.
func startsSyllable(r rune) bool {
	return isRomajiVowel(r) || r == 'y'
}

// longVowels spells out the vowels marked long, with a macron or a circumflex, as Hepburn writes them: ō is ou, as in
// toukyou, and ū is uu.
var longVowels = strings.NewReplacer("ā", "aa", "ī", "ii", "ū", "uu", "ē", "ee", "ō", "ou",
	"â", "aa", "î", "ii", "û", "uu", "ê", "ee", "ô", "ou")

// romajiKana is each romaji syllable's kana, in Hepburn and the Kunrei and loanword spellings beside it. The rarer
// l and v spellings are left out, so English words such as love stay English.
var romajiKana = map[string]string{
	"a": "あ", "i": "い", "u": "う", "e": "え", "o": "お",
	"ka": "か", "ki": "き", "ku": "く", "ke": "け", "ko": "こ",
	"ga": "が", "gi": "ぎ", "gu": "ぐ", "ge": "げ", "go": "ご",
	"sa": "さ", "shi": "し", "si": "し", "su": "す", "se": "せ", "so": "そ",
	"za": "ざ", "ji": "じ", "zi": "じ", "zu": "ず", "ze": "ぜ", "zo": "ぞ",
	"ta": "た", "chi": "ち", "ti": "ち", "tsu": "つ", "tu": "つ", "te": "て", "to": "と",
	"da": "だ", "di": "ぢ", "du": "づ", "de": "で", "do": "ど",
	"na": "な", "ni": "に", "nu": "ぬ", "ne": "ね", "no": "の",
	"ha": "は", "hi": "ひ", "fu": "ふ", "hu": "ふ", "he": "へ", "ho": "ほ",
	"ba": "ば", "bi": "び", "bu": "ぶ", "be": "べ", "bo": "ぼ",
	"pa": "ぱ", "pi": "ぴ", "pu": "ぷ", "pe": "ぺ", "po": "ぽ",
	"ma": "ま", "mi": "み", "mu": "む", "me": "め", "mo": "も",
	"ya": "や", "yu": "ゆ", "yo": "よ",
	"ra": "ら", "ri": "り", "ru": "る", "re": "れ", "ro": "ろ",
	"wa": "わ", "wo": "を", "wi": "うぃ", "we": "うぇ",
	"kya": "きゃ", "kyu": "きゅ", "kyo": "きょ", "gya": "ぎゃ", "gyu": "ぎゅ", "gyo": "ぎょ",
	"sha": "しゃ", "shu": "しゅ", "sho": "しょ", "she": "しぇ", "sya": "しゃ", "syu": "しゅ", "syo": "しょ",
	"ja": "じゃ", "ju": "じゅ", "jo": "じょ", "je": "じぇ", "jya": "じゃ", "jyu": "じゅ", "jyo": "じょ",
	"zya": "じゃ", "zyu": "じゅ", "zyo": "じょ",
	"cha": "ちゃ", "chu": "ちゅ", "cho": "ちょ", "che": "ちぇ", "tya": "ちゃ", "tyu": "ちゅ", "tyo": "ちょ",
	"nya": "にゃ", "nyu": "にゅ", "nyo": "にょ", "hya": "ひゃ", "hyu": "ひゅ", "hyo": "ひょ",
	"bya": "びゃ", "byu": "びゅ", "byo": "びょ", "pya": "ぴゃ", "pyu": "ぴゅ", "pyo": "ぴょ",
	"mya": "みゃ", "myu": "みゅ", "myo": "みょ", "rya": "りゃ", "ryu": "りゅ", "ryo": "りょ",
	"fa": "ふぁ", "fi": "ふぃ", "fe": "ふぇ", "fo": "ふぉ",
}
