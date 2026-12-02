---
status: accepted
date: 2026-12-02
---

# Page long lists by cursor (keyset), with search and counts on the server

## Context and problem statement

Songs, words, people, and pins can each run to thousands of rows, and docs/ui.md says every such list searches,
filters, sorts, and counts on the server and loads a page at a time. Until now each list was one bound call that
returned everything (`songs.Service.List`), and the screen searched what it had. We need one way to ask for a page
that every slice can use, with its SQL still in its own `sqlite.go`.

## Decision drivers

- A list must never skip or repeat a row while someone scrolls, even as songs are added or deleted meanwhile.
- Each page should cost the same, however far down it is.
- One shape for every list, so the frontend has one controller and one list component.
- Slices keep their own SQL (no shared query builder, no ORM), and bound input stays untrusted.

## Considered options

- Cursor (keyset) paging: the next page starts after the last row's sort key and ID
- Offset paging: `LIMIT n OFFSET k`
- Load everything and page in the page

## Decision outcome

Chosen option: "Cursor (keyset) paging", because it is the only one of the three whose pages don't shift when rows
are added or removed between reads, and whose cost doesn't grow with the page number when an index covers the sort.

The shared, database-free part is `internal/common/page`: the `Request` (query text, a sort from the list's
allow-list, a limit with a default and a maximum, an opaque cursor), the `Page[T]` (items, the list's total, how many
match, the next cursor), the cursor's encoding, and the search helpers (`Pattern` escapes `%`, `_`, and `\` for
`LIKE`; `Terms` adds the other kana script and romaji read as kana). A cursor holds its sort in the clear, a hash of
the list, search, and filters it belongs to, and the last row's key and ID, followed by 8 bytes of SHA-256; a cursor
edited, cut short, or used with another sort or search is refused as `fault.Invalid`. Each slice writes its own
`ORDER BY` and row-value condition, always ending in the row's ID so ties keep one order. The songs list
(`songs.Service.ListPage`) is the first, and the example to follow. On the frontend, `lib/pagedList.svelte.ts` holds
a list's state (a newer search wins, and asking for more twice asks once), and `components/kit/VirtualList.svelte`
draws only the rows in view.

### Consequences

- Good: no skipped or repeated rows while scrolling; the same contract for every list; the cursor is opaque, so a list
  can change its key without the frontend knowing.
- Good: counts and search run in SQL, so a phone never holds 10,000 rows to search them.
- Bad: no jumping to page 37. A desktop table pages forward and back, or scrolls; it can't show "page 37 of 200".
- Bad: a sort must end in a unique column (the ID), and a new sort needs its own condition and, at scale, an index.
- Bad: the cursor's checksum isn't a secret (no key), so it catches mistakes and tampering by hand, not a determined
  forger. That's enough: a cursor only says where to start in the caller's own list, its values reach SQL only as
  parameters, and every query is still scoped to the owner.
- Neutral: `LIKE` ignores case for ASCII only, which covers romaji and English; Japanese has no case. Romaji finds
  kana titles, not kanji ones; that would need each title's reading stored.

### Confirmation

`internal/common/page` has unit tests for the request's limits, the cursor round trip, and refused cursors. The songs
slice's integration tests (`songpage_integration_test.go`) page through more rows than a page holds with ties on the
sort key, search with `%`, `_`, and `\`, in either kana script and in romaji, and check that another owner's songs
never appear. The frontend's `pagedList.test.ts` checks that a late answer to an older search is dropped and that
loading more twice asks once.

No index was added for the songs list: measured with 20,000 songs in one library, the newest-first page takes about
3 ms with a sort in a temporary B-tree, the counts about 1 ms, and the title sort can't use an index anyway (it sorts
on `songs`, filtered on `library_songs`). A list that measures slow adds its index in a migration.

## Pros and cons of the options

### Cursor (keyset) paging

- Good, because rows added or removed between pages never shift the next page.
- Good, because with an index on the sort, each page is a seek, whatever its depth.
- Bad, because there are no page numbers, and every sort needs a tie-breaker.

### Offset paging

- Good, because it's the simplest SQL, and allows page numbers.
- Bad, because a song added while you scroll repeats a row, and one deleted skips one.
- Bad, because `OFFSET k` reads and throws away k rows, so deep pages get slower.

### Load everything and page in the page

- Good, because it needs no server work, and search is instant once loaded.
- Bad, because it breaks docs/ui.md's rule, holds every row in memory on a phone, and grows without bound.

## More information

Issue #100 (R0.9). The pattern is described under "Built for scale" in [docs/ui.md](../ui.md).
