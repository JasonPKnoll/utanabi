---
status: accepted
date: 2026-12-03
---

# Delete a song with Undo by hiding its library row for an hour

## Context and problem statement

Deleting a song (#112, R2.8) happens at once, with a toast that can undo it for about 8 seconds, not a confirm box
(docs/ui.md, "Undo over confirm"). Undo must bring back everything the owner had of the song: study progress, the
favourite, when it was last played and the line, its places in playlists, pinned lines, word times, sung readings,
offsets, the matched video, and recents. Until R2.8, deleting removed the owner's `library_songs` row, and its
cascades and triggers took all of that, and the song itself when no other library held it. The delete works on a
selection too (the desktop's Delete key).

## Decision drivers

- Undo restores exactly what was there, however much hangs off the song, with no copy of it to keep in step.
- Every owner-scoped read hides a deleted song at once: the library, playlists, recents, study, Spotify, YouTube,
  translations, and the Admin page's counts.
- Deleted songs still go for good, with what belonged to them, so the database doesn't keep them forever.

## Considered options

- A soft delete: `library_songs.deleted_at`, hidden from every query, let go for good later.
- A restore token: delete as before, after saving a snapshot of every owned row that cascades from the song.
- Delete after the toast: the page hides the song and calls Delete only once Undo's time is up.

## Decision outcome

Chosen option: "A soft delete", because the library row is already what everything of the owner's hangs off: while
it stays, nothing cascades, and Undo is one update. `028_deleted_songs.sql` adds `deleted_at` (null, or a time after
1970) and a partial index for the rows to let go. `Service.Delete(ids)` hides up to 500 songs at once, all or none,
and lets go for good the owner's songs deleted more than an hour before (`keepDeleted`, as playlists in record 0025);
`Service.Restore(ids)` brings them back. Every query that reads `library_songs` for an owner adds
`deleted_at IS NULL`, in the songs, study, recents, Spotify, YouTube, translations, and accounts slices, each with a
test that a deleted song is hidden. Adding a deleted song from a lyrics source again brings it back as it was
(`AddSavedSong`), since its row is still there.

### Consequences

- Good: Undo is exact and cheap, for one song or a selection; the cascades and triggers that run when a row goes for
  good are the same as before.
- Bad: every owner-scoped query must remember `deleted_at IS NULL`; a new one that forgets would show a deleted song
  for up to an hour. The tests that read each slice's queries with a deleted song catch the existing ones.
- Bad: a deleted song lingers, hidden, until its owner deletes something else an hour or more later; it's storage,
  not something anyone sees.

### Confirmation

`deleted_integration_test.go` covers hiding from every read and change in the songs slice, Undo bringing back the
song, its favourite, last played, playlist place, word times, offset, pin, and recent, all-or-none deletes, another
owner's refused, letting go an hour on (taking the song and its recents), and adding a deleted song again. Each other
slice's integration tests read with a deleted song, and `schema_integration_test.go` refuses a bad `deleted_at`. The
e2e suite deletes a song, undoes it, and deletes it again in both interfaces.

## Pros and cons of the options

### A restore token

- Good, because nothing else changes how it reads.
- Bad, because the snapshot must list every table that cascades from a library row, and stay in step as tables are
  added; a missed one is lost on Undo.

### Delete after the toast

- Good, because the server stays as it is.
- Bad, because closing the window or going offline within those seconds loses the delete, or the Undo, and other
  screens and devices show the song meanwhile.

## More information

Issue #112 (R2.8). Playlists' own delete with Undo is record [0025](0025-playlists-in-the-songs-slice.md).
