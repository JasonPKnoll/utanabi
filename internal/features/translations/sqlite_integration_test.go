//go:build integration

package translations

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/redact"
	"github.com/JasonPKnoll/utanabi/internal/common/secretbox"
	"github.com/JasonPKnoll/utanabi/internal/identity"
	"github.com/JasonPKnoll/utanabi/internal/store"
	"github.com/JasonPKnoll/utanabi/internal/store/storetest"
)

// twoUsers is a repository in server mode with two users: song 10 is in both libraries, and song 11 only in hana's.
func twoUsers(t *testing.T) (*SQLite, context.Context, context.Context) {
	t.Helper()
	db := storetest.New(t)
	if err := db.Migrate(t.Context(), store.Migrations()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	_, err := db.Querier().ExecContext(t.Context(), `
		INSERT INTO users (id, handle, name, created_at) VALUES (1, randomblob(32), 'hana', 1), (2, randomblob(32), 'kaze', 1);
		INSERT INTO songs (id, title, artist, source, source_ref, created_at, updated_at)
			VALUES (10, 'Test song', 'Test artist', 'user', NULL, 1, 1), (11, 'Another', 'Test artist', 'user', NULL, 1, 1);
		INSERT INTO lyric_lines (id, song_id, position, stanza, text) VALUES
			(100, 10, 0, 0, '空が青い'), (101, 10, 1, 0, '海へ行こう'), (110, 11, 0, 0, '雨が降る');
		INSERT INTO library_songs (owner, song_id, added_at) VALUES (1, 10, 1), (2, 10, 1), (1, 11, 1);`)
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	box, err := secretbox.New([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatalf("secretbox: %v", err)
	}
	hana := identity.Into(t.Context(), identity.User{ID: 1, Name: "hana"})
	kaze := identity.Into(t.Context(), identity.User{ID: 2, Name: "kaze"})
	return NewSQLite(db, identity.Accounts(), box), hana, kaze
}

func TestSQLiteSongLinesAreTheOwnersSongs(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	got, err := repo.SongLines(hana, 10)
	want := []Line{{ID: 100, Position: 0, Text: "空が青い"}, {ID: 101, Position: 1, Text: "海へ行こう"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("SongLines = %+v, %v, want %+v", got, err, want)
	}
	if _, err := repo.SongLines(kaze, 11); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("kaze reading hana's song: %v, want not found", err)
	}
}

func TestSQLiteKeepsASongsEnglishAndReplacesItWhenTranslatedAgain(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	empty, err := repo.SongEnglish(hana, 10)
	if err != nil || len(empty.Lines) != 0 {
		t.Fatalf("SongEnglish before = %+v, %v, want no lines", empty, err)
	}
	err = repo.SaveEnglish(hana, "model-a", []Saved{
		{LineID: 100, English: English{Natural: "The sky is blue", Literal: "sky blue"}},
		{LineID: 101, English: English{Natural: "Let's go to the sea"}},
	}, time.UnixMilli(1000))
	if err != nil {
		t.Fatalf("SaveEnglish: %v", err)
	}
	want := SongEnglish{SongID: 10, Model: "model-a", Lines: []LineEnglish{
		{Position: 0, English: English{Natural: "The sky is blue", Literal: "sky blue"}},
		{Position: 1, English: English{Natural: "Let's go to the sea"}},
	}}
	// The song is shared, and so is its English: kaze has it too.
	for _, ctx := range []context.Context{hana, kaze} {
		if got, err := repo.SongEnglish(ctx, 10); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("SongEnglish = %+v, %v, want %+v", got, err, want)
		}
	}
	err = repo.SaveEnglish(kaze, "model-b", []Saved{{LineID: 100, English: English{Natural: "Blue sky"}}},
		time.UnixMilli(2000))
	if err != nil {
		t.Fatalf("SaveEnglish again: %v", err)
	}
	got, err := repo.SongEnglish(hana, 10)
	if err != nil || got.Lines[0].English != (English{Natural: "Blue sky"}) {
		t.Errorf("after translating again: %+v, %v, want line 0 replaced with no literal", got, err)
	}
}

func TestSQLiteRefusesEnglishForALineOfSomeoneElsesSong(t *testing.T) {
	t.Parallel()

	repo, _, kaze := twoUsers(t)
	err := repo.SaveEnglish(kaze, "m", []Saved{{LineID: 110, English: English{Natural: "It rains"}}}, time.UnixMilli(1))
	if !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("err = %v, want not found", err)
	}
	if _, err := repo.SongEnglish(kaze, 11); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("SongEnglish of hana's song as kaze: %v, want not found", err)
	}
}

func TestSQLiteKeepsTheSettingsAndTheKeySealed(t *testing.T) {
	t.Parallel()

	repo, hana, _ := twoUsers(t)
	if got, err := repo.Settings(hana); err != nil || got.Engine != EngineOff {
		t.Fatalf("Settings with none = %+v, %v, want off", got, err)
	}
	server := Settings{Engine: EngineServer, URL: "http://localhost:11434/v1", Model: "qwen", Mode: ModeSong,
		Key: redact.New("sk-secret")}
	if err := repo.SaveSettings(hana, server, false, time.UnixMilli(1)); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
	if got, err := repo.Settings(hana); err != nil || !reflect.DeepEqual(got, server) {
		t.Errorf("Settings = %+v, %v, want %+v", got, err, server)
	}
	var sealed []byte
	if err := repo.db.Querier().QueryRowContext(hana, `SELECT sealed FROM server_secrets WHERE name = ?`, keyName).
		Scan(&sealed); err != nil || string(sealed) == "sk-secret" {
		t.Errorf("stored key = %q, %v, want it sealed", sealed, err)
	}

	moved := Settings{Engine: EngineServer, URL: "http://other/v1", Model: "m", Mode: ModeLine}
	if err := repo.SaveSettings(hana, moved, true, time.UnixMilli(2)); err != nil {
		t.Fatalf("SaveSettings keeping the key: %v", err)
	}
	if got, err := repo.Settings(hana); err != nil || got.Key.Reveal() != "sk-secret" || got.URL != moved.URL {
		t.Errorf("Settings = %+v, %v, want the new server with the old key", got, err)
	}

	if err := repo.SaveSettings(hana, Settings{Engine: EngineLocal}, false, time.UnixMilli(3)); err != nil {
		t.Fatalf("SaveSettings local: %v", err)
	}
	if got, err := repo.Settings(hana); err != nil || !reflect.DeepEqual(got, Settings{Engine: EngineLocal}) {
		t.Errorf("Settings = %+v, %v, want the local model with no server or key", got, err)
	}

	if err := repo.SaveSettings(hana, Settings{Engine: EngineOff}, false, time.UnixMilli(4)); err != nil {
		t.Fatalf("SaveSettings off: %v", err)
	}
	if got, err := repo.Settings(hana); err != nil || got.Engine != EngineOff {
		t.Errorf("Settings = %+v, %v, want off", got, err)
	}
}
