//go:build integration

package songs

import (
	"fmt"
	"testing"

	"github.com/JasonPKnoll/utanabi/internal/common/page"
	"github.com/JasonPKnoll/utanabi/internal/identity"
	"github.com/JasonPKnoll/utanabi/internal/store"
	"github.com/JasonPKnoll/utanabi/internal/store/storetest"
)

// benchSongs is how many songs the benchmark's library holds: twice docs/ui.md's 10,000.
const benchSongs = 20000

// seedLibrary fills one library with benchSongs songs of four lines each, every line with one word from 2,000
// dictionary entries, every other song synced, one in a hundred a favourite, one in ten played, and answered cards for
// 300 of the entries, written straight to the database in one transaction, as fast as it'll go.
func seedLibrary(b *testing.B) *SQLite {
	b.Helper()
	db := storetest.New(b)
	if err := db.Migrate(b.Context(), store.Migrations()); err != nil {
		b.Fatalf("Migrate: %v", err)
	}
	ctx := b.Context()
	err := db.WithTx(ctx, func(q store.Querier) error {
		for i := range benchSongs {
			var song int64
			err := q.QueryRowContext(ctx, `INSERT INTO songs (title, artist, source, created_at, updated_at)
				VALUES (?, ?, 'user', ?, ?) RETURNING id`,
				fmt.Sprintf("夜の歌 %05d", (i*7919)%benchSongs), fmt.Sprintf("Artist %03d", i%500), i+1, i+1,
			).Scan(&song)
			if err != nil {
				return err
			}
			var favourite, played any
			if i%100 == 0 {
				favourite = i + 1
			}
			if i%10 == 0 {
				played = (i*31)%benchSongs + 1
			}
			if _, err := q.ExecContext(ctx, `INSERT INTO library_songs (owner, song_id, added_at, favourited_at, played_at)
				VALUES (0, ?, ?, ?, ?)`, song, 1+i/3, favourite, played); err != nil {
				return err
			}
			for pos := range 4 {
				var start any
				if i%2 == 0 {
					start = pos * 1000
				}
				var line int64
				err := q.QueryRowContext(ctx, `INSERT INTO lyric_lines (song_id, position, stanza, text, start_ms)
					VALUES (?, ?, 0, '夜の空に', ?) RETURNING id`, song, pos, start).Scan(&line)
				if err != nil {
					return err
				}
				if _, err := q.ExecContext(ctx,
					`INSERT INTO line_tokens (line_id, position, surface) VALUES (?, 0, '夜')`, line); err != nil {
					return err
				}
				if _, err := q.ExecContext(ctx, `INSERT INTO line_words
					(line_id, first_token, last_token, kind, lemma, entry_id, sense_index)
					VALUES (?, 0, 0, 'content', '夜', ?, 0)`, line, 1+(i*4+pos)%2000); err != nil {
					return err
				}
			}
		}
		for entry := range 300 {
			var card int64
			err := q.QueryRowContext(ctx, `INSERT INTO cards (kind, owner, entry_id, sense_index, label, created_at)
				VALUES ('word', 0, ?, 0, '夜', 1) RETURNING id`, 1+entry).Scan(&card)
			if err != nil {
				return err
			}
			if _, err := q.ExecContext(ctx, `INSERT INTO card_progress
				(card_id, streak, right_count, wrong_count, reviewed_at) VALUES (?, 1, 1, 0, 1)`, card); err != nil {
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

// BenchmarkSongPage times a first page and a deep page of each sort, search, and filter of a 20,000-song library:
// go test -tags integration -run '^$' -bench SongPage ./internal/features/songs
func BenchmarkSongPage(b *testing.B) {
	repo := seedLibrary(b)
	cases := []struct {
		name    string
		req     page.Request
		filters Filters
	}{
		{name: "added", req: page.Request{}},
		{name: "title", req: page.Request{Sort: SortTitle}},
		{name: "artist", req: page.Request{Sort: SortArtist}},
		{name: "played", req: page.Request{Sort: SortPlayed}},
		{name: "played only", req: page.Request{Sort: SortPlayed}, filters: Filters{Played: true}},
		{name: "search", req: page.Request{Query: "歌 01"}},
		{name: "link", req: page.Request{Query: "https://youtu.be/dQw4w9WgXcQ"}},
		{name: "synced", filters: Filters{Synced: true}},
		{name: "favourites", filters: Filters{Favourites: true}},
		{name: "artist filter", filters: Filters{Artist: "artist 042"}},
		{name: "added filter", filters: Filters{AddedFrom: 1000, AddedTo: 4000}},
		{name: "studying", filters: Filters{Progress: ProgressStudying}},
		{name: "not started", filters: Filters{Progress: ProgressNotStarted}},
	}
	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				if _, err := ListSongPage(b.Context(), repo, c.req, c.filters); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(c.name+" deep", func(b *testing.B) {
			req := c.req
			req.Limit = 100
			for range 50 {
				p, err := ListSongPage(b.Context(), repo, req, c.filters)
				if err != nil {
					b.Fatal(err)
				}
				if p.Next == "" {
					break
				}
				req.Cursor = p.Next
			}
			for b.Loop() {
				if _, err := ListSongPage(b.Context(), repo, req, c.filters); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
