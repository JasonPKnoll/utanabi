import { describe, expect, it } from "vitest";

import {
  afterAnswer,
  front,
  inPlay,
  reviewIn,
  sessionCount,
  sessionOf,
  sessionSize,
  startSession,
  type Session,
} from "./studyQueue";

const cards = [
  { id: 1, learned: false, due: true, started: false },
  { id: 2, learned: true, due: false, started: true },
  { id: 3, learned: false, due: true, started: true },
  { id: 4, learned: false, due: true, started: false },
];

const many = Array.from({ length: 25 }, (_, i) => ({ id: i + 1, learned: false, due: true, started: false }));

describe("startSession", () => {
  it("holds the cards still to learn", () => {
    const s = startSession(cards);
    expect([...s.playing, ...s.waiting].sort()).toEqual([1, 3, 4]);
  });

  it("holds every card when asked", () => {
    const s = startSession(cards, { all: true });
    expect([...s.playing, ...s.waiting].sort()).toEqual([1, 2, 3, 4]);
  });

  it("puts the cards already started first", () => {
    expect(startSession(cards).playing[0]).toBe(3);
  });

  it("puts learned cards due for review before all", () => {
    const due = [...cards, { id: 5, learned: true, due: true, started: true }];
    expect(startSession(due).playing.slice(0, 2)).toEqual([5, 3]);
  });

  it("leaves out learned cards not due yet, unless asked for all, and then puts them last", () => {
    expect(startSession(cards).playing).not.toContain(2);
    const s = startSession(cards, { all: true });
    expect([...s.playing, ...s.waiting].at(-1)).toBe(2);
  });

  it("takes a session's worth, a few in play", () => {
    const s = startSession(many);
    expect(s.playing).toHaveLength(inPlay);
    expect(sessionCount(s)).toBe(sessionSize);
  });

  it("shuffles them", () => {
    // With random always 0, each card swaps with the first.
    expect(startSession(many.slice(0, 4), { random: () => 0 }).playing).toEqual([2, 3, 4]);
  });
});

describe("sessionOf", () => {
  it("keeps the cards in order", () => {
    expect(sessionOf([5, 6, 7, 8])).toEqual({ playing: [5, 6, 7], waiting: [8], done: 0 });
  });
});

describe("afterAnswer", () => {
  const session: Session = { playing: [1, 2, 3], waiting: [4, 5], done: 0 };

  it("sends a right card to the back", () => {
    expect(afterAnswer(session, true, false)).toEqual({ playing: [2, 3, 1], waiting: [4, 5], done: 0 });
  });

  it("brings a wrong card back after the others in play", () => {
    expect(afterAnswer(session, false, false)).toEqual({ playing: [2, 3, 1], waiting: [4, 5], done: 0 });
  });

  it("brings a wrong card back after a few others", () => {
    const wide: Session = { playing: [1, 2, 3, 4, 5], waiting: [], done: 0 };
    expect(afterAnswer(wide, false, false).playing).toEqual([2, 3, 4, 1, 5]);
  });

  it("brings in the next card only once one leaves", () => {
    expect(afterAnswer(session, true, true)).toEqual({ playing: [2, 3, 4], waiting: [5], done: 1 });
  });

  it("asks the last card again until it leaves, then ends", () => {
    const last: Session = { playing: [1], waiting: [], done: 9 };
    expect(front(afterAnswer(last, true, false))).toBe(1);
    const over = afterAnswer(last, true, true);
    expect(front(over)).toBeUndefined();
    expect(sessionCount(over)).toBe(10);
  });

  it("leaves an empty session as it is", () => {
    const empty: Session = { playing: [], waiting: [], done: 0 };
    expect(afterAnswer(empty, true, true)).toBe(empty);
  });
});

describe("reviewIn", () => {
  const hour = 3_600_000;
  it.each([
    [-hour, "now"],
    [0.4 * hour, "in an hour"],
    [5 * hour, "in 5 hours"],
    [24 * hour, "tomorrow"],
    [3 * 24 * hour, "in 3 days"],
    [14 * 24 * hour, "in 2 weeks"],
    [90 * 24 * hour, "in 3 months"],
  ])("%d ms ahead is %s", (ahead, want) => {
    expect(reviewIn(1_000_000 + ahead, 1_000_000)).toBe(want);
  });
});
