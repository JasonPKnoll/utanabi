import { render } from "svelte/server";
import { afterEach, describe, expect, it } from "vitest";

import type { Overview } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import { learn } from "../../lib/learn.svelte";
import Learn from "./Learn.svelte";

// The markup without Svelte's comments and scoped class names.
const bare = (body: string) => body.replace(/<!--.*?-->/g, "").replace(/ svelte-[a-z0-9]+/g, "");

const overview = (change: Partial<Overview> = {}): Overview => ({
  words: { new: 140, learning: 86, learned: 214, due: 29 },
  pins: { pinned: 5, due: 3 },
  songs: [
    { songId: 4, title: "夜明けのメロディ", artist: "", words: 96, wordsLearned: 41, wordsDue: 14, nextDueAt: 0 },
    { songId: 7, title: "雨上がりの街", artist: "", words: 74, wordsLearned: 70, wordsDue: 0, nextDueAt: 0 },
  ],
  studying: 2,
  weeks: [],
  ...change,
});

describe("phone Learn", () => {
  afterEach(() => learn.reset());

  it("shows your words, your songs, the tools, and today's review", () => {
    learn.overview = overview();
    const body = bare(render(Learn).body);
    expect(body).toMatch(/<h1[^>]*>Learn<\/h1>/);
    expect(body).toMatch(/Your words[\s\S]*Learned[\s\S]*214[\s\S]*Learning[\s\S]*86[\s\S]*New[\s\S]*140/);
    expect(body).toMatch(/Your words<\/h2> <a class="see-all" href="#\/words"[^>]*>See all<\/a>/);
    expect(body).toMatch(/<a class="song" href="#\/song\/4\/study"[\s\S]*夜明けのメロディ[\s\S]*41 of 96 words/);
    expect(body).toMatch(/<a class="tile" href="#\/pinned"[\s\S]*Pinned lines[\s\S]*3 to practise/);
    expect(body).toMatch(/<a class="tile" href="#\/grammar"[\s\S]*Grammar guide/);
    expect(body).toMatch(/<a class="button primary" href="#\/review">Start today's review · 32 cards<\/a>/);
  });

  it("starts with the pinned lines when no word is due", () => {
    learn.overview = overview({ words: { new: 1, learning: 0, learned: 4, due: 0 } });
    expect(bare(render(Learn).body)).toMatch(/href="#\/pinned\/practice">Start today's review · 3 cards</);
  });

  it("has no review button with nothing due", () => {
    learn.overview = overview({ words: { new: 1, learning: 0, learned: 4, due: 0 }, pins: { pinned: 0, due: 0 } });
    const body = bare(render(Learn).body);
    expect(body).not.toContain("Start today's review");
    expect(body).toContain("Nothing to review now");
    expect(body).toContain("Pin a line from a song");
  });

  it("says how to start, with nothing studied yet", () => {
    learn.overview = overview({ words: { new: 0, learning: 0, learned: 0, due: 0 }, songs: [], studying: 0 });
    const body = bare(render(Learn).body);
    expect(body).toContain("No words yet");
    expect(body).toContain("None yet. Open a song and tap Study to start one.");
  });

  it("draws a skeleton while it first loads", () => {
    const body = bare(render(Learn).body);
    expect(body).toContain("Loading what you're learning");
    expect(body).toMatch(/class="cards skeleton-wait"/);
  });
});
