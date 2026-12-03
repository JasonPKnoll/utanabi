import { render } from "svelte/server";
import { afterEach, describe, expect, it } from "vitest";

import type { Overview } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import { learn } from "../../lib/learn.svelte";
import Learn from "./Learn.svelte";

// The markup without Svelte's comments and scoped class names.
const bare = (body: string) =>
  body
    .replace(/<!--.*?-->/g, "")
    .replace(/ ?svelte-[a-z0-9]+/g, "")
    .replace(/ class=""/g, "");

const overview = (change: Partial<Overview> = {}): Overview => ({
  words: { new: 140, learning: 86, learned: 214, due: 24 },
  pins: { pinned: 5, due: 3 },
  songs: [
    { songId: 4, title: "夜明けのメロディ", artist: "", words: 96, wordsLearned: 41, wordsDue: 14, nextDueAt: 0 },
    { songId: 7, title: "雨上がりの街", artist: "", words: 74, wordsLearned: 70, wordsDue: 10, nextDueAt: 0 },
  ],
  studying: 2,
  weeks: [
    { week: "2026-11-23", learned: 12 },
    { week: "2026-11-30", learned: 34 },
  ],
  ...change,
});

describe("desktop Learn › Today", () => {
  afterEach(() => learn.reset());

  it("is a grid of today's review, your words, your songs, the weeks, and the tools", () => {
    learn.overview = overview();
    const body = bare(render(Learn).body);
    expect(body).toMatch(/<h1>Today<\/h1>/);
    expect(body).toMatch(/Today's review[\s\S]*words due<\/dt> <dd>24<\/dd>[\s\S]*pinned lines<\/dt> <dd>3<\/dd>/);
    expect(body).toMatch(/<a class="k-button primary" href="#\/review"[^>]*>Start review<\/a>/);
    expect(body).toContain("From 夜明けのメロディ (14), 雨上がりの街 (10), and your pinned lines.");
    expect(body).toMatch(/Your words[\s\S]*Learned<\/dt> <dd>214<\/dd>/);
    expect(body).toMatch(/Your words<\/h2> <a href="#\/words" aria-label="See all your words">See all<\/a>/);
    expect(body).toMatch(
      /<table>[\s\S]*<a href="#\/song\/4\/study" lang="ja">夜明けのメロディ<\/a>[\s\S]*41 of 96 words/,
    );
    expect(body).toMatch(
      /role="img" aria-label="Words learned each week for 2 weeks, oldest first: 12, and 34 this week"/,
    );
    expect(body).toContain("34 this week, your best yet");
    expect(body).toMatch(/<nav class="tools" aria-label="Resources and tools">[\s\S]*Pinned lines[\s\S]*Grammar guide/);
  });

  it("has nothing to start with nothing due", () => {
    learn.overview = overview({ words: { new: 3, learning: 0, learned: 2, due: 0 }, pins: { pinned: 0, due: 0 } });
    const body = bare(render(Learn).body);
    expect(body).not.toContain("Start review");
    expect(body).toContain("Nothing to review now");
  });

  it("draws a skeleton while it first loads", () => {
    const body = bare(render(Learn).body);
    expect(body).toContain("Loading what you're learning");
    expect(body).toMatch(/class="grid skeleton-wait"/);
  });
});
