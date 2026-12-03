//go:build integration

package dictionary_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
	"github.com/JasonPKnoll/utanabi/internal/dictionary"
	"github.com/JasonPKnoll/utanabi/internal/dictionary/dictbuild"
)

// word is an entry for a dictionary built for one test: kanji spellings (each read by every kana), kana, and one
// sense's glosses. A spelling ending in * is common.
type word struct {
	id      int64
	kanji   []string
	kana    []string
	glosses []string
}

// buildWords builds a dictionary.db of words, through the real builder.
func buildWords(t *testing.T, words []word) *dictionary.Dictionary {
	t.Helper()
	type form struct {
		Common bool     `json:"common"`
		Text   string   `json:"text"`
		Tags   []string `json:"tags"`
		// Kana only.
		AppliesToKanji []string `json:"appliesToKanji,omitempty"`
	}
	type gloss struct {
		Lang string `json:"lang"`
		Text string `json:"text"`
	}
	type sense struct {
		PartOfSpeech   []string `json:"partOfSpeech"`
		AppliesToKanji []string `json:"appliesToKanji"`
		AppliesToKana  []string `json:"appliesToKana"`
		Field          []string `json:"field"`
		Dialect        []string `json:"dialect"`
		Misc           []string `json:"misc"`
		Info           []string `json:"info"`
		Gloss          []gloss  `json:"gloss"`
	}
	type entry struct {
		ID    string  `json:"id"`
		Kanji []form  `json:"kanji"`
		Kana  []form  `json:"kana"`
		Sense []sense `json:"sense"`
	}
	forms := func(list []string, kana bool) []form {
		out := []form{}
		for _, text := range list {
			f := form{Common: strings.HasSuffix(text, "*"), Text: strings.TrimSuffix(text, "*"), Tags: []string{}}
			if kana {
				f.AppliesToKanji = []string{"*"}
			}
			out = append(out, f)
		}
		return out
	}
	file := struct {
		Version   string            `json:"version"`
		Languages []string          `json:"languages"`
		DictDate  string            `json:"dictDate"`
		Tags      map[string]string `json:"tags"`
		Words     []entry           `json:"words"`
	}{Version: "3.6.2", Languages: []string{"eng"}, DictDate: "2026-11-16", Tags: map[string]string{"n": "noun"}}
	for _, w := range words {
		s := sense{PartOfSpeech: []string{"n"}, AppliesToKanji: []string{"*"}, AppliesToKana: []string{"*"},
			Field: []string{}, Dialect: []string{}, Misc: []string{}, Info: []string{}}
		for _, g := range w.glosses {
			s.Gloss = append(s.Gloss, gloss{Lang: "eng", Text: g})
		}
		file.Words = append(file.Words, entry{ID: strconv.FormatInt(w.id, 10), Kanji: forms(w.kanji, false),
			Kana: forms(w.kana, true), Sense: []sense{s}})
	}
	data, err := json.Marshal(file)
	if err != nil {
		t.Fatalf("encode words: %v", err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "jmdict.json"), data, 0o600); err != nil {
		t.Fatalf("write words: %v", err)
	}
	jmdict, err := os.Open(filepath.Join(dir, "jmdict.json"))
	if err != nil {
		t.Fatalf("open words: %v", err)
	}
	defer jmdict.Close()
	grammarFile, err := os.Open("grammar.json")
	if err != nil {
		t.Fatalf("open grammar list: %v", err)
	}
	defer grammarFile.Close()
	grammar, err := dictbuild.ReadGrammar(grammarFile)
	if err != nil {
		t.Fatalf("ReadGrammar: %v", err)
	}
	path := filepath.Join(dir, "dictionary.db")
	if _, err := dictbuild.Build(t.Context(), path, jmdict, grammar, time.Now()); err != nil {
		t.Fatalf("Build: %v", err)
	}
	d, err := dictionary.Open(t.Context(), path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return d
}

// skyWords are words for ranking: 空 is sky itself, そら (look!) is read the same but isn't common, そらみみ starts
// with it, and the rest say sky in their meanings: as a word (blue sky, the sky), starting a word (skyscraper), and
// inside one (risky).
var skyWords = []word{
	{id: 100, kanji: []string{"空*"}, kana: []string{"そら*"}, glosses: []string{"sky"}},
	{id: 101, kana: []string{"そらみみ"}, glosses: []string{"mishearing"}},
	{id: 102, kanji: []string{"青空*"}, kana: []string{"あおぞら*"}, glosses: []string{"blue sky"}},
	{id: 103, kanji: []string{"天*"}, kana: []string{"てん*"}, glosses: []string{"heavens", "the sky"}},
	{id: 104, kanji: []string{"摩天楼"}, kana: []string{"まてんろう"}, glosses: []string{"skyscraper"}},
	{id: 105, kana: []string{"そら"}, glosses: []string{"look!"}},
	{id: 106, kanji: []string{"空港*"}, kana: []string{"くうこう*"}, glosses: []string{"airport"}},
	{id: 107, kanji: []string{"危険*"}, kana: []string{"きけん*"}, glosses: []string{"danger", "risky"}},
	{id: 108, kana: []string{"スカイ"}, glosses: []string{"sky (esp. in compounds)"}},
}

var searchSpec = page.Spec{Name: "dictionary", Sorts: []string{"best"}, DefaultLimit: 50, MaxLimit: 100}

func search(t *testing.T, d *dictionary.Dictionary, req page.Request) page.Page[dictionary.Entry] {
	t.Helper()
	q, err := searchSpec.Parse(req)
	if err != nil {
		t.Fatalf("Parse(%+v): %v", req, err)
	}
	p, err := d.Search(t.Context(), q)
	if err != nil {
		t.Fatalf("Search(%q): %v", req.Query, err)
	}
	return p
}

func TestSearchRanksWordsThenMeanings(t *testing.T) {
	t.Parallel()

	d := buildWords(t, skyWords)
	tests := []struct {
		name  string
		query string
		want  []int64
	}{
		{name: "the word, common first, then words that start with it", query: "そら", want: []int64{100, 105, 101}},
		{name: "katakana finds the word in hiragana", query: "ソラ", want: []int64{100, 105, 101}},
		{name: "romaji reads as kana", query: "sora", want: []int64{100, 105, 101}},
		{name: "a kanji spelling, then spellings that start with it", query: "空", want: []int64{100, 106}},
		{name: "a hiragana reading finds a katakana word", query: "すかい", want: []int64{108}},
		{
			name:  "meanings: the meaning itself, as a word, starting a word, then anywhere",
			query: "Sky",
			want:  []int64{100, 102, 103, 108, 104, 107},
		},
		{name: "nothing matches", query: "zzz", want: nil},
		{name: "a percent sign is only itself", query: "%%", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := search(t, d, page.Request{Query: tt.query})
			if !slices.Equal(ids(got.Items), tt.want) {
				t.Errorf("Search(%q) = %v, want %v", tt.query, ids(got.Items), tt.want)
			}
			if got.Matched != len(tt.want) || got.Total != len(skyWords) || got.Next != "" {
				t.Errorf("Search(%q) matched %d of %d, next %q; want %d of %d and no next", tt.query, got.Matched,
					got.Total, got.Next, len(tt.want), len(skyWords))
			}
		})
	}
}

func TestSearchReturnsWholeEntries(t *testing.T) {
	t.Parallel()

	d := openFixture(t)
	got := search(t, d, page.Request{Query: "ひか"})
	if len(got.Items) != 1 || got.Items[0].ID != 1272820 {
		t.Fatalf("Search(ひか) = %v, want 光る (1272820)", ids(got.Items))
	}
	e := got.Items[0]
	if len(e.Forms) != 2 || e.Forms[0].Text != "光る" || len(e.Senses) != 1 || e.Senses[0].Glosses[0] != "to shine" {
		t.Errorf("光る = %+v, want its forms and senses", e)
	}
}

func TestSearchWithNoTextFindsNothing(t *testing.T) {
	t.Parallel()

	d := buildWords(t, skyWords)
	got := search(t, d, page.Request{})
	if len(got.Items) != 0 || got.Matched != 0 || got.Total != len(skyWords) || got.Next != "" {
		t.Errorf("Search() = %v (matched %d, total %d, next %q), want nothing of %d", ids(got.Items), got.Matched,
			got.Total, got.Next, len(skyWords))
	}
}

func TestSizeCountsEveryEntry(t *testing.T) {
	t.Parallel()

	d := buildWords(t, skyWords)
	for range 2 {
		if got, err := d.Size(t.Context()); err != nil || got != len(skyWords) {
			t.Errorf("Size = %d, %v; want %d", got, err, len(skyWords))
		}
	}
}

func TestSearchPagesByCursor(t *testing.T) {
	t.Parallel()

	d := buildWords(t, skyWords)
	var seen []int64
	req := page.Request{Query: "sky", Limit: 2}
	for range 5 {
		p := search(t, d, req)
		seen = append(seen, ids(p.Items)...)
		if p.Matched != 6 {
			t.Errorf("page after %v matched %d, want 6", seen, p.Matched)
		}
		if p.Next == "" {
			break
		}
		req.Cursor = p.Next
	}
	if want := []int64{100, 102, 103, 108, 104, 107}; !slices.Equal(seen, want) {
		t.Errorf("pages = %v, want %v", seen, want)
	}

	q, err := searchSpec.Parse(page.Request{Query: "sky"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	q.Limit = 101
	var invalid *fault.InvalidError
	if _, err := d.Search(t.Context(), q); !errors.As(err, &invalid) || invalid.Field != "limit" {
		t.Errorf("Search with a limit of 101: err = %v, want invalid input on limit", err)
	}
}
