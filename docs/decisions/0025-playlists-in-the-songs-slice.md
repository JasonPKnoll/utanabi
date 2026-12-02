---
status: accepted
date: 2026-12-02
---

# Keep playlists in the songs slice, ordered by spaced positions, and deleted with a time for Undo

## Context and problem statement

Playlists (#110, R2.6) are each owner's own lists of songs from their library, in an order they choose: made,
renamed, reordered by drag or keyboard, filled and emptied a song or a selection at a time, and deleted with a toast's
Undo rather than a confirm box (docs/ui.md, "Undo over confirm"). A playlist's songs are a list that can grow, so it
needs the songs list's search, sorts, counts, and cursor paging (record 0019), and a playlist must only ever hold songs
of its owner's own library. Three choices had to be made: which slice owns them, how the order is kept, and how a
delete is undone.

## Decision drivers

- A playlist's songs show as the library's rows do, with the same search, sorts, counts, and paging, without a second
  copy of that SQL.
- Only the owner's own songs, refused by the database as well as the code (a composite foreign key, as
  `recent_songs` has in 023).
- Reordering is one quick write, whatever the playlist's length, and never leaves two songs at one place.
- Undo brings back exactly what was there.

## Considered options

- Where: a new `playlists` slice; or the songs slice, with a `Playlists` bound service beside `Service` and `Tools`.
- Order: whole numbers 0..n renumbered on every change; fractional (REAL) positions; whole-number positions spaced
  1024 apart, a moved song taking a number in the gap, and the playlist renumbered only when a gap runs out.
- Undo of a delete: the page recreates the playlist from what it held; a soft delete (`deleted_at`), hidden from
  every read and let go later.

## Decision outcome

Chosen options: **the songs slice**, because a playlist's songs are the songs list's (`ListPage` with the filter
`playlist` and the sort `playlist`), which a separate slice couldn't reuse without importing songs; **spaced whole
numbers**, because a move or an add writes only the songs that move, while `UNIQUE (playlist_id, position)` and a
`CHECK (position > 0)` keep the order whole; and **a soft delete**, because only the server knows a long playlist's
every song, and `Restore` then brings it back exactly.

- `027_playlists.sql`: `playlists` (owner, name of 1 to 100 characters on one line, `created_at`, `updated_at`,
  `deleted_at`, and `UNIQUE (owner, id)`), with the owner triggers every owned table has; `playlist_songs`
  (`playlist_id`, `owner`, `song_id`, `position`, `added_at`), whose `(owner, playlist_id)` references `playlists`
  and `(owner, song_id)` references `library_songs`, both cascading. A song is in a playlist once.
- `songs.Playlists` (bound): `List` (by name, latest changed, or newest, searched by name, paged by cursor, with
  `hasSong` for a song's Add to playlist), `Get`, `Create` (with songs to start it), `Rename`, `Delete`, `Restore`,
  `Add` and `Move` (a selection, just before a song or at the end), and `Remove`. The use case (`playlists.go`)
  validates every input; the SQL is in `sqlite.go`, in one transaction for each change.
- A deleted playlist is hidden from every read and change, and kept for an hour (`keepDeleted`): each later delete of
  the same owner's lets go of theirs deleted before that.

### Consequences

- Good: the playlist screen is the library list with one more filter, so both interfaces' list code is reused.
- Good: reordering a 10,000-song playlist writes a row or a few; renumbering happens only after many moves into one
  gap, and then once in the transaction.
- Bad: the songs slice grows again (a third bound service). If playlists gain much more of their own (sharing, smart
  playlists), they may move out, with the shared list query moved to `internal/common`.
- Bad: a deleted playlist lingers, hidden, until its owner deletes something else; that's storage, not something
  anyone sees.

### Confirmation

`playlists_integration_test.go` covers making, renaming, adding (at the end, before a song, a song already there, and
songs outside the library refused whole), moving (up, down, to the end, a selection), renumbering when a gap runs out,
removing, deleting and restoring (and another owner's refused), letting old deletions go, the playlists list's sorts,
search, counts, and `hasSong`, and a playlist's songs through `ListPage`. `playlists_test.go` covers the use case's
validation; `schema_integration_test.go` refuses bad playlists and entries, a song outside the owner's library or in
another owner's playlist, and checks the cascades.

## More information

Issue #110 (R2.6); the interface is #111 (R2.7). Cursor paging is record
[0019](0019-cursor-paging-for-long-lists.md), and the songs list's filters record
[0020](0020-songs-list-filters-sorts-and-link-search.md).
