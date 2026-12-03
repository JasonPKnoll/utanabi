---
status: accepted
date: 2026-12-03
---

# Work out the words list from the library on each read, one row per word meaning

## Context and problem statement

Learn › Words lists a person's words as learning, learned, and new, with what's due, searched, filtered by song and
part of speech, sorted, and counted, for libraries of 10,000 words (docs/ui.md, "Built for scale"; issue #117, R4.1).
Until now the study slice only knew a song's deck at a time: a word card is made the first time its song's deck or
path opens, so most of a library's words have no card, and a word's English is in `dictionary.db`, a separate file.
We need one bound call, `study.Service.WordPage`, with the shape of every other list (ADR 0019).

## Decision drivers

- "Your words" should be every word in your songs, not only the ones whose deck you happened to open, and what you've
  learned should stay learned when a song leaves the library.
- One row per word meaning, as the decks and cards have it: 空 as sky and 空 as empty are two things to learn.
- Learned and due must agree with the flashcards (`review.go`), which take the streak goal from config.
- Search by word, reading (either kana script, or romaji), and English, without attaching `dictionary.db` to the app
  database (ADR 0005).
- No second copy of the library's words to keep in step with every song added, rebuilt, deleted, or restored.

## Considered options

- Work the list out from the library's lines, the cards, and their progress on each read
- Keep a table of each owner's words, refreshed as their library changes
- Make a card for every word as a song is added, and list cards

## Decision outcome

Chosen option: "Work it out on each read". Your words are each word meaning (JMdict entry and sense) sung in a song of
your library, plus each word you've answered whose songs have since left it. A word is new until its card is first
answered (a card made by opening a deck but never answered is still new), learning while its streak is under the goal,
and learned from then on; due means learning, or learned with its review time come, so a new word is never due. The
due time is worked out in SQL from the same gaps as `review.go` (`reviewGapSQL`, with a test that pins it to them).

One statement reads a page: it works out every word once (a materialized CTE), counts them by status under the search,
song, and part of speech, and joins those counts to the page's rows, sorted due first (due longest ago, then the next
to come due, new words last) or by reading, and paged by cursor. A word's key is its entry and sense packed into one
number, `entry_id * 1000 + sense_index`, which sorts as the pair does and ends each sort; words with a sense index of
1000 or more, which JMdict doesn't have, are left out so two can never share a key. Part of speech is coarse (noun,
verb, adjective, adverb, other), from the word's head token and its conjugation class, so a na-adjective is an
adjective as learners know it.

Search by English is two steps: when the search has a Latin letter, the slice asks `dictionary.db` which senses of
your words' entries have a gloss containing it (`Dictionary.SensesMatching`, through the `MeaningSearch` port), and
the page matches those keys as well as word and reading. A search in kana or kanji skips that step.

### Consequences

- Good: nothing new to keep in step; a song added, rebuilt, or deleted shows in the list at the next read.
- Good: the list, the decks, and the songs' progress all count words the same way.
- Bad: every page reads the whole library's words. Measured with 10,000 words sung across 400 songs of 40 lines
  (`words_bench_integration_test.go`, pure Go SQLite on an M4 Pro), a page takes about 75 ms, whatever its depth or
  filter; a search in romaji or English about 120 ms, of which about 35 ms is finding your words' entries for the
  dictionary. About half of the 75 ms is gathering the library's word meanings (48,000 line words grouped into 10,000);
  the rest is reading each one's card, progress, and head token.
- Bad: an index doesn't help much: a covering partial index on `line_words (line_id, entry_id, sense_index)` saved
  under 10%, so none was added. If real libraries make the list slow, the next step is a per-owner table of word
  meanings refreshed when the library changes, the second option below.
- Neutral: a word's meaning on the list is the one it has in your songs; searching for its other meanings doesn't find
  it.

### Confirmation

`words_integration_test.go` pages through every sort and status a row at a time, counts by status, searches by word,
reading, katakana, romaji, and meaning (and `%` and `_` as themselves), filters by song (refusing one outside the
library) and part of speech, keeps a practised word from a deleted song, and keeps another owner's words out.
`words_test.go` covers the filters' validation, when the dictionary is asked, and the schedule of each word;
`internal/dictionary`'s `TestSensesMatching` covers the gloss search. `BenchmarkWordPage` measures it.

## Pros and cons of the options

### Work it out on each read

- Good, because it can't fall out of step with the library.
- Bad, because its cost grows with the library, not the page.

### A table of each owner's words

- Good, because a page would read 10,000 rows from an index instead of grouping 48,000.
- Bad, because it must be refreshed whenever a song is added, deleted, restored, or rebuilt, which the songs slice
  does, and the study slice can't hook into; a stale fingerprint check or triggers on shared `line_words` rows would be
  the price.

### A card for every word as a song is added

- Good, because the list would be the cards alone.
- Bad, because adding a song would write a card per word for every owner of it, and the songs slice would write the
  study slice's table.

## More information

Issue #117 (R4.1). The frontend's controller is `frontend/src/lib/wordList.svelte.ts`, for R4.5's Words screen. ADR
0019 is the paging this follows.
