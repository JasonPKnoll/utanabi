//go:build integration

package store_test

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/JasonPKnoll/utanabi/internal/common/morph"
	"github.com/JasonPKnoll/utanabi/internal/store"
	"github.com/JasonPKnoll/utanabi/internal/store/storetest"
)

// fixture is one user song and one online song, with the line 君の声を探している fully analysed: tokens, words with
// meanings and grammar, two conjugation steps, your natural English translation and an AI literal one, and one card
// of each kind.
const fixture = `
INSERT INTO songs (id, title, artist, source, created_at, updated_at) VALUES (1, '星の歌', 'Demo Artist', 'user', 1, 1);
INSERT INTO songs (id, title, source, source_ref, created_at, updated_at) VALUES (2, 'Online song', 'lrclib', '123', 1, 1);
INSERT INTO lyric_lines (id, song_id, position, stanza, text) VALUES
    (10, 1, 0, 0, '君の声を探している'),
    (11, 1, 1, 0, '夜の空に星が光る');
INSERT INTO line_tokens (line_id, position, surface, reading) VALUES
    (10, 0, '君', 'きみ'), (10, 1, 'の', 'の'), (10, 2, '声', 'こえ'), (10, 3, 'を', 'を'),
    (10, 4, '探し', 'さがし'), (10, 5, 'て', 'て'), (10, 6, 'いる', 'いる');
INSERT INTO line_words (id, line_id, first_token, last_token, kind, lemma, lemma_reading, conj_class, entry_id, sense_index, grammar_point_id) VALUES
    (100, 10, 0, 0, 'content', '君', 'きみ', NULL, 1, 0, NULL),
    (101, 10, 1, 1, 'particle', 'の', 'の', NULL, NULL, NULL, 'no-possession'),
    (102, 10, 2, 2, 'content', '声', 'こえ', NULL, 2, 0, NULL),
    (103, 10, 3, 3, 'particle', 'を', 'を', NULL, NULL, NULL, 'wo-object'),
    (104, 10, 4, 6, 'content', '探す', 'さがす', 'v5s', 3, 0, NULL);
INSERT INTO word_inflections (word_id, step, grammar_point_id) VALUES (104, 0, 'te-form'), (104, 1, 'teiru');
INSERT INTO line_translations (line_id, lang, style, origin, text, created_at) VALUES
    (10, 'en', 'natural', 'user', 'I am searching for your voice', 1);
INSERT INTO line_translations (line_id, lang, style, origin, model, text, created_at) VALUES
    (10, 'en', 'literal', 'ai', 'claude-sonnet-5-5', 'Your voice, I am searching', 1);
INSERT INTO cards (id, kind, entry_id, sense_index, context_line_id, label, label_reading, created_at)
    VALUES (1000, 'word', 3, 0, 10, '探す', 'さがす', 1);
INSERT INTO cards (id, kind, grammar_point_id, context_line_id, label, created_at)
    VALUES (1001, 'grammar', 'teiru', 10, '〜ている', 1);
INSERT INTO cards (id, kind, line_id, label, created_at) VALUES (1002, 'line', 11, '夜の空に星が光る', 1);
INSERT INTO users (id, handle, name, created_at) VALUES (5, randomblob(32), 'kaze', 1);
INSERT INTO passkeys (id, user_id, public_key, attestation_type, transports, sign_count, backup_eligible, backup_state, created_at)
    VALUES (randomblob(16), 5, x'01', 'none', '["internal"]', 0, 1, 1, 1);
INSERT INTO sessions (token_hash, user_id, created_at, expires_at) VALUES (randomblob(32), 5, 1, 2);
INSERT INTO library_songs (owner, song_id, added_at) VALUES (0, 1, 1), (0, 2, 1), (5, 2, 1);
INSERT INTO invites (id, code_hash, created_by, created_at, expires_at) VALUES (1, randomblob(32), 5, 1, 2);
`

func newSchemaDB(t *testing.T) *store.DB {
	t.Helper()
	db := storetest.New(t)
	if err := db.Migrate(t.Context(), store.Migrations()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if _, err := db.Querier().ExecContext(t.Context(), fixture); err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	return db
}

func count(t *testing.T, db *store.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := db.Querier().QueryRowContext(t.Context(), query, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

func TestSchemaSeedsTheLyricSources(t *testing.T) {
	t.Parallel()

	db := newSchemaDB(t)
	if got := count(t, db, `SELECT count(*) FROM lyric_sources WHERE code IN ('user', 'lrclib', 'netease', 'qqmusic')`); got != 4 {
		t.Errorf("lyric sources = %d, want 4", got)
	}
}

func TestSchemaAcceptsGoodRows(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		sql  string
		args []any
	}{
		{name: "a reading with the long vowel mark and an iteration mark",
			sql: `INSERT INTO line_tokens (line_id, position, surface, reading) VALUES (11, 0, 'ラーメン', 'らーめんゞ')`},
		{name: "a token without a reading",
			sql: `INSERT INTO line_tokens (line_id, position, surface) VALUES (11, 0, '、')`},
		{name: "a user's own word card for a meaning the device has a card for too",
			sql: `INSERT INTO cards (kind, owner, entry_id, sense_index, label, created_at) VALUES ('word', 5, 3, 0, '探す', 1)`},
		{name: "a user adding a song the device has",
			sql: `INSERT INTO library_songs (owner, song_id, added_at) VALUES (5, 1, 1)`},
		{name: "a favourite song",
			sql: `UPDATE library_songs SET favourited_at = 5 WHERE owner = 0 AND song_id = 1`},
		{name: "a song played, at a line",
			sql: `UPDATE library_songs SET played_at = 5, played_line = 3 WHERE owner = 0 AND song_id = 1`},
		{name: "a song played, with no line",
			sql: `UPDATE library_songs SET played_at = 5 WHERE owner = 0 AND song_id = 1`},
		{name: "an admin",
			sql: `UPDATE users SET admin = 1 WHERE id = 5`},
		{name: "a user on the beta",
			sql: `UPDATE users SET beta = 1 WHERE id = 5`},
		{name: "a used invite",
			sql: `INSERT INTO invites (code_hash, created_by, created_at, expires_at, used_by, used_at) VALUES (randomblob(32), 5, 1, 9, 5, 3)`},
		{name: "a card's progress",
			sql: `INSERT INTO card_progress (card_id, streak, right_count, wrong_count, reviewed_at) VALUES (1000, 2, 5, 1, 1)`},
		{name: "a Spotify link for a user",
			sql: `INSERT INTO spotify_links (owner, access_token, refresh_token, expires_at, connected_at) VALUES (5, 'a', 'r', 2, 1)`},
		{name: "a song's Spotify track",
			sql: `INSERT INTO spotify_tracks (song_id, track_id, matched_at) VALUES (2, '3sY7Sdc9a5xP0M2YbS0Xx7', 1)`},
		{name: "a Spotify track with its length",
			sql: `INSERT INTO spotify_tracks (song_id, track_id, duration_ms, matched_at) VALUES (2, '3sY7Sdc9a5xP0M2YbS0Xx7', 185500, 1)`},
		{name: "a lyric offset for a user",
			sql: `INSERT INTO lyric_offsets (owner, song_id, offset_ms) VALUES (5, 2, -5500)`},
		{name: "a lyric offset on the device",
			sql: `INSERT INTO lyric_offsets (owner, song_id, offset_ms) VALUES (0, 2, 60000)`},
		{name: "a YouTube video found by search",
			sql: `INSERT INTO youtube_videos (owner, song_id, video_id, title, channel, duration_ms, matched_at) VALUES (5, 2, 'dQw4w9WgXcQ', 'Matsuri', 'Fujii Kaze', 249000, 1)`},
		{name: "a YouTube video pasted on the device, with an offset",
			sql: `INSERT INTO youtube_videos (owner, song_id, video_id, offset_ms, chosen, matched_at) VALUES (0, 2, 'a-b_c1234XY', -900, 1, 1)`},
		{name: "a sealed server secret",
			sql: `INSERT INTO server_secrets (name, sealed, updated_at) VALUES ('youtube_api_key', randomblob(67), 1)`},
		{name: "a sung reading in katakana",
			sql: `INSERT INTO sung_readings (owner, line_id, first_token, last_token, surface, reading) VALUES (5, 10, 2, 2, '声', 'ボイス')`},
		{name: "a sung reading in hiragana over several tokens",
			sql: `INSERT INTO sung_readings (owner, line_id, first_token, last_token, surface, reading) VALUES (0, 10, 4, 6, '探している', 'さがしてる')`},
		{name: "a word time you tapped",
			sql: `INSERT INTO word_times (owner, line_id, at, start_ms, source) VALUES (5, 10, 0, 1500, 'user')`},
		{name: "word times found in the timing database, at a line's first and last characters",
			sql: `INSERT INTO word_times (owner, line_id, at, start_ms, source) VALUES (0, 10, 0, 0, 'amll'), (0, 10, 499, 3600000, 'amll')`},
		{name: "a song's first verse and its chorus",
			sql: `INSERT INTO song_sections (song_id, position, kind, number, first_line, last_line, again) VALUES (1, 0, 'verse', 1, 0, 3, 0), (1, 1, 'chorus', 0, 4, 7, 0), (1, 2, 'chorus', 0, 8, 11, 1)`},
		{name: "the local model translating",
			sql: `INSERT INTO translation_settings (id, engine, updated_at) VALUES (1, 'local', 1)`},
		{name: "a model server translating a song at a time",
			sql: `INSERT INTO translation_settings (id, engine, url, model, mode, updated_at) VALUES (1, 'server', 'http://localhost:11434/v1', 'qwen3', 'song', 1)`},
		{name: "a translation service with its model",
			sql: `INSERT INTO translation_settings (id, engine, service, model, updated_at) VALUES (1, 'service', 'openai', 'gpt-test', 1)`},
		{name: "DeepL translating, which has no model to choose",
			sql: `INSERT INTO translation_settings (id, engine, service, updated_at) VALUES (1, 'service', 'deepl', 1)`},
		{name: "a user's own translation service, with their sealed key",
			sql: `INSERT INTO own_translation (owner, service, model, sealed_key, updated_at) VALUES (5, 'anthropic', 'claude-test', randomblob(40), 1)`},
		{name: "a suspended account",
			sql: `UPDATE users SET suspended_at = 5 WHERE id = 5`},
		{name: "a song turned into Japanese from romaji",
			sql: `UPDATE songs SET from_romaji = 1 WHERE id = 1`},
		{name: "a pre-chorus, a chorus, and its post-chorus",
			sql: `INSERT INTO song_sections (song_id, position, kind, number, first_line, last_line, again) VALUES (1, 0, 'pre_chorus', 0, 0, 1, 0), (1, 1, 'chorus', 0, 2, 5, 0), (1, 2, 'post_chorus', 0, 6, 7, 0)`},
		{name: "a pinned phrase across two lines, with a note",
			sql: `INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text, note, created_at) VALUES (0, 1, 0, 2, 1, 3, '声を探している / 夜の空', 'my words', 1)`},
		{name: "a user's pinned phrase, answered",
			sql: `INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text, streak, right_count, wrong_count, reviewed_at, created_at) VALUES (5, 2, 0, 0, 0, 1, '君', 1, 2, 1, 9, 1)`},
		{name: "a pinned phrase unpinned, kept for Undo",
			sql: `INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text, created_at, unpinned_at) VALUES (0, 1, 0, 0, 0, 1, '夜', 1, 2)`},
		{name: "a token with its part of speech",
			sql: `INSERT INTO line_tokens (line_id, position, surface, reading, pos) VALUES (11, 0, '夜', 'よる', 'noun')`},
		{name: "a token without a part of speech",
			sql: `INSERT INTO line_tokens (line_id, position, surface, reading, pos) VALUES (11, 0, '夜', 'よる', NULL)`},
		{name: "a word in Latin letters without a reading",
			sql: `INSERT INTO line_tokens (line_id, position, surface) VALUES (11, 0, 'love');
			      INSERT INTO line_words (line_id, first_token, last_token, kind, lemma) VALUES (11, 0, 0, 'content', 'love')`},
		{name: "a second song from another source with the same ID",
			sql: `INSERT INTO songs (title, source, source_ref, created_at, updated_at) VALUES ('x', 'netease', '123', 1, 1)`},
		{name: "two user songs, both without a source ID",
			sql: `INSERT INTO songs (title, source, created_at, updated_at) VALUES ('x', 'user', 1, 1)`},
		{name: "a second card for a different meaning of the same word",
			sql: `INSERT INTO cards (kind, entry_id, sense_index, label, created_at) VALUES ('word', 3, 1, '探す', 1)`},
		{name: "a third conjugation step",
			sql: `INSERT INTO word_inflections (word_id, step, grammar_point_id) VALUES (104, 2, 'past')`},
		{name: "a natural AI translation next to your natural one",
			sql: `INSERT INTO line_translations (line_id, lang, style, origin, model, text, created_at) VALUES (10, 'en', 'natural', 'ai', 'claude-sonnet-5-5', 'I keep looking for your voice', 1)`},
		{name: "your literal translation next to the AI's literal one",
			sql: `INSERT INTO line_translations (line_id, lang, style, origin, text, created_at) VALUES (10, 'en', 'literal', 'user', 'Your voice searching', 1)`},
		{name: "a translation from a lyrics source",
			sql: `INSERT INTO line_translations (line_id, lang, style, origin, source, text, created_at) VALUES (10, 'en', 'natural', 'source', 'netease', 'Looking for your voice', 1)`},
		{name: "a recent search on the device and the same one for a user",
			sql: `INSERT INTO recent_searches (owner, query, used_at) VALUES (0, '夜に駆ける', 1), (5, '夜に駆ける', 2)`},
		{name: "a recent search of two hundred characters",
			sql: `INSERT INTO recent_searches (owner, query, used_at) VALUES (5, ?, 1)`, args: []any{strings.Repeat("夜", 200)}},
		{name: "a song a user opened lately, from their library",
			sql: `INSERT INTO recent_songs (owner, song_id, opened_at) VALUES (5, 2, 1)`},
		{name: "study settings for the device and for a user, and one with only a time zone",
			sql: `INSERT INTO study_settings (owner, daily_goal, time_zone) VALUES (0, 30, 'Asia/Tokyo'), (5, NULL, 'America/Argentina/Buenos_Aires')`},
		{name: "a goal of one card, and of five hundred",
			sql: `INSERT INTO study_settings (owner, daily_goal) VALUES (0, 1); UPDATE study_settings SET daily_goal = 500 WHERE owner = 0`},
		{name: "days of cards answered, one met and one not",
			sql: `INSERT INTO study_days (owner, day, answered, met) VALUES (0, '2026-12-01', 30, 1), (5, '2026-12-01', 4, 0)`},
		{name: "reading settings for the device and for a user",
			sql: `INSERT INTO reading_settings (owner, japanese, english, romaji, romaji_style) VALUES (0, 'furigana', 'off', 0, 'macrons'), (5, 'kana', 'words', 1, 'spelled')`},
		{name: "a user's playlist with a song from their library",
			sql: `INSERT INTO playlists (id, owner, name, created_at, updated_at) VALUES (1, 5, 'Drive', 1, 1);
			      INSERT INTO playlist_songs (playlist_id, owner, song_id, position, added_at) VALUES (1, 5, 2, 1024, 1)`},
		{name: "a song deleted from a library a moment ago",
			sql: `UPDATE library_songs SET deleted_at = 5 WHERE owner = 0 AND song_id = 1`},
		{name: "the device's playlist, deleted a moment ago, named in Japanese",
			sql: `INSERT INTO playlists (owner, name, created_at, updated_at, deleted_at) VALUES (0, '夜のドライブ', 1, 2, 3)`},
		{name: "two playlists with one name, each holding the same song",
			sql: `INSERT INTO playlists (id, owner, name, created_at, updated_at) VALUES (1, 5, 'Drive', 1, 1);
			      INSERT INTO playlists (id, owner, name, created_at, updated_at) VALUES (2, 5, 'Drive', 1, 1);
			      INSERT INTO playlist_songs (playlist_id, owner, song_id, position, added_at) VALUES (1, 5, 2, 1, 1), (2, 5, 2, 1, 1)`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			db := newSchemaDB(t)
			if _, err := db.Querier().ExecContext(t.Context(), tt.sql, tt.args...); err != nil {
				t.Errorf("got %v, want the row accepted", err)
			}
		})
	}
}

func TestSchemaRejectsBadRows(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		sql     string
		args    []any
		wantErr string
	}{
		{name: "a username with capitals", wantErr: "CHECK",
			sql: `INSERT INTO users (handle, name, created_at) VALUES (randomblob(32), 'Kaze', 1)`},
		{name: "a username too short", wantErr: "CHECK",
			sql: `INSERT INTO users (handle, name, created_at) VALUES (randomblob(32), 'kz', 1)`},
		{name: "a taken username", wantErr: "UNIQUE",
			sql: `INSERT INTO users (handle, name, created_at) VALUES (randomblob(32), 'kaze', 1)`},
		{name: "a user handle that isn't 32 bytes", wantErr: "CHECK",
			sql: `INSERT INTO users (handle, name, created_at) VALUES (randomblob(16), 'hana', 1)`},
		{name: "a passkey for no user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO passkeys (id, user_id, public_key, attestation_type, transports, sign_count, backup_eligible, backup_state, created_at) VALUES (randomblob(16), 99, x'01', 'none', '[]', 0, 0, 0, 1)`},
		{name: "a passkey whose transports aren't a list", wantErr: "CHECK",
			sql: `INSERT INTO passkeys (id, user_id, public_key, attestation_type, transports, sign_count, backup_eligible, backup_state, created_at) VALUES (randomblob(16), 5, x'01', 'none', 'usb', 0, 0, 0, 1)`},
		{name: "a session that ends before it starts", wantErr: "CHECK",
			sql: `INSERT INTO sessions (token_hash, user_id, created_at, expires_at) VALUES (randomblob(32), 5, 10, 10)`},
		{name: "a session token stored whole, not hashed", wantErr: "CHECK",
			sql: `INSERT INTO sessions (token_hash, user_id, created_at, expires_at) VALUES (randomblob(43), 5, 1, 2)`},
		{name: "a song in the library of no user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO library_songs (owner, song_id, added_at) VALUES (99, 1, 1)`},
		{name: "a song added twice to one library", wantErr: "UNIQUE",
			sql: `INSERT INTO library_songs (owner, song_id, added_at) VALUES (5, 2, 1)`},
		{name: "a card for no user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO cards (kind, owner, entry_id, sense_index, label, created_at) VALUES ('word', 99, 3, 0, '探す', 1)`},
		{name: "a second card for one meaning in one owner's cards", wantErr: "UNIQUE",
			sql: `INSERT INTO cards (kind, owner, entry_id, sense_index, label, created_at) VALUES ('word', 0, 3, 0, '探す', 1)`},
		{name: "admin that isn't 0 or 1", wantErr: "CHECK",
			sql: `UPDATE users SET admin = 2 WHERE id = 5`},
		{name: "an invite stored whole, not hashed", wantErr: "CHECK",
			sql: `INSERT INTO invites (code_hash, created_at, expires_at) VALUES (CAST('sszt-x59r-5rx2-emm7' AS BLOB), 1, 2)`},
		{name: "an invite that runs out before it's made", wantErr: "CHECK",
			sql: `INSERT INTO invites (code_hash, created_at, expires_at) VALUES (randomblob(32), 5, 5)`},
		{name: "an invite used by someone with no time", wantErr: "CHECK",
			sql: `INSERT INTO invites (code_hash, created_at, expires_at, used_by) VALUES (randomblob(32), 1, 2, 5)`},
		{name: "the same invite twice", wantErr: "UNIQUE",
			sql: `INSERT INTO invites (code_hash, created_at, expires_at) SELECT code_hash, 1, 2 FROM invites WHERE id = 1`},
		{name: "progress for a card that doesn't exist", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO card_progress (card_id, streak, right_count, wrong_count, reviewed_at) VALUES (9999, 0, 0, 0, 1)`},
		{name: "a negative streak", wantErr: "CHECK",
			sql: `INSERT INTO card_progress (card_id, streak, right_count, wrong_count, reviewed_at) VALUES (1000, -1, 0, 0, 1)`},
		{name: "a streak longer than the right answers", wantErr: "CHECK",
			sql: `INSERT INTO card_progress (card_id, streak, right_count, wrong_count, reviewed_at) VALUES (1000, 3, 2, 0, 1)`},
		{name: "progress never reviewed", wantErr: "CHECK",
			sql: `INSERT INTO card_progress (card_id, streak, right_count, wrong_count, reviewed_at) VALUES (1000, 0, 0, 0, 0)`},
		{name: "song without a title", wantErr: "CHECK",
			sql: `INSERT INTO songs (title, source, created_at, updated_at) VALUES ('', 'user', 1, 1)`},
		{name: "song title over 200 characters", wantErr: "CHECK",
			sql:  `INSERT INTO songs (title, source, created_at, updated_at) VALUES (?, 'user', 1, 1)`,
			args: []any{strings.Repeat("歌", 201)}},
		{name: "song from an unknown source", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO songs (title, source, source_ref, created_at, updated_at) VALUES ('x', 'spotify', '1', 1, 1)`},
		{name: "your own lyrics with a source ID", wantErr: "CHECK",
			sql: `INSERT INTO songs (title, source, source_ref, created_at, updated_at) VALUES ('x', 'user', '1', 1, 1)`},
		{name: "an online song without a source ID", wantErr: "CHECK",
			sql: `INSERT INTO songs (title, source, created_at, updated_at) VALUES ('x', 'lrclib', 1, 1)`},
		{name: "the same online song twice", wantErr: "UNIQUE",
			sql: `INSERT INTO songs (title, source, source_ref, created_at, updated_at) VALUES ('x', 'lrclib', '123', 1, 1)`},
		{name: "updated before it was created", wantErr: "CHECK",
			sql: `INSERT INTO songs (title, source, created_at, updated_at) VALUES ('x', 'user', 5, 4)`},
		{name: "line with a line break", wantErr: "CHECK",
			sql:  `INSERT INTO lyric_lines (song_id, position, stanza, text) VALUES (1, 2, 0, ?)`,
			args: []any{"星が\n光る"}},
		{name: "line with a leading space", wantErr: "CHECK",
			sql: `INSERT INTO lyric_lines (song_id, position, stanza, text) VALUES (1, 2, 0, ' 星')`},
		{name: "empty line", wantErr: "CHECK",
			sql: `INSERT INTO lyric_lines (song_id, position, stanza, text) VALUES (1, 2, 0, '')`},
		{name: "stanza ahead of the line's position", wantErr: "CHECK",
			sql: `INSERT INTO lyric_lines (song_id, position, stanza, text) VALUES (1, 2, 3, '星')`},
		{name: "two lines in the same position", wantErr: "UNIQUE",
			sql: `INSERT INTO lyric_lines (song_id, position, stanza, text) VALUES (1, 1, 0, '星')`},
		{name: "line for a song that doesn't exist", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO lyric_lines (song_id, position, stanza, text) VALUES (99, 0, 0, '星')`},
		{name: "reading in katakana", wantErr: "CHECK",
			sql: `INSERT INTO line_tokens (line_id, position, surface, reading) VALUES (11, 0, '夜', 'ヨル')`},
		{name: "reading with kanji in it", wantErr: "CHECK",
			sql: `INSERT INTO line_tokens (line_id, position, surface, reading) VALUES (11, 0, '夜', '夜る')`},
		{name: "token with an unknown part of speech", wantErr: "CHECK",
			sql: `INSERT INTO line_tokens (line_id, position, surface, reading, pos) VALUES (11, 0, '夜', 'よる', '名詞')`},
		{name: "token with a part of speech in capitals", wantErr: "CHECK",
			sql: `INSERT INTO line_tokens (line_id, position, surface, reading, pos) VALUES (11, 0, '夜', 'よる', 'Noun')`},
		{name: "token with an empty part of speech", wantErr: "CHECK",
			sql: `INSERT INTO line_tokens (line_id, position, surface, reading, pos) VALUES (11, 0, '夜', 'よる', '')`},
		{name: "existing token changed to an unknown part of speech", wantErr: "CHECK",
			sql: `UPDATE line_tokens SET pos = 'determiner' WHERE line_id = 10 AND position = 0`},
		{name: "word that overlaps another word", wantErr: "overlap",
			sql: `INSERT INTO line_words (line_id, first_token, last_token, kind, lemma, lemma_reading) VALUES (10, 3, 4, 'content', 'を探', 'をさが')`},
		{name: "word that ends past the last token", wantErr: "past the last token",
			sql: `INSERT INTO line_words (line_id, first_token, last_token, kind, lemma) VALUES (11, 0, 0, 'content', '夜')`},
		{name: "word moved onto another word", wantErr: "overlap",
			sql: `UPDATE line_words SET first_token = 2, last_token = 2 WHERE id = 100`},
		{name: "particle without a grammar point", wantErr: "CHECK",
			sql: `UPDATE line_words SET grammar_point_id = NULL WHERE id = 101`},
		{name: "meaning without a dictionary entry", wantErr: "CHECK",
			sql: `UPDATE line_words SET entry_id = NULL WHERE id = 100`},
		{name: "unknown kind of word", wantErr: "CHECK",
			sql: `UPDATE line_words SET kind = 'noun' WHERE id = 100`},
		{name: "badly formed conjugation class", wantErr: "CHECK",
			sql: `UPDATE line_words SET conj_class = 'Godan' WHERE id = 104`},
		{name: "badly formed grammar point ID", wantErr: "CHECK",
			sql: `UPDATE line_words SET grammar_point_id = 'Ni Place' WHERE id = 101`},
		{name: "conjugation steps with a gap", wantErr: "no gaps",
			sql: `INSERT INTO word_inflections (word_id, step, grammar_point_id) VALUES (104, 3, 'past')`},
		{name: "two conjugations in the same step", wantErr: "UNIQUE",
			sql: `INSERT INTO word_inflections (word_id, step, grammar_point_id) VALUES (104, 1, 'past')`},
		{name: "translation with a badly formed language code", wantErr: "CHECK",
			sql: `INSERT INTO line_translations (line_id, lang, style, origin, text, created_at) VALUES (11, 'EN', 'natural', 'user', 'Stars', 1)`},
		{name: "translation in an unknown style", wantErr: "CHECK",
			sql: `INSERT INTO line_translations (line_id, lang, style, origin, text, created_at) VALUES (11, 'en', 'poetic', 'user', 'Stars', 1)`},
		{name: "translation from an unknown origin", wantErr: "CHECK",
			sql: `INSERT INTO line_translations (line_id, lang, style, origin, text, created_at) VALUES (11, 'en', 'natural', 'machine', 'Stars', 1)`},
		{name: "AI translation without its model", wantErr: "CHECK",
			sql: `INSERT INTO line_translations (line_id, lang, style, origin, text, created_at) VALUES (11, 'en', 'natural', 'ai', 'Stars', 1)`},
		{name: "your translation claiming a model", wantErr: "CHECK",
			sql: `INSERT INTO line_translations (line_id, lang, style, origin, model, text, created_at) VALUES (11, 'en', 'natural', 'user', 'claude-sonnet-5-5', 'Stars', 1)`},
		{name: "a source's translation without the source", wantErr: "CHECK",
			sql: `INSERT INTO line_translations (line_id, lang, style, origin, text, created_at) VALUES (11, 'en', 'natural', 'source', 'Stars', 1)`},
		{name: "AI translation claiming a source", wantErr: "CHECK",
			sql: `INSERT INTO line_translations (line_id, lang, style, origin, model, source, text, created_at) VALUES (11, 'en', 'natural', 'ai', 'claude-sonnet-5-5', 'lrclib', 'Stars', 1)`},
		{name: "translation from an unknown lyrics source", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO line_translations (line_id, lang, style, origin, source, text, created_at) VALUES (11, 'en', 'natural', 'source', 'genius', 'Stars', 1)`},
		{name: "a second natural translation of yours", wantErr: "UNIQUE",
			sql: `INSERT INTO line_translations (line_id, lang, style, origin, text, created_at) VALUES (10, 'en', 'natural', 'user', 'again', 1)`},
		{name: "a second literal AI translation, even from another model", wantErr: "UNIQUE",
			sql: `INSERT INTO line_translations (line_id, lang, style, origin, model, text, created_at) VALUES (10, 'en', 'literal', 'ai', 'another-model', 'again', 1)`},
		{name: "word card without a meaning", wantErr: "CHECK",
			sql: `INSERT INTO cards (kind, entry_id, label, created_at) VALUES ('word', 5, 'x', 1)`},
		{name: "grammar card with a dictionary entry", wantErr: "CHECK",
			sql: `INSERT INTO cards (kind, grammar_point_id, entry_id, label, created_at) VALUES ('grammar', 'ga-subject', 5, 'x', 1)`},
		{name: "line card without a line", wantErr: "CHECK",
			sql: `INSERT INTO cards (kind, label, created_at) VALUES ('line', 'x', 1)`},
		{name: "line card with a context line", wantErr: "CHECK",
			sql: `INSERT INTO cards (kind, line_id, context_line_id, label, created_at) VALUES ('line', 10, 11, 'x', 1)`},
		{name: "a second card for the same meaning", wantErr: "UNIQUE",
			sql: `INSERT INTO cards (kind, entry_id, sense_index, label, created_at) VALUES ('word', 3, 0, '探す', 1)`},
		{name: "a second card for the same grammar point", wantErr: "UNIQUE",
			sql: `INSERT INTO cards (kind, grammar_point_id, label, created_at) VALUES ('grammar', 'teiru', 'x', 1)`},
		{name: "a Spotify link for no user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO spotify_links (owner, access_token, refresh_token, expires_at, connected_at) VALUES (99, 'a', 'r', 2, 1)`},
		{name: "a Spotify link with too long a list of scopes", wantErr: "CHECK",
			sql: `INSERT INTO spotify_links (owner, access_token, refresh_token, expires_at, connected_at, scopes) VALUES (5, 'a', 'r', 2, 1, printf('%.1001c', 'x'))`},
		{name: "a Spotify link with no token", wantErr: "CHECK",
			sql: `INSERT INTO spotify_links (owner, access_token, refresh_token, expires_at, connected_at) VALUES (5, '', 'r', 2, 1)`},
		{name: "a Spotify track ID that isn't one", wantErr: "CHECK",
			sql: `INSERT INTO spotify_tracks (song_id, track_id, matched_at) VALUES (2, 'spotify:track:3sY7Sdc9a', 1)`},
		{name: "a Spotify track for no song", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO spotify_tracks (song_id, track_id, matched_at) VALUES (99, '3sY7Sdc9a5xP0M2YbS0Xx7', 1)`},
		{name: "a Spotify track with no length", wantErr: "CHECK",
			sql: `INSERT INTO spotify_tracks (song_id, track_id, duration_ms, matched_at) VALUES (2, '3sY7Sdc9a5xP0M2YbS0Xx7', 0, 1)`},
		{name: "a lyric offset of more than a minute", wantErr: "CHECK",
			sql: `INSERT INTO lyric_offsets (owner, song_id, offset_ms) VALUES (5, 2, -60001)`},
		{name: "a lyric offset for no user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO lyric_offsets (owner, song_id, offset_ms) VALUES (99, 2, 1000)`},
		{name: "a lyric offset for no song", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO lyric_offsets (owner, song_id, offset_ms) VALUES (5, 99, 1000)`},
		{name: "a YouTube video ID that isn't one", wantErr: "CHECK",
			sql: `INSERT INTO youtube_videos (owner, song_id, video_id, matched_at) VALUES (5, 2, 'watch?v=dQw4', 1)`},
		{name: "a YouTube video with an offset of more than a minute", wantErr: "CHECK",
			sql: `INSERT INTO youtube_videos (owner, song_id, video_id, offset_ms, matched_at) VALUES (5, 2, 'dQw4w9WgXcQ', 60001, 1)`},
		{name: "a YouTube video for no user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO youtube_videos (owner, song_id, video_id, matched_at) VALUES (99, 2, 'dQw4w9WgXcQ', 1)`},
		{name: "a YouTube video for no song", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO youtube_videos (owner, song_id, video_id, matched_at) VALUES (5, 99, 'dQw4w9WgXcQ', 1)`},
		{name: "a server secret too short to be sealed", wantErr: "CHECK",
			sql: `INSERT INTO server_secrets (name, sealed, updated_at) VALUES ('youtube_api_key', x'00', 1)`},
		{name: "a server secret with a name that isn't one", wantErr: "CHECK",
			sql: `INSERT INTO server_secrets (name, sealed, updated_at) VALUES ('YouTube Key', randomblob(67), 1)`},
		{name: "a sung reading in kanji", wantErr: "CHECK",
			sql: `INSERT INTO sung_readings (owner, line_id, first_token, last_token, surface, reading) VALUES (0, 10, 2, 2, '声', '歌')`},
		{name: "a sung reading in Latin letters", wantErr: "CHECK",
			sql: `INSERT INTO sung_readings (owner, line_id, first_token, last_token, surface, reading) VALUES (0, 10, 2, 2, '声', 'voice')`},
		{name: "a sung reading that ends before it starts", wantErr: "CHECK",
			sql: `INSERT INTO sung_readings (owner, line_id, first_token, last_token, surface, reading) VALUES (0, 10, 4, 3, '声', 'うた')`},
		{name: "a sung reading for no user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO sung_readings (owner, line_id, first_token, last_token, surface, reading) VALUES (99, 10, 2, 2, '声', 'うた')`},
		{name: "a second sung reading for one word in one owner's readings", wantErr: "UNIQUE",
			sql: `INSERT INTO sung_readings (owner, line_id, first_token, last_token, surface, reading) VALUES (0, 10, 2, 2, '声', 'うた');
			      INSERT INTO sung_readings (owner, line_id, first_token, last_token, surface, reading) VALUES (0, 10, 2, 2, '声', 'こえ')`},
		{name: "a word time before the line's first character", wantErr: "CHECK",
			sql: `INSERT INTO word_times (owner, line_id, at, start_ms, source) VALUES (0, 10, -1, 1000, 'user')`},
		{name: "a word time past the longest line", wantErr: "CHECK",
			sql: `INSERT INTO word_times (owner, line_id, at, start_ms, source) VALUES (0, 10, 500, 1000, 'user')`},
		{name: "a negative word time", wantErr: "CHECK",
			sql: `INSERT INTO word_times (owner, line_id, at, start_ms, source) VALUES (0, 10, 0, -1, 'user')`},
		{name: "a word time past an hour", wantErr: "CHECK",
			sql: `INSERT INTO word_times (owner, line_id, at, start_ms, source) VALUES (0, 10, 0, 3600001, 'user')`},
		{name: "a word time from an unknown source", wantErr: "CHECK",
			sql: `INSERT INTO word_times (owner, line_id, at, start_ms, source) VALUES (0, 10, 0, 1000, 'musixmatch')`},
		{name: "a word time for no user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO word_times (owner, line_id, at, start_ms, source) VALUES (99, 10, 0, 1000, 'user')`},
		{name: "a word time for no line", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO word_times (owner, line_id, at, start_ms, source) VALUES (0, 999, 0, 1000, 'user')`},
		{name: "two word times at one character in one owner's times", wantErr: "UNIQUE",
			sql: `INSERT INTO word_times (owner, line_id, at, start_ms, source) VALUES (0, 10, 2, 1000, 'user'), (0, 10, 2, 1200, 'user')`},
		{name: "a section of no known kind", wantErr: "CHECK",
			sql: `INSERT INTO song_sections (song_id, position, kind, number, first_line, last_line, again) VALUES (1, 0, 'hook', 0, 0, 1, 0)`},
		{name: "a second row of translation settings", wantErr: "CHECK",
			sql: `INSERT INTO translation_settings (id, engine, updated_at) VALUES (2, 'local', 1)`},
		{name: "an unknown translation engine", wantErr: "CHECK",
			sql: `INSERT INTO translation_settings (id, engine, updated_at) VALUES (1, 'cloud', 1)`},
		{name: "a model server with no model", wantErr: "CHECK",
			sql: `INSERT INTO translation_settings (id, engine, url, mode, updated_at) VALUES (1, 'server', 'http://x/v1', 'song', 1)`},
		{name: "a model server at an address that isn't http", wantErr: "CHECK",
			sql: `INSERT INTO translation_settings (id, engine, url, model, mode, updated_at) VALUES (1, 'server', 'file:///etc/passwd', 'm', 'song', 1)`},
		{name: "the local model with a server address", wantErr: "CHECK",
			sql: `INSERT INTO translation_settings (id, engine, url, updated_at) VALUES (1, 'local', 'http://x/v1', 1)`},
		{name: "a model server asked an unknown way", wantErr: "CHECK",
			sql: `INSERT INTO translation_settings (id, engine, url, model, mode, updated_at) VALUES (1, 'server', 'http://x/v1', 'm', 'poem', 1)`},
		{name: "a translation service with no name", wantErr: "CHECK",
			sql: `INSERT INTO translation_settings (id, engine, model, updated_at) VALUES (1, 'service', 'm', 1)`},
		{name: "a model server named as a service", wantErr: "CHECK",
			sql: `INSERT INTO translation_settings (id, engine, service, url, model, mode, updated_at) VALUES (1, 'server', 'openai', 'http://x/v1', 'm', 'song', 1)`},
		{name: "the local model with a model chosen", wantErr: "CHECK",
			sql: `INSERT INTO translation_settings (id, engine, model, updated_at) VALUES (1, 'local', 'm', 1)`},
		{name: "a translation service named with other letters", wantErr: "CHECK",
			sql: `INSERT INTO translation_settings (id, engine, service, updated_at) VALUES (1, 'service', 'Open AI', 1)`},
		{name: "an own translation service with no key", wantErr: "CHECK",
			sql: `INSERT INTO own_translation (owner, service, sealed_key, updated_at) VALUES (5, 'deepl', x'00', 1)`},
		{name: "an own translation service for no user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO own_translation (owner, service, sealed_key, updated_at) VALUES (99, 'deepl', randomblob(40), 1)`},
		{name: "an account suspended at no time", wantErr: "CHECK",
			sql: `UPDATE users SET suspended_at = 0 WHERE id = 5`},
		{name: "a song from romaji that's neither yes nor no", wantErr: "CHECK",
			sql: `UPDATE songs SET from_romaji = 2 WHERE id = 1`},
		{name: "a post-chorus with a number", wantErr: "CHECK",
			sql: `INSERT INTO song_sections (song_id, position, kind, number, first_line, last_line, again) VALUES (1, 0, 'post_chorus', 1, 0, 1, 0)`},
		{name: "a chorus with a number", wantErr: "CHECK",
			sql: `INSERT INTO song_sections (song_id, position, kind, number, first_line, last_line, again) VALUES (1, 0, 'chorus', 2, 0, 1, 0)`},
		{name: "a section that ends before it starts", wantErr: "CHECK",
			sql: `INSERT INTO song_sections (song_id, position, kind, number, first_line, last_line, again) VALUES (1, 0, 'verse', 1, 3, 2, 0)`},
		{name: "a section for no song", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO song_sections (song_id, position, kind, number, first_line, last_line, again) VALUES (999, 0, 'verse', 1, 0, 1, 0)`},
		{name: "two sections in one place", wantErr: "UNIQUE",
			sql: `INSERT INTO song_sections (song_id, position, kind, number, first_line, last_line, again) VALUES (1, 0, 'verse', 1, 0, 1, 0), (1, 0, 'chorus', 0, 2, 3, 0)`},
		{name: "a pinned phrase that ends where it starts", wantErr: "CHECK",
			sql: `INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text, created_at) VALUES (0, 1, 0, 2, 0, 2, 'x', 1)`},
		{name: "a pinned phrase of five lines", wantErr: "CHECK",
			sql: `INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text, created_at) VALUES (0, 1, 0, 0, 4, 1, 'x', 1)`},
		{name: "a pinned phrase with an empty note", wantErr: "CHECK",
			sql: `INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text, note, created_at) VALUES (0, 1, 0, 0, 0, 1, 'x', '', 1)`},
		{name: "a pinned phrase answered with no time", wantErr: "CHECK",
			sql: `INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text, right_count, created_at) VALUES (0, 1, 0, 0, 0, 1, 'x', 1, 1)`},
		{name: "a pinned phrase with a streak longer than its right answers", wantErr: "CHECK",
			sql: `INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text, streak, right_count, reviewed_at, created_at) VALUES (0, 1, 0, 0, 0, 1, 'x', 2, 1, 1, 1)`},
		{name: "a pinned phrase for no user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text, created_at) VALUES (99, 1, 0, 0, 0, 1, 'x', 1)`},
		{name: "a pinned phrase from no song", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text, created_at) VALUES (0, 999, 0, 0, 0, 1, 'x', 1)`},
		{name: "a pinned phrase unpinned at no time", wantErr: "CHECK",
			sql: `INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text, created_at, unpinned_at) VALUES (0, 1, 0, 0, 0, 1, 'x', 1, 0)`},
		{name: "the same phrase pinned twice", wantErr: "UNIQUE",
			sql: `INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text, created_at) VALUES (0, 1, 0, 0, 0, 1, 'x', 1), (0, 1, 0, 0, 0, 1, 'x', 2)`},
		{name: "a beta that's neither on nor off", wantErr: "CHECK",
			sql: `UPDATE users SET beta = 2 WHERE id = 5`},
		{name: "a second card for the same line", wantErr: "UNIQUE",
			sql: `INSERT INTO cards (kind, line_id, label, created_at) VALUES ('line', 11, 'x', 1)`},
		{name: "a daily goal of no cards", wantErr: "CHECK",
			sql: `INSERT INTO study_settings (owner, daily_goal) VALUES (5, 0)`},
		{name: "a daily goal over five hundred cards", wantErr: "CHECK",
			sql: `INSERT INTO study_settings (owner, daily_goal) VALUES (5, 501)`},
		{name: "a time zone that's empty", wantErr: "CHECK",
			sql: `INSERT INTO study_settings (owner, time_zone) VALUES (5, '')`},
		{name: "a time zone that's a path", wantErr: "CHECK",
			sql: `INSERT INTO study_settings (owner, time_zone) VALUES (5, '../etc/localtime')`},
		{name: "study settings twice for one owner", wantErr: "UNIQUE",
			sql: `INSERT INTO study_settings (owner, daily_goal) VALUES (5, 10), (5, 20)`},
		{name: "study settings for an owner who isn't a user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO study_settings (owner, daily_goal) VALUES (9, 10)`},
		{name: "study settings moved to an owner who isn't a user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO study_settings (owner, daily_goal) VALUES (5, 10); UPDATE study_settings SET owner = 9 WHERE owner = 5`},
		{name: "a study day that isn't a date", wantErr: "CHECK",
			sql: `INSERT INTO study_days (owner, day, answered, met) VALUES (5, '1 December', 1, 0)`},
		{name: "a study day with nothing answered", wantErr: "CHECK",
			sql: `INSERT INTO study_days (owner, day, answered, met) VALUES (5, '2026-12-01', 0, 0)`},
		{name: "a study day neither met nor not", wantErr: "CHECK",
			sql: `INSERT INTO study_days (owner, day, answered, met) VALUES (5, '2026-12-01', 1, 2)`},
		{name: "a study day with fewer than no words learned", wantErr: "CHECK",
			sql: `INSERT INTO study_days (owner, day, answered, met, learned) VALUES (5, '2026-12-01', 1, 0, -1)`},
		{name: "the same study day twice for one owner", wantErr: "UNIQUE",
			sql: `INSERT INTO study_days (owner, day, answered, met) VALUES (5, '2026-12-01', 1, 0), (5, '2026-12-01', 2, 0)`},
		{name: "a study day for an owner who isn't a user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO study_days (owner, day, answered, met) VALUES (9, '2026-12-01', 1, 0)`},
		{name: "a study day moved to an owner who isn't a user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO study_days (owner, day, answered, met) VALUES (5, '2026-12-01', 1, 0); UPDATE study_days SET owner = 9 WHERE owner = 5`},
		{name: "reading settings with Japanese as romaji", wantErr: "CHECK",
			sql: `INSERT INTO reading_settings (owner, japanese, english, romaji, romaji_style) VALUES (5, 'romaji', 'off', 0, 'macrons')`},
		{name: "reading settings with English as a switch", wantErr: "CHECK",
			sql: `INSERT INTO reading_settings (owner, japanese, english, romaji, romaji_style) VALUES (5, 'furigana', 'on', 0, 'macrons')`},
		{name: "reading settings with romaji neither on nor off", wantErr: "CHECK",
			sql: `INSERT INTO reading_settings (owner, japanese, english, romaji, romaji_style) VALUES (5, 'furigana', 'off', 2, 'macrons')`},
		{name: "reading settings with a romaji style of their own", wantErr: "CHECK",
			sql: `INSERT INTO reading_settings (owner, japanese, english, romaji, romaji_style) VALUES (5, 'furigana', 'off', 1, 'kunrei')`},
		{name: "reading settings twice for one owner", wantErr: "UNIQUE",
			sql: `INSERT INTO reading_settings (owner, japanese, english, romaji, romaji_style) VALUES (5, 'furigana', 'off', 0, 'macrons'), (5, 'kana', 'off', 0, 'macrons')`},
		{name: "reading settings for an owner who isn't a user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO reading_settings (owner, japanese, english, romaji, romaji_style) VALUES (9, 'furigana', 'off', 0, 'macrons')`},
		{name: "reading settings moved to an owner who isn't a user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO reading_settings (owner, japanese, english, romaji, romaji_style) VALUES (5, 'furigana', 'off', 0, 'macrons');
			      UPDATE reading_settings SET owner = 9 WHERE owner = 5`},
		{name: "an empty recent search", wantErr: "CHECK",
			sql: `INSERT INTO recent_searches (owner, query, used_at) VALUES (5, '', 1)`},
		{name: "a recent search with spaces around it", wantErr: "CHECK",
			sql: `INSERT INTO recent_searches (owner, query, used_at) VALUES (5, ' yoru ', 1)`},
		{name: "a recent search over two hundred characters", wantErr: "CHECK",
			sql: `INSERT INTO recent_searches (owner, query, used_at) VALUES (5, ?, 1)`, args: []any{strings.Repeat("夜", 201)}},
		{name: "a recent search with no time", wantErr: "CHECK",
			sql: `INSERT INTO recent_searches (owner, query, used_at) VALUES (5, 'yoru', 0)`},
		{name: "the same recent search twice for one owner", wantErr: "UNIQUE",
			sql: `INSERT INTO recent_searches (owner, query, used_at) VALUES (5, 'yoru', 1), (5, 'yoru', 2)`},
		{name: "a recent search for an owner who isn't a user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO recent_searches (owner, query, used_at) VALUES (9, 'yoru', 1)`},
		{name: "a recent search moved to an owner who isn't a user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO recent_searches (owner, query, used_at) VALUES (5, 'yoru', 1);
			      UPDATE recent_searches SET owner = 9 WHERE owner = 5`},
		{name: "a recent song not in the owner's library", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO recent_songs (owner, song_id, opened_at) VALUES (5, 1, 1)`},
		{name: "a recent song with no time", wantErr: "CHECK",
			sql: `INSERT INTO recent_songs (owner, song_id, opened_at) VALUES (5, 2, 0)`},
		{name: "a favourite from no time", wantErr: "CHECK",
			sql: `UPDATE library_songs SET favourited_at = 0 WHERE owner = 0 AND song_id = 1`},
		{name: "a favourite from before 1970", wantErr: "CHECK",
			sql: `UPDATE library_songs SET favourited_at = -5 WHERE owner = 0 AND song_id = 1`},
		{name: "a favourite as text", wantErr: "cannot store TEXT",
			sql: `UPDATE library_songs SET favourited_at = 'yes' WHERE owner = 0 AND song_id = 1`},
		{name: "a song played at no time", wantErr: "CHECK",
			sql: `UPDATE library_songs SET played_at = 0 WHERE owner = 0 AND song_id = 1`},
		{name: "a line played in a song never played", wantErr: "CHECK",
			sql: `UPDATE library_songs SET played_line = 2 WHERE owner = 0 AND song_id = 1`},
		{name: "a line played before the first", wantErr: "CHECK",
			sql: `UPDATE library_songs SET played_at = 5, played_line = -1 WHERE owner = 0 AND song_id = 1`},
		{name: "the same recent song twice for one owner", wantErr: "UNIQUE",
			sql: `INSERT INTO recent_songs (owner, song_id, opened_at) VALUES (5, 2, 1), (5, 2, 2)`},
		{name: "a song deleted at no time", wantErr: "CHECK",
			sql: `UPDATE library_songs SET deleted_at = 0 WHERE owner = 0 AND song_id = 1`},
		{name: "a song deleted as text", wantErr: "cannot store TEXT",
			sql: `UPDATE library_songs SET deleted_at = 'now' WHERE owner = 0 AND song_id = 1`},
		{name: "a playlist for an owner who isn't a user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO playlists (owner, name, created_at, updated_at) VALUES (9, 'Drive', 1, 1)`},
		{name: "a playlist moved to an owner who isn't a user", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO playlists (id, owner, name, created_at, updated_at) VALUES (1, 5, 'Drive', 1, 1); UPDATE playlists SET owner = 9 WHERE id = 1`},
		{name: "a playlist with no name", wantErr: "CHECK",
			sql: `INSERT INTO playlists (owner, name, created_at, updated_at) VALUES (5, '', 1, 1)`},
		{name: "a playlist name with spaces around it", wantErr: "CHECK",
			sql: `INSERT INTO playlists (owner, name, created_at, updated_at) VALUES (5, ' Drive ', 1, 1)`},
		{name: "a playlist name on two lines", wantErr: "CHECK",
			sql: `INSERT INTO playlists (owner, name, created_at, updated_at) VALUES (5, 'Night' || char(10) || 'drive', 1, 1)`},
		{name: "a playlist name over a hundred characters", wantErr: "CHECK",
			sql:  `INSERT INTO playlists (owner, name, created_at, updated_at) VALUES (5, ?, 1, 1)`,
			args: []any{strings.Repeat("夜", 101)}},
		{name: "a playlist changed before it was made", wantErr: "CHECK",
			sql: `INSERT INTO playlists (owner, name, created_at, updated_at) VALUES (5, 'Drive', 5, 4)`},
		{name: "a playlist deleted at no time", wantErr: "CHECK",
			sql: `INSERT INTO playlists (owner, name, created_at, updated_at, deleted_at) VALUES (5, 'Drive', 1, 1, 0)`},
		{name: "a playlist song not in the owner's library", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO playlists (id, owner, name, created_at, updated_at) VALUES (1, 5, 'Drive', 1, 1); INSERT INTO playlist_songs (playlist_id, owner, song_id, position, added_at) VALUES (1, 5, 1, 1, 1)`},
		{name: "a song in another owner's playlist", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO playlists (id, owner, name, created_at, updated_at) VALUES (1, 5, 'Drive', 1, 1); INSERT INTO playlist_songs (playlist_id, owner, song_id, position, added_at) VALUES (1, 0, 1, 1, 1)`},
		{name: "a song in no playlist", wantErr: "FOREIGN KEY",
			sql: `INSERT INTO playlist_songs (playlist_id, owner, song_id, position, added_at) VALUES (7, 5, 2, 1, 1)`},
		{name: "the same song twice in a playlist", wantErr: "UNIQUE",
			sql: `INSERT INTO playlists (id, owner, name, created_at, updated_at) VALUES (1, 5, 'Drive', 1, 1); INSERT INTO playlist_songs (playlist_id, owner, song_id, position, added_at) VALUES (1, 5, 2, 1, 1), (1, 5, 2, 2, 1)`},
		{name: "two songs at one place in a playlist", wantErr: "UNIQUE",
			sql: `INSERT INTO playlists (id, owner, name, created_at, updated_at) VALUES (1, 5, 'Drive', 1, 1); INSERT INTO library_songs (owner, song_id, added_at) VALUES (5, 1, 1);
			      INSERT INTO playlist_songs (playlist_id, owner, song_id, position, added_at) VALUES (1, 5, 2, 1, 1), (1, 5, 1, 1, 1)`},
		{name: "a playlist song at no place", wantErr: "CHECK",
			sql: `INSERT INTO playlists (id, owner, name, created_at, updated_at) VALUES (1, 5, 'Drive', 1, 1); INSERT INTO playlist_songs (playlist_id, owner, song_id, position, added_at) VALUES (1, 5, 2, 0, 1)`},
		{name: "a playlist song added at no time", wantErr: "CHECK",
			sql: `INSERT INTO playlists (id, owner, name, created_at, updated_at) VALUES (1, 5, 'Drive', 1, 1); INSERT INTO playlist_songs (playlist_id, owner, song_id, position, added_at) VALUES (1, 5, 2, 1, 0)`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			db := newSchemaDB(t)
			_, err := db.Querier().ExecContext(t.Context(), tt.sql, tt.args...)
			if err == nil {
				t.Fatalf("the row was accepted, want an error containing %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestSchemaAcceptsEveryPartOfSpeechCode(t *testing.T) {
	t.Parallel()

	db := newSchemaDB(t)
	for i, pos := range morph.AllPOS() {
		_, err := db.Querier().ExecContext(t.Context(),
			`INSERT INTO line_tokens (line_id, position, surface, pos) VALUES (11, ?, '夜', ?)`, i, string(pos))
		if err != nil {
			t.Errorf("pos %q: got %v, want the row accepted", pos, err)
		}
	}
}

func TestSchemaDeletingASongRemovesEverythingFromIt(t *testing.T) {
	t.Parallel()

	db := newSchemaDB(t)
	_, err := db.Querier().ExecContext(t.Context(),
		`INSERT INTO sung_readings (owner, line_id, first_token, last_token, surface, reading) VALUES (0, 10, 2, 2, '声', 'うた');
		 INSERT INTO word_times (owner, line_id, at, start_ms, source) VALUES (0, 10, 0, 1000, 'user');
		 INSERT INTO song_sections (song_id, position, kind, number, first_line, last_line, again) VALUES (1, 0, 'verse', 1, 0, 1, 0);
		 INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text, created_at) VALUES (0, 1, 0, 0, 0, 1, '君', 1)`)
	if err != nil {
		t.Fatalf("insert sung reading and word time: %v", err)
	}
	if _, err := db.Querier().ExecContext(t.Context(), `DELETE FROM songs WHERE id = 1`); err != nil {
		t.Fatalf("delete song: %v", err)
	}

	gone := map[string]string{
		"lines":           `SELECT count(*) FROM lyric_lines WHERE song_id = 1`,
		"furigana pieces": `SELECT count(*) FROM line_tokens WHERE line_id IN (10, 11)`,
		"words":           `SELECT count(*) FROM line_words WHERE line_id IN (10, 11)`,
		"inflections":     `SELECT count(*) FROM word_inflections WHERE word_id = 104`,
		"translations":    `SELECT count(*) FROM line_translations WHERE line_id IN (10, 11)`,
		"word times":      `SELECT count(*) FROM word_times WHERE line_id IN (10, 11)`,
		"sections":        `SELECT count(*) FROM song_sections WHERE song_id = 1`,
		"line card":       `SELECT count(*) FROM cards WHERE id = 1002`,
		"sung readings":   `SELECT count(*) FROM sung_readings WHERE line_id IN (10, 11)`,
		"pinned phrases":  `SELECT count(*) FROM pinned_phrases WHERE song_id = 1`,
	}
	for what, query := range gone {
		if got := count(t, db, query); got != 0 {
			t.Errorf("%s left after deleting the song: %d", what, got)
		}
	}

	if got := count(t, db, `SELECT count(*) FROM cards WHERE id IN (1000, 1001) AND context_line_id IS NULL`); got != 2 {
		t.Errorf("word and grammar cards kept without their context line = %d, want 2", got)
	}
	if got := count(t, db, `SELECT count(*) FROM songs WHERE id = 2`); got != 1 {
		t.Errorf("the other song was deleted too")
	}
}

func TestSchemaLibrariesAndAccounts(t *testing.T) {
	t.Parallel()

	db := newSchemaDB(t)
	q := db.Querier()
	exec := func(query string) {
		t.Helper()
		if _, err := q.ExecContext(t.Context(), query); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}

	// Song 2 is in two libraries: letting one go keeps it for the other, and takes it from that library's recent
	// songs.
	exec(`INSERT INTO recent_songs (owner, song_id, opened_at) VALUES (0, 2, 1)`)
	exec(`DELETE FROM library_songs WHERE owner = 0 AND song_id = 2`)
	if got := count(t, db, `SELECT count(*) FROM songs WHERE id = 2`); got != 1 {
		t.Errorf("song 2 after one library let it go = %d rows, want 1", got)
	}
	if got := count(t, db, `SELECT count(*) FROM recent_songs WHERE owner = 0`); got != 0 {
		t.Errorf("recent songs after the library let song 2 go = %d, want 0", got)
	}

	// Removing the user removes their passkeys, sessions, cards, and library, and the songs only they had.
	exec(`INSERT INTO cards (kind, owner, entry_id, sense_index, label, created_at) VALUES ('word', 5, 3, 0, '探す', 1)`)
	exec(`INSERT INTO sung_readings (owner, line_id, first_token, last_token, surface, reading) VALUES (5, 10, 2, 2, '声', 'うた')`)
	exec(`INSERT INTO spotify_links (owner, access_token, refresh_token, expires_at, connected_at) VALUES (5, 'a', 'r', 2, 1)`)
	exec(`INSERT INTO word_times (owner, line_id, at, start_ms, source) VALUES (5, 10, 0, 1000, 'user')`)
	exec(`INSERT INTO pinned_phrases (owner, song_id, first_line, first_char, last_line, end_char, text, created_at) VALUES (5, 2, 0, 0, 0, 1, '君', 1)`)
	exec(`INSERT INTO recent_searches (owner, query, used_at) VALUES (5, 'yoru', 1)`)
	exec(`INSERT INTO recent_songs (owner, song_id, opened_at) VALUES (5, 2, 1)`)
	exec(`INSERT INTO reading_settings (owner, japanese, english, romaji, romaji_style) VALUES (5, 'kana', 'off', 0, 'macrons')`)
	exec(`DELETE FROM users WHERE id = 5`)
	for name, query := range map[string]string{
		"their keys":     `SELECT count(*) FROM passkeys WHERE user_id = 5`,
		"their sign-ins": `SELECT count(*) FROM sessions WHERE user_id = 5`,
		"their cards":    `SELECT count(*) FROM cards WHERE owner = 5`,
		"their readings": `SELECT count(*) FROM sung_readings WHERE owner = 5`,
		"their timings":  `SELECT count(*) FROM word_times WHERE owner = 5`,
		"their Spotify":  `SELECT count(*) FROM spotify_links WHERE owner = 5`,
		"their pins":     `SELECT count(*) FROM pinned_phrases WHERE owner = 5`,
		"their searches": `SELECT count(*) FROM recent_searches WHERE owner = 5`,
		"their recents":  `SELECT count(*) FROM recent_songs WHERE owner = 5`,
		"their reading":  `SELECT count(*) FROM reading_settings WHERE owner = 5`,
		"their library":  `SELECT count(*) FROM library_songs WHERE owner = 5`,
		"song 2":         `SELECT count(*) FROM songs WHERE id = 2`,
	} {
		if got := count(t, db, query); got != 0 {
			t.Errorf("%s left after removing the user = %d, want 0", name, got)
		}
	}
	if got := count(t, db, `SELECT count(*) FROM songs WHERE id = 1`); got != 1 {
		t.Errorf("the device's song 1 after removing the user = %d rows, want 1", got)
	}
}

func TestSchemaPlaylistsGoWithTheirSongsAndOwners(t *testing.T) {
	t.Parallel()

	db := newSchemaDB(t)
	q := db.Querier()
	run := func(query string) {
		t.Helper()
		if _, err := q.ExecContext(t.Context(), query); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	run(`INSERT INTO playlists (id, owner, name, created_at, updated_at) VALUES (1, 0, 'Mine', 1, 1), (2, 5, 'Kaze', 1, 1), (3, 0, 'Other', 1, 1)`)
	run(`INSERT INTO playlist_songs (playlist_id, owner, song_id, position, added_at) VALUES (1, 0, 1, 1, 1), (1, 0, 2, 2, 1), (2, 5, 2, 1, 1), (3, 0, 1, 1, 1)`)

	// Letting a song go from a library takes it from that owner's playlists only.
	run(`DELETE FROM library_songs WHERE owner = 0 AND song_id = 2`)
	if got := count(t, db, `SELECT count(*) FROM playlist_songs WHERE song_id = 2`); got != 1 {
		t.Errorf("playlist songs of song 2 after the device let it go = %d, want 1, kaze's", got)
	}
	// Deleting a playlist for good takes its songs, and only its.
	run(`DELETE FROM playlists WHERE id = 1`)
	if got := count(t, db, `SELECT count(*) FROM playlist_songs WHERE playlist_id = 1`); got != 0 {
		t.Errorf("songs of a deleted playlist = %d, want 0", got)
	}
	if got := count(t, db, `SELECT count(*) FROM playlist_songs WHERE playlist_id = 3`); got != 1 {
		t.Errorf("songs of the other playlist = %d, want 1", got)
	}
	// Removing a user takes their playlists and what's in them.
	run(`DELETE FROM users WHERE id = 5`)
	for name, query := range map[string]string{
		"their playlists":      `SELECT count(*) FROM playlists WHERE owner = 5`,
		"their playlist songs": `SELECT count(*) FROM playlist_songs WHERE owner = 5`,
	} {
		if got := count(t, db, query); got != 0 {
			t.Errorf("%s left after removing the user = %d, want 0", name, got)
		}
	}
}

func TestSchemaGivesEarlierSongsToTheDevice(t *testing.T) {
	t.Parallel()

	db := storetest.New(t)
	migrations := store.Migrations()
	// The migrations up to 005, before accounts.
	before := fstest.MapFS{}
	entries, err := fs.ReadDir(migrations, ".")
	if err != nil {
		t.Fatalf("read migrations: %v", err)
	}
	for _, e := range entries {
		if e.Name() >= "006" {
			continue
		}
		data, err := fs.ReadFile(migrations, e.Name())
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		before[e.Name()] = &fstest.MapFile{Data: data}
	}
	if err := db.Migrate(t.Context(), before); err != nil {
		t.Fatalf("Migrate to 005: %v", err)
	}
	if _, err := db.Querier().ExecContext(t.Context(),
		`INSERT INTO songs (id, title, source, created_at, updated_at) VALUES (1, '星の歌', 'user', 7, 7)`); err != nil {
		t.Fatalf("insert song: %v", err)
	}
	if err := db.Migrate(t.Context(), migrations); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if got := count(t, db, `SELECT count(*) FROM library_songs WHERE owner = 0 AND song_id = 1 AND added_at = 7`); got != 1 {
		t.Errorf("library rows for the earlier song = %d, want the device's", got)
	}
}
