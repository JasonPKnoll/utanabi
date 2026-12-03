package study

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/jtext"
)

// A phrase is a sentence, not a verse: four lines at most. A note is a few sentences.
const (
	maxPhraseLines = 4
	maxNote        = 500
)

// PinRequest pins a run of a song's lyrics: from character FirstChar of the line at position FirstLine up to, not
// including, character EndChar of the line at LastLine, with your note of what it means, which may be empty.
// Characters are code points. The run is widened to whole tokens, so it never cuts a word in two.
type PinRequest struct {
	SongID    int64  `json:"songId"`
	FirstLine int    `json:"firstLine"`
	FirstChar int    `json:"firstChar"`
	LastLine  int    `json:"lastLine"`
	EndChar   int    `json:"endChar"`
	Note      string `json:"note"`
}

// RubyPart is a piece of a phrase with the furigana over it, if it has any.
type RubyPart struct {
	Text    string `json:"text"`
	Reading string `json:"reading"`
}

// PhraseLine is the part of one line a phrase holds, with furigana. Whole says the phrase holds all of the line, and
// English is the whole line's natural English, when it's been translated.
type PhraseLine struct {
	Position int        `json:"position"`
	Ruby     []RubyPart `json:"ruby"`
	Whole    bool       `json:"whole"`
	English  string     `json:"english"`
}

// PhraseWord is a word in a phrase that the dictionary has: its dictionary form, its reading when that isn't the
// form itself, and the meaning it has in the song.
type PhraseWord struct {
	Label   string `json:"label"`
	Reading string `json:"reading"`
	Meaning string `json:"meaning"`
}

// Phrase is a pinned phrase, as the app shows and practises it: where it is in which song, its text, its lines with
// furigana and their English, the words in it with their meanings, your note, and your progress. A phrase whose song
// has been built again with different lines has only its text, as pinned, in one line with no furigana or words.
type Phrase struct {
	ID        int64        `json:"id"`
	SongID    int64        `json:"songId"`
	Title     string       `json:"title"`
	Artist    string       `json:"artist"`
	FirstLine int          `json:"firstLine"`
	FirstChar int          `json:"firstChar"`
	LastLine  int          `json:"lastLine"`
	EndChar   int          `json:"endChar"`
	Text      string       `json:"text"`
	Lines     []PhraseLine `json:"lines"`
	Words     []PhraseWord `json:"words"`
	Note      string       `json:"note"`
	Progress  Progress     `json:"progress"`
}

// Pins is every phrase you've pinned, newest first, and how many right answers in a row learn one.
type Pins struct {
	Goal    int      `json:"goal"`
	Phrases []Phrase `json:"phrases"`
}

// PinCount is how many phrases you've pinned, and how many of them are due to practise now.
type PinCount struct {
	Pinned int `json:"pinned"`
	Due    int `json:"due"`
}

// SpanToken is one token of a line: its text and its reading, in kana, if it has one.
type SpanToken struct {
	Surface string
	Reading string
}

// SpanWord is a word of a line that the dictionary has, over its tokens FirstToken to LastToken.
type SpanWord struct {
	FirstToken   int
	LastToken    int
	EntryID      int64
	SenseIndex   int
	Lemma        string
	LemmaReading string
}

// SpanLine is a line as a phrase is made from it: its text, tokens, and words, and its natural English if it has one.
type SpanLine struct {
	Position int
	Text     string
	Tokens   []SpanToken
	Words    []SpanWord
	English  string
}

// NewPhrase is a phrase to pin, its run already widened to whole tokens and its text taken from the lines.
type NewPhrase struct {
	SongID    int64
	FirstLine int
	FirstChar int
	LastLine  int
	EndChar   int
	Text      string
	Note      string
}

// StoredPhrase is a pinned phrase as kept, with the song it's from and that song's lines first to last as they are
// now.
type StoredPhrase struct {
	ID        int64
	SongID    int64
	Title     string
	Artist    string
	FirstLine int
	FirstChar int
	LastLine  int
	EndChar   int
	Text      string
	Note      string
	Progress  Progress
	Lines     []SpanLine
}

// PhraseRepository keeps pinned phrases and your progress on them. Each is one owner's.
type PhraseRepository interface {
	// SpanLines returns the song's lines at positions first to last, those of them it has, or fault.ErrNotFound
	// when the song isn't in the caller's library.
	SpanLines(ctx context.Context, songID int64, first, last int) ([]SpanLine, error)
	// SavePhrase pins a phrase and returns its ID. A phrase pinned again at the same place is the same one, and keeps
	// its note unless a new one is given, and its progress; one unpinned and still kept comes back. A song outside the
	// caller's library is fault.ErrNotFound.
	SavePhrase(ctx context.Context, p NewPhrase, now time.Time) (int64, error)
	// Phrases returns the caller's pinned phrases from the song, or from every song for 0, newest first.
	Phrases(ctx context.Context, songID int64) ([]StoredPhrase, error)
	// PhraseProgress returns the caller's progress on each pinned phrase.
	PhraseProgress(ctx context.Context) ([]Progress, error)
	// SetPhraseNote replaces a phrase's note, or clears it for "", or returns fault.ErrNotFound for no such phrase.
	SetPhraseNote(ctx context.Context, id int64, note string) error
	// Unpin hides a phrase, unpinned at at, or returns fault.ErrNotFound for no such phrase, and lets go for good the
	// caller's phrases unpinned before purge.
	Unpin(ctx context.Context, id int64, at, purge time.Time) error
	// Repin brings back a phrase the caller unpinned that's still kept, with its note and progress, and returns its
	// song, or fault.ErrNotFound for none.
	Repin(ctx context.Context, id int64) (int64, error)
	// AnswerPhrase adds a right or wrong answer to a phrase's progress, or returns fault.ErrNotFound for no such
	// phrase.
	AnswerPhrase(ctx context.Context, id int64, right bool, now time.Time, day Day) (Progress, error)
}

// Pin pins a run of a song's lyrics to practise, widened to whole tokens, and returns it as the app shows it.
func Pin(ctx context.Context, repo PhraseRepository, dict Dictionary, req PinRequest, goal int, now time.Time) (
	Phrase, error,
) {
	switch {
	case req.SongID <= 0:
		return Phrase{}, fault.Invalid("songId", "must be positive")
	case req.FirstLine < 0:
		return Phrase{}, fault.Invalid("firstLine", "can't be negative")
	case req.LastLine < req.FirstLine:
		return Phrase{}, fault.Invalid("lastLine", "can't come before the first line")
	case req.LastLine-req.FirstLine >= maxPhraseLines:
		return Phrase{}, fault.Invalid("lastLine", "a phrase holds four lines at most")
	case req.FirstChar < 0:
		return Phrase{}, fault.Invalid("firstChar", "can't be negative")
	case req.LastLine == req.FirstLine && req.EndChar <= req.FirstChar:
		return Phrase{}, fault.Invalid("endChar", "must come after the first character")
	}
	note, err := cleanNote(req.Note)
	if err != nil {
		return Phrase{}, err
	}
	lines, err := repo.SpanLines(ctx, req.SongID, req.FirstLine, req.LastLine)
	if err != nil {
		return Phrase{}, err
	}
	if len(lines) != req.LastLine-req.FirstLine+1 {
		return Phrase{}, fault.Invalid("lastLine", "is past the end of the song")
	}
	first, last := lines[0], lines[len(lines)-1]
	if req.FirstChar >= utf8.RuneCountInString(first.Text) {
		return Phrase{}, fault.Invalid("firstChar", "is past the end of its line")
	}
	if req.EndChar <= 0 || req.EndChar > utf8.RuneCountInString(last.Text) {
		return Phrase{}, fault.Invalid("endChar", "is outside its line")
	}

	p := NewPhrase{SongID: req.SongID, FirstLine: req.FirstLine, LastLine: req.LastLine, Note: note,
		FirstChar: tokenStart(first, req.FirstChar), EndChar: tokenEnd(last, req.EndChar)}
	p.Text = phraseText(lines, p.FirstLine, p.FirstChar, p.LastLine, p.EndChar)
	if p.Text == "" {
		return Phrase{}, fault.Invalid("phrase", "has no words in it")
	}
	id, err := repo.SavePhrase(ctx, p, now)
	if err != nil {
		return Phrase{}, err
	}
	return phraseOf(ctx, repo, dict, req.SongID, id, goal, now)
}

// SongPhrases returns the phrases pinned from a song, newest first.
func SongPhrases(ctx context.Context, repo PhraseRepository, dict Dictionary, songID int64, goal int, now time.Time) (
	[]Phrase, error,
) {
	if songID <= 0 {
		return nil, fault.Invalid("songId", "must be positive")
	}
	return phrases(ctx, repo, dict, songID, goal, now)
}

// AllPhrases returns the phrases pinned from every song in your library, newest first.
func AllPhrases(ctx context.Context, repo PhraseRepository, dict Dictionary, goal int, now time.Time) (Pins, error) {
	list, err := phrases(ctx, repo, dict, 0, goal, now)
	if err != nil {
		return Pins{}, err
	}
	return Pins{Goal: goal, Phrases: list}, nil
}

// CountPins says how many phrases are pinned, and how many are due to practise.
func CountPins(ctx context.Context, repo PhraseRepository, goal int, now time.Time) (PinCount, error) {
	all, err := repo.PhraseProgress(ctx)
	if err != nil {
		return PinCount{}, err
	}
	count := PinCount{Pinned: len(all)}
	for _, p := range all {
		if schedule(p, goal, now).Due {
			count.Due++
		}
	}
	return count, nil
}

// SetNote replaces a phrase's note with what you wrote, or clears it.
func SetNote(ctx context.Context, repo PhraseRepository, id int64, note string) error {
	if id <= 0 {
		return fault.Invalid("id", "must be positive")
	}
	note, err := cleanNote(note)
	if err != nil {
		return err
	}
	return repo.SetPhraseNote(ctx, id, note)
}

// keepUnpinned is how long an unpinned phrase is kept for Undo before it goes for good.
const keepUnpinned = time.Hour

// Unpin takes a phrase off your pinned lines at once, kept for an hour so Undo (Repin) can bring it back.
func Unpin(ctx context.Context, repo PhraseRepository, id int64, now time.Time) error {
	if id <= 0 {
		return fault.Invalid("id", "must be positive")
	}
	return repo.Unpin(ctx, id, now, now.Add(-keepUnpinned))
}

// Repin brings back a phrase you unpinned, as Undo does, with its note and progress, and returns it as the app shows
// it.
func Repin(ctx context.Context, repo PhraseRepository, dict Dictionary, id int64, goal int, now time.Time) (
	Phrase, error,
) {
	if id <= 0 {
		return Phrase{}, fault.Invalid("id", "must be positive")
	}
	songID, err := repo.Repin(ctx, id)
	if err != nil {
		return Phrase{}, err
	}
	return phraseOf(ctx, repo, dict, songID, id, goal, now)
}

// phraseOf returns one of a song's phrases as the app shows it.
func phraseOf(ctx context.Context, repo PhraseRepository, dict Dictionary, songID, id int64, goal int, now time.Time) (
	Phrase, error,
) {
	all, err := SongPhrases(ctx, repo, dict, songID, goal, now)
	if err != nil {
		return Phrase{}, err
	}
	for _, ph := range all {
		if ph.ID == id {
			return ph, nil
		}
	}
	return Phrase{}, fault.ErrNotFound
}

// AnswerPhrase records whether you knew a phrase, and returns your progress on it now.
func AnswerPhrase(ctx context.Context, repo PhraseRepository, days DayRepository, id int64, right bool, goal int,
	now time.Time,
) (Progress, error) {
	if id <= 0 {
		return Progress{}, fault.Invalid("id", "must be positive")
	}
	day, err := answerDay(ctx, days, now)
	if err != nil {
		return Progress{}, err
	}
	p, err := repo.AnswerPhrase(ctx, id, right, now, day)
	if err != nil {
		return Progress{}, err
	}
	return schedule(p, goal, now), nil
}

func phrases(ctx context.Context, repo PhraseRepository, dict Dictionary, songID int64, goal int, now time.Time) (
	[]Phrase, error,
) {
	stored, err := repo.Phrases(ctx, songID)
	if err != nil {
		return nil, err
	}
	out := make([]Phrase, 0, len(stored))
	var ids []int64
	type sense struct {
		entry int64
		index int
	}
	senses := make([][]sense, len(stored))
	for i, s := range stored {
		ph, words := buildPhrase(s)
		ph.Progress = schedule(s.Progress, goal, now)
		out = append(out, ph)
		for _, w := range words {
			senses[i] = append(senses[i], sense{w.EntryID, w.SenseIndex})
			ids = append(ids, w.EntryID)
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	slices.Sort(ids)
	found, err := dict.Entries(ctx, slices.Compact(ids))
	if errors.Is(err, ErrNoMeanings) {
		found = nil
	} else if err != nil {
		return nil, err
	}
	byID := make(map[int64]Entry, len(found))
	for _, e := range found {
		byID[e.ID] = e
	}
	for i := range out {
		for k, s := range senses[i] {
			for _, sn := range byID[s.entry].Senses {
				if sn.Index == s.index {
					out[i].Words[k].Meaning = strings.Join(sn.Glosses, "; ")
				}
			}
		}
	}
	return out, nil
}

// buildPhrase is a stored phrase as the app shows it, from its lines as they are now, with the words in it whose
// meanings are still to be looked up, in the same order as its Words. A phrase whose lines no longer hold its text is
// only its text.
func buildPhrase(s StoredPhrase) (Phrase, []SpanWord) {
	ph := Phrase{ID: s.ID, SongID: s.SongID, Title: s.Title, Artist: s.Artist, FirstLine: s.FirstLine,
		FirstChar: s.FirstChar, LastLine: s.LastLine, EndChar: s.EndChar, Text: s.Text, Note: s.Note,
		Lines: []PhraseLine{}, Words: []PhraseWord{}}
	fits := len(s.Lines) == s.LastLine-s.FirstLine+1 &&
		utf8.RuneCountInString(s.Lines[0].Text) > s.FirstChar &&
		utf8.RuneCountInString(s.Lines[len(s.Lines)-1].Text) >= s.EndChar &&
		phraseText(s.Lines, s.FirstLine, s.FirstChar, s.LastLine, s.EndChar) == s.Text
	if !fits {
		ph.Lines = append(ph.Lines, PhraseLine{Position: s.FirstLine, Ruby: []RubyPart{{Text: s.Text}}})
		return ph, nil
	}
	type key struct {
		entry int64
		sense int
	}
	seen := map[key]bool{}
	var words []SpanWord
	for _, l := range s.Lines {
		from, to := window(l, s.FirstLine, s.FirstChar, s.LastLine, s.EndChar)
		line := PhraseLine{Position: l.Position, Whole: from == 0 && to == utf8.RuneCountInString(l.Text),
			English: l.English, Ruby: lineRuby(l, from, to)}
		if len(line.Ruby) == 0 {
			continue
		}
		ph.Lines = append(ph.Lines, line)
		firstTok, lastTok := tokensIn(l, from, to)
		for _, w := range l.Words {
			k := key{w.EntryID, w.SenseIndex}
			if w.LastToken < firstTok || w.FirstToken > lastTok || seen[k] {
				continue
			}
			seen[k] = true
			words = append(words, w)
			reading := jtext.ToHiragana(w.LemmaReading)
			if jtext.IsKana(w.Lemma) || reading == w.Lemma {
				reading = ""
			}
			ph.Words = append(ph.Words, PhraseWord{Label: w.Lemma, Reading: reading})
		}
	}
	return ph, words
}

// window is the run of characters, from and up to to, that a phrase holds of one of its lines.
func window(l SpanLine, firstLine, firstChar, lastLine, endChar int) (int, int) {
	from, to := 0, utf8.RuneCountInString(l.Text)
	if l.Position == firstLine {
		from = firstChar
	}
	if l.Position == lastLine {
		to = endChar
	}
	return from, to
}

// phraseText is a phrase's text: what it holds of each line, without the spaces at either end, joined by " / ".
func phraseText(lines []SpanLine, firstLine, firstChar, lastLine, endChar int) string {
	var parts []string
	for _, l := range lines {
		from, to := window(l, firstLine, firstChar, lastLine, endChar)
		runes := []rune(l.Text)
		if from >= to || to > len(runes) {
			continue
		}
		if part := strings.TrimFunc(string(runes[from:to]), unicode.IsSpace); part != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, " / ")
}

// tokensFit reports whether the line's tokens join back into exactly its text, so their places can be counted.
func tokensFit(l SpanLine) bool {
	if len(l.Tokens) == 0 {
		return false
	}
	var b strings.Builder
	for _, t := range l.Tokens {
		b.WriteString(t.Surface)
	}
	return b.String() == l.Text
}

// tokenStart is the start of the token that character at is in, so a phrase starts at a whole word.
func tokenStart(l SpanLine, at int) int {
	if !tokensFit(l) {
		return at
	}
	start := 0
	for _, t := range l.Tokens {
		n := utf8.RuneCountInString(t.Surface)
		if at < start+n {
			return start
		}
		start += n
	}
	return at
}

// tokenEnd is the end of the token that the character before end is in, so a phrase ends at a whole word.
func tokenEnd(l SpanLine, end int) int {
	if !tokensFit(l) {
		return end
	}
	start := 0
	for _, t := range l.Tokens {
		n := utf8.RuneCountInString(t.Surface)
		if end <= start+n {
			return start + n
		}
		start += n
	}
	return end
}

// tokensIn is the first and last of the line's tokens that the run from and up to to touches, or -1, -1 for none.
func tokensIn(l SpanLine, from, to int) (int, int) {
	first, last := -1, -1
	if !tokensFit(l) {
		return first, last
	}
	start := 0
	for i, t := range l.Tokens {
		end := start + utf8.RuneCountInString(t.Surface)
		if end > from && start < to {
			if first < 0 {
				first = i
			}
			last = i
		}
		start = end
	}
	return first, last
}

// lineRuby is the run of the line from and up to to, in pieces with furigana over the kanji, without the spaces at
// either end. A token the run only partly holds, which happens only when the line has changed, keeps no reading.
func lineRuby(l SpanLine, from, to int) []RubyPart {
	var parts []RubyPart
	if !tokensFit(l) {
		runes := []rune(l.Text)
		if from < to && to <= len(runes) {
			parts = []RubyPart{{Text: string(runes[from:to])}}
		}
	} else {
		start := 0
		for _, t := range l.Tokens {
			runes := []rune(t.Surface)
			end := start + len(runes)
			if end > from && start < to {
				if start >= from && end <= to {
					for _, p := range jtext.Ruby(t.Surface, t.Reading) {
						parts = append(parts, RubyPart{Text: p.Text, Reading: p.Reading})
					}
				} else {
					parts = append(parts, RubyPart{Text: string(runes[max(from-start, 0):min(to-start, len(runes))])})
				}
			}
			start = end
		}
	}
	blank := func(p RubyPart) bool { return strings.TrimFunc(p.Text, unicode.IsSpace) == "" }
	for len(parts) > 0 && blank(parts[0]) {
		parts = parts[1:]
	}
	for len(parts) > 0 && blank(parts[len(parts)-1]) {
		parts = parts[:len(parts)-1]
	}
	return parts
}

// cleanNote is a note as kept: normalized, without spaces at either end, and not too long.
func cleanNote(note string) (string, error) {
	note = strings.TrimSpace(jtext.Normalize(note))
	if utf8.RuneCountInString(note) > maxNote {
		return "", fault.Invalid("note", "can be 500 characters at most")
	}
	return note, nil
}
