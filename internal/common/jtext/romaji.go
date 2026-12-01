package jtext

import (
	"strings"
	"unicode"
)

// Romaji writes kana in modified Hepburn romaji, spelled out kana by kana: しゃ is sha, ちゃ is cha, じゃ is ja, っ
// doubles the consonant after it (っち is tchi), ん is n (n' before a vowel or y), and ー repeats the vowel before it.
// を is o. Katakana is read like hiragana, and anything that isn't kana is kept as written.
func Romaji(kana string) string {
	return romanize(ToHiragana(kana), false)
}

// RomajiMacrons writes kana in modified Hepburn romaji with long vowels marked: おう and おお are ō, うう is ū, ああ is
// ā, ええ is ē, and ー lengthens the vowel before it (コーヒー is kōhī). いい stays ii and えい stays ei, as Hepburn writes
// them. verb is for a verb in its dictionary form, whose final う is its own ending, not a long vowel: 思う is omou.
func RomajiMacrons(kana string, verb bool) string {
	hira := ToHiragana(kana)
	if verb {
		hira = verbEnding(hira)
	}
	return romanize(hira, true)
}

// ownU stands for a う that is a verb's own ending, which never lengthens the vowel before it.
const ownU = '\uE000'

// verbEnding marks a final う as a verb's own ending.
func verbEnding(hira string) string {
	if strings.HasSuffix(hira, "う") {
		return strings.TrimSuffix(hira, "う") + string(ownU)
	}
	return hira
}

// macron is each vowel with a line over it, for a long vowel.
var macron = map[rune]rune{'a': 'ā', 'i': 'ī', 'u': 'ū', 'e': 'ē', 'o': 'ō'}

// lengthens reports whether a vowel kana makes the vowel before it long: あ after a, う after o or u, え after e, and お
// after o.
func lengthens(syl string, before byte) bool {
	switch syl {
	case "a":
		return before == 'a'
	case "u":
		return before == 'o' || before == 'u'
	case "e":
		return before == 'e'
	case "o":
		return before == 'o'
	}
	return false
}

// romanize writes hiragana in romaji, with long vowels as macrons when macrons is set.
func romanize(hira string, macrons bool) string {
	rs := []rune(hira)
	var b runeBuilder
	prev, prevKana := "", rune(0)
	for i := 0; i < len(rs); {
		switch r := rs[i]; r {
		case 'っ':
			next, _ := syllable(rs, i+1)
			switch {
			case strings.HasPrefix(next, "ch"):
				b.addByte('t')
			case next != "" && !isVowel(next[0]):
				b.addByte(next[0])
			}
			i++
		case 'ん':
			b.addByte('n')
			if next, _ := syllable(rs, i+1); next != "" && (isVowel(next[0]) || next[0] == 'y') {
				b.addByte('\'')
			}
			prev = "n"
			i++
		case 'ー':
			if v := lastVowel(prev); v != 0 {
				if macrons {
					b.lengthen()
				} else {
					b.addByte(v)
				}
			}
			i++
		case ownU:
			b.addByte('u')
			prev, prevKana = "u", 'う'
			i++
		case 'ゝ':
			b.addString(prev)
			i++
		case 'ゞ':
			if voiced, ok := kanaRomaji[prevKana+1]; ok && strings.ContainsRune(voiceable, prevKana) {
				b.addString(voiced)
			} else {
				b.addString(prev)
			}
			i++
		default:
			syl, n := syllable(rs, i)
			if n == 0 {
				b.addRune(r)
				prev, prevKana = "", 0
				i++
				continue
			}
			if macrons && n == 1 && lengthens(syl, lastVowel(prev)) && !b.long() {
				b.lengthen()
				// The vowel is still the one before, so a third like it (おおう) doesn't lengthen it again.
				prevKana = r
				i++
				continue
			}
			b.addString(syl)
			prev, prevKana = syl, r
			i += n
		}
	}
	return b.String()
}

// runeBuilder builds romaji, and can put a macron over the last vowel written.
type runeBuilder struct{ rs []rune }

func (b *runeBuilder) addByte(c byte) { b.rs = append(b.rs, rune(c)) }

func (b *runeBuilder) addRune(r rune) { b.rs = append(b.rs, r) }

func (b *runeBuilder) addString(s string) { b.rs = append(b.rs, []rune(s)...) }

func (b *runeBuilder) String() string { return string(b.rs) }

// lengthen puts a macron over the last vowel, when it's the last letter written.
func (b *runeBuilder) lengthen() {
	if n := len(b.rs); n > 0 {
		if m, ok := macron[b.rs[n-1]]; ok {
			b.rs[n-1] = m
		}
	}
}

// long reports whether the last letter written is a long vowel already.
func (b *runeBuilder) long() bool {
	if n := len(b.rs); n > 0 {
		for _, m := range macron {
			if b.rs[n-1] == m {
				return true
			}
		}
	}
	return false
}

// RomajiToken is one token of a line, for RomajiLine.
type RomajiToken struct {
	Surface string
	// Reading is the token's kana. It is empty for punctuation, Latin text, and numbers, which are written as they are.
	Reading string
	// Particle marks a particle, so は, へ, and を are read wa, e, and o.
	Particle bool
	// Attach writes the token onto the one before it, with no space: the た in 見た (mita).
	Attach bool
	// Verb marks a verb, whose final う in its dictionary form is its own ending, not a long vowel: 思う is omou, even
	// with macrons.
	Verb bool
}

// RomajiLine writes a line's tokens in romaji, with a space between words. A token is joined to the one before it when
// it is marked Attach, when the one before ends in っ (待っ and てる are matteru), and when both are Latin text that
// was written without a space between them. Japanese punctuation becomes its Latin form (、 is a comma).
func RomajiLine(tokens []RomajiToken) string {
	return romajiLine(tokens, false)
}

// RomajiLineMacrons writes a line's tokens as RomajiLine does, with long vowels marked as RomajiMacrons marks them.
func RomajiLineMacrons(tokens []RomajiToken) string {
	return romajiLine(tokens, true)
}

func romajiLine(tokens []RomajiToken, macrons bool) string {
	type word struct {
		text  string
		kana  bool
		glue  bool
		punct bool
	}
	var words []word
	space, open := false, false
	for _, t := range tokens {
		if strings.TrimFunc(t.Surface, unicode.IsSpace) == "" || t.Surface == "・" {
			space = true
			continue
		}
		var prev *word
		if len(words) > 0 {
			prev = &words[len(words)-1]
		}
		w := word{}
		mark, isMark := punctuation[t.Surface]
		switch {
		case t.Reading != "":
			w = word{text: ToHiragana(t.Reading), kana: true}
			if t.Particle {
				w.text = particleKana(w.text)
			}
			if t.Verb && strings.HasSuffix(t.Surface, "う") {
				w.text = verbEnding(w.text)
			}
			w.glue = t.Attach || (prev != nil && prev.kana && strings.HasSuffix(prev.text, "っ"))
		case isMark:
			w = word{text: mark.text, punct: true, glue: !mark.open}
		default:
			w = word{text: t.Surface, glue: prev != nil && !prev.kana && !prev.punct}
		}
		closing := isMark && !mark.open
		if space && !closing {
			w.glue = false
		}
		if open {
			w.glue = true
		}
		open = isMark && mark.open
		space = false

		if w.glue && w.kana && prev != nil && prev.kana {
			prev.text += w.text
			continue
		}
		words = append(words, w)
	}

	var b strings.Builder
	for i, w := range words {
		if i > 0 && !w.glue {
			b.WriteByte(' ')
		}
		if w.kana {
			b.WriteString(romanize(w.text, macrons))
		} else {
			b.WriteString(w.text)
		}
	}
	return b.String()
}

// particleKana spells a particle the way it sounds, so that は reads wa (including the は at the end of には and では),
// へ reads e, and を reads o.
func particleKana(kana string) string {
	switch {
	case kana == "へ":
		return "え"
	case kana == "を":
		return "お"
	case strings.HasSuffix(kana, "は"):
		return strings.TrimSuffix(kana, "は") + "わ"
	default:
		return kana
	}
}

type mark struct {
	text string
	open bool
}

var punctuation = map[string]mark{
	"、": {text: ","}, "，": {text: ","}, ",": {text: ","},
	"。": {text: "."}, "．": {text: "."}, ".": {text: "."},
	"！": {text: "!"}, "!": {text: "!"},
	"？": {text: "?"}, "?": {text: "?"},
	"…": {text: "..."}, "‥": {text: ".."},
	"～": {text: "~"}, "〜": {text: "~"},
	"「": {text: `"`, open: true}, "」": {text: `"`},
	"『": {text: `"`, open: true}, "』": {text: `"`},
	"（": {text: "(", open: true}, "）": {text: ")"},
	"(": {text: "(", open: true}, ")": {text: ")"},
}

// syllable reads the kana syllable starting at rs[i]: one kana, or two when the second is a small kana that joins it
// (きゃ, ふぁ). It returns the romaji and how many runes it used, or 0 when rs[i] isn't a kana it knows.
func syllable(rs []rune, i int) (string, int) {
	if i >= len(rs) {
		return "", 0
	}
	if i+1 < len(rs) {
		if s, ok := digraphs[string(rs[i:i+2])]; ok {
			return s, 2
		}
		if head, ok := yoon[rs[i]]; ok {
			if v, ok := smallY[rs[i+1]]; ok {
				return head + v, 2
			}
		}
	}
	if s, ok := kanaRomaji[rs[i]]; ok {
		return s, 1
	}
	return "", 0
}

// voiceable are the kana whose voiced form is the next character: か and が, は and ば.
const voiceable = "かきくけこさしすせそたちつてとはひふへほ"

func isVowel(c byte) bool {
	return strings.IndexByte("aeiou", c) >= 0
}

func lastVowel(syl string) byte {
	if syl == "" || !isVowel(syl[len(syl)-1]) {
		return 0
	}
	return syl[len(syl)-1]
}

// yoon is the start of each digraph with a small ゃ, ゅ, or ょ: き and ゃ make kya, し and ゃ make sha.
var yoon = map[rune]string{
	'き': "ky", 'ぎ': "gy", 'し': "sh", 'じ': "j", 'ち': "ch", 'ぢ': "j", 'に': "ny",
	'ひ': "hy", 'び': "by", 'ぴ': "py", 'み': "my", 'り': "ry",
}

var smallY = map[rune]string{'ゃ': "a", 'ゅ': "u", 'ょ': "o"}

// digraphs are the pairs with a small vowel, mostly from loanwords: ファ, ティ, ヴァ, シェ.
var digraphs = map[string]string{
	"ふぁ": "fa", "ふぃ": "fi", "ふぇ": "fe", "ふぉ": "fo", "ふゅ": "fyu",
	"てぃ": "ti", "てゅ": "tyu", "でぃ": "di", "でゅ": "dyu", "とぅ": "tu", "どぅ": "du",
	"うぃ": "wi", "うぇ": "we", "うぉ": "wo", "いぇ": "ye",
	"ゔぁ": "va", "ゔぃ": "vi", "ゔぇ": "ve", "ゔぉ": "vo", "ゔゅ": "vyu",
	"しぇ": "she", "じぇ": "je", "ちぇ": "che",
	"つぁ": "tsa", "つぃ": "tsi", "つぇ": "tse", "つぉ": "tso",
}

var kanaRomaji = map[rune]string{
	'あ': "a", 'い': "i", 'う': "u", 'え': "e", 'お': "o",
	'か': "ka", 'き': "ki", 'く': "ku", 'け': "ke", 'こ': "ko",
	'が': "ga", 'ぎ': "gi", 'ぐ': "gu", 'げ': "ge", 'ご': "go",
	'さ': "sa", 'し': "shi", 'す': "su", 'せ': "se", 'そ': "so",
	'ざ': "za", 'じ': "ji", 'ず': "zu", 'ぜ': "ze", 'ぞ': "zo",
	'た': "ta", 'ち': "chi", 'つ': "tsu", 'て': "te", 'と': "to",
	'だ': "da", 'ぢ': "ji", 'づ': "zu", 'で': "de", 'ど': "do",
	'な': "na", 'に': "ni", 'ぬ': "nu", 'ね': "ne", 'の': "no",
	'は': "ha", 'ひ': "hi", 'ふ': "fu", 'へ': "he", 'ほ': "ho",
	'ば': "ba", 'び': "bi", 'ぶ': "bu", 'べ': "be", 'ぼ': "bo",
	'ぱ': "pa", 'ぴ': "pi", 'ぷ': "pu", 'ぺ': "pe", 'ぽ': "po",
	'ま': "ma", 'み': "mi", 'む': "mu", 'め': "me", 'も': "mo",
	'や': "ya", 'ゆ': "yu", 'よ': "yo",
	'ら': "ra", 'り': "ri", 'る': "ru", 'れ': "re", 'ろ': "ro",
	'わ': "wa", 'ゐ': "i", 'ゑ': "e", 'を': "o",
	'ゔ': "vu",
	'ぁ': "a", 'ぃ': "i", 'ぅ': "u", 'ぇ': "e", 'ぉ': "o",
	'ゃ': "ya", 'ゅ': "yu", 'ょ': "yo", 'ゎ': "wa", 'ゕ': "ka", 'ゖ': "ke",
}
