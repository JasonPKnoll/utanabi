package lookup

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

// fakeDictionary is the Dictionary port with words of its own. With installed false, every call is ErrNotInstalled.
type fakeDictionary struct {
	installed bool
	words     []Word
	asked     page.Query
}

func (f *fakeDictionary) Search(_ context.Context, q page.Query) (page.Page[Word], error) {
	f.asked = q
	if !f.installed {
		return page.Page[Word]{}, ErrNotInstalled
	}
	return page.Page[Word]{Items: f.words, Total: 200000, Matched: len(f.words), Next: "more"}, nil
}

func (f *fakeDictionary) Words(_ context.Context, ids []int64) ([]Word, error) {
	if !f.installed {
		return nil, ErrNotInstalled
	}
	var found []Word
	for _, w := range f.words {
		if slices.Contains(ids, w.ID) {
			found = append(found, w)
		}
	}
	return found, nil
}

func (f *fakeDictionary) Size(context.Context) (int, error) {
	if !f.installed {
		return 0, ErrNotInstalled
	}
	return 200000, nil
}

func (f *fakeDictionary) Tags(_ context.Context, codes []string) (map[string]string, error) {
	if !f.installed {
		return nil, ErrNotInstalled
	}
	known := map[string]string{"n": "noun (common) (futsuumeishi)", "prt": "particle", "uk": "usually written using kana alone",
		"rK": "rarely used kanji form", "v5u": "Godan verb with 'u' ending"}
	tags := map[string]string{}
	for _, c := range codes {
		if d, ok := known[c]; ok {
			tags[c] = d
		}
	}
	return tags, nil
}

func (f *fakeDictionary) Attribution() string { return "JMdict credit" }

var (
	sora = Word{ID: 1245290, Forms: []Form{
		{Text: "空", Reading: "そら", Kanji: true, Common: true, Tags: []string{}},
		{Text: "宙", Reading: "そら", Kanji: true, Tags: []string{"rK"}},
		{Text: "そら", Reading: "そら", Common: true, Tags: []string{}},
		{Text: "ソラ", Reading: "そら", Tags: []string{"sk"}},
	}, Senses: []Sense{
		{Index: 0, Glosses: []string{"sky", "the air"}, PartsOfSpeech: []string{"n"}, Misc: []string{}},
		{Index: 1, Glosses: []string{"weather"}, PartsOfSpeech: []string{"n"}, Misc: []string{"xyz"}},
	}}
	kudasai = Word{ID: 1184270, Forms: []Form{
		{Text: "下さい", Reading: "ください", Kanji: true, Common: true, Tags: []string{}},
		{Text: "ください", Reading: "ください", Common: true, Tags: []string{}},
	}, Senses: []Sense{{Index: 0, Glosses: []string{"please"}, PartsOfSpeech: []string{"exp"}, Misc: []string{"uk"}}}}
	tabako = Word{ID: 1576820, Forms: []Form{
		{Text: "煙草", Reading: "たばこ", Kanji: true, Tags: []string{}},
		{Text: "タバコ", Reading: "たばこ", Common: true, Tags: []string{}},
	}, Senses: []Sense{{Index: 0, Glosses: []string{"tobacco"}, PartsOfSpeech: []string{"n"}, Misc: []string{}}}}
	omou = Word{ID: 1589350, Forms: []Form{
		{Text: "思う", Reading: "おもう", Kanji: true, Common: true, Tags: []string{}},
		{Text: "おもう", Reading: "おもう", Common: true, Tags: []string{}},
	}, Senses: []Sense{{Index: 0, Glosses: []string{"to think"}, PartsOfSpeech: []string{"v5u", "vt"}}}}
	ni = Word{ID: 2028990, Forms: []Form{{Text: "に", Reading: "に", Common: true, Tags: []string{}}},
		Senses: []Sense{{Index: 0, Glosses: []string{"at", "in"}, PartsOfSpeech: []string{"prt"}}}}
	nimotsu = Word{ID: 1195250, Forms: []Form{
		{Text: "荷", Reading: "に", Kanji: true, Common: true, Tags: []string{}},
		{Text: "に", Reading: "に", Common: true, Tags: []string{}},
	}, Senses: []Sense{{Index: 0, Glosses: []string{"load"}, PartsOfSpeech: []string{"n"}}}}
)

var points = []GrammarPoint{
	{ID: "ga-subject", Kind: "particle", Pattern: "が", Title: "Subject marker", Meaning: "Marks the subject."},
	{ID: "ni-place", Kind: "particle", Pattern: "に", Title: "Place of being", Meaning: "Where something is."},
	{ID: "ni-purpose", Kind: "particle", Pattern: "〜に行く", Title: "Purpose of going", Meaning: "Going to do."},
	{ID: "ni-time", Kind: "particle", Pattern: "に", Title: "Point in time", Meaning: "When."},
	{ID: "nanka-casual", Kind: "particle", Pattern: "なんか / なんて", Title: "Things like", Meaning: "Casual."},
	{ID: "te-form", Kind: "conjugation", Pattern: "〜て", Title: "Te form", Meaning: "Joins."},
}

func TestStatusOf(t *testing.T) {
	t.Parallel()

	got, err := StatusOf(t.Context(), &fakeDictionary{installed: true})
	if want := (Status{Installed: true, Words: 200000, Attribution: "JMdict credit"}); err != nil || got != want {
		t.Errorf("StatusOf = %+v, %v; want %+v", got, err, want)
	}
	got, err = StatusOf(t.Context(), &fakeDictionary{})
	if err != nil || got != (Status{}) {
		t.Errorf("StatusOf without the dictionary = %+v, %v; want not installed", got, err)
	}
}

func TestSearchListsEachWordAsUsuallyWritten(t *testing.T) {
	t.Parallel()

	dict := &fakeDictionary{installed: true, words: []Word{sora, kudasai, tabako, ni}}
	got, err := Search(t.Context(), dict, page.Request{Query: "  そら "})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	want := []Result{
		{EntryID: 1245290, Word: "空", Reading: "そら", Common: true, Meaning: "sky; the air"},
		{EntryID: 1184270, Word: "ください", Common: true, Meaning: "please"},
		{EntryID: 1576820, Word: "煙草", Reading: "タバコ", Common: true, Meaning: "tobacco"},
		{EntryID: 2028990, Word: "に", Common: true, Meaning: "at; in"},
	}
	if !reflect.DeepEqual(got.Items, want) {
		t.Errorf("Search = %+v, want %+v", got.Items, want)
	}
	if got.Total != 200000 || got.Matched != 4 || got.Next != "more" {
		t.Errorf("counts = %d of %d, next %q; want the dictionary's", got.Matched, got.Total, got.Next)
	}
	if dict.asked.Text != "そら" || dict.asked.Limit != 50 || dict.asked.Sort != SortBest {
		t.Errorf("asked the dictionary %+v, want そら, 50, best", dict.asked)
	}
}

func TestSearchRefusesBadInput(t *testing.T) {
	t.Parallel()

	var invalid *fault.InvalidError
	_, err := Search(t.Context(), &fakeDictionary{installed: true}, page.Request{Limit: 101})
	if !errors.As(err, &invalid) || invalid.Field != "limit" {
		t.Errorf("Search with a limit of 101: err = %v, want invalid input on limit", err)
	}
	_, err = Search(t.Context(), &fakeDictionary{installed: true}, page.Request{Sort: "title"})
	if !errors.As(err, &invalid) || invalid.Field != "sort" {
		t.Errorf("Search by title: err = %v, want invalid input on sort", err)
	}
}

func TestSearchWithoutTheDictionaryFindsNothing(t *testing.T) {
	t.Parallel()

	got, err := Search(t.Context(), &fakeDictionary{}, page.Request{Query: "sky"})
	if err != nil || len(got.Items) != 0 || got.Items == nil || got.Matched != 0 {
		t.Errorf("Search = %+v, %v; want an empty page", got, err)
	}
}

func TestLookDescribesEverySpellingAndMeaning(t *testing.T) {
	t.Parallel()

	got, err := Look(t.Context(), &fakeDictionary{installed: true, words: []Word{sora}}, points, 1245290)
	if err != nil {
		t.Fatalf("Look: %v", err)
	}
	want := Entry{
		Installed: true, EntryID: 1245290, Word: "空", Reading: "そら", Romaji: "sora", RomajiMacrons: "sora",
		Common: true,
		Spellings: []Spelling{
			{Text: "空", Readings: []string{"そら"}, Common: true, Notes: []string{}},
			{Text: "宙", Readings: []string{"そら"}, Notes: []string{"rarely used kanji form"}},
		},
		// ソラ is search-only, so it isn't shown.
		Readings: []Spelling{{Text: "そら", Readings: []string{}, Common: true, Notes: []string{}}},
		Senses: []Meaning{
			{Index: 0, Glosses: []string{"sky", "the air"}, PartsOfSpeech: []string{"noun (common) (futsuumeishi)"},
				Notes: []string{}},
			{Index: 1, Glosses: []string{"weather"}, PartsOfSpeech: []string{"noun (common) (futsuumeishi)"},
				Notes: []string{"xyz"}},
		},
		Grammar:     []GrammarLink{},
		Attribution: "JMdict credit",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Look(空) =\n%+v\nwant\n%+v", got, want)
	}
}

func TestLookWritesTheWordAsUsuallyWritten(t *testing.T) {
	t.Parallel()

	dict := &fakeDictionary{installed: true, words: []Word{kudasai, tabako, omou}}
	tests := []struct {
		id                                 int64
		word, reading, romaji, withMacrons string
	}{
		{id: 1184270, word: "ください", reading: "ください", romaji: "kudasai", withMacrons: "kudasai"},
		{id: 1576820, word: "煙草", reading: "タバコ", romaji: "tabako", withMacrons: "tabako"},
		{id: 1589350, word: "思う", reading: "おもう", romaji: "omou", withMacrons: "omou"},
	}
	for _, tt := range tests {
		got, err := Look(t.Context(), dict, points, tt.id)
		if err != nil {
			t.Fatalf("Look(%d): %v", tt.id, err)
		}
		if got.Word != tt.word || got.Reading != tt.reading || got.Romaji != tt.romaji ||
			got.RomajiMacrons != tt.withMacrons {
			t.Errorf("Look(%d) = %s, %s, %s, %s; want %s, %s, %s, %s", tt.id, got.Word, got.Reading, got.Romaji,
				got.RomajiMacrons, tt.word, tt.reading, tt.romaji, tt.withMacrons)
		}
	}
}

func TestLookLinksAParticleToItsGrammarPoints(t *testing.T) {
	t.Parallel()

	dict := &fakeDictionary{installed: true, words: []Word{ni, nimotsu}}
	got, err := Look(t.Context(), dict, points, 2028990)
	if err != nil {
		t.Fatalf("Look(に): %v", err)
	}
	var linked []string
	for _, g := range got.Grammar {
		linked = append(linked, g.ID)
	}
	if want := []string{"ni-place", "ni-time"}; !slices.Equal(linked, want) {
		t.Errorf("に links to %v, want %v", linked, want)
	}
	if got.Grammar[0] != (GrammarLink{ID: "ni-place", Title: "Place of being", Pattern: "に",
		Meaning: "Where something is."}) {
		t.Errorf("first link = %+v", got.Grammar[0])
	}

	got, err = Look(t.Context(), dict, points, 1195250)
	if err != nil || len(got.Grammar) != 0 || got.Grammar == nil {
		t.Errorf("荷 (に, a load) links to %v, %v; want none, as it's no particle", got.Grammar, err)
	}
}

func TestLookRefusesAWordItDoesntHave(t *testing.T) {
	t.Parallel()

	dict := &fakeDictionary{installed: true, words: []Word{sora}}
	if _, err := Look(t.Context(), dict, points, 999); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("Look(999): err = %v, want not found", err)
	}
	var invalid *fault.InvalidError
	if _, err := Look(t.Context(), dict, points, 0); !errors.As(err, &invalid) || invalid.Field != "id" {
		t.Errorf("Look(0): err = %v, want invalid input on id", err)
	}
	got, err := Look(t.Context(), &fakeDictionary{}, points, 1245290)
	if err != nil || got.Installed {
		t.Errorf("Look without the dictionary = %+v, %v; want not installed", got, err)
	}
}

type fakeExamples struct {
	entryID int64
	q       page.Query
}

func (f *fakeExamples) Examples(_ context.Context, entryID int64, q page.Query) (page.Page[Example], error) {
	f.entryID, f.q = entryID, q
	return page.Page[Example]{Items: []Example{}}, nil
}

func TestExamplesAsksForTheWordsLines(t *testing.T) {
	t.Parallel()

	repo := &fakeExamples{}
	if _, err := Examples(t.Context(), repo, 1245290, page.Request{Limit: 10}); err != nil {
		t.Fatalf("Examples: %v", err)
	}
	if repo.entryID != 1245290 || repo.q.Limit != 10 || repo.q.Sort != SortSong {
		t.Errorf("asked for %d with %+v, want 1245290, 10, song", repo.entryID, repo.q)
	}

	var invalid *fault.InvalidError
	if _, err := Examples(t.Context(), repo, 0, page.Request{}); !errors.As(err, &invalid) || invalid.Field != "id" {
		t.Errorf("Examples(0): err = %v, want invalid input on id", err)
	}
	_, err := Examples(t.Context(), repo, 1, page.Request{Query: "x"})
	if !errors.As(err, &invalid) || invalid.Field != "query" {
		t.Errorf("Examples searched: err = %v, want invalid input on query", err)
	}
}
