package songs

import (
	"context"
	"strings"
	"unicode"

	"github.com/JasonPKnoll/utanabi/internal/common/jtext"
	"github.com/JasonPKnoll/utanabi/internal/common/morph"
)

// kanaOnly reports whether s is written in kana alone, with the long-vowel mark: ニヤ, ひやり, ハッ.
func kanaOnly(s string) bool {
	return s != "" && !strings.ContainsFunc(s, func(r rune) bool {
		return !unicode.In(r, unicode.Hiragana, unicode.Katakana) && r != 'ー'
	})
}

// joinTsukuVerbs makes one verb of a sound or feeling word written in kana and the つく after it, when the dictionary
// has the two as a godan verb: ニヤついて is にやつく "to smirk", where kagome reads ニヤ and つく "to be lit", and
// イラついてる is いらつく "to get irritated". The verb keeps the つく word's conjugation, and the stem is read as part of
// the verb, so the romaji writes it as one word (niyatsuite).
func (m *meanings) joinTsukuVerbs(ctx context.Context, words []WordAnalysis, tokens []Token) ([]WordAnalysis, error) {
	var out []WordAnalysis
	for k := 0; k < len(words); k++ {
		w := words[k]
		if k+1 >= len(words) || !singleKanaWord(w, tokens) {
			out = append(out, w)
			continue
		}
		next := words[k+1]
		head := tokens[next.FirstToken]
		if next.Kind != WordContent || next.FirstToken != w.LastToken+1 || head.POS != morph.Verb ||
			!strings.HasPrefix(head.Surface, "つ") {
			out = append(out, w)
			continue
		}
		var steps []string
		switch head.base() {
		case "つく":
			steps = next.Steps
		case "ついてる":
			// kagome reads ついてる as a verb of its own: it's つく in the spoken 〜てる form.
			steps = append([]string{"te-form", "teru"}, next.Steps...)
		default:
			out = append(out, w)
			continue
		}
		stem := tokens[w.FirstToken].Surface
		lemma, reading := stem+"つく", jtext.ToHiragana(stem)+"つく"
		// JMdict writes these verbs in hiragana: にやつく, いらつく.
		entries, err := m.lookup(ctx, reading, reading)
		if err != nil {
			return nil, err
		}
		if !hasCode(entries, func(c string) bool { return c == "v5k" }) {
			out = append(out, w)
			continue
		}
		verb := WordAnalysis{FirstToken: w.FirstToken, LastToken: next.LastToken, Kind: WordContent, ConjClass: "v5k",
			Steps: steps, Source: AnalysisAuto, head: w.FirstToken}
		verb.Lemma, verb.LemmaReading = cleanLemma(lemma, reading)
		tokens[w.FirstToken].POS = morph.Verb
		out = append(out, verb)
		k++
	}
	return out, nil
}

// joinMimeticTo makes one adverb of a sound or feeling word written in kana and the と after it, as the dictionary
// has them: ハッと and ギュッと are はっと "with a start" and ぎゅっと "tightly", where kagome reads と as the particle
// "with", and ヒヤリっと is ひやり "(feeling a chill) suddenly", a word that takes と, said with a small っ before it.
// With する straight after, and a dictionary word that takes する, it's one verb: ハッとする is はっとする. The romaji
// writes the と onto the word: hatto, hiyaritto.
func (m *meanings) joinMimeticTo(ctx context.Context, words []WordAnalysis, tokens []Token) ([]WordAnalysis, error) {
	var out []WordAnalysis
	for k := 0; k < len(words); k++ {
		w := words[k]
		if k+1 >= len(words) || !singleKanaWord(w, tokens) {
			out = append(out, w)
			continue
		}
		to := words[k+1]
		toToken := tokens[to.FirstToken]
		if to.Kind == WordContent || to.FirstToken != w.LastToken+1 || to.FirstToken != to.LastToken ||
			(toToken.Surface != "と" && toToken.Surface != "っと") {
			out = append(out, w)
			continue
		}
		adverb, ok, err := m.mimeticAdverb(ctx, tokens[w.FirstToken].Surface, toToken.Surface)
		if err != nil {
			return nil, err
		}
		if !ok {
			out = append(out, w)
			continue
		}
		adverb.FirstToken, adverb.LastToken, adverb.head = w.FirstToken, to.LastToken, w.FirstToken
		tokens[w.FirstToken].POS = morph.Adverb
		if toToken.Surface == "っと" {
			// っと has nothing before it to join in the romaji; と after ハッ joins already, for its small っ.
			tokens[to.FirstToken].POS = morph.Suffix
		}
		k++
		// ハッとする: with する after it, and a dictionary word that takes する, the adverb is a する verb.
		if k+1 < len(words) && adverb.takesSuru {
			suru := words[k+1]
			if suru.Kind == WordContent && suru.FirstToken == adverb.LastToken+1 &&
				tokens[suru.FirstToken].base() == "する" {
				adverb.LastToken = suru.LastToken
				adverb.Lemma, adverb.LemmaReading = cleanLemma(adverb.Lemma+"する", adverb.LemmaReading+"する")
				adverb.ConjClass, adverb.Steps = "vs", suru.Steps
				k++
			}
		}
		out = append(out, adverb.WordAnalysis)
	}
	return out, nil
}

// mimetic is an adverb made of a kana word and its と, and whether the dictionary has it with する too.
type mimetic struct {
	WordAnalysis
	takesSuru bool
}

// mimeticAdverb finds the adverb a kana word and its と make: the two together when the dictionary has them as an
// adverb (はっと), or else the word alone when it's one that takes と (ひやり). っと is only the second kind: the と of
// a word like ひやり, said with a small っ.
func (m *meanings) mimeticAdverb(ctx context.Context, stem, to string) (mimetic, bool, error) {
	adverb := func(c string) bool { return c == "adv" || c == "adv-to" }
	suru := func(c string) bool { return c == "vs" }
	if to == "と" {
		// JMdict writes these words in hiragana: はっと, ぎゅっと, ひやり.
		lemma, reading := stem+"と", jtext.ToHiragana(stem)+"と"
		entries, err := m.lookup(ctx, reading, reading)
		if err != nil {
			return mimetic{}, false, err
		}
		if hasCode(entries, adverb) {
			w := WordAnalysis{Kind: WordContent, Source: AnalysisAuto}
			w.Lemma, w.LemmaReading = cleanLemma(lemma, reading)
			return mimetic{WordAnalysis: w, takesSuru: hasCode(entries, suru)}, true, nil
		}
	}
	reading := jtext.ToHiragana(stem)
	entries, err := m.lookup(ctx, reading, reading)
	if err != nil {
		return mimetic{}, false, err
	}
	if !hasCode(entries, func(c string) bool { return c == "adv-to" }) {
		return mimetic{}, false, nil
	}
	w := WordAnalysis{Kind: WordContent, Source: AnalysisAuto}
	w.Lemma, w.LemmaReading = cleanLemma(stem, reading)
	return mimetic{WordAnalysis: w, takesSuru: hasCode(entries, suru)}, true, nil
}

// singleKanaWord reports whether a content word is one token, a noun or an adverb, written in kana alone.
func singleKanaWord(w WordAnalysis, tokens []Token) bool {
	t := tokens[w.FirstToken]
	return w.Kind == WordContent && w.FirstToken == w.LastToken && (t.POS == morph.Noun || t.POS == morph.Adverb) &&
		kanaOnly(t.Surface)
}
