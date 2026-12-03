---
status: accepted
date: 2026-12-03
---

# Count cards a day in the owner's own time zone, sent by their device, for a daily goal and a streak

## Context and problem statement

Learn shows a daily card goal and a streak of days that met it ("12-day streak · 18 of 30 today", issue #118, R4.2),
and You › Study sets the goal, 30 cards by default. The study slice kept only each card's last answer
(`card_progress.reviewed_at`), not how many were answered on which day, and nothing said when a person's day starts:
on a server, the server's clock and its zone aren't theirs. `study_streak` (right answers in a row that learn a card)
is a setting for the whole app in `settings.json`, so it's no model for a goal each person chooses.

## Decision drivers

- A day is the person's own: answering at 23:30 in Tokyo counts for that evening, not for the server's date.
- Each person's goal and streak are theirs, on every device, as the reading settings are (decision 0027).
- Meeting the goal is final for that day: raising the goal later mustn't undo a day already met, nor break a streak.
- Cheap on every answer, and a streak read without walking every answer ever made.
- No zone database to ship by hand, and nothing a device sends goes unchecked.

## Considered options

- A count of cards for each owner and day, the day taken in a time zone the device sends and the server keeps
- A log of every answer's time, grouped into days when read with the zone sent then
- The device sends its UTC offset with every answer

## Decision outcome

Chosen option: "A count for each owner and day, in a time zone the device sends". `study_settings` keeps each owner's
daily goal (null for the default, 30) and time zone (an IANA name, such as Asia/Tokyo, null for the server's own);
`study_days` keeps, for each owner and date in that zone, how many cards they answered (a pinned line practised
counts as one, as it's scheduled as one) and whether the day met its goal. Each answer adds one in the same
transaction as its progress, and the answer that reaches the goal in force then sets `met`, which stays set. Today
counts as met once its cards reach the goal now, so lowering the goal shows at once. The streak is the run of met days
that reaches today, or yesterday while today isn't met yet; the best streak is the longest run. Both are worked out
when read, from the owner's days, newest first.

The app sends the device's zone (`Intl.DateTimeFormat().resolvedOptions().timeZone`) once a person is in
(`Study.SetTimeZone`), so it follows them when they travel, and the server writes it only when it changed. The
server checks it with `time.LoadLocation`, refusing "Local" and anything that isn't a zone name, and the column's
`CHECK` allows only the characters zone names use. The binary carries Go's zone database (`time/tzdata`, about
450 KB), since Windows and the phones may have none for Go to read.

`Study.Today` returns `{goal, doneToday, met, streak, bestStreak}` for the Learn hubs (R4.3, R4.4); `SetDailyGoal`
takes 1 to 500.

### Consequences

- Good: a day is the person's own, on a server or on the device, and the goal and streak follow the account.
- Good: an answer costs one more upsert in its transaction; a streak reads one row per day studied.
- Bad: a day is fixed by the zone at the time of each answer, so flying east can make a day short, or two answers
  land on the next date; and answers made before the app first sends a zone count in the server's.
- Bad: the binary is about 450 KB larger for the zone database.
- Neutral: an answer counts whether right or wrong; the goal is about practice, not score.

### Confirmation

`daily_test.go` covers the streak and best streak through met and missed days, month ends, a lowered goal, a day
ahead in another zone, and the zone's day boundary, and refuses bad goals and zones. `daily_integration_test.go` counts
card and pinned-line answers by day, keeps a met day met when the goal rises, counts no refused answer, keeps each
owner's days their own, and removes them with the account. `schema_integration_test.go` proves the tables refuse a bad
goal, zone, date, or owner. The e2e test sets a goal in Settings, reloads, and finds it on Learn.

## Pros and cons of the options

### A count for each owner and day, in a zone the device sends

- Good, because answers and reads are both small, and a met day stays met.
- Bad, because the day is fixed when the answer is made.

### A log of every answer

- Good, because days could be drawn again in any zone, after the fact.
- Bad, because it grows with every answer forever, and a streak reads all of it.

### A UTC offset with every answer

- Good, because nothing is kept but the count.
- Bad, because every answering call (cards, line cards, pinned lines) changes shape, and an offset can't say when a
  daylight-saving change moves it.

## More information

Issue #118 (R4.2). The frontend controller is `frontend/src/lib/studyDay.svelte.ts`; the phone's Learn hub shows the
line now, and the full Learn hubs come with R4.3 and R4.4.
