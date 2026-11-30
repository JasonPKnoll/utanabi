package songs

import (
	"slices"
	"strconv"

	"github.com/JasonPKnoll/utanabi/internal/common/jtext"
)

// SectionKind is the part of a song a section is.
type SectionKind string

// The parts of a song.
const (
	SectionIntro      SectionKind = "intro"
	SectionVerse      SectionKind = "verse"
	SectionPreChorus  SectionKind = "pre_chorus"
	SectionChorus     SectionKind = "chorus"
	SectionPostChorus SectionKind = "post_chorus"
	SectionBridge     SectionKind = "bridge"
	SectionOutro      SectionKind = "outro"
)

// Section is a part of a song: its lines, FirstLine to LastLine by position, and what part it is. Number counts the
// verses (Verse 1, Verse 2), and is 0 for the rest. Again is true for a section that repeats one before it, such as
// every chorus after the first.
type Section struct {
	Kind      SectionKind `json:"kind"`
	Number    int         `json:"number"`
	FirstLine int         `json:"firstLine"`
	LastLine  int         `json:"lastLine"`
	Again     bool        `json:"again"`
	Label     string      `json:"label"`
}

// The share of a stanza's lines sung in another stanza too for it to be a chorus, and the longest a stanza can be to
// be the song's intro.
const (
	chorusShare  = 0.5
	longestIntro = 2
)

// stanza is a run of a song's lines between blank lines, by position, with each line's text as compared.
type stanza struct {
	number      int
	first, last int
	keys        []string
}

// findSections works out a song's parts from its stanzas. A chorus is sung again and again, so a stanza most of whose
// lines come back in another stanza is chorus, and so is one that opens with a hook, even with new words after it: a
// line that opens a chorus, or two stanzas or more. Stanzas of chorus side by side are one chorus, less the pre-chorus
// before it and the post-chorus after it that repeat with it (chorusRoles). The rest between
// two choruses is a verse, or, once the song has had two choruses, a bridge, when it's shorter than its verses. A
// stanza just before a chorus that's sung before another chorus too is a pre-chorus. A short stanza that opens the
// song before anything else is the intro, and what comes after the last chorus is the outro. A song with no chorus
// is a verse a stanza. Lines with nothing to compare, such as "(Instrumental)", go with the stanza they're in.
func findSections(lines []Line) []Section {
	stanzas := stanzasOf(lines)
	if len(stanzas) == 0 {
		return nil
	}
	sung := map[string]int{}
	for _, st := range stanzas {
		seen := map[string]bool{}
		for _, k := range st.keys {
			if k != "" && !seen[k] {
				seen[k] = true
				sung[k]++
			}
		}
	}
	chorus := make([]bool, len(stanzas))
	again := make([]float64, len(stanzas))
	for i, st := range stanzas {
		n, repeated := 0, 0
		for _, k := range st.keys {
			if k == "" {
				continue
			}
			n++
			if sung[k] > 1 {
				repeated++
			}
		}
		if n > 0 {
			again[i] = float64(repeated) / float64(n)
		}
		chorus[i] = n > 0 && again[i] >= chorusShare
	}
	// A chorus can keep its hook and change its words: a line that opens two stanzas or more, or opens a chorus, is a
	// hook, and every stanza it opens is chorus.
	opens := map[string]int{}
	for _, st := range stanzas {
		opens[st.keys[0]]++
	}
	hooks := map[string]bool{}
	for i, st := range stanzas {
		if k := st.keys[0]; k != "" && (chorus[i] || opens[k] > 1) {
			hooks[k] = true
		}
	}
	for i, st := range stanzas {
		chorus[i] = chorus[i] || hooks[st.keys[0]]
	}
	if !slices.Contains(chorus, true) {
		out := make([]Section, len(stanzas))
		for i, st := range stanzas {
			out[i] = section(SectionVerse, i+1, st.first, st.last, false)
		}
		return out
	}

	// Runs of stanzas: chorus runs, and the runs of the rest between them.
	var runs []stanzaRun
	for i := range stanzas {
		if n := len(runs); n > 0 && runs[n-1].chorus == chorus[i] {
			runs[n-1].last = i
			continue
		}
		runs = append(runs, stanzaRun{chorus: chorus[i], first: i, last: i})
	}
	roles := chorusRoles(stanzas, chorus, runs)
	lastChorus := 0
	for i, r := range runs {
		if r.chorus {
			lastChorus = i
		}
	}

	var out []Section
	verses, choruses := 0, 0
	seenKeys := map[string]bool{}
	repeats := func(from, to int) bool {
		for _, st := range stanzas[from : to+1] {
			for _, k := range st.keys {
				if k != "" && !seenKeys[k] {
					return false
				}
			}
		}
		return true
	}
	remember := func(from, to int) {
		for _, st := range stanzas[from : to+1] {
			for _, k := range st.keys {
				seenKeys[k] = true
			}
		}
	}
	add := func(kind SectionKind, from, to int) {
		number := 0
		if kind == SectionVerse {
			verses++
			number = verses
		}
		out = append(out, section(kind, number, stanzas[from].first, stanzas[to].last, repeats(from, to)))
		remember(from, to)
	}
	averageVerse := averageLength(stanzas, chorus)
	for i, r := range runs {
		if r.chorus {
			choruses++
			for from := r.first; from <= r.last; {
				to := from
				for to < r.last && roles[to+1] == roles[from] {
					to++
				}
				add(roles[from], from, to)
				from = to + 1
			}
			continue
		}
		from, to := r.first, r.last
		if i == 0 && from < to && lineCount(stanzas[from]) <= longestIntro && again[from] == 0 {
			add(SectionIntro, from, from)
			from++
		}
		if i == len(runs)-1 && i > lastChorus {
			add(SectionOutro, from, to)
			continue
		}
		// The stanza before a chorus, when it's sung before a chorus elsewhere too, is a pre-chorus of its own.
		pre := -1
		if i < len(runs)-1 && to > from && again[to] > 0 {
			pre = to
			to--
		}
		switch {
		case choruses >= 2 && i < lastChorus && float64(stanzaLines(stanzas, from, to)) < averageVerse:
			add(SectionBridge, from, to)
		default:
			add(SectionVerse, from, to)
		}
		if pre >= 0 {
			add(SectionPreChorus, pre, pre)
		}
	}
	return out
}

// stanzaRun is a run of stanzas side by side that are all chorus, or all not, by stanza index.
type stanzaRun struct {
	chorus      bool
	first, last int
}

// chorusRoles says what each stanza of a chorus run is. A run of chorus often holds more than the chorus: the
// pre-chorus that builds up to it and the tag sung after it repeat too, so they're found as chorus with it. The chorus
// itself is what's sung the most, in lines: the stanzas alike to one another, by their opening line or half their
// lines, with the most lines sung in all. Each run's repeated stanzas before its first of those are its pre-chorus,
// and its repeated stanzas after its last are its post-chorus. A run with none of the chorus stays chorus whole, and
// so does a song whose stanzas are all sung alike.
func chorusRoles(stanzas []stanza, chorus []bool, runs []stanzaRun) []SectionKind {
	group := make([]int, len(stanzas))
	for i := range group {
		group[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		if group[i] != i {
			group[i] = find(group[i])
		}
		return group[i]
	}
	for i := range stanzas {
		for j := i + 1; j < len(stanzas); j++ {
			if chorus[i] && chorus[j] && alike(stanzas[i], stanzas[j]) {
				group[find(j)] = find(i)
			}
		}
	}
	sung, count := map[int]int{}, map[int]int{}
	most := 0
	for i, st := range stanzas {
		if chorus[i] {
			g := find(i)
			sung[g] += len(st.keys)
			count[g]++
			most = max(most, sung[g])
		}
	}

	roles := make([]SectionKind, len(stanzas))
	for _, r := range runs {
		if !r.chorus {
			continue
		}
		first, last := -1, -1
		for i := r.first; i <= r.last; i++ {
			roles[i] = SectionChorus
			if sung[find(i)] == most {
				if first < 0 {
					first = i
				}
				last = i
			}
		}
		if first < 0 {
			continue
		}
		for i := first - 1; i >= r.first && count[find(i)] > 1; i-- {
			roles[i] = SectionPreChorus
		}
		for i := last + 1; i <= r.last && count[find(i)] > 1; i++ {
			roles[i] = SectionPostChorus
		}
	}
	return roles
}

// alike reports whether two stanzas are the same part sung again: they open with the same line, or half the lines of
// the shorter are in the other.
func alike(a, b stanza) bool {
	if a.keys[0] != "" && a.keys[0] == b.keys[0] {
		return true
	}
	in := map[string]bool{}
	for _, k := range a.keys {
		if k != "" {
			in[k] = true
		}
	}
	shared, other := 0, map[string]bool{}
	for _, k := range b.keys {
		if k != "" && !other[k] {
			other[k] = true
			if in[k] {
				shared++
			}
		}
	}
	return shared > 0 && 2*shared >= min(len(in), len(other))
}

func stanzasOf(lines []Line) []stanza {
	var out []stanza
	for _, l := range lines {
		key := jtext.Plain(l.Text)
		if n := len(out); n > 0 && out[n-1].number == l.Stanza {
			out[n-1].last = l.Position
			out[n-1].keys = append(out[n-1].keys, key)
			continue
		}
		out = append(out, stanza{number: l.Stanza, first: l.Position, last: l.Position, keys: []string{key}})
	}
	return out
}

func lineCount(s stanza) int { return len(s.keys) }

func stanzaLines(stanzas []stanza, from, to int) int {
	n := 0
	for _, st := range stanzas[from : to+1] {
		n += len(st.keys)
	}
	return n
}

// averageLength is how many lines the song's stanzas that aren't chorus have, on average.
func averageLength(stanzas []stanza, chorus []bool) float64 {
	n, lines := 0, 0
	for i, st := range stanzas {
		if !chorus[i] {
			n++
			lines += len(st.keys)
		}
	}
	if n == 0 {
		return 0
	}
	return float64(lines) / float64(n)
}

func section(kind SectionKind, number, first, last int, again bool) Section {
	return Section{Kind: kind, Number: number, FirstLine: first, LastLine: last, Again: again, Label: labelOf(kind, number)}
}

func labelOf(kind SectionKind, number int) string {
	switch kind {
	case SectionIntro:
		return "Intro"
	case SectionVerse:
		if number > 0 {
			return "Verse " + strconv.Itoa(number)
		}
		return "Verse"
	case SectionPreChorus:
		return "Pre-chorus"
	case SectionChorus:
		return "Chorus"
	case SectionPostChorus:
		return "Post-chorus"
	case SectionBridge:
		return "Bridge"
	case SectionOutro:
		return "Outro"
	}
	return ""
}
