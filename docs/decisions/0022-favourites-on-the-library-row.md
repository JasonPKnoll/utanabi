---
status: accepted
date: 2026-12-02
---

# Keep a favourite as a time on the owner's library row, in the songs slice

## Context and problem statement

The Library redesign (#106, R2.2) lets you mark a song as a favourite with a heart, on the song view and in the song
list, and shows your favourites as a segment on the phone and a sidebar item on the desktop. A song from a lyrics
source is shared by everyone who adds it, so a favourite must be each owner's own, and the songs list must filter by
it in SQL, with its count.

## Decision drivers

- Each owner's own, scoped by `identity.Owners` like everything else.
- Gone when the song leaves the library or the user is removed, with nothing else to clean up.
- Cheap to filter and count in the songs list's one query (record 0020).

## Considered options

- A `favourited_at` column on `library_songs`
- A `favourite_songs` table of its own, keyed by owner and song
- A playlist named Favourites

## Decision outcome

Chosen option: "A `favourited_at` column on `library_songs`", because the library row is already exactly "this
owner's copy of this song": the list reads it without a join, letting the song go or removing the user takes the
mark with it, and no new triggers are needed. It's a time rather than a flag, so favourites can one day be sorted by
when they were marked; marking one again keeps the first time. The songs slice owns it (`SetFavourite`, and
`Favourites` in the list's filters), since the songs list is where it's read.

### Consequences

- Good: one migration line with a CHECK (null, or a time after 1970), a schema test for a bad row, and no new owner
  triggers.
- Good: the filter and its count cost a few milliseconds in a 20,000-song library (`BenchmarkSongPage`), so it has no
  index.
- Bad: favourites aren't a playlist; when playlists come, Favourites stays its own place, as the mockups have it.

### Confirmation

`favourites_integration_test.go` covers marking, marking again, unmarking, another owner's copy of a shared song, a
song outside the library, and the list's filter paging through; `schema_integration_test.go` refuses a favourite at
0, before 1970, or as text. The frontend's heart is tested in `FavouriteButton.test.ts` and `favourites.test.ts`, and
the e2e suite marks one from the song view and finds it under Favourites in both interfaces.

## Pros and cons of the options

### A column on `library_songs`

- Good, because it needs no join, triggers, or cleanup.
- Bad, because the library row grows a column for each such mark.

### A table of its own

- Good, because the library row stays as it is.
- Bad, because it needs its own owner triggers and a cascade from the library row, and a join in every list query.

### A playlist named Favourites

- Bad, because playlists don't exist yet, and a favourite is one tap, not a choice of list.

## More information

Issue #106 (R2.2). The list's filters are record [0020](0020-songs-list-filters-sorts-and-link-search.md).
