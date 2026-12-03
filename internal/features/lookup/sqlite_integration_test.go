//go:build integration

package lookup

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/common/page"
	"github.com/JasonPKnoll/utanabi/internal/identity"
	"github.com/JasonPKnoll/utanabi/internal/store"
	"github.com/JasonPKnoll/utanabi/internal/store/storetest"
)

// The JMdict entries the fixture's words are: 星 (star), 光る (to shine), and 探す (to search for).
const (
	hoshi  = 1376310
	hikaru = 1272820
	sagasu = 1593670
)

// library is a repository in server mode with two users: hana has songs 10 (Yoru) and 11 (asa), kaze has song 10 and
// song 12 (Hiru), which hana doesn't. Line 100, 星が光る, has 星 and 光る; line 101, 君を探している, has 探している,
// the word 探す conjugated; line 102 is line 100 sung again; song 11's line 110, 星を見る, has 星 too, and so does song
// 12's line 120.
func library(t *testing.T) (*SQLite, *store.DB, context.Context, context.Context) {
	t.Helper()
	db := storetest.New(t)
	if err := db.Migrate(t.Context(), store.Migrations()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	_, err := db.Querier().ExecContext(t.Context(), fmt.Sprintf(`
		INSERT INTO users (id, handle, name, created_at) VALUES (1, randomblob(32), 'hana', 1), (2, randomblob(32), 'kaze', 1);
		INSERT INTO songs (id, title, artist, source, source_ref, created_at, updated_at)
			VALUES (10, 'Yoru', 'YOASOBI', 'lrclib', '1', 1, 1),
			       (11, 'asa', 'Aimer', 'lrclib', '2', 1, 1),
			       (12, 'Hiru', 'Ado', 'lrclib', '3', 1, 1);
		INSERT INTO library_songs (owner, song_id, added_at) VALUES (1, 10, 1), (1, 11, 1), (2, 10, 1), (2, 12, 1);
		INSERT INTO lyric_lines (id, song_id, position, stanza, text) VALUES
			(100, 10, 0, 0, '星が光る'), (101, 10, 1, 0, '君を探している'), (102, 10, 2, 0, '星が光る'),
			(110, 11, 0, 0, '星を見る'), (120, 12, 0, 0, '星が降る');
		INSERT INTO line_tokens (line_id, position, surface, reading) VALUES
			(100, 0, '星', 'ほし'), (100, 1, 'が', NULL), (100, 2, '光る', 'ひかる'),
			(101, 0, '君', 'きみ'), (101, 1, 'を', NULL), (101, 2, '探し', 'さがし'), (101, 3, 'て', NULL), (101, 4, 'いる', NULL),
			(102, 0, '星', 'ほし'), (102, 1, 'が', NULL), (102, 2, '光る', 'ひかる'),
			(110, 0, '星', 'ほし'), (110, 1, 'を', NULL), (110, 2, '見る', 'みる'),
			(120, 0, '星', 'ほし'), (120, 1, 'が', NULL), (120, 2, '降る', 'ふる');
		INSERT INTO line_words (id, line_id, first_token, last_token, kind, lemma, entry_id, sense_index) VALUES
			(1000, 100, 0, 0, 'content', '星', %[1]d, 0),
			(1001, 100, 2, 2, 'content', '光る', %[2]d, 0),
			(1011, 101, 2, 4, 'content', '探す', %[3]d, 0),
			(1020, 102, 0, 0, 'content', '星', %[1]d, 0),
			(1021, 102, 2, 2, 'content', '光る', %[2]d, 0),
			(1100, 110, 0, 0, 'content', '星', %[1]d, 1),
			(1200, 120, 0, 0, 'content', '星', %[1]d, 0);`, hoshi, hikaru, sagasu))
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	hana := identity.Into(t.Context(), identity.User{ID: 1, Name: "hana"})
	kaze := identity.Into(t.Context(), identity.User{ID: 2, Name: "kaze"})
	return NewSQLite(db, identity.Accounts()), db, hana, kaze
}

func query(t *testing.T, id int64, req page.Request) page.Query {
	t.Helper()
	q, err := examples.Parse(req, fmt.Sprint(id))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return q
}

// written is an example as a line, the marked word in brackets and furigana after the kanji: [星(ほし)]が光(ひか)る.
func written(e Example) string {
	var b strings.Builder
	for _, p := range e.Pieces {
		text := p.Text
		if p.Reading != "" {
			text += "(" + p.Reading + ")"
		}
		if p.Mark {
			text = "[" + text + "]"
		}
		b.WriteString(text)
	}
	return fmt.Sprintf("%s:%d %s", e.Title, e.Position, b.String())
}

func writtenAll(p page.Page[Example]) []string {
	out := make([]string, len(p.Items))
	for i, e := range p.Items {
		out[i] = written(e)
	}
	return out
}

func TestSQLiteFindsAWordsLinesInYourSongsOnly(t *testing.T) {
	t.Parallel()

	repo, _, hana, kaze := library(t)
	got, err := repo.Examples(hana, hoshi, query(t, hoshi, page.Request{}))
	if err != nil {
		t.Fatalf("Examples: %v", err)
	}
	// By title, whatever its case (asa before Yoru), and 星が光る once, where it's first sung, though the song sings
	// it twice.
	want := "[asa:0 [星(ほし)]を見(み)る Yoru:0 [星(ほし)]が光(ひか)る]"
	if fmt.Sprint(writtenAll(got)) != want || got.Total != 2 || got.Matched != 2 || got.Next != "" {
		t.Errorf("hana's 星 = %v (total %d, matched %d, next %q), want %s", writtenAll(got), got.Total, got.Matched,
			got.Next, want)
	}
	if got.Items[0].SongID != 11 || got.Items[0].Artist != "Aimer" {
		t.Errorf("first example = %+v, want song 11 by Aimer", got.Items[0])
	}

	got, err = repo.Examples(kaze, hoshi, query(t, hoshi, page.Request{}))
	if err != nil {
		t.Fatalf("Examples: %v", err)
	}
	if want := "[Hiru:0 [星(ほし)]が降(ふ)る Yoru:0 [星(ほし)]が光(ひか)る]"; fmt.Sprint(writtenAll(got)) != want {
		t.Errorf("kaze's 星 = %v, want %s", writtenAll(got), want)
	}
}

func TestSQLiteMarksAConjugatedWordWhole(t *testing.T) {
	t.Parallel()

	repo, _, hana, _ := library(t)
	got, err := repo.Examples(hana, sagasu, query(t, sagasu, page.Request{}))
	if err != nil {
		t.Fatalf("Examples: %v", err)
	}
	if want := "[Yoru:1 君(きみ)を[探(さが)][している]]"; fmt.Sprint(writtenAll(got)) != want {
		t.Errorf("探す = %v, want %s", writtenAll(got), want)
	}
	got, err = repo.Examples(hana, 1, query(t, 1, page.Request{}))
	if err != nil || len(got.Items) != 0 || got.Total != 0 {
		t.Errorf("a word in none of your songs = %v, %v, want none", writtenAll(got), err)
	}
}

func TestSQLitePagesByCursor(t *testing.T) {
	t.Parallel()

	repo, _, hana, _ := library(t)
	first, err := repo.Examples(hana, hoshi, query(t, hoshi, page.Request{Limit: 1}))
	if err != nil {
		t.Fatalf("first page: %v", err)
	}
	if fmt.Sprint(writtenAll(first)) != "[asa:0 [星(ほし)]を見(み)る]" || first.Next == "" || first.Total != 2 {
		t.Fatalf("first page = %v, next %q, total %d", writtenAll(first), first.Next, first.Total)
	}
	second, err := repo.Examples(hana, hoshi, query(t, hoshi, page.Request{Limit: 1, Cursor: first.Next}))
	if err != nil {
		t.Fatalf("second page: %v", err)
	}
	if fmt.Sprint(writtenAll(second)) != "[Yoru:0 [星(ほし)]が光(ひか)る]" || second.Next != "" {
		t.Errorf("second page = %v, next %q", writtenAll(second), second.Next)
	}
}

func TestSQLiteLeavesOutADeletedSong(t *testing.T) {
	t.Parallel()

	repo, db, hana, _ := library(t)
	if _, err := db.Querier().ExecContext(t.Context(),
		`UPDATE library_songs SET deleted_at = 5 WHERE owner = 1 AND song_id = 11`); err != nil {
		t.Fatalf("delete: %v", err)
	}
	got, err := repo.Examples(hana, hoshi, query(t, hoshi, page.Request{}))
	if err != nil || fmt.Sprint(writtenAll(got)) != "[Yoru:0 [星(ほし)]が光(ひか)る]" {
		t.Errorf("Examples = %v, %v, want only song 10's", writtenAll(got), err)
	}
}

func TestSQLiteShowsALineBeingAnalysedAgainWhole(t *testing.T) {
	t.Parallel()

	repo, db, hana, _ := library(t)
	if _, err := db.Querier().ExecContext(t.Context(),
		`UPDATE lyric_lines SET text = '星を見るよ' WHERE id = 110`); err != nil {
		t.Fatalf("change the line: %v", err)
	}
	got, err := repo.Examples(hana, hoshi, query(t, hoshi, page.Request{}))
	if err != nil {
		t.Fatalf("Examples: %v", err)
	}
	if want := "asa:0 星を見るよ"; written(got.Items[0]) != want {
		t.Errorf("changed line = %s, want %s", written(got.Items[0]), want)
	}
}

func TestSQLiteNeedsASignedInUser(t *testing.T) {
	t.Parallel()

	repo, _, _, _ := library(t)
	if _, err := repo.Examples(t.Context(), hoshi, query(t, hoshi, page.Request{})); err == nil {
		t.Errorf("Examples with no one signed in: no error")
	}
}
