---
status: accepted
date: 2026-12-01
---

# Write romaji-only lyrics in Japanese with a local converter built from the IPA dictionary

## Context and problem statement

Some songs come from the lyrics source only in romaji, which leaves no kanji, furigana, or word meanings to learn
from.

## Decision drivers

- Works offline and on every server, with no AI service set up.
- No lyrics sent to anyone.
- A wrong guess must be visible to the learner.

## Considered options

- Read the romaji as kana, then write it in kanji with kagome's IPA dictionary indexed by reading, steered by
  JMdict's common, usually-kana, and variant marks
- Ask an AI translation service to write it in Japanese
- Leave romaji songs as they are

## Decision outcome

Chosen option: the local converter. It works like an input method run backwards, with general rules: a word that
runs across a romaji space is re-cut there, an unknown word with a long vowel becomes katakana, English stays
English, and wa, o, and e on their own are particles. The song is marked `from_romaji`, and the song view says its
kanji may be wrong.

### Consequences

- Good: works everywhere, sends nothing anywhere, and takes about a second per song.
- Bad: words that sound alike are a guess (芽 or 目), since neither dictionary says how often each word is used.

### Confirmation

The converter's tests in `internal/common/morph`, the songs slice's romaji tests, and migration 022's schema cases.

## More information

Pull request #82.
