---
status: accepted
date: 2026-12-03
---

# A lookup slice for the dictionary, ranking JMdict in plain SQL over dictionary.db as it is

## Context and problem statement

Learn's dictionary lookup (R4.8, #124) looks up any word of JMdict, in your songs or not: by how it's written (空),
how it's read, in either kana or in romaji (そら, ソラ, sora), or what it means in English (sky), best match first, a
page at a time, with each word's page of every spelling, reading, and meaning, and the lines of your songs that use
it. `dictionary.db` has some 220,000 entries, 510,000 spellings with readings, and 250,000 senses whose glosses are
JSON arrays. It had lookups by exact spelling and reading only (`Lookup`), and meaning matches within given entries
(`SensesMatching`). Where should the lookup live, and how should it search?

## Decision drivers

- Slices never import one another; the songs slice's word sheet already shows a word's meanings.
- Prefer no change to `dictionary.db`'s schema: a change means rebuilding every copy and bumping its version.
- Built for scale and quick: every search answers well inside a second, typed letter by letter.
- The app runs without `dictionary.db`, and says so.

## Considered options

- A full-text index (FTS5) of glosses and readings in `dictionary.db`, which means a schema change and a rebuild.
- Ranked plain SQL over the tables as they are: spellings and readings by their indexes, as ranges (a prefix is
  `form >= ? AND form < ? || U+10FFFF`), and meanings by a scan of the senses with a `LIKE` on the gloss list as text,
  so most senses are passed over before their glosses are read.
- Search methods on the songs slice, beside `LookupWord`.

## Decision outcome

Chosen option: plain SQL in `internal/dictionary` (`Search`, `Size`), and a new slice, `internal/features/lookup`, for
the bound service (`Status`, `Search`, `Entry`, `Examples`). A search ranks each entry by its best match, packed in one
number the cursor keeps (`dictionary/search.go`): the word itself, then words that start with it, then meanings that
are it ("to eat" for eat), have it as a word, start a word with it, or have it anywhere, each with common words first.
Kana is folded to hiragana for readings, and romaji is read as kana through `page.Terms`. Measured on the real
`dictionary.db`, a search takes 1 to 50 ms, and the worst, a two-letter English word in 60,000 glosses, about 280 ms.
`Entry` describes a word's codes in words, shows its usual spelling (its kana for a word usually written in kana),
hides search-only spellings, and links the grammar points a particle or other function word stands for, by pattern.
`Examples` is the grammar guide's query (decision 0033) by `line_words.entry_id`, whose index already exists. The
frontend draws a word with the word sheet's `WordDetails`, and the lines with the grammar guide's, now shared as
`SongLines`. No table or migration is added.

### Consequences

- Good: no schema change; any `dictionary.db` of version 1 searches as it is.
- Good: the songs slice doesn't grow; the lookup is its own slice, reading the songs' words as the grammar slice does.
- Bad: meaning search scans the senses, so it slows with a short, common English word; one letter isn't searched as a
  meaning at all. FTS5 is the step if that ever matters.
- Bad: the examples query and its pieces are written twice, here and in the grammar slice, since slices don't share
  code; their tests cover both.
