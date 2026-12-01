package morph

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ikawaha/kagome-dict/dict"
	"github.com/ikawaha/kagome-dict/ipa"
	"github.com/ikawaha/kagome/v2/tokenizer"

	"github.com/JasonPKnoll/utanabi/internal/common/jtext"
)

// Spelling is what a dictionary of meanings says of one kanji spelling, so ToKanji can prefer the usual one. ToKanji
// looks a word up by its spelling and reading joined by | (目|め), and when that's missing or the word is conjugated,
// by its dictionary form alone (握る).
type Spelling struct {
	Common      bool
	UsuallyKana bool
	Variant     bool
}

// The costs added to a candidate spelling, in the IPA dictionary's own units, where a common word costs a few
// thousand. They were tuned by hand on everyday phrases.
const (
	// rareCost is for a kanji spelling the dictionary of meanings doesn't mark common (泪 for なみだ), and for a
	// katakana spelling of a word that isn't a loanword (ユメ for ゆめ).
	rareCost = 2500
	// usuallyKanaCost is for a kanji spelling of a word usually written in kana (下さい, 居る).
	usuallyKanaCost = 2000
	// variantCost is for a spelling that isn't its word's first (逢う beside 会う).
	variantCost = 1500
	// kanaCost is for writing a word that has kanji in kana, so kana wins only over a rare or unlikely spelling.
	kanaCost = 1500
	// wordCost is for every word, so a phrase is cut into as few words as it can be: もったいない as 勿体無い, not as
	// 盛っ, た, and 以内.
	wordCost = 1000
)

// ToKanji writes each of phrases, in hiragana with a space between words, the way Japanese is usually written, with
// kanji, kana, and katakana for loanwords: こころ を ください becomes 心をください, and はあと ハート. It works like an input
// method, turned around: the IPA dictionary is indexed by reading, and the cheapest path through each phrase wins,
// with the costs above added from spellings. Without spellings (nil),
// the IPA dictionary's costs alone choose, and no word is written in kana in place of its kanji. A word the dictionary doesn't know stays in hiragana,
// or turns to katakana when it has a long vowel (べいびい is ベイビー), as loanwords do; so does a word with a long
// vowel that only comes out as several words with kanji. Homophones are a guess (咲いた
// or 裂いた), so the result is a draft for a person to check.
//
// It builds its index on each call, about a second and as much memory again as the analyzer, and lets it go after,
// since lyrics in romaji are rare.
func (a *Analyzer) ToKanji(phrases []string, spellings map[string]Spelling) ([]string, error) {
	t, err := tokenizer.New(byReading(ipa.Dict(), spellings), tokenizer.OmitBosEos())
	if err != nil {
		return nil, fmt.Errorf("morph: build the reading index failed (%v)", err)
	}
	out := make([]string, len(phrases))
	for i, phrase := range phrases {
		out[i] = strings.Join(writeWords(t, strings.Fields(phrase)), "")
	}
	return out, nil
}

// writeWords writes a run of words in hiragana, one result per word. The run is read whole, so each word is read
// beside its neighbours (は after a noun is the particle). Romaji puts a space between words, so a dictionary word
// that runs across one is a wrong cut (藻 and 唄 for もう たい): the run is split there, and each side read alone.
func writeWords(t *tokenizer.Tokenizer, words []string) []string {
	ends := make([]int, len(words))
	at := 0
	for j, w := range words {
		at += utf8.RuneCountInString(w)
		ends[j] = at
	}
	written := make([]string, len(words))
	unknown, pieces := make([]bool, len(words)), make([]int, len(words))
	w := 0
	for _, tok := range t.Tokenize(strings.Join(words, "")) {
		for w < len(words)-1 && tok.Start >= ends[w] {
			w++
		}
		if tok.End > ends[w] {
			return append(writeWords(t, words[:w+1]), writeWords(t, words[w+1:])...)
		}
		pieces[w]++
		f := tok.Features()
		if tok.Class == tokenizer.KNOWN && len(f) > 0 {
			written[w] += f[len(f)-1]
			continue
		}
		unknown[w] = true
		written[w] += tok.Surface
	}
	for j, word := range words {
		// A word with a long vowel that the dictionary doesn't have whole is most likely a loanword it doesn't know,
		// not a run of short words that happen to share its sounds (米 and 微意 for べいびい).
		if hasLongVowel(word) && (unknown[j] || (pieces[j] > 1 && hasKanji(written[j]))) {
			written[j] = loanword(word)
		}
	}
	return written
}

// hasLongVowel reports whether a word in hiragana has a vowel doubled after a kana with the same vowel (はあ, びい),
// which in a word the dictionary doesn't know is most likely a loanword's long vowel.
func hasLongVowel(hira string) bool {
	rs := []rune(hira)
	for i := 1; i < len(rs); i++ {
		if strings.ContainsRune("あいうえお", rs[i]) && vowelOf(rs[i-1]) == rs[i] {
			return true
		}
	}
	return false
}

// loanword writes a word in hiragana in katakana, with each long vowel as ー: べいびい is ベイビー.
func loanword(hira string) string {
	rs := []rune(hira)
	out := []rune(jtext.ToKatakana(hira))
	for i := 1; i < len(rs); i++ {
		if strings.ContainsRune("あいうえお", rs[i]) && vowelOf(rs[i-1]) == rs[i] {
			out[i] = 'ー'
		}
	}
	return string(out)
}

type candidate struct {
	key, surface string
	id           int
	kana         bool
}

// byReading returns a copy of d indexed by each word's reading instead of its spelling, with the spelling added as
// the last feature and each word's cost changed by how usual its spelling is. A word with kanji is also there in
// kana.
func byReading(d *dict.Dict, spellings map[string]Spelling) *dict.Dict {
	surfaces := make([]string, len(d.Morphs))
	walk(d.Index, 0, nil, func(key string, id int) {
		for i := id; i <= id+int(d.Index.Dup[int32(id)]); i++ { //nolint:gosec // IDs are the dictionary's own
			surfaces[i] = key
		}
	})

	var list []candidate
	for id, content := range d.Contents {
		surface := surfaces[id]
		pos := d.POSTable.POSs[id]
		reading := feature(content, len(pos), ipa.Reading)
		// A lone katakana letter (ポ, ヨ) is mostly an abbreviation, and would take any kana the phrase has left.
		if surface == "" || reading == "" || !hasJapanese(surface) || d.POSTable.NameList[pos[0]] == "記号" ||
			(utf8.RuneCountInString(surface) == 1 && hasKatakana(surface)) {
			continue
		}
		key := readingKey(reading)
		list = append(list, candidate{key: key, surface: surface, id: id})
		if hasKanji(surface) && spellings != nil && usualWord(content, len(pos), spellings) {
			list = append(list, candidate{key: key, surface: jtext.ToHiragana(reading), id: id, kana: true})
		}
	}
	slices.SortStableFunc(list, func(x, y candidate) int { return strings.Compare(x.key, y.key) })

	out := *d
	out.Morphs = make(dict.Morphs, len(list))
	out.Contents = make(dict.Contents, len(list))
	out.POSTable.POSs = make([]dict.POS, len(list))
	keys := make([]string, len(list))
	for i, c := range list {
		keys[i] = c.key
		content := d.Contents[c.id]
		out.Contents[i] = append(slices.Clip(content), c.surface)
		out.POSTable.POSs[i] = d.POSTable.POSs[c.id]
		m := d.Morphs[c.id]
		m.Weight = clampCost(int(m.Weight) + wordCost + spellingCost(c, content, len(out.POSTable.POSs[i]), spellings))
		out.Morphs[i] = m
	}
	idx, err := dict.BuildIndexTable(keys)
	if err != nil {
		// The keys were sorted just above, the only thing BuildIndexTable checks.
		panic(fmt.Sprintf("morph: build the reading index failed (%v)", err))
	}
	out.Index = idx
	return &out
}

// usualWord reports whether a word is common or usually written in kana, so worth trying in kana: a rare word in
// kana would only match stray syllables (びい).
func usualWord(content []string, posCount int, spellings map[string]Spelling) bool {
	s := spellings[feature(content, posCount, ipa.BaseForm)]
	return s.Common || s.UsuallyKana
}

func spellingCost(c candidate, content []string, posCount int, spellings map[string]Spelling) int {
	base := feature(content, posCount, ipa.BaseForm)
	if base == "" {
		base = c.surface
	}
	s, ok := spellings[base+"|"+jtext.ToHiragana(feature(content, posCount, ipa.Reading))]
	if !ok || base != c.surface {
		s = spellings[base]
	}
	if c.kana {
		if s.UsuallyKana {
			return 0
		}
		return kanaCost
	}
	cost := 0
	if hasKatakana(c.surface) && !strings.Contains(feature(content, posCount, ipa.Reading), "ー") {
		cost += rareCost
	}
	if hasKanji(c.surface) && spellings != nil {
		if !s.Common {
			cost += rareCost
		}
		if s.UsuallyKana {
			cost += usuallyKanaCost
		}
		if s.Variant {
			cost += variantCost
		}
	}
	return cost
}

// walk calls fn with every key in a kagome index and the ID of its first word, depth first from node p.
func walk(idx dict.IndexTable, p int, prefix []byte, fn func(key string, id int)) {
	da := idx.Da
	base := int(da[p].Base)
	for c := range 256 {
		q := base + c
		if q < 0 || q >= len(da) || int(da[q].Check) != p {
			continue
		}
		if c == 0 {
			if da[q].Base <= 0 {
				fn(string(prefix), int(-da[q].Base))
			}
			continue
		}
		walk(idx, q, append(prefix, byte(c)), fn)
	}
}

// readingKey is a reading as romaji gives it, in hiragana with each long vowel mark spelled out: ハート is はあと.
func readingKey(reading string) string {
	rs := []rune(jtext.ToHiragana(reading))
	for i, r := range rs {
		if r == 'ー' && i > 0 {
			if v := vowelOf(rs[i-1]); v != 0 {
				rs[i] = v
			}
		}
	}
	return string(rs)
}

func vowelOf(r rune) rune {
	for _, row := range []string{
		"あかさたなはまやらわがざだばぱぁゃゎ", "いきしちにひみりぎじぢびぴぃ", "うくすつぬふむゆるぐずづぶぷぅゅゔ",
		"えけせてねへめれげぜでべぺぇ", "おこそとのほもよろをごぞどぼぽぉょ",
	} {
		if strings.ContainsRune(row, r) {
			return []rune(row)[0]
		}
	}
	return 0
}

// feature returns IPA feature i of a word, given its contents and how many POS features come before them, or "".
func feature(content []string, posCount, i int) string {
	i -= posCount
	if i < 0 || i >= len(content) || content[i] == "*" {
		return ""
	}
	return content[i]
}

func clampCost(c int) int16 {
	return int16(max(min(c, 32767), -32768))
}

func hasKanji(s string) bool { return strings.ContainsFunc(s, isHan) }

func hasKatakana(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return unicode.Is(unicode.Katakana, r) })
}

func hasJapanese(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool {
		return isHan(r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r)
	})
}

func isHan(r rune) bool { return unicode.Is(unicode.Han, r) }
