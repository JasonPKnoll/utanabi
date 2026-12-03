//go:build integration

package study

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/identity"
	"github.com/JasonPKnoll/utanabi/internal/store"
	"github.com/JasonPKnoll/utanabi/internal/store/storetest"
)

// A song of two lines: 星が光った (光る, entry 1) and 君がいる 光る (君, entry 2, then 光る again), with particles and a
// word that has no dictionary meaning, neither of which is a card.
const fixture = `
INSERT INTO songs (id, title, source, created_at, updated_at) VALUES (1, '星の歌', 'user', 1, 1);
INSERT INTO library_songs (owner, song_id, added_at) VALUES (0, 1, 1);
INSERT INTO lyric_lines (id, song_id, position, stanza, text) VALUES (10, 1, 0, 0, '星が光った'), (11, 1, 1, 0, '君がいる 光る');
INSERT INTO line_tokens (line_id, position, surface, reading) VALUES
    (10, 0, '星', 'ほし'), (10, 1, 'が', 'が'), (10, 2, '光っ', 'ひかっ'), (10, 3, 'た', 'た'),
    (11, 0, '君', 'きみ'), (11, 1, 'が', 'が'), (11, 2, 'いる', 'いる'), (11, 3, ' ', NULL), (11, 4, '光る', 'ひかる');
INSERT INTO line_words (line_id, first_token, last_token, kind, lemma, lemma_reading, entry_id, sense_index, grammar_point_id) VALUES
    (10, 0, 0, 'content', '星', 'ほし', NULL, NULL, NULL),
    (10, 1, 1, 'particle', 'が', 'が', NULL, NULL, 'ga-subject'),
    (10, 2, 3, 'content', '光る', 'ひかる', 1, 0, NULL),
    (11, 0, 0, 'content', '君', 'きみ', 2, 0, NULL),
    (11, 1, 1, 'particle', 'が', 'が', NULL, NULL, 'ga-subject'),
    (11, 4, 4, 'content', '光る', 'ひかる', 1, 0, NULL);
`

func newRepo(t *testing.T) *SQLite {
	t.Helper()
	db := storetest.New(t)
	if err := db.Migrate(t.Context(), store.Migrations()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if _, err := db.Querier().ExecContext(t.Context(), fixture); err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	return NewSQLite(db, identity.OnDevice())
}

func TestSongWordsAreTheMeaningfulWordsInOrder(t *testing.T) {
	t.Parallel()

	title, got, err := newRepo(t).SongWords(t.Context(), 1)
	if err != nil {
		t.Fatalf("SongWords: %v", err)
	}
	if title != "星の歌" {
		t.Errorf("title = %q, want 星の歌", title)
	}
	want := []SongWord{
		{EntryID: 1, Lemma: "光る", LemmaReading: "ひかる", LineID: 10, LineText: "星が光った", WordStart: 2, WordText: "光った"},
		{EntryID: 2, Lemma: "君", LemmaReading: "きみ", LineID: 11, LinePosition: 1, LineText: "君がいる 光る",
			WordStart: 0, WordText: "君"},
		{EntryID: 1, Lemma: "光る", LemmaReading: "ひかる", LineID: 11, LinePosition: 1, LineText: "君がいる 光る",
			WordStart: 5, WordText: "光る"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SongWords\n got  %+v\n want %+v", got, want)
	}
}

func TestSongWordsOfAMissingSong(t *testing.T) {
	t.Parallel()

	if _, _, err := newRepo(t).SongWords(t.Context(), 99); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("SongWords(99) error = %v, want not found", err)
	}
}

func TestWordCardsAreSavedOnceAndKeepTheirProgress(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	_, words, err := repo.SongWords(t.Context(), 1)
	if err != nil {
		t.Fatalf("SongWords: %v", err)
	}
	now := time.UnixMilli(1000)
	first, err := repo.WordCards(t.Context(), words[:2], now)
	if err != nil {
		t.Fatalf("WordCards: %v", err)
	}
	if len(first) != 2 || first[0].Label != "光る" || first[0].LabelReading != "ひかる" || first[1].Label != "君" {
		t.Fatalf("WordCards = %+v, want 光る and 君", first)
	}
	if _, err := repo.RecordAnswer(t.Context(), first[0].ID, true, now, someDay); err != nil {
		t.Fatalf("RecordAnswer: %v", err)
	}

	again, err := repo.WordCards(t.Context(), words, now)
	if err != nil {
		t.Fatalf("WordCards again: %v", err)
	}
	if again[0].ID != first[0].ID || again[2].ID != first[0].ID || again[1].ID != first[1].ID {
		t.Errorf("cards the second time = %+v, want the same cards, 光る both times", again)
	}
	if p := again[0].Progress; !p.ReviewedAt.Equal(now) || p.Streak != 1 || p.Right != 1 {
		t.Errorf("光る progress = %+v, want one right answer, at %v", again[0].Progress, now)
	}
}

func TestRecordAnswerCountsTheStreak(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	_, words, err := repo.SongWords(t.Context(), 1)
	if err != nil {
		t.Fatalf("SongWords: %v", err)
	}
	cards, err := repo.WordCards(t.Context(), words[:1], time.UnixMilli(1))
	if err != nil {
		t.Fatalf("WordCards: %v", err)
	}
	id := cards[0].ID
	answers := []struct {
		right bool
		want  Progress
	}{
		{true, Progress{Streak: 1, Right: 1}},
		{true, Progress{Streak: 2, Right: 2}},
		{false, Progress{Streak: 0, Right: 2, Wrong: 1}},
		{true, Progress{Streak: 1, Right: 3, Wrong: 1}},
	}
	for i, a := range answers {
		at := time.UnixMilli(int64(10 + i))
		got, err := repo.RecordAnswer(t.Context(), id, a.right, at, someDay)
		if err != nil {
			t.Fatalf("RecordAnswer %d: %v", i, err)
		}
		if !got.ReviewedAt.Equal(at) {
			t.Errorf("after answer %d: reviewed at %v, want %v", i, got.ReviewedAt, at)
		}
		got.ReviewedAt = time.Time{}
		if got != a.want {
			t.Errorf("after answer %d (%v): %+v, want %+v", i, a.right, got, a.want)
		}
	}
	if _, err := repo.RecordAnswer(t.Context(), 9999, true, time.UnixMilli(1), someDay); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("RecordAnswer(missing card) error = %v, want not found", err)
	}
}

func TestCardsAndProgressAreEachUsersOwn(t *testing.T) {
	t.Parallel()

	db := storetest.New(t)
	if err := db.Migrate(t.Context(), store.Migrations()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if _, err := db.Querier().ExecContext(t.Context(), fixture+`
		INSERT INTO users (id, handle, name, created_at) VALUES (1, randomblob(32), 'hana', 1), (2, randomblob(32), 'kaze', 1);
		INSERT INTO library_songs (owner, song_id, added_at) VALUES (1, 1, 1), (2, 1, 1);`); err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	repo := NewSQLite(db, identity.Accounts())
	hana := identity.Into(t.Context(), identity.User{ID: 1, Name: "hana"})
	kaze := identity.Into(t.Context(), identity.User{ID: 2, Name: "kaze"})

	_, words, err := repo.SongWords(hana, 1)
	if err != nil {
		t.Fatalf("SongWords: %v", err)
	}
	hanas, err := repo.WordCards(hana, words[:1], time.UnixMilli(1))
	if err != nil {
		t.Fatalf("WordCards hana: %v", err)
	}
	if _, err := repo.RecordAnswer(hana, hanas[0].ID, true, time.UnixMilli(2), someDay); err != nil {
		t.Fatalf("RecordAnswer: %v", err)
	}
	kazes, err := repo.WordCards(kaze, words[:1], time.UnixMilli(1))
	if err != nil {
		t.Fatalf("WordCards kaze: %v", err)
	}
	if kazes[0].ID == hanas[0].ID || kazes[0].Progress != (Progress{}) {
		t.Errorf("kaze's card = %+v, want a card of his own with no progress", kazes[0])
	}
	if _, err := repo.RecordAnswer(kaze, hanas[0].ID, false, time.UnixMilli(3), someDay); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("kaze answering hana's card: %v, want not found", err)
	}
	if _, _, err := repo.SongWords(t.Context(), 1); !errors.Is(err, fault.ErrUnauthorized) {
		t.Errorf("SongWords with no one signed in: %v, want unauthorized", err)
	}
}

func TestSongWordsOfASongInSomeoneElsesLibrary(t *testing.T) {
	t.Parallel()

	db := storetest.New(t)
	if err := db.Migrate(t.Context(), store.Migrations()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if _, err := db.Querier().ExecContext(t.Context(), fixture+`
		INSERT INTO users (id, handle, name, created_at) VALUES (1, randomblob(32), 'hana', 1);`); err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	hana := identity.Into(t.Context(), identity.User{ID: 1, Name: "hana"})
	if _, _, err := NewSQLite(db, identity.Accounts()).SongWords(hana, 1); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("hana reading the device's song: %v, want not found", err)
	}
}

func TestSongLinesHasTheLinesAndParts(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	if _, err := repo.db.Querier().ExecContext(t.Context(), `
		INSERT INTO song_sections (song_id, position, kind, number, first_line, last_line, again)
		VALUES (1, 0, 'verse', 1, 0, 0, 0), (1, 1, 'pre_chorus', 0, 1, 1, 0)`); err != nil {
		t.Fatalf("insert sections: %v", err)
	}
	title, lines, sections, err := repo.SongLines(t.Context(), 1)
	if err != nil {
		t.Fatalf("SongLines: %v", err)
	}
	wantLines := []PathLine{{ID: 10, Position: 0, Text: "星が光った"}, {ID: 11, Position: 1, Text: "君がいる 光る"}}
	wantSections := []PathSection{
		{Kind: "verse", Label: "Verse 1", FirstLine: 0, LastLine: 0},
		{Kind: "pre_chorus", Label: "Pre-chorus", FirstLine: 1, LastLine: 1},
	}
	if title != "星の歌" || !reflect.DeepEqual(lines, wantLines) || !reflect.DeepEqual(sections, wantSections) {
		t.Errorf("SongLines = %q, %+v, %+v", title, lines, sections)
	}
	if _, _, _, err := repo.SongLines(t.Context(), 99); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("a missing song: %v, want not found", err)
	}
}

func TestLineCardsAreSavedOnceAndKeepTheirProgress(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	now := time.Unix(1000, 0)
	refs := []LineRef{{LineID: 10, Label: "星が光った"}, {LineID: 11, Label: "君がいる 光る"}}
	first, err := repo.LineCards(t.Context(), refs, now)
	if err != nil {
		t.Fatalf("LineCards: %v", err)
	}
	if len(first) != 2 || first[0].ID == first[1].ID {
		t.Fatalf("LineCards = %+v, want two cards", first)
	}
	if _, err := repo.RecordAnswer(t.Context(), first[0].ID, true, now, someDay); err != nil {
		t.Fatalf("RecordAnswer: %v", err)
	}
	again, err := repo.LineCards(t.Context(), refs, now)
	if err != nil {
		t.Fatalf("LineCards again: %v", err)
	}
	if again[0].ID != first[0].ID || again[0].Progress.Streak != 1 || again[1].Progress.Streak != 0 {
		t.Errorf("LineCards again = %+v, want the same cards, the first with its right answer", again)
	}
}

func TestPinnedPhrasesAreKeptWithTheirLinesAndProgress(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	ctx := t.Context()
	if _, err := repo.db.Querier().ExecContext(ctx, `
		INSERT INTO line_translations (line_id, lang, style, origin, model, text, created_at)
			VALUES (10, 'en', 'natural', 'ai', 'lfm2', 'A star shone', 1);
		INSERT INTO line_translations (line_id, lang, style, origin, text, created_at)
			VALUES (10, 'en', 'natural', 'user', 'The star shone', 1)`); err != nil {
		t.Fatalf("insert translations: %v", err)
	}

	lines, err := repo.SpanLines(ctx, 1, 0, 1)
	if err != nil {
		t.Fatalf("SpanLines: %v", err)
	}
	if len(lines) != 2 || lines[0].English != "The star shone" || len(lines[0].Tokens) != 4 ||
		len(lines[0].Words) != 1 || len(lines[1].Words) != 2 || lines[1].English != "" {
		t.Fatalf("SpanLines = %+v, want both lines with tokens, the meaningful words, and your English first", lines)
	}
	if _, err := repo.SpanLines(ctx, 2, 0, 1); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("SpanLines of a song not in the library = %v, want not found", err)
	}

	now := time.UnixMilli(5000)
	p := NewPhrase{SongID: 1, FirstLine: 0, FirstChar: 0, LastLine: 1, EndChar: 4, Text: "星が光った / 君がいる",
		Note: "a note"}
	id, err := repo.SavePhrase(ctx, p, now)
	if err != nil {
		t.Fatalf("SavePhrase: %v", err)
	}
	p.Note = ""
	again, err := repo.SavePhrase(ctx, p, now.Add(time.Second))
	if err != nil || again != id {
		t.Fatalf("SavePhrase again = %d, %v, want the same phrase %d", again, err, id)
	}
	other, err := repo.SavePhrase(ctx, NewPhrase{SongID: 1, FirstLine: 1, FirstChar: 0, LastLine: 1, EndChar: 1,
		Text: "君"}, now.Add(2*time.Second))
	if err != nil {
		t.Fatalf("SavePhrase other: %v", err)
	}

	got, err := repo.Phrases(ctx, 1)
	if err != nil {
		t.Fatalf("Phrases: %v", err)
	}
	if len(got) != 2 || got[0].ID != other || got[1].ID != id {
		t.Fatalf("Phrases = %+v, want the newest first", got)
	}
	if got[1].Note != "a note" || got[1].Title != "星の歌" || len(got[1].Lines) != 2 {
		t.Errorf("phrase = %+v, want its note kept, its song, and its two lines", got[1])
	}
	if all, err := repo.Phrases(ctx, 0); err != nil || len(all) != 2 {
		t.Errorf("Phrases(0) = %d, %v, want both", len(all), err)
	}

	if err := repo.SetPhraseNote(ctx, id, "new note"); err != nil {
		t.Fatalf("SetPhraseNote: %v", err)
	}
	if err := repo.SetPhraseNote(ctx, 999, "x"); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("SetPhraseNote(999) = %v, want not found", err)
	}
	progress, err := repo.AnswerPhrase(ctx, id, true, now, someDay)
	if err != nil {
		t.Fatalf("AnswerPhrase: %v", err)
	}
	if progress.Streak != 1 || progress.Right != 1 || !progress.ReviewedAt.Equal(now) {
		t.Errorf("progress = %+v, want one right", progress)
	}
	if progress, err = repo.AnswerPhrase(ctx, id, false, now, someDay); err != nil || progress.Streak != 0 || progress.Wrong != 1 {
		t.Errorf("progress = %+v, %v, want the streak ended", progress, err)
	}
	if _, err := repo.AnswerPhrase(ctx, 999, true, now, someDay); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("AnswerPhrase(999) = %v, want not found", err)
	}
	all, err := repo.PhraseProgress(ctx)
	if err != nil || len(all) != 2 {
		t.Fatalf("PhraseProgress = %+v, %v, want two", all, err)
	}

	later := now.Add(time.Minute)
	purge := later.Add(-time.Hour)
	if err := repo.Unpin(ctx, other, later, purge); err != nil {
		t.Fatalf("Unpin: %v", err)
	}
	if err := repo.Unpin(ctx, other, later, purge); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("Unpin again = %v, want not found", err)
	}
	if got, err = repo.Phrases(ctx, 1); err != nil || len(got) != 1 || got[0].Note != "new note" {
		t.Errorf("Phrases after Unpin = %+v, %v, want the one with the new note", got, err)
	}

	// An unpinned phrase is kept a while, out of sight: its note, its progress, and its answers can't change.
	if err := repo.Unpin(ctx, id, later, purge); err != nil {
		t.Fatalf("Unpin: %v", err)
	}
	if all, err := repo.PhraseProgress(ctx); err != nil || len(all) != 0 {
		t.Errorf("PhraseProgress after Unpin = %+v, %v, want none", all, err)
	}
	if err := repo.SetPhraseNote(ctx, id, "x"); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("SetPhraseNote of an unpinned phrase = %v, want not found", err)
	}
	if _, err := repo.AnswerPhrase(ctx, id, true, now, someDay); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("AnswerPhrase of an unpinned phrase = %v, want not found", err)
	}

	// Undo brings it back as it was.
	song, err := repo.Repin(ctx, id)
	if err != nil || song != 1 {
		t.Fatalf("Repin = %d, %v, want song 1", song, err)
	}
	if _, err := repo.Repin(ctx, id); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("Repin of a pinned phrase = %v, want not found", err)
	}
	if got, err = repo.Phrases(ctx, 1); err != nil || len(got) != 1 || got[0].ID != id || got[0].Note != "new note" ||
		got[0].Progress.Wrong != 1 {
		t.Errorf("Phrases after Repin = %+v, %v, want it back with its note and progress", got, err)
	}

	// Pinning the same place again brings an unpinned phrase back too.
	back, err := repo.SavePhrase(ctx, NewPhrase{SongID: 1, FirstLine: 1, FirstChar: 0, LastLine: 1, EndChar: 1,
		Text: "君"}, later)
	if err != nil || back != other {
		t.Fatalf("SavePhrase of an unpinned place = %d, %v, want %d back", back, err, other)
	}
	if all, err := repo.Phrases(ctx, 1); err != nil || len(all) != 2 {
		t.Errorf("Phrases after pinning it again = %d, %v, want both", len(all), err)
	}

	// An hour on, the next unpin lets it go for good.
	if err := repo.Unpin(ctx, other, later, purge); err != nil {
		t.Fatalf("Unpin other again: %v", err)
	}
	hourOn := later.Add(time.Hour + time.Minute)
	if err := repo.Unpin(ctx, id, hourOn, hourOn.Add(-time.Hour)); err != nil {
		t.Fatalf("Unpin an hour on: %v", err)
	}
	if _, err := repo.Repin(ctx, other); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("Repin after an hour = %v, want not found", err)
	}
	if _, err := repo.Repin(ctx, id); err != nil {
		t.Errorf("Repin of the one just unpinned = %v, want it back", err)
	}
}

func TestPinnedPhrasesAreTheirOwnersOnly(t *testing.T) {
	t.Parallel()

	db := storetest.New(t)
	if err := db.Migrate(t.Context(), store.Migrations()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if _, err := db.Querier().ExecContext(t.Context(), fixture+`
		INSERT INTO users (id, handle, name, created_at) VALUES (1, randomblob(32), 'hana', 1), (2, randomblob(32), 'kaze', 1);
		INSERT INTO library_songs (owner, song_id, added_at) VALUES (1, 1, 1);`); err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	repo := NewSQLite(db, identity.Accounts())
	hana := identity.Into(t.Context(), identity.User{ID: 1, Name: "hana"})
	kaze := identity.Into(t.Context(), identity.User{ID: 2, Name: "kaze"})

	id, err := repo.SavePhrase(hana, NewPhrase{SongID: 1, FirstLine: 0, LastLine: 0, EndChar: 1, Text: "星"},
		time.UnixMilli(1))
	if err != nil {
		t.Fatalf("SavePhrase: %v", err)
	}
	if list, err := repo.Phrases(kaze, 0); err != nil || len(list) != 0 {
		t.Errorf("another owner's Phrases = %+v, %v, want none", list, err)
	}
	if err := repo.Unpin(kaze, id, time.UnixMilli(2), time.UnixMilli(1)); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("another owner's Unpin = %v, want not found", err)
	}
	if err := repo.Unpin(hana, id, time.UnixMilli(2), time.UnixMilli(1)); err != nil {
		t.Fatalf("Unpin: %v", err)
	}
	if _, err := repo.Repin(kaze, id); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("another owner's Repin = %v, want not found", err)
	}
	if _, err := repo.Repin(hana, id); err != nil {
		t.Fatalf("Repin: %v", err)
	}
	if _, err := repo.AnswerPhrase(kaze, id, true, time.UnixMilli(1), someDay); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("another owner's AnswerPhrase = %v, want not found", err)
	}
	if _, err := repo.SavePhrase(kaze, NewPhrase{SongID: 1, LastLine: 0, EndChar: 1, Text: "星"},
		time.UnixMilli(1)); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("pinning from a song not in their library = %v, want not found", err)
	}
	if _, err := repo.SpanLines(kaze, 1, 0, 0); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("SpanLines of a song not in their library = %v, want not found", err)
	}

	// Letting the song go from the library takes its pins with it.
	if _, err := db.Querier().ExecContext(t.Context(), `DELETE FROM library_songs WHERE owner = 1`); err != nil {
		t.Fatalf("delete library song: %v", err)
	}
	var n int
	if err := db.Querier().QueryRowContext(t.Context(), `SELECT count(*) FROM pinned_phrases`).Scan(&n); err != nil || n != 0 {
		t.Errorf("pins left after the song left the library = %d, %v, want 0", n, err)
	}
}

func TestLibraryProgressCountsEachSongsMeaningsAndThoseLearned(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	ctx := t.Context()
	now := time.UnixMilli(1000)
	_, words, err := repo.SongWords(ctx, 1)
	if err != nil {
		t.Fatalf("SongWords: %v", err)
	}
	cards, err := repo.WordCards(ctx, firstOfEach(words), now)
	if err != nil {
		t.Fatalf("WordCards: %v", err)
	}
	// 光る learned (three right), 君 started (one right).
	for i := 0; i < 3; i++ {
		if _, err := repo.RecordAnswer(ctx, cards[0].ID, true, now, someDay); err != nil {
			t.Fatalf("RecordAnswer: %v", err)
		}
	}
	if _, err := repo.RecordAnswer(ctx, cards[1].ID, true, now, someDay); err != nil {
		t.Fatalf("RecordAnswer: %v", err)
	}
	got, err := repo.LibraryProgress(ctx, 3)
	if err != nil {
		t.Fatalf("LibraryProgress: %v", err)
	}
	// 光る is sung twice but is one meaning; 星 has no meaning, and the particles aren't words.
	want := []SongProgress{{SongID: 1, Words: 2, WordsLearned: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("LibraryProgress = %+v, want %+v", got, want)
	}
}

func TestASongDeletedFromTheLibraryIsHiddenFromStudy(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	ctx := t.Context()
	if _, err := repo.SavePhrase(ctx, NewPhrase{SongID: 1, LastLine: 0, EndChar: 1, Text: "星"},
		time.UnixMilli(1)); err != nil {
		t.Fatalf("SavePhrase: %v", err)
	}
	if _, err := repo.db.Querier().ExecContext(ctx, `UPDATE library_songs SET deleted_at = 5 WHERE song_id = 1`); err != nil {
		t.Fatal(err)
	}
	if _, _, err := repo.SongWords(ctx, 1); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("SongWords = %v, want not found", err)
	}
	if _, _, _, err := repo.SongLines(ctx, 1); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("SongLines = %v, want not found", err)
	}
	if _, err := repo.SpanLines(ctx, 1, 0, 0); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("SpanLines = %v, want not found", err)
	}
	if list, err := repo.Phrases(ctx, 0); err != nil || len(list) != 0 {
		t.Errorf("Phrases = %+v, %v; want none", list, err)
	}
	if list, err := repo.PhraseProgress(ctx); err != nil || len(list) != 0 {
		t.Errorf("PhraseProgress = %+v, %v; want none", list, err)
	}
	if list, err := repo.LibraryProgress(ctx, 3); err != nil || len(list) != 0 {
		t.Errorf("LibraryProgress = %+v, %v; want none", list, err)
	}
	if _, err := repo.SavePhrase(ctx, NewPhrase{SongID: 1, LastLine: 0, EndChar: 2, Text: "星が"},
		time.UnixMilli(1)); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("pinning from a deleted song = %v, want not found", err)
	}

	if _, err := repo.db.Querier().ExecContext(ctx, `UPDATE library_songs SET deleted_at = NULL WHERE song_id = 1`); err != nil {
		t.Fatal(err)
	}
	if list, err := repo.Phrases(ctx, 0); err != nil || len(list) != 1 {
		t.Errorf("Phrases after Undo = %+v, %v; want the pin back", list, err)
	}
}
