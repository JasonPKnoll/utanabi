---
status: accepted
date: 2026-12-03
---

# Keep the reading settings per account on the server, as two choices of three and a romaji switch

## Context and problem statement

The reading aids (furigana, kana only, romaji and its style, the word-by-word gloss, and English lines) were six
switches kept in each device's `localStorage` (`utanabi.readingAids`), changed from a song's Display sheet and from
Settings, each screen loading its own copy. Some could contradict each other (words and lines both on), and a person
reading on their phone and their laptop set them twice. docs/ui.md asks for "two choices of three" and "one reading
setting, two ways in", with romaji off by default for new accounts (issue #113, R3.1).

## Decision drivers

- One setting: the song's Reading sheet and You › Reading show and change the same value, at once, on every screen.
- One person, many devices: an account should read the same way on each.
- Choices that can't contradict: Japanese is one of furigana, kanji only, or kana only; English one of off, lines, or
  word by word; romaji a switch, with its style (tōkyō or toukyou) kept while it's off.
- A song opens with the right aids at once, with no flash of the defaults while the server answers.
- Nobody loses what they chose before.

## Considered options

- A `reading_settings` table in a new `reading` slice, one row per owner, with a copy on the device for a quick start
- The same columns on `users`
- Keep them in `localStorage`, reshaped into the new model

## Decision outcome

Chosen option: "a `reading_settings` table in a new `reading` slice", because it follows the account to every device,
works for the device owner (0) on the desktop and phone apps just as recents and playlists do, and keeps the choices
honest with `CHECK` constraints. `Reading.Get` returns the settings and whether they were ever saved; `Reading.Set`
saves all four at once. One controller, `frontend/src/lib/reading.svelte.ts`, holds them for every screen: it starts
from the device's copy (`utanabi.reading`), reads the account's once it's in, and saves a change optimistically,
putting it back with a toast when the save fails. The song view's pieces still read the old switches, derived with
`aidsOf`, so nothing downstream changed shape.

Carrying over what a device had: when an account has nothing saved and the device has the old switches, they're turned
into the new model (`fromAids`: kana wins over furigana, as it did on screen; word by word wins over lines, since it's
the most English; romaji keeps its style) and saved, once, and the device's old copy is forgotten. An account that
has its own already keeps them, and a new account on a device that had someone else's starts from the defaults, so
romaji is off for every new account.

"Word by word" shows each word's English under it and no line sentences: the two are one choice now, and keeping a
line translation out of it means turning it on never starts a translation (which may run a model or call a paid
service) that the person didn't ask for.

### Consequences

- Good: one setting on every device and screen; contradictory combinations can't be saved.
- Good: the song view still opens at once with the device's copy; the server's answer replaces it if different.
- Bad: one more call as the app opens, and a write per change.
- Bad: someone who had both words and lines on loses the line sentences under the gloss; they choose Lines to get them.

### Confirmation

`internal/features/reading` has unit tests for the use case and integration tests for both queries;
`internal/store/schema_integration_test.go` proves the table refuses a choice that isn't one, a second row per owner,
and an owner who isn't a user. `frontend/src/lib/reading.test.ts` covers the carry-over, the defaults for a new account,
and a change that fails. The e2e tests change them in the song view and in Settings and read them back from the server.

## Pros and cons of the options

### A table in a new slice

- Good, because it's owner-scoped like every other piece of a person's data, and small.
- Bad, because it's one more slice and service to bind.

### Columns on `users`

- Good, because no new table.
- Bad, because the desktop and phone apps have no user row (the owner is the device, 0).

### `localStorage`, reshaped

- Good, because no server work.
- Bad, because each device keeps its own, which is what docs/ui.md asks to end.

## More information

Issue #113 (R3.1). The choices and their words are in `frontend/src/lib/reading.svelte.ts`; the shared control is
`frontend/src/components/ReadingChoices.svelte`.
