---
status: accepted
date: 2026-12-03
---

# Unpin a line with Undo by hiding its pin for an hour

## Context and problem statement

Pinning a line from the song view (#116, R3.4) happens at once, with Undo in a toast, and so does unpinning, in the
song view and on the Pinned lines screen (docs/ui.md, "Undo over confirm"). Undo of a pin is an unpin. Undo of an
unpin has to bring the pin back as it was, with your note and your progress on it (streak, answers, when it's due),
but `Unpin` deleted the `pinned_phrases` row, and pinning the same place again made a new one with none of that.

## Decision drivers

- Undo restores the pin exactly, note and progress too.
- Every read of pinned lines hides an unpinned one at once: the song's pins, Pinned lines, their count, practice, and
  the Library's Studying filter.
- Unpinned lines still go for good, so they aren't kept forever.

## Considered options

- A soft unpin: `pinned_phrases.unpinned_at`, hidden from every query, let go an hour on, as songs (record 0026).
- Re-pin from the page: Undo calls `Pin` again with the old range and `SetPhraseNote` with the old note.
- Unpin after the toast: the page hides the pin and calls `Unpin` only once Undo's time is up.

## Decision outcome

Chosen option: "A soft unpin", the pattern record 0026 set for songs. `030_unpinned_phrases.sql` adds `unpinned_at`
(null, or a time after 1970) and a partial index for the rows to let go. `Unpin` hides a pin and lets go for good the
owner's pins unpinned more than an hour before (`keepUnpinned`); the new bound method `Repin(id)` brings one back and
returns it as the app shows it. The study slice's reads and writes of pins (`Phrases`, `PhraseProgress`,
`SetPhraseNote`, `AnswerPhrase`) and the songs slice's Studying filter add `unpinned_at IS NULL`. Pinning the same
place again brings an unpinned pin back too, with its progress, since the row is still there under the same unique
key.

### Consequences

- Good: Undo is exact and one update; the page needs nothing kept but the pin's ID.
- Bad: every query of `pinned_phrases` must remember `unpinned_at IS NULL`; the integration tests read with an
  unpinned pin to catch the existing ones.
- Bad: an unpinned pin lingers, hidden, until its owner unpins something else an hour or more later.

### Confirmation

`sqlite_integration_test.go` in the study slice covers hiding (reads, notes, answers), Repin bringing back the note
and progress, pinning the same place again, another owner's refused, and letting go an hour on;
`songfilters_integration_test.go` checks an unpinned practised pin isn't Studying; `schema_integration_test.go`
refuses a bad `unpinned_at`. The e2e suite pins, undoes, unpins, and undoes in both interfaces.

## Pros and cons of the options

### Re-pin from the page

- Good: no schema change.
- Bad: the progress is lost, and the pin gets a new ID and date, so it moves in Pinned lines.

### Unpin after the toast

- Good: no schema change, and the pin is exact.
- Bad: closing the page in those 8 seconds leaves the pin pinned, and every other screen and device sees it meanwhile.
