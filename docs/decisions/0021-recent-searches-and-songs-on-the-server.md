---
status: accepted
date: 2026-12-02
---

# Keep recent searches and songs per account on the server, in a slice of their own

## Context and problem statement

The desktop's search palette (Ctrl or Cmd+K) and the phone's search screen offer your recent searches and the songs you
opened lately before you type (docs/ui.md, "Recognition over recall"). Nothing kept either: the songs table has no
"last opened", and searches were never saved. Where should they live, and which slice owns them?

## Decision drivers

- One person, many devices: a server account used from a phone and a laptop should see the same recents.
- Every repository query is scoped to its owner (`identity.Owners`); a recent song must be a song in your library.
- Small and bounded: recents are a help, never a history that grows without end.
- No slice imports another.

## Considered options

- Two tables in a new `recents` slice, kept on the server, the newest 20 of each per owner
- The same tables inside the songs slice
- Browser storage (`localStorage`) on each device

## Decision outcome

Chosen option: "Two tables in a new `recents` slice", because they follow the account to every device, and the slice
stays small and owns one job: searching happens in the songs slice and the search screen, opening a song in the song
view, and neither is the natural owner of "recent".

`recent_searches` keeps `(owner, query, used_at)`, the query normalized as a list's search is, unique per owner;
`recent_songs` keeps `(owner, song_id, opened_at)` with a foreign key to `library_songs`, so letting a song go from
your library, or removing the user, takes it from your recents. Adding one keeps the newest 20 and lets the rest go,
in the same transaction. The song view calls `OpenedSong` as it opens a song; search calls `AddSearch` when you search
(Enter, a recent search again, or choosing a result), never on every keystroke, and never for a link.

### Consequences

- Good: the same recents on every device; bounded at 20 rows of each per owner; cleared with one call, with Undo.
- Good: the palette and the phone's search screen share one controller (`lib/recents.svelte.ts`).
- Bad: one more call as each song opens, fire and forget; on the desktop and phone apps, it's one more write to the
  local database.
- Bad: a search you'd rather not keep is kept until it ages out or you clear them.

### Confirmation

`internal/features/recents` has unit tests for the use case and integration tests for every query, and
`internal/store/schema_integration_test.go` proves the tables refuse a bad row, a song outside the owner's library,
and an owner who isn't a user. The e2e tests check the palette on the desktop and the recents on the phone.

## Pros and cons of the options

### Two tables in a new `recents` slice

- Good, because it's small, owner-scoped, and follows the account.
- Bad, because it's one more slice and service to bind.

### The same tables inside the songs slice

- Good, because no new slice.
- Bad, because the songs repository port is already large, and every fake of it would grow.

### Browser storage on each device

- Good, because no server work at all.
- Bad, because each device would have its own recents, and the app's rule keeps state that must persist on the server.

## More information

Issue #104 (R1.4). The palette's options are in `frontend/src/lib/palette.svelte.ts`.
