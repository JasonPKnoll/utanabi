package study

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
)

// fakePins keeps pinned phrases in memory over a song of the lines given, as the repository would.
type fakePins struct {
	lines    []SpanLine
	saved    []NewPhrase
	stored   []StoredPhrase
	notes    map[int64]string
	unpinned []unpinCall
}

type unpinCall struct {
	id        int64
	at, purge time.Time
}

func (f *fakePins) SpanLines(_ context.Context, songID int64, first, last int) ([]SpanLine, error) {
	if songID != 1 {
		return nil, fault.ErrNotFound
	}
	var out []SpanLine
	for _, l := range f.lines {
		if l.Position >= first && l.Position <= last {
			out = append(out, l)
		}
	}
	return out, nil
}

func (f *fakePins) SavePhrase(ctx context.Context, p NewPhrase, _ time.Time) (int64, error) {
	f.saved = append(f.saved, p)
	id := int64(len(f.saved))
	lines, err := f.SpanLines(ctx, p.SongID, p.FirstLine, p.LastLine)
	if err != nil {
		return 0, err
	}
	f.stored = append([]StoredPhrase{{ID: id, SongID: p.SongID, Title: "星の歌", FirstLine: p.FirstLine,
		FirstChar: p.FirstChar, LastLine: p.LastLine, EndChar: p.EndChar, Text: p.Text, Note: p.Note,
		Lines: lines}}, f.stored...)
	return id, nil
}

func (f *fakePins) Phrases(context.Context, int64) ([]StoredPhrase, error) { return f.stored, nil }

func (f *fakePins) PhraseProgress(context.Context) ([]Progress, error) {
	var out []Progress
	for _, s := range f.stored {
		out = append(out, s.Progress)
	}
	return out, nil
}

func (f *fakePins) SetPhraseNote(_ context.Context, id int64, note string) error {
	if f.notes == nil {
		f.notes = map[int64]string{}
	}
	f.notes[id] = note
	return nil
}

func (f *fakePins) Unpin(_ context.Context, id int64, at, purge time.Time) error {
	f.unpinned = append(f.unpinned, unpinCall{id: id, at: at, purge: purge})
	return nil
}

func (f *fakePins) Repin(_ context.Context, id int64) (int64, error) {
	for _, s := range f.stored {
		if s.ID == id {
			return s.SongID, nil
		}
	}
	return 0, fault.ErrNotFound
}

func (f *fakePins) AnswerPhrase(context.Context, int64, bool, time.Time, Day) (Progress, error) {
	return Progress{Streak: 1, Right: 1}, nil
}

// Two made-up lines: 星が光った (星, が, 光っ, た) and 君がいる 光る, with a space token, and the first's English.
func pinLines() []SpanLine {
	return []SpanLine{
		{Position: 0, Text: "星が光った", English: "The star shone",
			Tokens: []SpanToken{{"星", "ほし"}, {"が", "が"}, {"光っ", "ひかっ"}, {"た", "た"}},
			Words:  []SpanWord{{FirstToken: 2, LastToken: 3, EntryID: 1, Lemma: "光る", LemmaReading: "ひかる"}}},
		{Position: 1, Text: "君がいる 光る",
			Tokens: []SpanToken{{"君", "きみ"}, {"が", "が"}, {"いる", "いる"}, {" ", ""}, {"光る", "ひかる"}},
			Words: []SpanWord{{FirstToken: 0, LastToken: 0, EntryID: 2, Lemma: "君", LemmaReading: "きみ"},
				{FirstToken: 4, LastToken: 4, EntryID: 1, Lemma: "光る", LemmaReading: "ひかる"}}},
	}
}

func TestPinWidensTheRunToWholeTokens(t *testing.T) {
	t.Parallel()

	repo := &fakePins{lines: pinLines()}
	// From inside 光っ to inside it again: the whole token, 光っ.
	got, err := Pin(t.Context(), repo, dict, PinRequest{SongID: 1, FirstLine: 0, FirstChar: 3, LastLine: 0, EndChar: 4},
		3, time.Now())
	if err != nil {
		t.Fatalf("Pin: %v", err)
	}
	if s := repo.saved[0]; s.FirstChar != 2 || s.EndChar != 4 || s.Text != "光っ" {
		t.Errorf("saved %+v, want 光っ, characters 2 to 4", s)
	}
	if got.Text != "光っ" || len(got.Lines) != 1 || got.Lines[0].Whole {
		t.Errorf("Pin = %+v, want part of one line", got)
	}
	wantRuby := []RubyPart{{Text: "光", Reading: "ひか"}, {Text: "っ"}}
	if !reflect.DeepEqual(got.Lines[0].Ruby, wantRuby) {
		t.Errorf("ruby = %+v, want %+v", got.Lines[0].Ruby, wantRuby)
	}
	if got.Lines[0].English != "The star shone" {
		t.Errorf("English = %q, want the line's", got.Lines[0].English)
	}
	wantWords := []PhraseWord{{Label: "光る", Reading: "ひかる", Meaning: "to shine; to glitter"}}
	if !reflect.DeepEqual(got.Words, wantWords) {
		t.Errorf("words = %+v, want %+v", got.Words, wantWords)
	}
}

func TestPinAcrossTwoLines(t *testing.T) {
	t.Parallel()

	repo := &fakePins{lines: pinLines()}
	got, err := Pin(t.Context(), repo, dict,
		PinRequest{SongID: 1, FirstLine: 0, FirstChar: 0, LastLine: 1, EndChar: 5, Note: "  my own words  "}, 3,
		time.Now())
	if err != nil {
		t.Fatalf("Pin: %v", err)
	}
	if got.Text != "星が光った / 君がいる" {
		t.Errorf("text = %q, want both lines' parts without the trailing space", got.Text)
	}
	if len(got.Lines) != 2 || !got.Lines[0].Whole || got.Lines[1].Whole {
		t.Errorf("lines = %+v, want the whole first line and part of the second", got.Lines)
	}
	if got.Note != "my own words" {
		t.Errorf("note = %q, want it trimmed", got.Note)
	}
	// 光る is in the phrase once, though both lines have it, and the 光る after the space is outside it.
	if len(got.Words) != 2 || got.Words[0].Label != "光る" || got.Words[1].Label != "君" {
		t.Errorf("words = %+v, want 光る then 君", got.Words)
	}
}

func TestPinRefusesARunThatIsntInTheSong(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		req   PinRequest
		field string
	}{
		{"no song", PinRequest{FirstLine: 0, LastLine: 0, EndChar: 1}, "songId"},
		{"ending before it starts", PinRequest{SongID: 1, FirstLine: 0, FirstChar: 3, LastLine: 0, EndChar: 3}, "endChar"},
		{"the last line before the first", PinRequest{SongID: 1, FirstLine: 1, LastLine: 0, EndChar: 1}, "lastLine"},
		{"five lines", PinRequest{SongID: 1, FirstLine: 0, LastLine: 4, EndChar: 1}, "lastLine"},
		{"past the song's last line", PinRequest{SongID: 1, FirstLine: 1, LastLine: 2, EndChar: 1}, "lastLine"},
		{"past the end of the line", PinRequest{SongID: 1, FirstLine: 0, LastLine: 0, EndChar: 6}, "endChar"},
		{"starting past the end of the line", PinRequest{SongID: 1, FirstLine: 0, FirstChar: 5, LastLine: 1,
			EndChar: 1}, "firstChar"},
		{"only a space", PinRequest{SongID: 1, FirstLine: 1, FirstChar: 4, LastLine: 1, EndChar: 5}, "phrase"},
		{"a note too long", PinRequest{SongID: 1, LastLine: 0, EndChar: 1, Note: string(make([]rune, 501))}, "note"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &fakePins{lines: pinLines()}
			_, err := Pin(t.Context(), repo, dict, tt.req, 3, time.Now())
			var invalid *fault.InvalidError
			if !errors.As(err, &invalid) || invalid.Field != tt.field {
				t.Fatalf("err = %v, want invalid %s", err, tt.field)
			}
			if len(repo.saved) != 0 {
				t.Errorf("saved %+v, want nothing", repo.saved)
			}
		})
	}
}

func TestPinOfASongNotInTheLibraryIsNotFound(t *testing.T) {
	t.Parallel()

	_, err := Pin(t.Context(), &fakePins{lines: pinLines()}, dict,
		PinRequest{SongID: 2, FirstLine: 0, LastLine: 0, EndChar: 1}, 3, time.Now())
	if !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("err = %v, want not found", err)
	}
}

func TestAPhraseWhoseLinesChangedIsOnlyItsText(t *testing.T) {
	t.Parallel()

	repo := &fakePins{stored: []StoredPhrase{{ID: 1, SongID: 1, FirstLine: 0, FirstChar: 0, LastLine: 0,
		EndChar: 2, Text: "月が", Lines: pinLines()[:1]}}}
	got, err := AllPhrases(t.Context(), repo, dict, 3, time.Now())
	if err != nil {
		t.Fatalf("AllPhrases: %v", err)
	}
	want := []PhraseLine{{Position: 0, Ruby: []RubyPart{{Text: "月が"}}}}
	if got.Goal != 3 || len(got.Phrases) != 1 || !reflect.DeepEqual(got.Phrases[0].Lines, want) ||
		len(got.Phrases[0].Words) != 0 {
		t.Errorf("AllPhrases = %+v, want only its text, %+v", got, want)
	}
}

func TestPhrasesWithoutTheDictionaryHaveWordsWithoutMeanings(t *testing.T) {
	t.Parallel()

	repo := &fakePins{lines: pinLines()}
	got, err := Pin(t.Context(), repo, fakeDict{err: ErrNoMeanings},
		PinRequest{SongID: 1, FirstLine: 0, FirstChar: 0, LastLine: 0, EndChar: 5}, 3, time.Now())
	if err != nil {
		t.Fatalf("Pin: %v", err)
	}
	if len(got.Words) != 1 || got.Words[0].Meaning != "" {
		t.Errorf("words = %+v, want 光る with no meaning", got.Words)
	}
}

func TestCountPinsCountsThoseDue(t *testing.T) {
	t.Parallel()

	now := time.Now()
	repo := &fakePins{stored: []StoredPhrase{
		{Progress: Progress{}},
		{Progress: Progress{Streak: 3, Right: 3, ReviewedAt: now.Add(-time.Hour)}},
		{Progress: Progress{Streak: 3, Right: 3, ReviewedAt: now.Add(-48 * time.Hour)}},
	}}
	got, err := CountPins(t.Context(), repo, 3, now)
	if err != nil {
		t.Fatalf("CountPins: %v", err)
	}
	if want := (PinCount{Pinned: 3, Due: 2}); got != want {
		t.Errorf("CountPins = %+v, want %+v: the new one and the one learned two days ago", got, want)
	}
}

func TestUnpinKeepsThePhraseAnHourForUndo(t *testing.T) {
	t.Parallel()

	repo := &fakePins{}
	now := time.UnixMilli(10_000_000)
	if err := Unpin(t.Context(), repo, 4, now); err != nil {
		t.Fatalf("Unpin: %v", err)
	}
	want := []unpinCall{{id: 4, at: now, purge: now.Add(-time.Hour)}}
	if !reflect.DeepEqual(repo.unpinned, want) {
		t.Errorf("unpinned %+v, want %+v", repo.unpinned, want)
	}
}

func TestRepinReturnsThePhraseAsTheAppShowsIt(t *testing.T) {
	t.Parallel()

	repo := &fakePins{lines: pinLines()}
	pinned, err := Pin(t.Context(), repo, dict, PinRequest{SongID: 1, FirstLine: 0, LastLine: 0, EndChar: 5},
		3, time.Now())
	if err != nil {
		t.Fatalf("Pin: %v", err)
	}
	got, err := Repin(t.Context(), repo, dict, pinned.ID, 3, time.Now())
	if err != nil {
		t.Fatalf("Repin: %v", err)
	}
	if got.ID != pinned.ID || got.Text != "星が光った" || len(got.Lines) != 1 {
		t.Errorf("Repin = %+v, want the phrase pinned", got)
	}
	if _, err := Repin(t.Context(), repo, dict, 99, 3, time.Now()); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("Repin(99) = %v, want not found", err)
	}
	var invalid *fault.InvalidError
	if _, err := Repin(t.Context(), repo, dict, 0, 3, time.Now()); !errors.As(err, &invalid) {
		t.Errorf("Repin(0) = %v, want invalid id", err)
	}
}

func TestSetNoteTrimsAndRefusesNoPhrase(t *testing.T) {
	t.Parallel()

	repo := &fakePins{}
	if err := SetNote(t.Context(), repo, 4, " under the stars "); err != nil {
		t.Fatalf("SetNote: %v", err)
	}
	if repo.notes[4] != "under the stars" {
		t.Errorf("note = %q, want it trimmed", repo.notes[4])
	}
	var invalid *fault.InvalidError
	if err := SetNote(t.Context(), repo, 0, "x"); !errors.As(err, &invalid) {
		t.Errorf("SetNote(0) = %v, want invalid id", err)
	}
	if err := Unpin(t.Context(), repo, -1, time.Now()); !errors.As(err, &invalid) {
		t.Errorf("Unpin(-1) = %v, want invalid id", err)
	}
	if _, err := AnswerPhrase(t.Context(), repo, &fakeDays{}, 0, true, 3, time.Now()); !errors.As(err, &invalid) {
		t.Errorf("AnswerPhrase(0) = %v, want invalid id", err)
	}
}
