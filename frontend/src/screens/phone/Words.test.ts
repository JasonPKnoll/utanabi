import { render } from "svelte/server";
import { afterEach, describe, expect, it } from "vitest";

import type {
  ListedWord,
  WordCounts,
  WordPage,
} from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import { forgetSeenWords, noCounts, WordList } from "../../lib/wordList.svelte";
import DesktopWords from "../desktop/Words.svelte";
import PhoneWords from "./Words.svelte";

// The markup without Svelte's comments and scoped class names.
const bare = (body: string) =>
  body
    .replace(/<!--.*?-->/g, "")
    .replace(/ ?svelte-[a-z0-9]+/g, "")
    .replace(/ class=""/g, "");

const word = (key: number, change: Partial<ListedWord> = {}): ListedWord => ({
  key,
  entryId: key,
  senseIndex: 0,
  cardId: key,
  label: "心",
  reading: "こころ",
  meaning: "heart",
  partOfSpeech: "noun",
  status: "learning",
  progress: { streak: 2, right: 2, wrong: 0, learned: false, due: true, dueAt: 0 },
  ...change,
});

// The screens show the list they showed last at once (lib/wordList.svelte.ts), so a list read and left stands in
// for the server here.
async function seen(items: ListedWord[], counts: WordCounts) {
  const page: WordPage = {
    items,
    total: counts.new + counts.learning + counts.learned,
    matched: items.length,
    next: "",
    counts,
    goal: 3,
  };
  const list = new WordList("due", {}, () => Promise.resolve(page));
  await list.load();
  list.stop();
}

afterEach(() => forgetSeenWords());

describe("phone Words", () => {
  it("has the segments with their counts, the search, the filters, the words, and Practise", async () => {
    await seen(
      [
        word(1),
        word(2, {
          label: "探す",
          reading: "さがす",
          meaning: "to look for",
          status: "new",
          progress: { streak: 0, right: 0, wrong: 0, learned: false, due: false, dueAt: 0 },
        }),
      ],
      { ...noCounts, new: 1050, learning: 4120, learned: 5902, due: 48 },
    );
    const body = bare(render(PhoneWords).body);
    expect(body).toMatch(/<a class="icon-button" href="#\/learn" aria-label="Back to Learn">/);
    expect(body).toMatch(/<h1>Words<\/h1> <p[^>]*>11,072 words<\/p>/);
    expect(body).toMatch(
      /role="radiogroup" aria-label="Show"[\s\S]*All<span class="detail"> 11,072[\s\S]*Learning<span class="detail"> 4,120/,
    );
    expect(body).toContain('placeholder="Search words, readings, or meanings"');
    expect(body).toMatch(/Song<\/span>[\s\S]*Part of speech[\s\S]*Due first/);
    expect(body).toMatch(/こころ[\s\S]*心[\s\S]*heart[\s\S]*aria-label="2 of 3 in a row"[\s\S]*Due now/);
    expect(body).toMatch(/探す[\s\S]*to look for[\s\S]*aria-label="New"[\s\S]*New/);
    expect(body).toMatch(/<a class="button primary" href="#\/review">Practise the 48 due now<\/a>/);
  });

  it("says nothing's due instead of Practise, with nothing due", async () => {
    await seen([word(1, { status: "learned" })], { ...noCounts, learned: 1 });
    const body = bare(render(PhoneWords).body);
    expect(body).not.toContain("Practise");
    expect(body).toContain("Nothing due now");
  });

  it("says how words come, with none yet", async () => {
    await seen([], noCounts);
    const body = bare(render(PhoneWords).body);
    expect(body).toContain("No words yet");
    expect(body).toContain("songs in your library");
    expect(body).not.toContain('aria-label="Show"');
  });

  it("draws a skeleton of its rows while it first loads", () => {
    const body = bare(render(PhoneWords).body);
    expect(body).toContain("Loading your words");
    expect(body).toMatch(/class="skeleton-wait"[^>]*>[\s\S]*class="word"/);
  });
});

describe("desktop Words", () => {
  it("has a toolbar with Practise, the segments and chips, a table of the words, and the details pane", async () => {
    await seen([word(1)], { ...noCounts, learning: 1, due: 1 });
    const body = bare(render(DesktopWords).body);
    expect(body).toMatch(/<h1>Words<\/h1>/);
    expect(body).toContain('placeholder="Filter words"');
    expect(body).toMatch(/<a class="k-button primary" href="#\/review"[^>]*>Practise the 1 due now<\/a>/);
    expect(body).toMatch(/role="radiogroup" aria-label="Show"/);
    expect(body).toMatch(/Song[\s\S]*Part of speech[\s\S]*Sort:(&nbsp;|\u00a0)<\/span>Due first/);
    expect(body).toMatch(/role="grid" aria-label="Your words"/);
    expect(body).toMatch(
      /role="columnheader"[\s\S]*Word[\s\S]*Meaning[\s\S]*Part of speech[\s\S]*Step[\s\S]*Next review/,
    );
    expect(body).toMatch(
      /role="row" id="word-1"[\s\S]*心[\s\S]*こころ[\s\S]*heart[\s\S]*Noun[\s\S]*2\/3[\s\S]*Due now/,
    );
  });
});
