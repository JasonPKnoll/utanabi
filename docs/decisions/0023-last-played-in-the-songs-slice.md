---
status: accepted
date: 2026-12-02
---

# Keep when each song was last played, and its line, on the library row in the songs slice, apart from recents

## Context and problem statement

The Library redesign (#107, R2.3) remembers when each song was last played and the line you were on: the desktop has
Recently played in its sidebar, and the phone's Library a Continue card that goes back to that line and a list sorted
by Recently played. R1.4's recents slice (record [0021](0021-recent-searches-and-songs-on-the-server.md)) already
records the songs you opened (`recent_songs`), for the search palette. Should last played live there, or in the
songs slice?

## Decision drivers

- Recently played is a sort and a filter of the songs list (record 0020), so it must be in the same SQL as the rest
  of the list, paged by cursor, for 10,000 songs.
- Every song in the library has a last played time, or none; recents keeps only the newest 20.
- No slice imports another.
- Writes come often, as the line moves, so they must be cheap and throttled.

## Considered options

- `played_at` and `played_line` columns on `library_songs`, in the songs slice
- More columns on `recent_songs`, in the recents slice
- A `song_plays` table of its own

## Decision outcome

Chosen option: "Columns on `library_songs`, in the songs slice", because the songs list reads them in its one
query without a join, every song in the library has one, and they go with the library row as favourites do (record
0022). Recents stays what it is: a short list of what you opened lately, for the palette, trimmed to 20, which a
list of 10,000 songs can't sort by.

- `Played(id, line)` saves the time and the line's position. The line must be one the song has (or 0 for a song
  with none), and the song in the caller's library; otherwise it's not found. The song view calls it at once on
  opening a song (opening is playing, for Continue), then at most every 15 seconds as the line moves, and once more
  as you leave (`lib/lastPlayed.ts`).
- `Continue()` returns the song played last, its line, and how many lines it has, or null.
- The songs list gains the `played` sort (latest first, songs never played after, newest first) and the `played`
  filter. An index on `(owner, coalesce(played_at, 0), song_id)` serves the sort.

### Consequences

- Good: Recently played pages like any other sort: about 2 ms for a page at any depth in a 20,000-song library,
  with the index (`BenchmarkSongPage`).
- Good: one owner's plays are never another's, even for a shared song.
- Bad: opening a song and playing it count the same; the app doesn't know whether the music ran. That's what
  Continue needs: the place you were reading.
- Bad: two places say "you opened this lately", `recent_songs.opened_at` and `library_songs.played_at`. They answer
  different questions (the palette's short list, and the list's sort), and the song view writes both.
- Bad: a line saved in the last seconds before the page closes can be lost, since the last save goes out as you
  leave the song view, not as the tab closes.

### Confirmation

`played_integration_test.go` covers saving, the latest winning, a line the song doesn't have, a song outside the
library, a song with no lines, another owner's plays, and the sort and filter paging through ties;
`schema_integration_test.go` refuses a time of 0, a line without a time, and a line before the first.
`lastPlayed.test.ts` checks the throttle, and the e2e suite plays a line and finds it in Recently played (desktop)
and in Continue (phone), which opens at that line.

## Pros and cons of the options

### Columns on `library_songs`

- Good, because the list's sort needs no join, and there's nothing to clean up.
- Bad, because the library row keeps growing marks of its own.

### Columns on `recent_songs`

- Good, because recents already writes when a song opens.
- Bad, because recents keeps 20 songs, so it can't sort a library, and the songs list would have to read another
  slice's table for its main sort.

### A table of its own

- Good, because it could keep a history of plays.
- Bad, because a history isn't asked for, and it needs owner triggers and a join for the list.

## More information

Issue #107 (R2.3). Records [0020](0020-songs-list-filters-sorts-and-link-search.md),
[0021](0021-recent-searches-and-songs-on-the-server.md), and [0022](0022-favourites-on-the-library-row.md).
