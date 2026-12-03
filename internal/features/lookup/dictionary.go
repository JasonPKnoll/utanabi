package lookup

import (
	"context"

	"github.com/JasonPKnoll/utanabi/internal/common/page"
	"github.com/JasonPKnoll/utanabi/internal/dictionary"
)

// JMdict is the Dictionary backed by internal/dictionary.
type JMdict struct {
	dict *dictionary.Dictionary
}

// NewJMdict returns a Dictionary that reads d. A nil d means dictionary.db isn't installed, and every call returns
// ErrNotInstalled.
func NewJMdict(d *dictionary.Dictionary) *JMdict {
	return &JMdict{dict: d}
}

// Search returns one page of the words that match q's text, best first.
func (j *JMdict) Search(ctx context.Context, q page.Query) (page.Page[Word], error) {
	if j.dict == nil {
		return page.Page[Word]{}, ErrNotInstalled
	}
	found, err := j.dict.Search(ctx, q)
	if err != nil {
		return page.Page[Word]{}, err
	}
	return page.Page[Word]{Items: words(found.Items), Total: found.Total, Matched: found.Matched, Next: found.Next}, nil
}

// Words returns the words with the given IDs.
func (j *JMdict) Words(ctx context.Context, ids []int64) ([]Word, error) {
	if j.dict == nil {
		return nil, ErrNotInstalled
	}
	found, err := j.dict.Entries(ctx, ids)
	if err != nil {
		return nil, err
	}
	return words(found), nil
}

// Size is how many words the dictionary has.
func (j *JMdict) Size(ctx context.Context) (int, error) {
	if j.dict == nil {
		return 0, ErrNotInstalled
	}
	return j.dict.Size(ctx)
}

// Tags describes dictionary codes in words.
func (j *JMdict) Tags(ctx context.Context, codes []string) (map[string]string, error) {
	if j.dict == nil {
		return nil, ErrNotInstalled
	}
	return j.dict.Tags(ctx, codes)
}

// Attribution is JMdict's credit.
func (j *JMdict) Attribution() string {
	return dictionary.Attribution()
}

// BuiltInGrammar returns the grammar list built into the app (dictionary.Grammar), which needs no dictionary.db.
func BuiltInGrammar() ([]GrammarPoint, error) {
	list, err := dictionary.Grammar()
	if err != nil {
		return nil, err
	}
	points := make([]GrammarPoint, len(list))
	for i, g := range list {
		points[i] = GrammarPoint{ID: g.ID, Kind: string(g.Kind), Pattern: g.Pattern, Title: g.Title, Meaning: g.Meaning}
	}
	return points, nil
}

func words(found []dictionary.Entry) []Word {
	list := make([]Word, len(found))
	for i, e := range found {
		w := Word{ID: e.ID, Forms: make([]Form, len(e.Forms)), Senses: make([]Sense, len(e.Senses))}
		for k, f := range e.Forms {
			w.Forms[k] = Form{Text: f.Text, Reading: f.Reading, Kanji: f.Kanji, Common: f.Common, Tags: f.Tags}
		}
		for k, s := range e.Senses {
			w.Senses[k] = Sense{Index: s.Index, Glosses: s.Glosses, PartsOfSpeech: s.PartsOfSpeech, Misc: s.Misc}
		}
		list[i] = w
	}
	return list
}
