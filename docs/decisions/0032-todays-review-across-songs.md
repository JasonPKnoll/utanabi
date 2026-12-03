---
status: accepted
date: 2026-12-03
---

# Today's review: the word cards due across your songs, then the pinned lines due

## Context and problem statement

Learn's hub (R4.3, the phone; R4.4, the desktop's Learn › Today) leads with one action, Start today's review, and the
phone's Learn tab carries a badge of what's due. Until now a word card could only be asked from its song's quiz
(`Study.Deck`), one song at a time, and the badge counted only pinned lines (`Study.PinCount`). The hub also lists
the songs you're studying, which no query gave with titles and progress.

## Decision drivers

- One primary action: everything due today, from one button, whatever song it's from.
- Reuse what works: the same cards, progress, schedule, and daily count as each song's quiz and the Pinned lines
  practice, so an answer anywhere counts everywhere.
- Cheap where it's asked often: the badge is read on every move between screens.
- Built for scale: thousands of words and hundreds of songs.

## Considered options

- A review over every song: a new `Study.Review` that reads the word cards due across the library, asked on the
  quiz's own card (`WordCard`) in sessions of ten, then hands on to the Pinned lines practice for the lines due.
- Start the first song's quiz with anything due, then the next song's.
- One mixed queue of word cards and pinned lines in a new screen.

## Decision outcome

Chosen option: a review over every song, words first, then pinned lines. Three bound methods in the study slice
(`today.go`):

- `Due`: how many word cards and pinned lines are due. Word cards due are counted from `cards` and `card_progress`
  alone: every word card with progress is one of your words, so this is the words list's due count (record 0029)
  without working out the whole list. It backs the phone's Learn badge.
- `Overview`: Learn's summary, the words list's counts by status (`WordPage`'s own statement, one row), the pinned
  lines' count, and up to five of the songs you're studying, the most recently studied first, with how many there are.
  "Studying" is the songs list's Studying filter (a word or line card answered, or a pinned line practised); each song
  shows its words learned of its words, as the library's progress does, and how many are due. Lines learned need a
  song's path worked out, so the hub shows words.
- `Review`: up to 100 of the word cards due, the longest due first, each with a line it's sung in (as the words list
  takes it) and that line's furigana, plus how many words and pinned lines are due in all. A card leaves the review
  once it's learned again or reviewed right, as in the quiz. The pinned lines due follow on `#/pinned/practice`, the
  Pinned lines screen's practice started on arrival.

### Consequences

- Good: Start today's review covers everything due; the badge counts it; nothing new is stored.
- Good: the review reuses the quiz's card, queue, and `Study.Answer`, so streaks, reviews, and the daily goal stay one.
- Bad: two steps rather than one queue, words then pinned lines; the review hands over to the Pinned lines screen.
- Bad: a common word answered in one song counts every song it's in as studied, as the Library's filter already does.

### Confirmation

Integration tests (`today_integration_test.go`) check that `DueWords` equals the words list's due count, the order and
lines of `DueCards`, and `StudiedSongs`' order, counts, and next review; unit tests check the use cases.

## Pros and cons of the options

### A review over every song

- Good, because one button reaches all that's due, and the cards ask what the quiz asks.
- Bad, because a new screen (`screens/Review.svelte`) and bound method.

### The songs' quizzes one after another

- Good, because nothing new on the server.
- Bad, because each quiz reads and makes its song's whole deck, and new words would mix into a review.

### One mixed queue

- Good, because one session.
- Bad, because a word card is typed and a pinned line is self-graded: one screen would hold both ways of asking.

## More information

R4.3 (#119) and R4.4 (#120). Records 0029 (the words list) and 0030 (the daily goal) are what this builds on.
