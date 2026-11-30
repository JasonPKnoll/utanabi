package study

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/jtext"
)

// Path is a song learned a line at a time: its steps, in the order they're learned, chorus first, and the song's
// parts that hold them. Goal is how many right answers in a row learn a card.
type Path struct {
	SongID int64  `json:"songId"`
	Title  string `json:"title"`
	Goal   int    `json:"goal"`
	Parts  []Part `json:"parts"`
	Steps  []Step `json:"steps"`
}

// Part is one of the song's parts with steps of its own, such as the chorus: its label, its kind, and its steps, by
// index into Path.Steps. A part whose every line is learned in an earlier one, such as the chorus sung again, has none
// and isn't listed.
type Part struct {
	Label   string `json:"label"`
	Kind    string `json:"kind"`
	Steps   []int  `json:"steps"`
	Learned int    `json:"learned"`
}

// Step is one bite of a song: a line, or two when the first is too short to learn alone, by position. CardID is its
// line card, which asks what the line means, and Words the word cards first met in it. A step is learned once its line
// card and every one of its words are.
type Step struct {
	Lines    []int    `json:"lines"`
	Text     string   `json:"text"`
	CardID   int64    `json:"cardId"`
	Progress Progress `json:"progress"`
	Words    []int64  `json:"words"`
	Learned  bool     `json:"learned"`
}

// PathLine is one line of a song, as a path is made from it.
type PathLine struct {
	ID       int64
	Position int
	Text     string
}

// PathSection is one of a song's parts as stored: its kind, its label, and its lines by position.
type PathSection struct {
	Kind      string
	Label     string
	FirstLine int
	LastLine  int
}

// LineRef is the line a line card is for, and the text it shows.
type LineRef struct {
	LineID int64
	Label  string
}

// StoredLineCard is a line card as saved, with its progress.
type StoredLineCard struct {
	ID       int64
	Progress Progress
}

// PathRepository has what a path is made from, and keeps its line cards.
type PathRepository interface {
	Repository
	// SongLines returns the song's title, its lines in order, and its parts, or fault.ErrNotFound when the song
	// isn't in the library. A song whose parts haven't been worked out has none.
	SongLines(ctx context.Context, songID int64) (string, []PathLine, []PathSection, error)
	// LineCards returns a line card for each line, in the same order, saving the ones that don't exist yet.
	LineCards(ctx context.Context, lines []LineRef, now time.Time) ([]StoredLineCard, error)
}

// How much a line can hold and still be too little to learn alone, so it's joined to the next. A kanji counts twice,
// since it carries a word: "ないない" (4) is joined, "サビの歌" (5) is a line of its own. In Latin letters it's 6:
// "Yeah", "Oh oh".
const (
	shortLine      = 4
	shortLatinLine = 6
)

// isShort reports whether a line is too little to learn alone.
func isShort(text string) bool {
	key := jtext.Plain(text)
	weight, latin := 0, true
	for _, r := range key {
		weight++
		if unicode.Is(unicode.Han, r) {
			weight++
		}
		if r > unicode.MaxASCII {
			latin = false
		}
	}
	if latin {
		return weight <= shortLatinLine
	}
	return weight <= shortLine
}

// SongPath returns the song as steps to learn a line at a time, saving the cards they need that don't exist yet. The
// choruses come first, since they're sung the most, then the other parts in the song's order. A line sung again is
// learned once, where it's first met, and so is each word.
func SongPath(ctx context.Context, repo PathRepository, songID int64, goal int, now time.Time) (Path, error) {
	if songID <= 0 {
		return Path{}, fault.Invalid("songId", "must be positive")
	}
	title, lines, sections, err := repo.SongLines(ctx, songID)
	if err != nil {
		return Path{}, err
	}
	path := Path{SongID: songID, Title: title, Goal: goal, Parts: []Part{}, Steps: []Step{}}
	if len(lines) == 0 {
		return path, nil
	}
	if len(sections) == 0 {
		sections = []PathSection{{Kind: "verse", Label: "The song", FirstLine: lines[0].Position,
			LastLine: lines[len(lines)-1].Position}}
	}
	ordered := slices.Clone(sections)
	slices.SortStableFunc(ordered, func(a, b PathSection) int {
		return boolOrder(a.Kind != "chorus") - boolOrder(b.Kind != "chorus")
	})

	byPosition := make(map[int]PathLine, len(lines))
	for _, l := range lines {
		byPosition[l.Position] = l
	}
	seen := map[string]bool{}
	type unit struct {
		lines []PathLine
	}
	var refs []LineRef
	for _, sec := range ordered {
		var units []unit
		for pos := sec.FirstLine; pos <= sec.LastLine; pos++ {
			l, ok := byPosition[pos]
			key := jtext.Plain(l.Text)
			if !ok || key == "" || seen[key] {
				continue
			}
			seen[key] = true
			units = append(units, unit{lines: []PathLine{l}})
		}
		units = joinShort(units, func(u unit) bool {
			return len(u.lines) == 1 && isShort(u.lines[0].Text)
		}, func(a, b unit) unit { return unit{lines: append(slices.Clone(a.lines), b.lines...)} })
		if len(units) == 0 {
			continue
		}
		part := Part{Label: sec.Label, Kind: sec.Kind}
		for _, u := range units {
			texts := make([]string, len(u.lines))
			positions := make([]int, len(u.lines))
			for i, l := range u.lines {
				texts[i], positions[i] = l.Text, l.Position
			}
			text := strings.Join(texts, " / ")
			part.Steps = append(part.Steps, len(path.Steps))
			path.Steps = append(path.Steps, Step{Lines: positions, Text: text, Words: []int64{}})
			refs = append(refs, LineRef{LineID: u.lines[0].ID, Label: text})
		}
		path.Parts = append(path.Parts, part)
	}

	lineCards, err := repo.LineCards(ctx, refs, now)
	if err != nil {
		return Path{}, err
	}
	for i := range path.Steps {
		path.Steps[i].CardID, path.Steps[i].Progress = lineCards[i].ID, lineCards[i].Progress
		path.Steps[i].Progress = schedule(lineCards[i].Progress, goal, now)
	}

	if err := addWords(ctx, repo, songID, &path, lines, goal, now); err != nil {
		return Path{}, err
	}
	for pi, part := range path.Parts {
		for _, si := range part.Steps {
			if path.Steps[si].Learned {
				path.Parts[pi].Learned++
			}
		}
	}
	return path, nil
}

// addWords gives each step the word cards first met in it, in the path's order, and works out which steps are
// learned. A word sung in a line the path skips, a repeat of one it has, belongs to the step with that line.
func addWords(ctx context.Context, repo PathRepository, songID int64, path *Path, lines []PathLine, goal int,
	now time.Time,
) error {
	_, words, err := repo.SongWords(ctx, songID)
	if err != nil {
		return err
	}
	stepOfKey := map[string]int{}
	for si, st := range path.Steps {
		for _, pos := range st.Lines {
			for _, l := range lines {
				if l.Position == pos {
					stepOfKey[jtext.Plain(l.Text)] = si
				}
			}
		}
	}
	stepOfLine := map[int64]int{}
	for _, l := range lines {
		if si, ok := stepOfKey[jtext.Plain(l.Text)]; ok {
			stepOfLine[l.ID] = si
		}
	}
	type key struct {
		entry int64
		sense int
	}
	firstStep := map[key]int{}
	var unique []SongWord
	for _, w := range words {
		si, ok := stepOfLine[w.LineID]
		if !ok {
			continue
		}
		k := key{w.EntryID, w.SenseIndex}
		if at, met := firstStep[k]; !met || si < at {
			if !met {
				unique = append(unique, w)
			}
			firstStep[k] = si
		}
	}
	if len(unique) == 0 {
		for i := range path.Steps {
			path.Steps[i].Learned = path.Steps[i].Progress.Learned
		}
		return nil
	}
	cards, err := repo.WordCards(ctx, unique, now)
	if err != nil {
		return err
	}
	wordLearned := map[int64]bool{}
	for i, c := range cards {
		si := firstStep[key{unique[i].EntryID, unique[i].SenseIndex}]
		path.Steps[si].Words = append(path.Steps[si].Words, c.ID)
		wordLearned[c.ID] = c.Progress.Streak >= goal
	}
	for i, st := range path.Steps {
		learned := st.Progress.Learned
		for _, id := range st.Words {
			learned = learned && wordLearned[id]
		}
		path.Steps[i].Learned = learned
	}
	return nil
}

// joinShort joins each short unit to the next in its part, or to the one before when it's the last.
func joinShort[T any](units []T, short func(T) bool, join func(a, b T) T) []T {
	var out []T
	for i := 0; i < len(units); i++ {
		u := units[i]
		if short(u) && i+1 < len(units) {
			out = append(out, join(u, units[i+1]))
			i++
			continue
		}
		if short(u) && len(out) > 0 {
			out[len(out)-1] = join(out[len(out)-1], u)
			continue
		}
		out = append(out, u)
	}
	return out
}

// sectionLabel is how a part is named: Verse 2, Chorus, Pre-chorus, Post-chorus.
func sectionLabel(kind string, number int) string {
	switch kind {
	case "verse":
		if number > 0 {
			return "Verse " + strconv.Itoa(number)
		}
		return "Verse"
	case "pre_chorus":
		return "Pre-chorus"
	case "post_chorus":
		return "Post-chorus"
	}
	if kind == "" {
		return ""
	}
	return strings.ToUpper(kind[:1]) + kind[1:]
}

func boolOrder(b bool) int {
	if b {
		return 1
	}
	return 0
}
