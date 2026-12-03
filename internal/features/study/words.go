package study

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

// Your words are every word meaning sung in a song of your library that the dictionary has, as the songs' decks count
// them, and every word you've practised whose songs have since left it: what you've learned stays learned. Each is
// new until you first answer its card, then learning, then learned once its streak reaches the goal.
const (
	StatusNew      = "new"
	StatusLearning = "learning"
	StatusLearned  = "learned"
	// StatusDue is the words to practise now: those being learned, and those learned whose review time has come. It
	// overlaps the others, so it's a filter and a count of its own.
	StatusDue = "due"
)

// The words list's sorts: due first (the words due longest ago, then the next to come due, and new words last), or
// by reading in kana order, with words that have no reading last.
const (
	WordSortDue  = "due"
	WordSortWord = "word"
)

// The parts of speech a word is filed under, coarser than the analyzer's: a na-adjective is an adjective here, as
// learners know it, and a pronoun is a noun.
const (
	PartNoun      = "noun"
	PartVerb      = "verb"
	PartAdjective = "adjective"
	PartAdverb    = "adverb"
	PartOther     = "other"
)

var partsOfSpeech = []string{PartNoun, PartVerb, PartAdjective, PartAdverb, PartOther}

// senseSpan packs a word meaning's entry and sense into one key, entry*senseSpan + sense, which sorts as the pair
// does. No JMdict entry has anywhere near this many senses, and the queries leave out any that would.
const senseSpan = 1000

// WordFilters narrow the words list. Each left empty doesn't narrow it.
type WordFilters struct {
	// Status is StatusNew, StatusLearning, StatusLearned, StatusDue, or empty for any.
	Status string `json:"status"`
	// SongID keeps only the words sung in this song of your library; 0 for any.
	SongID int64 `json:"songId"`
	// PartOfSpeech is one of PartNoun, PartVerb, PartAdjective, PartAdverb, PartOther, or empty for any.
	PartOfSpeech string `json:"partOfSpeech"`
}

// ListedWord is one word meaning on the words list. Key names it (its entry and sense packed into one number) and
// stays the same; CardID is its card, or 0 when it has none yet. Label is the dictionary form, Reading its hiragana,
// and Meaning the English it has in your songs. Status is StatusNew, StatusLearning, or StatusLearned, and a new
// word is never due.
type ListedWord struct {
	Key          int64    `json:"key"`
	EntryID      int64    `json:"entryId"`
	SenseIndex   int      `json:"senseIndex"`
	CardID       int64    `json:"cardId"`
	Label        string   `json:"label"`
	Reading      string   `json:"reading"`
	Meaning      string   `json:"meaning"`
	PartOfSpeech string   `json:"partOfSpeech"`
	Status       string   `json:"status"`
	Progress     Progress `json:"progress"`
	// dueAt is where the word sorts due first, for the next page's cursor.
	dueAt int64
}

// WordCounts are how many words there are of each status, under the search, song, and part of speech, whatever the
// status filter: the numbers on the list's segments. Due overlaps the others.
type WordCounts struct {
	New      int `json:"new"`
	Learning int `json:"learning"`
	Learned  int `json:"learned"`
	Due      int `json:"due"`
}

// WordPage is one page of the words list, as page.Page has it (Total is all your words, Matched those that match the
// search and every filter), with the counts by status, and Goal, how many right answers in a row learn a word, which
// each word's streak is a step toward.
type WordPage struct {
	Items   []ListedWord `json:"items"`
	Total   int          `json:"total"`
	Matched int          `json:"matched"`
	Next    string       `json:"next"`
	Counts  WordCounts   `json:"counts"`
	Goal    int          `json:"goal"`
}

// SenseKey is one meaning of a dictionary entry.
type SenseKey struct {
	EntryID    int64
	SenseIndex int
}

// WordQuery is a validated request for a page of the words list. Meanings are the word meanings whose English
// matches the search, found in the dictionary, which the list finds as well as those whose word or reading does.
// Goal and Now decide which words are learned and which are due.
type WordQuery struct {
	page.Query
	Filters  WordFilters
	Meanings []SenseKey
	Goal     int
	Now      time.Time
}

// WordRepository reads the caller's words.
type WordRepository interface {
	// WordEntries returns the dictionary entries of the caller's words, in the song songID alone unless it's 0.
	WordEntries(ctx context.Context, songID int64) ([]int64, error)
	// WordPage returns one page of the caller's words for q, without their meanings, or fault.ErrNotFound when the
	// song filter is a song outside their library.
	WordPage(ctx context.Context, q WordQuery) (WordPage, error)
}

// MeaningSearch finds word meanings by their English.
type MeaningSearch interface {
	// SensesMatching returns the senses of the entries ids whose English contains text, ignoring ASCII case, or
	// ErrNoMeanings.
	SensesMatching(ctx context.Context, ids []int64, text string) ([]SenseKey, error)
}

// wordList is what the words list allows: search by word, reading, or meaning, two sorts, and pages of up to 100.
var wordList = page.Spec{Name: "words", Sorts: []string{WordSortDue, WordSortWord}, DefaultLimit: 50, MaxLimit: 100}

// WordDictionary is what the words list asks of the dictionary: the meanings it shows, and the search by them.
type WordDictionary interface {
	Dictionary
	MeaningSearch
}

// ListWordPage returns one page of your words, searched by word, reading (in either kana script or romaji), or
// English meaning, filtered, sorted, and counted on the server, each with its meaning in your songs.
func ListWordPage(ctx context.Context, repo WordRepository, dict WordDictionary, req page.Request, filters WordFilters,
	goal int, now time.Time,
) (WordPage, error) {
	if err := checkWordFilters(filters); err != nil {
		return WordPage{}, err
	}
	q, err := wordList.Parse(req, filters.scope())
	if err != nil {
		return WordPage{}, err
	}
	wq := WordQuery{Query: q, Filters: filters, Goal: goal, Now: now}
	if hasLatin(q.Text) {
		if wq.Meanings, err = meaningsMatching(ctx, repo, dict, filters.SongID, q.Text); err != nil {
			return WordPage{}, err
		}
	}
	p, err := repo.WordPage(ctx, wq)
	if err != nil {
		return WordPage{}, err
	}
	if p.Items == nil {
		p.Items = []ListedWord{}
	}
	p.Goal = goal
	if err := addMeanings(ctx, dict, p.Items); err != nil {
		return WordPage{}, err
	}
	for i, w := range p.Items {
		p.Items[i].Progress = schedule(w.Progress, goal, now)
		// A card never answered is always due to a deck, but on the list it's new, which due leaves out.
		p.Items[i].Progress.Due = p.Items[i].Progress.Due && w.Status != StatusNew
	}
	return p, nil
}

func checkWordFilters(f WordFilters) error {
	switch f.Status {
	case "", StatusNew, StatusLearning, StatusLearned, StatusDue:
	default:
		return fault.Invalid("status", "must be "+strings.Join([]string{StatusNew, StatusLearning, StatusLearned,
			StatusDue}, ", ")+", or empty")
	}
	if f.SongID < 0 {
		return fault.Invalid("songId", "must not be negative")
	}
	if f.PartOfSpeech != "" && !slices.Contains(partsOfSpeech, f.PartOfSpeech) {
		return fault.Invalid("partOfSpeech", "must be "+strings.Join(partsOfSpeech, ", ")+", or empty")
	}
	return nil
}

// scope is the filters written out, which a cursor is bound to.
func (f WordFilters) scope() string {
	return strings.Join([]string{f.Status, strconv.FormatInt(f.SongID, 10), f.PartOfSpeech}, "\x1f")
}

// meaningsMatching asks the dictionary which of your words' meanings have English that contains text. Without the
// dictionary, the search finds words by their word and reading alone.
func meaningsMatching(ctx context.Context, repo WordRepository, dict MeaningSearch, songID int64, text string) (
	[]SenseKey, error,
) {
	ids, err := repo.WordEntries(ctx, songID)
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	found, err := dict.SensesMatching(ctx, ids, text)
	if errors.Is(err, ErrNoMeanings) {
		return nil, nil
	}
	return found, err
}

// hasLatin says whether text has a Latin letter, so it could be part of an English meaning.
func hasLatin(text string) bool {
	return strings.ContainsFunc(text, func(r rune) bool { return r < utf8.RuneSelf && unicode.IsLetter(r) })
}

// addMeanings gives each word the English of its meaning, when the dictionary is installed and has it.
func addMeanings(ctx context.Context, dict Dictionary, words []ListedWord) error {
	if len(words) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(words))
	for _, w := range words {
		if !slices.Contains(ids, w.EntryID) {
			ids = append(ids, w.EntryID)
		}
	}
	entries, err := dict.Entries(ctx, ids)
	if errors.Is(err, ErrNoMeanings) {
		return nil
	}
	if err != nil {
		return err
	}
	glosses := map[SenseKey]string{}
	for _, e := range entries {
		for _, s := range e.Senses {
			glosses[SenseKey{e.ID, s.Index}] = strings.Join(s.Glosses, "; ")
		}
	}
	for i, w := range words {
		words[i].Meaning = glosses[SenseKey{w.EntryID, w.SenseIndex}]
	}
	return nil
}

// reviewGapMillis is reviewGaps in milliseconds, for the queries that work out when a learned word is due.
func reviewGapMillis() []int64 {
	gaps := make([]int64, len(reviewGaps))
	for i, g := range reviewGaps {
		gaps[i] = g.Milliseconds()
	}
	return gaps
}
