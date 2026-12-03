import { afterEach, describe, expect, it } from "vitest";

import type {
  ListedWord,
  WordCounts,
  WordFilters,
  WordPage,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import type { ListRequest } from "./pagedList.svelte";
import { dueLabel, forgetSeenWords, formatCount, noCounts, WordList, wordFilters } from "./wordList.svelte";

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
