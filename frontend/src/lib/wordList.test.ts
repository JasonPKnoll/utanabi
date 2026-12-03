import { afterEach, describe, expect, it } from "vitest";

import type {
  ListedWord,
  WordCounts,
  WordFilters,
  WordPage,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import type { ListRequest } from "./pagedList.svelte";
import {
  asWord,
  dueLabel,
  forgetSeenWords,
  formatCount,
  noCounts,
  practiseLabel,
  rubyFor,
  segments,
  standing,
  stepOf,
  WordList,
  wordFilters,
} from "./wordList.svelte";

afterEach(() => forgetSeenWords());

const word = (key: number, change: Partial<ListedWord> = {}): ListedWord => ({
  key,
  entryId: Math.floor(key / 1000),
  senseIndex: key % 1000,
  cardId: 0,
  label: `語${key}`,
  reading: "ご",
  meaning: "word",
  partOfSpeech: "noun",
  status: "new",
  progress: { streak: 0, right: 0, wrong: 0, learned: false, due: false, dueAt: 0 },
  ...change,
});

const counts = (change: Partial<WordCounts> = {}): WordCounts => ({ ...noCounts, ...change });

// A server answering each read with the next page given, and keeping what it was asked.
function server(pages: WordPage[]) {
  const asked: { req: ListRequest; filters: WordFilters }[] = [];
  const fetch = (req: ListRequest, filters: WordFilters) => {
    asked.push({ req, filters });
    const page = pages[asked.length - 1];
    return page ? Promise.resolve(page) : Promise.reject(new Error("no page"));
  };
  return { asked, fetch };
}

const page = (items: ListedWord[], c: WordCounts, next = ""): WordPage => ({
  items,
  total: 12,
  matched: items.length,
  next,
  counts: c,
  goal: 3,
});

describe("WordList", () => {
  it("reads the first page with its counts, then the next", async () => {
    const s = server([
      page([word(1001000)], counts({ new: 4, learning: 5, learned: 3, due: 2 }), "c1"),
      page([word(1002000)], counts({ new: 4, learning: 5, learned: 3, due: 2 })),
    ]);
    const w = new WordList("due", {}, s.fetch);
    await w.load();
    expect(s.asked[0]).toEqual({
      req: { query: "", sort: "due", limit: 0, cursor: "" },
      filters: { status: "", songId: 0, partOfSpeech: "" },
    });
    expect(w.counts).toEqual({ new: 4, learning: 5, learned: 3, due: 2 });
    await w.list.loadMore();
    expect(w.list.items.map((i) => i.key)).toEqual([1001000, 1002000]);
  });

  it("asks for one status, keeping the counts of every status", async () => {
    const s = server([page([word(1001000)], counts({ new: 1, due: 1 })), page([], counts({ new: 1, due: 1 }))]);
    const w = new WordList("due", {}, s.fetch);
    await w.load();
    await w.setStatus("learned");
    expect(s.asked[1]?.filters).toEqual(wordFilters({ status: "learned" }));
    expect(w.list.noResults).toBe(true);
    expect(w.counts).toEqual(counts({ new: 1, due: 1 }));
  });

  it("shows the list it showed last at once when it opens again", async () => {
    const first = server([page([word(1001000)], counts({ new: 1 }))]);
    const before = new WordList("due", {}, first.fetch);
    await before.load();
    before.stop();

    const again = new WordList("due", {}, server([]).fetch);
    expect(again.list.loaded).toBe(true);
    expect(again.list.items.map((i) => i.key)).toEqual([1001000]);
    expect(again.counts).toEqual(counts({ new: 1 }));

    const narrowed = new WordList("due", { status: "new" }, server([]).fetch);
    expect(narrowed.list.loaded).toBe(false);
  });

  it("keeps the list as it started, not narrowed", async () => {
    const s = server([page([word(1001000)], counts({ new: 1 })), page([], counts({ new: 1 }))]);
    const w = new WordList("due", {}, s.fetch);
    await w.load();
    await w.setStatus("learned");
    w.stop();
    const again = new WordList("due", {}, server([]).fetch);
    expect(again.list.items.map((i) => i.key)).toEqual([1001000]);
  });

  it("keeps how many are due in all while a song narrows the counts, for Practise", async () => {
    const s = server([
      { ...page([word(1001000)], counts({ learning: 9, due: 7 })), goal: 5 },
      page([word(1001000)], counts({ learning: 2, due: 1 })),
    ]);
    const w = new WordList("due", {}, s.fetch);
    await w.load();
    expect(w.allDue).toBe(7);
    expect(w.goal).toBe(5);
    expect(w.narrowed).toBe(false);
    await w.setSong({ id: 4, title: "夜明けのメロディ" });
    expect(s.asked[1]?.filters).toEqual(wordFilters({ songId: 4 }));
    expect(w.narrowed).toBe(true);
    expect(w.songLabel).toBe("夜明けのメロディ");
    expect(w.counts.due).toBe(1);
    expect(w.allDue).toBe(7);
  });

  it("names the song chosen until Clear lets every song back", async () => {
    const s = server([page([], counts()), page([], counts()), page([], counts())]);
    const w = new WordList("due", {}, s.fetch);
    await w.load();
    await w.setSong({ id: 2, title: "雨上がりの街" });
    expect(w.songLabel).toBe("雨上がりの街");
    await w.list.clear();
    expect(w.songLabel).toBe("Song");
  });

  it("moves the selection along the rows, stopping at either end", async () => {
    const s = server([page([word(1001000), word(1002000), word(1003000)], counts())]);
    const w = new WordList("due", {}, s.fetch);
    await w.load();
    w.move(1);
    expect(w.selected).toBe(1001000);
    w.move(1);
    w.move(1);
    w.move(1);
    expect(w.current?.key).toBe(1003000);
    w.move(-5);
    expect(w.selected).toBe(1001000);
    w.select(null);
    w.move(-1);
    expect(w.selected).toBe(1003000);
  });
});

describe("segments", () => {
  it("are All, then each status, with their counts", () => {
    expect(segments(counts({ new: 1050, learning: 4120, learned: 5902, due: 48 }))).toEqual([
      { value: "", label: "All", detail: "11,072" },
      { value: "learning", label: "Learning", detail: "4,120" },
      { value: "learned", label: "Learned", detail: "5,902" },
      { value: "new", label: "New", detail: "1,050" },
    ]);
  });
});

describe("stepOf", () => {
  const progress = (streak: number) => ({ streak, right: streak, wrong: 0, learned: false, due: true, dueAt: 0 });

  it.each([
    { name: "a new word", status: "new", streak: 0, want: { filled: 0, label: "New", short: "0/3" } },
    {
      name: "a word two in a row",
      status: "learning",
      streak: 2,
      want: { filled: 2, label: "2 of 3 in a row", short: "2/3" },
    },
    { name: "a learned word", status: "learned", streak: 7, want: { filled: 3, label: "Learned", short: "3/3" } },
  ])("steps $name", ({ status, streak, want }) => {
    expect(stepOf({ status, progress: progress(streak) }, 3)).toMatchObject({ ...want, of: 3 });
  });
});

describe("standing", () => {
  it("says a word's step, next review, answers, and part of speech; a new word only its step and part", () => {
    const now = Date.UTC(2026, 11, 1);
    const learning = word(1, {
      status: "learning",
      partOfSpeech: "verb",
      progress: { streak: 1, right: 4, wrong: 2, learned: false, due: true, dueAt: now },
    });
    expect(standing(learning, 3, now)).toEqual([
      { term: "Step", value: "1 of 3 in a row" },
      { term: "Next review", value: "Due now" },
      { term: "Answers", value: "4 right · 2 wrong" },
      { term: "Part of speech", value: "Verb" },
    ]);
    expect(standing(word(2), 3, now)).toEqual([
      { term: "Step", value: "New" },
      { term: "Part of speech", value: "Noun" },
    ]);
  });
});

describe("practiseLabel", () => {
  it("counts the words due across every song, and says all when the list is narrowed", () => {
    expect(practiseLabel(48, false)).toBe("Practise the 48 due now");
    expect(practiseLabel(1200, true)).toBe("Practise all 1,200 due now");
  });
});

describe("rubyFor", () => {
  it.each([
    { label: "心", reading: "こころ", want: [{ text: "心", reading: "こころ" }] },
    {
      label: "探す",
      reading: "さがす",
      want: [
        { text: "探", reading: "さが" },
        { text: "す", reading: "" },
      ],
    },
    {
      label: "お茶",
      reading: "おちゃ",
      want: [
        { text: "お", reading: "" },
        { text: "茶", reading: "ちゃ" },
      ],
    },
    { label: "ありがとう", reading: "ありがとう", want: [{ text: "ありがとう", reading: "" }] },
    { label: "ハート", reading: "はーと", want: [{ text: "ハート", reading: "" }] },
    { label: "見る", reading: "", want: [{ text: "見る", reading: "" }] },
  ])("puts $reading over $label", ({ label, reading, want }) => {
    expect(rubyFor(label, reading)).toEqual(want);
  });
});

describe("asWord", () => {
  it("makes a content word of the dictionary form, looked up by its entry and sense", () => {
    const w = asWord(word(1234005, { label: "光る", reading: "ひかる", meaning: "to shine" }));
    expect(w).toMatchObject({
      text: "光る",
      lemma: "光る",
      lemmaReading: "ひかる",
      kind: "content",
      entryId: 1234,
      senseIndex: 5,
      gloss: "to shine",
    });
  });
});

describe("dueLabel", () => {
  const now = Date.UTC(2026, 11, 1, 12);
  const day = 24 * 60 * 60 * 1000;
  const progress = (due: boolean, dueAt: number) => ({
    streak: 3,
    right: 3,
    wrong: 0,
    learned: true,
    due,
    dueAt,
  });

  it.each([
    { name: "new", w: { status: "new", progress: progress(false, 0) }, want: "New" },
    { name: "learning", w: { status: "learning", progress: progress(true, 0) }, want: "Due now" },
    { name: "learned and due", w: { status: "learned", progress: progress(true, now - day) }, want: "Due now" },
    { name: "in a few hours", w: { status: "learned", progress: progress(false, now + 3_600_000) }, want: "In 1 day" },
    { name: "in a day", w: { status: "learned", progress: progress(false, now + day) }, want: "In 1 day" },
    { name: "in six days", w: { status: "learned", progress: progress(false, now + 6 * day) }, want: "In 6 days" },
  ])("says $name as $want", ({ w, want }) => {
    expect(dueLabel(w, now)).toBe(want);
  });
});

describe("formatCount", () => {
  it("groups thousands", () => {
    expect(formatCount(4120)).toBe("4,120");
    expect(formatCount(0)).toBe("0");
  });
});
