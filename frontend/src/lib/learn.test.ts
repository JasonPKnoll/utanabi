import { describe, expect, it } from "vitest";

import type { Overview, StudiedSong } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import {
  cards,
  dueCount,
  LearnScreen,
  reviewTarget,
  songNext,
  songShare,
  songWords,
  tools,
  wordShares,
  type LearnCalls,
} from "./learn.svelte";
import { pinnedHref, pinnedPracticeHref, reviewHref } from "./route";

const overview = (change: Partial<Overview> = {}): Overview => ({
  words: { new: 140, learning: 86, learned: 214, due: 24 },
  pins: { pinned: 5, due: 3 },
  songs: [],
  studying: 0,
  ...change,
});

const song = (change: Partial<StudiedSong> = {}): StudiedSong => ({
  songId: 1,
  title: "夜明けのメロディ",
  artist: "",
  words: 96,
  wordsLearned: 41,
  wordsDue: 0,
  nextDueAt: 0,
  ...change,
});

const settle = () => new Promise((resolve) => setTimeout(resolve, 0));

describe("today's review", () => {
  it("counts the word cards and pinned lines due", () => {
    expect(dueCount(overview())).toBe(27);
  });

  it("starts with the words, then the pinned lines, and nowhere with nothing due", () => {
    expect(reviewTarget(overview())).toBe(reviewHref);
    expect(reviewTarget(overview({ words: { new: 1, learning: 0, learned: 3, due: 0 } }))).toBe(pinnedPracticeHref);
    expect(
      reviewTarget(overview({ words: { new: 1, learning: 0, learned: 3, due: 0 }, pins: { pinned: 2, due: 0 } })),
    ).toBeNull();
  });

  it("counts cards in words", () => {
    expect(cards(1)).toBe("1 card");
    expect(cards(32)).toBe("32 cards");
  });
});

describe("wordShares", () => {
  it("is each status's share of your words", () => {
    expect(wordShares({ new: 1, learning: 1, learned: 2, due: 1 })).toEqual({
      learned: 0.5,
      learning: 0.25,
      fresh: 0.25,
    });
  });

  it("is nothing with no words", () => {
    expect(wordShares({ new: 0, learning: 0, learned: 0, due: 0 })).toEqual({ learned: 0, learning: 0, fresh: 0 });
  });
});

describe("a song you're studying", () => {
  it("says how far through its words you are", () => {
    expect(songWords(song())).toBe("41 of 96 words");
    expect(songWords(song({ words: 1, wordsLearned: 0 }))).toBe("0 of 1 word");
    expect(songShare(song({ words: 4, wordsLearned: 1 }))).toBe(0.25);
    expect(songShare(song({ words: 0, wordsLearned: 0 }))).toBe(0);
  });

  it("says when its words next need you", () => {
    const now = Date.UTC(2026, 11, 3, 9);
    expect(songNext(song({ wordsDue: 14 }), now)).toBe("14 due now");
    expect(songNext(song({ nextDueAt: now + 24 * 3_600_000 }), now)).toBe("Review tomorrow");
    expect(songNext(song({ nextDueAt: now + 3 * 24 * 3_600_000 }), now)).toBe("Review in 3 days");
    expect(songNext(song({ wordsLearned: 0 }), now)).toBe("Nothing learned yet");
    expect(songNext(song(), now)).toBe("Nothing due");
  });
});

describe("tools", () => {
  it.each([
    { pins: { pinned: 0, due: 0 }, want: "Pin a line from a song" },
    { pins: { pinned: 5, due: 3 }, want: "3 to practise" },
    { pins: { pinned: 5, due: 0 }, want: "5 pinned, none due" },
  ])("lists pinned lines: $want", ({ pins, want }) => {
    expect(tools(overview({ pins }))).toEqual([{ name: "Pinned lines", about: want, href: pinnedHref }]);
  });
});

describe("LearnScreen", () => {
  it("keeps what it showed while it reads again, and forgets it for someone else", async () => {
    let answer = overview({ songs: null });
    const screen = new LearnScreen({ Overview: () => Promise.resolve(answer) });
    screen.start("aiko");
    await screen.load();
    expect(screen.overview?.songs).toEqual([]);

    answer = overview({ studying: 2 });
    const reading = screen.load();
    expect(screen.overview?.studying).toBe(0);
    await reading;
    expect(screen.overview?.studying).toBe(2);

    answer = overview({ studying: 7 });
    screen.start("kaze");
    expect(screen.overview).toBeNull();
    await settle();
    expect(screen.overview?.studying).toBe(7);
  });

  it("shows a failure only when it has nothing to show", async () => {
    let failing = true;
    const calls: LearnCalls = {
      Overview: () => (failing ? Promise.reject(new Error("offline")) : Promise.resolve(overview())),
    };
    const screen = new LearnScreen(calls);
    await screen.load();
    expect(screen.failure).not.toBeNull();

    failing = false;
    await screen.load();
    expect(screen.failure).toBeNull();
    failing = true;
    await screen.load();
    expect(screen.failure).toBeNull();
    expect(screen.overview).not.toBeNull();
  });

  it("drops an answer for whoever was in before", async () => {
    const pending: ((o: Overview) => void)[] = [];
    const screen = new LearnScreen({ Overview: () => new Promise((resolve) => pending.push(resolve)) });
    screen.start("aiko");
    const reading = screen.load();
    screen.start("kaze");
    pending[0]?.(overview({ studying: 9 }));
    await reading;
    expect(screen.overview).toBeNull();
    pending[1]?.(overview({ studying: 4 }));
    await settle();
    expect(screen.overview?.studying).toBe(4);
  });

  it("forgets everything on sign-out", async () => {
    const screen = new LearnScreen({ Overview: () => Promise.resolve(overview()) });
    await screen.load();
    screen.reset();
    expect(screen.overview).toBeNull();
  });
});
