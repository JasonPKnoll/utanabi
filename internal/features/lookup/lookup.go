// Package lookup is the dictionary lookup in Learn: any word of JMdict, found by how it's written, how it's read (in
// either kana, or in romaji), or what it means, whether or not it's in your songs, with its page of every spelling,
// reading, and meaning, the grammar points it stands for, and the lines of your songs that use it.
package lookup

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/jtext"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

// ErrNotInstalled means dictionary.db isn't installed. The app runs without it, and the lookup says so.
var ErrNotInstalled = errors.New("lookup: the dictionary isn't installed")

// Word is one JMdict entry as the Dictionary port gives it.
type Word struct {
	ID     int64
	Forms  []Form
	Senses []Sense
}

// Form is one spelling of a word with one reading. Reading is in hiragana; a kana spelling is its own reading.
type Form struct {
	Text    string
	Reading string
	Kanji   bool
	Common  bool
	Tags    []string
}

// Sense is one meaning of a word, with JMdict's codes for its parts of speech and usage.
type Sense struct {
	Index         int
	Glosses       []string
	PartsOfSpeech []string
	Misc          []string
}

// Dictionary is JMdict, read only. Each method returns ErrNotInstalled when dictionary.db isn't installed.
type Dictionary interface {
	// Search returns one page of the words that match q's text, best first: the word itself, words that start with
	// it, then English meanings. Total is every word in the dictionary.
	Search(ctx context.Context, q page.Query) (page.Page[Word], error)
	// Words returns the words with the given IDs, leaving out IDs it doesn't have.
	Words(ctx context.Context, ids []int64) ([]Word, error)
	// Size is how many words the dictionary has.
	Size(ctx context.Context) (int, error)
	// Tags describes JMdict's codes in words, leaving out codes it doesn't know.
	Tags(ctx context.Context, codes []string) (map[string]string, error)
	Attribution() string
}

// Status says whether the dictionary is installed, how many words it has, and JMdict's credit, which its licence
// asks for wherever its words show.
type Status struct {
	Installed   bool   `json:"installed"`
	Words       int    `json:"words"`
	Attribution string `json:"attribution"`
}

// Result is a word found by a search, as the list of results shows it.
type Result struct {
	EntryID int64 `json:"entryId"`
	// Word is how it's usually written, and Reading its kana when that's different.
	Word    string `json:"word"`
	Reading string `json:"reading"`
	Common  bool   `json:"common"`
	// Meaning is its first sense's English.
	Meaning string `json:"meaning"`
}

// Entry is a word's page: everything JMdict says about it. It has the fields of the song view's word meanings
// (installed, entryId, senses, attribution), so the word sheet's details show it the same way. Installed is false when
// the dictionary isn't installed, and then nothing else is set.
type Entry struct {
	Installed bool  `json:"installed"`
	EntryID   int64 `json:"entryId"`
	// Word is how it's usually written; Reading is its kana, which is Word itself for a word written in kana.
	Word          string `json:"word"`
	Reading       string `json:"reading"`
	Romaji        string `json:"romaji"`
	RomajiMacrons string `json:"romajiMacrons"`
	Common        bool   `json:"common"`
	// Spellings are its kanji spellings, each with its readings; Readings are its kana spellings.
	Spellings   []Spelling    `json:"spellings"`
	Readings    []Spelling    `json:"readings"`
	Senses      []Meaning     `json:"senses"`
	Grammar     []GrammarLink `json:"grammar"`
	Attribution string        `json:"attribution"`
}

// Spelling is one way a word is written. Readings are a kanji spelling's readings, in the kana the word's kana
// spellings use. Notes are JMdict's notes on it in words, such as "rarely used kanji form".
type Spelling struct {
	Text     string   `json:"text"`
	Readings []string `json:"readings"`
	Common   bool     `json:"common"`
	Notes    []string `json:"notes"`
}

// Meaning is one sense of a word, with its parts of speech and usage notes in words.
type Meaning struct {
	Index         int      `json:"index"`
	Glosses       []string `json:"glosses"`
	PartsOfSpeech []string `json:"partsOfSpeech"`
	Notes         []string `json:"notes"`
}

// GrammarPoint is a point of the grammar list built into the app.
type GrammarPoint struct {
	ID      string
	Kind    string
	Pattern string
	Title   string
	Meaning string
}

// GrammarLink is a grammar point a word stands for, linking to its page in the grammar guide: に the particle is
// ni-place, ni-time, and the rest.
type GrammarLink struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Pattern string `json:"pattern"`
	Meaning string `json:"meaning"`
}

// SortBest is the results' one sort: the best match first.
const SortBest = "best"

// results is what a search allows: one sort, and pages of up to 100.
var results = page.Spec{Name: "dictionary", Sorts: []string{SortBest}, DefaultLimit: 50, MaxLimit: 100}

// StatusOf says whether the dictionary is installed, and how many words it has.
func StatusOf(ctx context.Context, dict Dictionary) (Status, error) {
	n, err := dict.Size(ctx)
	if errors.Is(err, ErrNotInstalled) {
		return Status{}, nil
	}
	if err != nil {
		return Status{}, err
	}
	return Status{Installed: true, Words: n, Attribution: dict.Attribution()}, nil
}

// Search returns one page of the words that match req's search, best first. Without the dictionary, nothing matches.
func Search(ctx context.Context, dict Dictionary, req page.Request) (page.Page[Result], error) {
	q, err := results.Parse(req)
	if err != nil {
		return page.Page[Result]{}, err
	}
	found, err := dict.Search(ctx, q)
	if errors.Is(err, ErrNotInstalled) {
		return page.Page[Result]{Items: []Result{}}, nil
	}
	if err != nil {
		return page.Page[Result]{}, err
	}
	p := page.Page[Result]{Items: make([]Result, 0, len(found.Items)), Total: found.Total, Matched: found.Matched,
		Next: found.Next}
	for _, w := range found.Items {
		head := headword(w)
		r := Result{EntryID: w.ID, Word: head.Text, Common: slices.ContainsFunc(w.Forms, func(f Form) bool {
			return f.Common
		})}
		if head.Kanji {
			r.Reading = kanaOf(w, head.Reading)
		}
		if len(w.Senses) > 0 {
			r.Meaning = strings.Join(w.Senses[0].Glosses, "; ")
		}
		p.Items = append(p.Items, r)
	}
	return p, nil
}

// Look returns the page of the word with JMdict entry number id: every spelling, reading, and meaning, with codes put
// in words, and the grammar points among points it stands for. A word the dictionary doesn't have is
// fault.ErrNotFound.
func Look(ctx context.Context, dict Dictionary, points []GrammarPoint, id int64) (Entry, error) {
	if id <= 0 {
		return Entry{}, fault.Invalid("id", "must be positive")
	}
	found, err := dict.Words(ctx, []int64{id})
	if errors.Is(err, ErrNotInstalled) {
		return Entry{}, nil
	}
	if err != nil {
		return Entry{}, err
	}
	if len(found) == 0 {
		return Entry{}, fault.ErrNotFound
	}
	w := found[0]

	var codes []string
	for _, f := range w.Forms {
		codes = append(codes, f.Tags...)
	}
	for _, s := range w.Senses {
		codes = append(codes, s.PartsOfSpeech...)
		codes = append(codes, s.Misc...)
	}
	slices.Sort(codes)
	tags, err := dict.Tags(ctx, slices.Compact(codes))
	if err != nil {
		return Entry{}, err
	}
	describe := func(list []string) []string {
		out := make([]string, 0, len(list))
		for _, c := range list {
			if d, ok := tags[c]; ok {
				out = append(out, d)
			} else {
				out = append(out, c)
			}
		}
		return out
	}

	head := headword(w)
	reading := kanaOf(w, head.Reading)
	e := Entry{Installed: true, EntryID: w.ID, Word: head.Text, Reading: reading, Romaji: jtext.Romaji(reading),
		RomajiMacrons: jtext.RomajiMacrons(reading, isVerbEndingInU(w)), Spellings: []Spelling{},
		Readings: []Spelling{}, Senses: []Meaning{}, Grammar: grammarOf(w, points), Attribution: dict.Attribution()}
	for _, f := range w.Forms {
		e.Common = e.Common || f.Common
		if searchOnly(f) {
			continue
		}
		if !f.Kanji {
			e.Readings = append(e.Readings, Spelling{Text: f.Text, Readings: []string{}, Common: f.Common,
				Notes: describe(f.Tags)})
			continue
		}
		at := slices.IndexFunc(e.Spellings, func(s Spelling) bool { return s.Text == f.Text })
		if at < 0 {
			e.Spellings = append(e.Spellings, Spelling{Text: f.Text, Readings: []string{}, Notes: describe(f.Tags)})
			at = len(e.Spellings) - 1
		}
		e.Spellings[at].Readings = append(e.Spellings[at].Readings, kanaOf(w, f.Reading))
		e.Spellings[at].Common = e.Spellings[at].Common || f.Common
	}
	for _, s := range w.Senses {
		e.Senses = append(e.Senses, Meaning{Index: s.Index, Glosses: append([]string{}, s.Glosses...),
			PartsOfSpeech: describe(s.PartsOfSpeech), Notes: describe(s.Misc)})
	}
	return e, nil
}

// searchOnly reports whether a spelling is one JMdict keeps only for searching (sK, sk): a misspelling people type,
// never shown.
func searchOnly(f Form) bool {
	return slices.Contains(f.Tags, "sK") || slices.Contains(f.Tags, "sk")
}

// headword is how a word is usually written: its first kanji spelling, or its first kana one when it has none or its
// first sense is usually written in kana (uk), as ください is rather than 下さい. Search-only spellings are passed over.
func headword(w Word) Form {
	shown := slices.DeleteFunc(slices.Clone(w.Forms), searchOnly)
	if len(shown) == 0 {
		shown = w.Forms
	}
	if len(shown) == 0 {
		return Form{}
	}
	kana := len(w.Senses) > 0 && slices.Contains(w.Senses[0].Misc, "uk")
	for _, f := range shown {
		if f.Kanji != kana {
			return f
		}
	}
	return shown[0]
}

// kanaOf is a reading as the word's kana spellings write it, in katakana for a katakana word: タバコ rather than
// たばこ. A reading with no kana spelling of its own stays in hiragana.
func kanaOf(w Word, reading string) string {
	for _, f := range w.Forms {
		if !f.Kanji && f.Reading == reading {
			return f.Text
		}
	}
	return reading
}

// isVerbEndingInU reports whether the word is a godan verb in う (v5u), whose final う is its own ending, not a long
// vowel: 思う is omou.
func isVerbEndingInU(w Word) bool {
	for _, s := range w.Senses {
		for _, p := range s.PartsOfSpeech {
			if strings.HasPrefix(p, "v5u") {
				return true
			}
		}
	}
	return false
}

// functionWords are the parts of speech of the words grammar points are made of: particles, auxiliaries, the
// copula, conjunctions, and set expressions.
var functionWords = []string{"prt", "aux", "aux-v", "aux-adj", "cop", "conj", "exp"}

// grammarOf is the grammar points a word stands for: those whose pattern, or one of its forms (なんか / なんて), is one of
// the word's kana spellings, with any 〜 in front of it dropped, for a word that's a particle or another function
// word. 画 (が, a picture) is no particle, so it stands for none.
func grammarOf(w Word, points []GrammarPoint) []GrammarLink {
	links := []GrammarLink{}
	function := slices.ContainsFunc(w.Senses, func(s Sense) bool {
		return slices.ContainsFunc(s.PartsOfSpeech, func(p string) bool { return slices.Contains(functionWords, p) })
	})
	if !function {
		return links
	}
	for _, p := range points {
		for form := range strings.SplitSeq(p.Pattern, "/") {
			form = jtext.ToHiragana(strings.TrimLeft(strings.TrimSpace(form), "〜~"))
			if form != "" && slices.ContainsFunc(w.Forms, func(f Form) bool { return !f.Kanji && f.Reading == form }) {
				links = append(links, GrammarLink{ID: p.ID, Title: p.Title, Pattern: p.Pattern, Meaning: p.Meaning})
				break
			}
		}
	}
	return links
}
