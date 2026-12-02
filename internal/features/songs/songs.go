// Package songs keeps the songs the user is learning, with their lyrics as lines.
package songs

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/jtext"
	"github.com/JasonPKnoll/utanabi/internal/common/morph"
	"github.com/JasonPKnoll/utanabi/internal/common/page"
)

// SourceUser marks lyrics the user typed in themselves.
const SourceUser = "user"

const (
	maxTitleLen  = 200
	maxArtistLen = 200
	maxLyricsLen = 20000
	maxLineLen   = 500
)

// Line is one sung line. Stanza goes up by one at each verse break. StartMS is when the line starts, in milliseconds
// from the start of the song, and is set only for synced lyrics.
type Line struct {
	Position int    `json:"position"`
	Stanza   int    `json:"stanza"`
	Text     string `json:"text"`
	StartMS  *int64 `json:"startMs"`
	// Ruby is the line in pieces, with furigana over the kanji, and Romaji is the line in Latin letters, spelled kana
	// by kana (toukyou); RomajiMacrons marks long vowels instead (tōkyō). All are worked out from Tokens and never
	// stored. A line without tokens is one piece with no reading, and no romaji.
	Ruby          []RubyPart `json:"ruby"`
	Romaji        string     `json:"romaji"`
	RomajiMacrons string     `json:"romajiMacrons"`
	// Words are the line's learnable words, in order, and Pieces the whole line cut at their edges, so each word can
	// be shown, with its furigana, as one thing to tap. Gloss is the direct, word-by-word translation, such as
	// "night · 's · sky · in · star · (subject) · shine". All three are worked out when the song is read, never stored.
	Words  []Word      `json:"words"`
	Pieces []LinePiece `json:"pieces"`
	Gloss  string      `json:"gloss"`
	// Tokens are the line's stored analysis. Nil means the line hasn't been analysed, or its tokens didn't fit it.
	Tokens []Token `json:"-"`
	// Analysis is the line's stored words. Nil means its words haven't been found yet.
	Analysis []WordAnalysis `json:"-"`
	// Sung are the readings you set for words of the line that aren't sung as written.
	Sung []SungReading `json:"-"`
	// Times are when the line's words start, yours or found, in order; empty when only the line's start is known.
	// TimesBy says whose: TimesByUser, a timing source's code, or empty.
	Times   []WordTime `json:"times"`
	TimesBy string     `json:"timesBy"`
}

// LinePiece is a run of a line: one word, or text that belongs to no word, such as punctuation. Word is the index of
// the word in Line.Words, or -1.
type LinePiece struct {
	Ruby []RubyPart `json:"ruby"`
	Word int        `json:"word"`
}

// Word is one learnable word of a line, as the song view shows it. It covers the line's tokens FirstToken to
// LastToken. Lemma is its dictionary form, Gloss the short meaning it has in this line ("to search for"), Short its
// part of the line's word-by-word gloss, shown under the word ("search for", "'s", "(subject)"), and Form a plain
// sentence about how it is conjugated ("探す, in the 〜ている form"). Grammar is what a particle or set phrase does
// here. EntryID is 0, and SenseIndex null, when the dictionary doesn't have the word or isn't installed.
type Word struct {
	FirstToken   int    `json:"firstToken"`
	LastToken    int    `json:"lastToken"`
	Text         string `json:"text"`
	Lemma        string `json:"lemma"`
	LemmaReading string `json:"lemmaReading"`
	LemmaRomaji  string `json:"lemmaRomaji"`
	// LemmaRomajiMacrons, RomajiMacrons, and SungRomajiMacrons are the same as LemmaRomaji, Romaji, and SungRomaji,
	// with long vowels marked as the line's RomajiMacrons marks them.
	LemmaRomajiMacrons string `json:"lemmaRomajiMacrons"`
	// Romaji is the word as it's sung in the line, in Latin letters, by the same rules as the line's romaji: は as a
	// particle is wa, and a word you set a sung reading for is written as it's sung.
	Romaji        string         `json:"romaji"`
	RomajiMacrons string         `json:"romajiMacrons"`
	Kind          WordKind       `json:"kind"`
	ConjClass     string         `json:"conjClass"`
	EntryID       int64          `json:"entryId"`
	SenseIndex    *int           `json:"senseIndex"`
	Gloss         string         `json:"gloss"`
	Short         string         `json:"short"`
	Grammar       *GrammarPoint  `json:"grammar"`
	Steps         []GrammarPoint `json:"steps"`
	Form          string         `json:"form"`
	// Sung is how you said the word is sung, when that isn't how it's written (羅針盤 sung コンパス), in kana, with
	// SungRomaji its romaji. Empty otherwise. The furigana over the word shows it.
	Sung              string `json:"sung"`
	SungRomaji        string `json:"sungRomaji"`
	SungRomajiMacrons string `json:"sungRomajiMacrons"`
}

// GrammarPoint is one use of a particle, one conjugation, or one pattern, from the app's grammar list.
type GrammarPoint struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Pattern     string `json:"pattern"`
	Title       string `json:"title"`
	Meaning     string `json:"meaning"`
	Explanation string `json:"explanation"`
}

// RubyPart is a piece of a line, with the furigana that goes over it. Reading is empty for kana and anything else
// that needs none.
type RubyPart struct {
	Text    string `json:"text"`
	Reading string `json:"reading"`
}

// Token is one piece of a line from the analyzer: 探している is 探し, て, and いる. Surface is exactly as written, so a
// line's surfaces join back into its text. Reading is hiragana, empty for punctuation and Latin text.
//
// The other fields are the IPA dictionary's, which finding words needs: Detail and Detail2 are the part of speech's
// sub-categories (格助詞, 引用), BaseForm the dictionary form, and ConjType and ConjForm how the token conjugates
// (五段・サ行, 連用形). Only Surface, Reading, and POS are stored, so tokens read back from the database don't have them.
type Token struct {
	Surface  string
	Reading  string
	POS      morph.POS
	Detail   string
	Detail2  string
	BaseForm string
	ConjType string
	ConjForm string
	// sung and sungEnd are set while a song is shown, on the first token of a word with a sung reading: the reading,
	// and the word's last token.
	sung    string
	sungEnd int
}

// Analyzer splits a line into tokens with their readings, parts of speech, and IPA fields.
type Analyzer interface {
	Analyze(ctx context.Context, text string) ([]Token, error)
	// ToKanji writes each of phrases, in hiragana, as Japanese is usually written, preferring the usual spellings
	// among spellings, which may be nil.
	ToKanji(ctx context.Context, phrases []string, spellings map[string]morph.Spelling) ([]string, error)
}

// ErrNoMeanings means the dictionary of word meanings isn't installed. Words are still found, and particles and
// conjugations still explained, without it.
var ErrNoMeanings = errors.New("songs: word meanings are not installed")

// Dictionary looks up word meanings and grammar points. Lookup, Entries, and Tags return ErrNoMeanings when the
// dictionary of meanings isn't installed; the grammar list is always there.
type Dictionary interface {
	// Lookup returns the entries with a spelling that matches form, and reading when it isn't empty, most common
	// first.
	Lookup(ctx context.Context, form, reading string) ([]Entry, error)
	// Entries returns the entries with the given IDs. IDs the dictionary doesn't have are left out.
	Entries(ctx context.Context, ids []int64) ([]Entry, error)
	// Tags describes dictionary codes in words: "Godan verb with 'su' ending" for v5s.
	Tags(ctx context.Context, codes []string) (map[string]string, error)
	// GrammarPoint returns the grammar point with the given ID, and false when there is none.
	GrammarPoint(id string) (GrammarPoint, bool)
	// Spellings says, for each kanji spelling, whether it is common, usually written in kana, or a variant.
	Spellings(ctx context.Context) (map[string]morph.Spelling, error)
	// Attribution is the credit the dictionary's licence requires wherever its meanings are shown.
	Attribution() string
}

// Entry is one dictionary word, with its spellings and its senses in dictionary order.
type Entry struct {
	ID     int64
	Forms  []Form
	Senses []Sense
}

// Form is one spelling of an entry with one of its readings, in hiragana. Common is true when JMdict marks the
// spelling as in common use.
type Form struct {
	Text    string
	Reading string
	Common  bool
}

// Sense is one meaning of an entry. PartsOfSpeech and Misc are JMdict codes, such as v5s and uk.
type Sense struct {
	Index         int
	Glosses       []string
	PartsOfSpeech []string
	Misc          []string
}

// Song is one song with its lines. SourceRef is the lyrics source's own ID for the song, empty for your own lyrics.
// DurationMS is 0 when the length isn't known.
type Song struct {
	ID         int64  `json:"id"`
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	Source     string `json:"source"`
	SourceRef  string `json:"sourceRef"`
	DurationMS int64  `json:"durationMs"`
	Lines      []Line `json:"lines"`
	// Sections are the song's parts, in order: verses, choruses, and the rest, each a run of its lines.
	Sections []Section `json:"sections"`
	// Japanese is false for lyrics that aren't Japanese, such as Chinese: they're shown as written, with no furigana,
	// romaji, or words, since reading their kanji as Japanese would be wrong.
	Japanese bool `json:"japanese"`
	// FromRomaji is true when the lyrics came in romaji only and were turned into Japanese when the song was added:
	// the kanji are the app's best guess, and may be wrong.
	FromRomaji bool `json:"fromRomaji"`
	// Favourite is true when you've marked the song as a favourite.
	Favourite bool `json:"favourite"`
}

// Summary is a song without its lines, for lists.
type Summary struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Artist string `json:"artist"`
	// Synced is true when the lyrics have line times, so they can follow the song.
	Synced bool `json:"synced"`
	// AddedAt is when the song was added to the library, in milliseconds since 1970.
	AddedAt int64 `json:"addedAt"`
	// Favourite is true when you've marked the song as a favourite.
	Favourite bool `json:"favourite"`
	// PlayedAt is when you last played or opened the song, in milliseconds since 1970, or 0 for never.
	PlayedAt int64 `json:"playedAt"`
	// DurationMS is the song's length, or 0 when it isn't known (your own lyrics have none).
	DurationMS int64 `json:"durationMs"`
	// order is the song's position in the playlist the list was narrowed to, for the cursor; 0 for none.
	order int64
}

// Continue is the song you played last, and where you were in it, for the phone Library's Continue card.
type Continue struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Artist string `json:"artist"`
	// Line is the position of the line you were on, and Lines how many the song has.
	Line     int   `json:"line"`
	Lines    int   `json:"lines"`
	PlayedAt int64 `json:"playedAt"`
}

// maxLinePosition is past any line a song can have: lyrics are at most maxLyricsLen characters.
const maxLinePosition = maxLyricsLen

// NewSong is a song the user adds with their own lyrics, pasted or typed as text: one sung line per line, and a blank
// line between verses.
type NewSong struct {
	Title  string `json:"title"`
	Artist string `json:"artist"`
	Lyrics string `json:"lyrics"`
}

// Repository stores songs.
type Repository interface {
	AddSong(ctx context.Context, song Song) (Song, error)
	Songs(ctx context.Context) ([]Summary, error)
	// SongPage returns one page of the library: the songs that match q's search (their title or artist contains one of
	// its terms, or they're the track or video its link is to) and its filters, in its sort, after its cursor, with the
	// library's total and how many match.
	SongPage(ctx context.Context, q SongQuery) (page.Page[Summary], error)
	SongByID(ctx context.Context, id int64) (Song, error)
	// SetFavourite marks the song as a favourite of the caller's, or unmarks it. Marking one already marked keeps when
	// it was first marked. It returns fault.ErrNotFound when the song isn't in the caller's library.
	SetFavourite(ctx context.Context, id int64, favourite bool) error
	// SetPlayed saves that the caller played the song at, at the line in position line. It returns fault.ErrNotFound
	// when the song isn't in the caller's library, or has lines and none at that position.
	SetPlayed(ctx context.Context, id int64, line int, at time.Time) error
	// LastPlayed returns the song the caller played last, or nil when they've played none.
	LastPlayed(ctx context.Context) (*Continue, error)
	// DeleteSongs hides songs of the caller's library, deleted at at, so RestoreSongs can bring them back, all of them
	// or, with fault.ErrNotFound, none; and lets go for good the caller's songs deleted before purge.
	DeleteSongs(ctx context.Context, ids []int64, at, purge time.Time) error
	// RestoreSongs brings back songs deleted and not yet let go, with everything of the caller's that was theirs.
	RestoreSongs(ctx context.Context, ids []int64) error
	// SongIDsBySource returns the library's song ID for each of refs that is already saved from source.
	SongIDsBySource(ctx context.Context, source string, refs []string) (map[string]int64, error)
	// AddSavedSong adds a song already saved from source, by someone else, to this library and returns its ID; ok is
	// false when no one has saved it.
	AddSavedSong(ctx context.Context, source, ref string) (id int64, ok bool, err error)
	// SetSungReading saves how a word of a line is sung, replacing the one there, or removes it when Reading is empty.
	// It returns fault.ErrNotFound when the song isn't in the library or has no such line.
	SetSungReading(ctx context.Context, songID int64, reading SungReading) error
	// SaveAnalysis stores the tokens and words of a saved song's lines that have none yet, and leaves lines that
	// already have them as they are.
	SaveAnalysis(ctx context.Context, songID int64, lines []Line) error
	// SaveMeanings sets the dictionary entry, meaning, and conjugation class of words found without one. Words that
	// gained one meanwhile, and words you corrected, are left as they are.
	SaveMeanings(ctx context.Context, words []WordAnalysis) error
	// SetWordTimes replaces the word times of each of lines, from source, or removes them for a line with none. Found
	// times never replace yours: from any source but TimesByUser, a line you timed is left as it is. It returns
	// fault.ErrNotFound when the song isn't in the library.
	SetWordTimes(ctx context.Context, songID int64, source string, lines []LineTimes) error
	// ClearWordTimes removes every word time of the song, yours and found ones.
	ClearWordTimes(ctx context.Context, songID int64) error
	// SaveSections stores the song's parts, replacing any there were.
	SaveSections(ctx context.Context, songID int64, sections []Section) error
	// ReplaceLines replaces a song's lines, with their analysis, and everything that belongs to them, keeping the
	// song and what belongs to it. For the admins' tools only. It returns fault.ErrNotFound when the song isn't in
	// the caller's library.
	ReplaceLines(ctx context.Context, songID, durationMS int64, fromRomaji bool, lines []Line) error
}

// AddSong validates a song the user typed in, splits its lyrics into lines, analyses them, and saves it.
func AddSong(ctx context.Context, repo Repository, analyzer Analyzer, dict Dictionary, in NewSong) (Song, error) {
	title, err := oneLine("title", in.Title, maxTitleLen)
	if err != nil {
		return Song{}, err
	}
	if title == "" {
		return Song{}, fault.Invalid("title", "is required")
	}
	artist, err := oneLine("artist", in.Artist, maxArtistLen)
	if err != nil {
		return Song{}, err
	}
	lines, err := splitLyrics(in.Lyrics)
	if err != nil {
		return Song{}, err
	}
	converted, err := fromRomaji(ctx, analyzer, dict, lines)
	if err != nil {
		return Song{}, err
	}
	if err := analyzeLines(ctx, analyzer, dict, lines); err != nil {
		return Song{}, err
	}
	song, err := repo.AddSong(ctx, Song{Title: title, Artist: artist, Source: SourceUser, Lines: lines,
		FromRomaji: converted})
	if err != nil {
		return Song{}, err
	}
	return present(ctx, dict, song)
}

// ListSongs returns every song, newest first.
func ListSongs(ctx context.Context, repo Repository) ([]Summary, error) {
	return repo.Songs(ctx)
}

// GetSong returns one song with its lines, their furigana, and their romaji.
func GetSong(ctx context.Context, repo Repository, analyzer Analyzer, dict Dictionary, id int64) (Song, error) {
	if id <= 0 {
		return Song{}, fault.Invalid("id", "must be positive")
	}
	return loadSong(ctx, repo, analyzer, dict, id)
}

// SetFavourite marks a song of your library as a favourite, or unmarks it.
func SetFavourite(ctx context.Context, repo Repository, id int64, favourite bool) error {
	if id <= 0 {
		return fault.Invalid("id", "must be positive")
	}
	return repo.SetFavourite(ctx, id, favourite)
}

// SetPlayed saves that you're playing or reading a song of your library, at the line in position line, now.
func SetPlayed(ctx context.Context, repo Repository, id int64, line int, now time.Time) error {
	if id <= 0 {
		return fault.Invalid("id", "must be positive")
	}
	if line < 0 || line > maxLinePosition {
		return fault.Invalid("line", "must be a line of the song")
	}
	return repo.SetPlayed(ctx, id, line, now)
}

// DeleteSongs deletes songs from your library at once. They're kept, hidden, for a while (keepDeleted), so
// RestoreSongs can bring each back with all that was yours of it; after that they go for good, with everything that
// belongs to them.
func DeleteSongs(ctx context.Context, repo Repository, ids []int64, now time.Time) error {
	clean, err := songIDs(ids)
	if err != nil {
		return err
	}
	return repo.DeleteSongs(ctx, clean, now, now.Add(-keepDeleted))
}

// RestoreSongs brings back songs you deleted a moment ago, the Undo of DeleteSongs.
func RestoreSongs(ctx context.Context, repo Repository, ids []int64) error {
	clean, err := songIDs(ids)
	if err != nil {
		return err
	}
	return repo.RestoreSongs(ctx, clean)
}

func oneLine(field, s string, maxLen int) (string, error) {
	s = strings.TrimSpace(jtext.Normalize(s))
	if strings.ContainsRune(s, '\n') {
		return "", fault.Invalid(field, "must be one line")
	}
	if utf8.RuneCountInString(s) > maxLen {
		return "", tooLong(field, maxLen)
	}
	return s, nil
}

// splitLyrics turns pasted lyrics into lines. Spaces at either end of a line are dropped, and any run of blank lines
// between two sung lines starts a new stanza.
func splitLyrics(lyrics string) ([]Line, error) {
	lyrics = jtext.Normalize(lyrics)
	if utf8.RuneCountInString(lyrics) > maxLyricsLen {
		return nil, tooLong("lyrics", maxLyricsLen)
	}

	var lines []Line
	stanza, gap := 0, false
	for raw := range strings.SplitSeq(lyrics, "\n") {
		text := strings.TrimSpace(raw)
		if text == "" {
			gap = true
			continue
		}
		if utf8.RuneCountInString(text) > maxLineLen {
			return nil, fault.Invalid("lyrics", "has a line over "+strconv.Itoa(maxLineLen)+" characters")
		}
		if gap && len(lines) > 0 {
			stanza++
		}
		gap = false
		lines = append(lines, Line{Position: len(lines), Stanza: stanza, Text: text})
	}
	if len(lines) == 0 {
		return nil, fault.Invalid("lyrics", "is required")
	}
	return lines, nil
}

func tooLong(field string, maxLen int) error {
	return fault.Invalid(field, "must be at most "+strconv.Itoa(maxLen)+" characters")
}
