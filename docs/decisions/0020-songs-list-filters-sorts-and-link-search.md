---
status: accepted
date: 2026-12-02
---

# Filter, sort, and search the songs list by link on the server, with the filters bound into the cursor

## Context and problem statement

Record [0019](0019-cursor-paging-for-long-lists.md) gave the songs list (`songs.Service.ListPage`) a search, two sorts,
and keyset paging. The Library redesign (#105, R2.1) needs the rest of docs/ui.md's "Built for scale" for 10,000
songs: filters (studying, not started, synced lyrics, artist, date added; favourites and recently played follow with
their data in R2.2 and R2.3), a sort by artist, and finding a song by a pasted Spotify or YouTube link. Each choice
touches `internal/features/songs` (its use case and `sqlite.go`), `internal/common/page`, and the link parsers the
spotify and youtube slices already had.

## Decision drivers

- Filters and counts run in SQL, never by loading the library into the page.
- A cursor from one filter must never be used with another, or a page would skip or repeat songs.
- "Studying" is about the study slice's cards, but no slice imports another.
- A pasted link means the same thing everywhere it's read: playing it, adding the song, or finding it in the library.
- Measure before adding an index.

## Considered options

- Filters as a second argument to `ListPage`, validated in the use case, written into the cursor's scope
- Filters folded into `page.Request` for every list
- Filters applied in the page, after reading

## Decision outcome

Chosen option: "Filters as a second argument", because the shape of each list's filters is its own: `page.Request`
stays the same for every list, the frontend's `PagedList` already passes its filters beside the request, and
`page.Spec.Parse`'s scope binds a cursor to the filters it came from (`fault.Invalid("cursor")` otherwise).

- **Filters** (`songs.Filters`): `progress` (`studying`, `not-started`, or none), `synced`, `artist` (exact, in any
  ASCII case), and `addedFrom`/`addedTo` (milliseconds, from inclusive, to exclusive). Each is checked in the use case
  against an allow-list or a range, as `fault.Invalid` naming the field.
- **Studying** means the owner has answered a card for one of the song's word meanings or lines, or practised a line
  they pinned from it. The songs slice reads the `cards`, `card_progress`, and `pinned_phrases` tables in SQL in its
  own `sqlite.go`, without importing the study slice. A word's card is shared by every song with that meaning, so
  practising 夜 in one song counts the others with 夜 as studying too; that's the shared deck working as designed.
  A card saved but never answered doesn't count.
- **Sorts**: added (newest first), title, and artist (each artist's songs by title, songs with no artist last). A
  sort by more than one key needs a second text in the cursor, so `page.Position` gains `Then`.
- **Search by link**: the Spotify and YouTube link parsers move to `internal/common/links`, which the spotify and
  youtube slices now call too. When the search is a track or video link, the list finds the song with that Spotify
  track, or with that YouTube video as the owner's own, instead of searching titles. A bare 11-letter video ID isn't
  read as a link there, since it could be a title.
- **An index**, `library_songs_by_added` (`owner, added_at, song_id`, migration 024), for the default sort.

### Consequences

- Good: every filter and sort pages correctly through ties, with total and matched counts from the server; tests
  page each sort a row at a time under a filter.
- Good: one place reads Spotify and YouTube links; the songs slice gained no dependency on another slice.
- Bad: "studying" follows the study slice's tables. If they change, the songs slice's query must change with them;
  `songfilters_integration_test.go` writes those rows directly, so a schema change breaks it loudly.
- Bad: a word card counts for every song with that meaning, which may surprise someone who studied only one.
- Neutral: the artist filter is exact. A list of the library's artists to pick from is for the Library redesign.

### Confirmation

Unit tests check each filter's validation, link detection, and that a cursor belongs to its filters
(`songs_test.go`). Integration tests (`songfilters_integration_test.go`) cover each filter, the artist sort through
ties, studying and not started (a word, a shared word, a line, a pin, an unanswered card, another owner's card), and
search by link (another owner's video isn't found). `internal/common/links` has its own tests.

Measured with `BenchmarkSongPage` (`songpage_bench_integration_test.go`): 20,000 songs in one library, four lines
each with one word, every other song synced, and 300 answered word cards that reach about 12,000 songs. With the
pure Go driver on an M4 Pro, the first page and a page 5,000 rows down cost the same: newest first went from about
30 ms to 2 ms with the index; title, artist, search, and link 5 to 9 ms; the date and artist filters 3 to 9 ms; synced
about 23 ms and studying or not started about 33 ms, most of it in the counts, which test every song. All are well
inside the 100 ms docs/ui.md allows, so no other index was added.

## Pros and cons of the options

### Filters as a second argument to `ListPage`

- Good, because each list keeps its own filter type, and `page` stays free of any one list's fields.
- Bad, because a bound method takes two arguments, where the frontend's call must pass both.

### Filters folded into `page.Request`

- Good, because one argument.
- Bad, because `page` would carry every list's filters, or an untyped map that each slice must parse again.

### Filters applied in the page

- Bad, because it breaks docs/ui.md's rule and gets the counts wrong past the first page.

## More information

Issue #105 (R2.1). Builds on [0019](0019-cursor-paging-for-long-lists.md). Favourites (#106) and recently played
(#107) add their filter and sort to the same list.
