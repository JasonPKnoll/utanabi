---
status: proposed
date: 2026-12-01
---

# Choose a word's short English label from how it's translated in example sentences

## Context and problem statement

Each word shows a short English label: today, the first English word of the JMdict meaning the app picks. Inside a
meaning, JMdict lists its English words in whatever order its editors wrote them, not by how often each is the right
translation, so 心 shows "mind" where "heart" is far more usual.

## Decision drivers

- A general rule, not a hand-kept list of words.
- Works offline, from data built into `dictionary.db`.
- The learner can still correct a label for their song.

## Considered options

- Count, at dictionary build time, which of a word's English words appear in the English translations of Tatoeba's
  Japanese sentences that use it, and show the most frequent; plus a label a person can choose for a word in a song
- Prefer an English word that appears in the song's title or the line's translation
- A hand-written list of preferred labels for common words
- Keep JMdict's order

## Decision outcome

Proposed: the Tatoeba counts, with a label you choose in the word sheet for the cases they get wrong. Waiting on a
go-ahead.

### Consequences

- Good: fixes the label for every word with enough example sentences, with no list to keep.
- Bad: a bigger dictionary build, a new credit for Tatoeba's licence (CC BY 2.0 FR), and rare words keep JMdict's
  order.

## More information

Raised from Heart 111, where 心 showed "mind".
