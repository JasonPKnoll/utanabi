//go:build integration

package study

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/page"
	"github.com/JasonPKnoll/utanabi/internal/identity"
	"github.com/JasonPKnoll/utanabi/internal/store"
	"github.com/JasonPKnoll/utanabi/internal/store/storetest"
)

// The benchmark's library: benchWords word meanings (docs/ui.md's 10,000) sung across 400 songs of 40 lines, three
// words a line, so each word is sung about five times, and benchPractised of them answered, at every streak.
const (
	benchWords     = 10000
	benchSongs     = 400
	benchPractised = 6000
)

var benchNow = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

var benchParts = []string{"noun", "verb", "adjective", "adverb", "noun", "noun"}

// seedWords fills one library as above, written straight to the database in one transaction.
func seedWords(b *testing.B) *SQLite {
	b.Helper()
	db := storetest.New(b)
	if err := db.Migrate(b.Context(), store.Migrations()); err != nil {
		b.Fatalf("Migrate: %v", err)
	}
	ctx := b.Context()
	err := db.WithTx(ctx, func(q store.Querier) error {
		word := 0
		for song := 1; song <= benchSongs; song++ {
			if _, err := q.ExecContext(ctx, `INSERT INTO songs (id, title, source, created_at, updated_at)
				VALUES (?, ?, 'user', 1, 1)`, song, fmt.Sprintf("歌 %03d", song)); err != nil {
				return err
			}
			if _, err := q.ExecContext(ctx, `INSERT INTO library_songs (owner, song_id, added_at) VALUES (0, ?, 1)`,
				song); err != nil {
				return err
			}
			for pos := range 40 {
				var line int64
				err := q.QueryRowContext(ctx, `INSERT INTO lyric_lines (song_id, position, stanza, text)
					VALUES (?, ?, 0, '心空夜') RETURNING id`, song, pos).Scan(&line)
				if err != nil {
					return err
				}
				for k := range 3 {
					entry := 1 + (word*7919)%benchWords
					word++
					reading := kanaName(entry)
					if _, err := q.ExecContext(ctx, `INSERT INTO line_tokens (line_id, position, surface, reading, pos)
						VALUES (?, ?, '心', ?, ?)`, line, k, reading, benchParts[entry%len(benchParts)]); err != nil {
						return err
					}
					if _, err := q.ExecContext(ctx, `INSERT INTO line_words
						(line_id, first_token, last_token, kind, lemma, lemma_reading, entry_id, sense_index)
						VALUES (?, ?, ?, 'content', ?, ?, ?, 0)`, line, k, k, "語"+reading, reading, entry); err != nil {
						return err
					}
				}
			}
		}
		for entry := 1; entry <= benchPractised; entry++ {
			var card int64
			err := q.QueryRowContext(ctx, `INSERT INTO cards (kind, owner, entry_id, sense_index, label, label_reading,
				created_at) VALUES ('word', 0, ?, 0, ?, ?, 1) RETURNING id`, entry, "語"+kanaName(entry),
				kanaName(entry)).Scan(&card)
			if err != nil {
				return err
			}
			streak := entry % 9
			if _, err := q.ExecContext(ctx, `INSERT INTO card_progress
				(card_id, streak, right_count, wrong_count, reviewed_at) VALUES (?, ?, ?, 1, ?)`,
				card, streak, streak, benchNow.Add(-time.Duration(entry)*time.Hour).UnixMilli()); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		b.Fatalf("seed: %v", err)
	}
	return NewSQLite(db, identity.OnDevice())
}

// kanaName is a reading for an entry, three kana long, so readings sort and search like real ones.
func kanaName(n int) string {
	const kana = "あいうえおかきくけこさしすせそたちつてとなにぬねのはひふへほまみむめもやゆよらりるれろわ"
	runes := []rune(kana)
	return string([]rune{runes[n%len(runes)], runes[(n/len(runes))%len(runes)], runes[(n/7)%len(runes)]})
}

// benchDict has every entry, and finds a meaning for one in fifty.
type benchDict struct{}

func (benchDict) Entries(_ context.Context, ids []int64) ([]Entry, error) {
	list := make([]Entry, len(ids))
	for i, id := range ids {
		list[i] = Entry{ID: id, Senses: []Sense{{Index: 0, Glosses: []string{fmt.Sprintf("meaning %d", id)}}}}
	}
	return list, nil
}

func (benchDict) SensesMatching(_ context.Context, ids []int64, _ string) ([]SenseKey, error) {
	var found []SenseKey
	for _, id := range ids {
		if id%50 == 0 {
			found = append(found, SenseKey{EntryID: id})
		}
	}
	return found, nil
}

// BenchmarkWordPage times a first page and a deep page of each sort, search, and filter of 10,000 words:
// go test -tags integration -run '^$' -bench WordPage ./internal/features/study
func BenchmarkWordPage(b *testing.B) {
	repo := seedWords(b)
	cases := []struct {
		name    string
		req     page.Request
		filters WordFilters
	}{
		{name: "due"},
		{name: "word", req: page.Request{Sort: WordSortWord}},
		{name: "search", req: page.Request{Query: "かき"}},
		{name: "search romaji", req: page.Request{Query: "kaki"}},
		{name: "due now", filters: WordFilters{Status: StatusDue}},
		{name: "new", filters: WordFilters{Status: StatusNew}},
		{name: "learned", filters: WordFilters{Status: StatusLearned}},
		{name: "song", filters: WordFilters{SongID: 200}},
		{name: "verbs", filters: WordFilters{PartOfSpeech: PartVerb}},
	}
	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				if _, err := ListWordPage(b.Context(), repo, benchDict{}, c.req, c.filters, 3, benchNow); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(c.name+" deep", func(b *testing.B) {
			req := c.req
			req.Limit = 100
			for range 50 {
				p, err := ListWordPage(b.Context(), repo, benchDict{}, req, c.filters, 3, benchNow)
				if err != nil {
					b.Fatal(err)
				}
				if p.Next == "" {
					break
				}
				req.Cursor = p.Next
			}
			for b.Loop() {
				if _, err := ListWordPage(b.Context(), repo, benchDict{}, req, c.filters, 3, benchNow); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
