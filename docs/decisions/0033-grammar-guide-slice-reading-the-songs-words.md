---
status: accepted
date: 2026-12-03
---

# A grammar slice for the grammar guide, reading the songs slice's words for its examples

## Context and problem statement

Learn's grammar guide (R4.6, #122) lists every grammar point and, for each, the lines of your own songs that use it,
each opening the song at that line. The points are the hand-written list built into the app (`dictionary.Grammar`,
from `internal/dictionary/grammar.json`, about a hundred). Which lines use a point is already stored: each word of a
line has its particle or set phrase's point (`line_words.grammar_point_id`) and its conjugation steps
(`word_inflections.grammar_point_id`). Where should the guide live, and how should it find the lines?

## Decision drivers

- Slices never import one another; shared code goes to `internal/common`.
- Built for scale: a common particle (の, が) can be in tens of thousands of lines of a big library.
- The guide works without `dictionary.db`, as particle explanations already do.

## Considered options

- A new `grammar` slice: the points from the built-in list, and an owner-scoped query over the songs' tables.
- Grammar methods on the songs slice, which writes the words.
- Grammar methods on the study slice, which owns Learn.
- The examples worked out in the page from each song's words.

## Decision outcome

Chosen option: a new slice, `internal/features/grammar`, with one bound service. `Points` returns the built-in list
in its order (read once by the page, searched and grouped there, since it's small and grows only by hand). `Examples`
returns a point's lines a page at a time (`internal/common/page`, keyset by song title, song, and line), counting
them, and leaving out deleted songs; a line sung more than once in a song is one example, where it's first sung. Each
line comes in pieces with furigana from its tokens, the words that carry the point marked. Its `sqlite.go` reads the
songs slice's tables and writes nothing, as the study slice already reads songs' lines. Migration 033 indexes
`word_inflections` by grammar point, so finding a conjugation's words doesn't read every step there is
(`line_words` already had its index).

### Consequences

- Good: the guide is its own small slice; songs and study don't grow, and the list needs no dictionary.db.
- Good: the examples query is owner-scoped and paged, so it holds for a big library.
- Bad: a second slice reads the songs slice's tables, so a change to `line_words` or `word_inflections` has another
  reader to keep working (its integration tests cover it).
- Neutral: the list shows no count of each point's lines; that would mean an aggregate over every line of the library
  on each open. A point's page counts its own.
