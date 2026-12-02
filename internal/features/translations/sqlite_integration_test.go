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

func TestSQLiteKeepsAServiceForEveryone(t *testing.T) {
	t.Parallel()

	repo, hana, _ := twoUsers(t)
	set := Settings{Engine: EngineService, Service: ServiceDeepL, Key: redact.New("k-shared:fx")}
	if err := repo.SaveSettings(hana, set, false, time.UnixMilli(1000)); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
	got, err := repo.Settings(hana)
	if err != nil || !reflect.DeepEqual(got, set) {
		t.Errorf("Settings = %+v, %v, want %+v", got, err, set)
	}
	// Choosing another of its models keeps the key.
	set = Settings{Engine: EngineService, Service: ServiceOpenAI, Model: "gpt-test"}
	if err := repo.SaveSettings(hana, set, true, time.UnixMilli(2000)); err != nil {
		t.Fatalf("SaveSettings keeping the key: %v", err)
	}
	got, err = repo.Settings(hana)
	set.Key = redact.New("k-shared:fx")
	if err != nil || !reflect.DeepEqual(got, set) {
		t.Errorf("Settings = %+v, %v, want %+v", got, err, set)
	}
}

func TestSQLiteKeepsEachOwnersOwnServiceForThemAlone(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	none, err := repo.Own(hana)
	if err != nil || none.Engine != EngineOff {
		t.Fatalf("Own before = %+v, %v, want none", none, err)
	}
	mine := Settings{Engine: EngineService, Service: ServiceAnthropic, Model: "claude-test", Key: redact.New("sk-hana")}
	if err := repo.SaveOwn(hana, mine, false, time.UnixMilli(1000)); err != nil {
		t.Fatalf("SaveOwn: %v", err)
	}
	if got, err := repo.Own(hana); err != nil || !reflect.DeepEqual(got, mine) {
		t.Errorf("hana's own = %+v, %v, want %+v", got, err, mine)
	}
	if got, err := repo.Own(kaze); err != nil || got.Engine != EngineOff {
		t.Errorf("kaze's own = %+v, %v, want none: hana's is hers alone", got, err)
	}
	// Another model, keeping the key.
	mine.Model = "claude-other"
	if err := repo.SaveOwn(hana, Settings{Engine: EngineService, Service: ServiceAnthropic, Model: "claude-other"}, true,
		time.UnixMilli(2000)); err != nil {
		t.Fatalf("SaveOwn keeping the key: %v", err)
	}
	if got, err := repo.Own(hana); err != nil || !reflect.DeepEqual(got, mine) {
		t.Errorf("hana's own = %+v, %v, want %+v", got, err, mine)
	}
	// Keeping a key there isn't is refused.
	err = repo.SaveOwn(kaze, Settings{Engine: EngineService, Service: ServiceDeepL}, true, time.UnixMilli(2000))
	var invalid *fault.InvalidError
	if !errors.As(err, &invalid) || invalid.Field != "key" {
		t.Errorf("kaze keeping no key: %v, want invalid key", err)
	}
	if err := repo.ForgetOwn(hana); err != nil {
		t.Fatalf("ForgetOwn: %v", err)
	}
	if got, err := repo.Own(hana); err != nil || got.Engine != EngineOff {
		t.Errorf("hana's own after forgetting = %+v, %v, want none", got, err)
	}
}

func TestSQLiteAnOwnersSealedKeyDoesntOpenForAnotherOwner(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	if err := repo.SaveOwn(hana, Settings{Engine: EngineService, Service: ServiceDeepL, Key: redact.New("sk-hana")}, false,
		time.UnixMilli(1000)); err != nil {
		t.Fatalf("SaveOwn: %v", err)
	}
	// Someone with the database copies hana's sealed key into kaze's row.
	if _, err := repo.db.Querier().ExecContext(t.Context(), `
		INSERT INTO own_translation (owner, service, sealed_key, updated_at)
		SELECT 2, service, sealed_key, updated_at FROM own_translation WHERE owner = 1`); err != nil {
		t.Fatalf("copy: %v", err)
	}
	got, err := repo.Own(kaze)
	if err != nil || !got.Key.IsZero() {
		t.Errorf("kaze's own = %+v, %v, want no key that opens", got, err)
	}
}

func TestSQLiteHidesASongDeletedFromTheLibrary(t *testing.T) {
	t.Parallel()

	repo, hana, kaze := twoUsers(t)
	if _, err := repo.db.Querier().ExecContext(t.Context(),
		`UPDATE library_songs SET deleted_at = 5 WHERE owner = 1 AND song_id = 10`); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SongLines(hana, 10); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("hana reading the song she deleted: %v, want not found", err)
	}
	if _, err := repo.SongLines(kaze, 10); err != nil {
		t.Errorf("kaze reading his own copy: %v", err)
	}
}
