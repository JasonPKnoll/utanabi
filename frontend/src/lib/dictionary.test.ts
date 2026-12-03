import { describe, expect, it } from "vitest";

import type {
  Entry,
  Example,
  Result,
  Status,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/lookup";
import { WordKind } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import { DictionaryLookup, entryAsWord, wordsLabel, type LookupCalls } from "./dictionary.svelte";
import type { ListPage, ListRequest } from "./pagedList.svelte";

function entry(id: number, over: Partial<Entry> = {}): Entry {
  return {
    installed: true,
    entryId: id,
    word: "空",
    reading: "そら",
    romaji: "sora",
    romajiMacrons: "sora",
    common: true,
    spellings: [{ text: "空", readings: ["そら"], common: true, notes: [] }],
    readings: [{ text: "そら", readings: [], common: true, notes: [] }],
    senses: [{ index: 0, glosses: ["sky"], partsOfSpeech: ["noun"], notes: [] }],
    grammar: [],
    attribution: "JMdict credit",
    ...over,
  };
}

const result = (id: number): Result => ({ entryId: id, word: "空", reading: "そら", common: true, meaning: "sky" });

function calls() {
  const fake = {
    statusRead: 0,
    searched: [] as ListRequest[],
    opened: [] as number[],
    asked: [] as ListRequest[],
    word: (id: number) => entry(id),
    Status: (): Promise<Status> => {
      fake.statusRead++;
      return Promise.resolve({ installed: true, words: 219127, attribution: "JMdict credit" });
    },
    Search: (req: ListRequest): Promise<ListPage<Result>> => {
      fake.searched.push(req);
      return Promise.resolve({ items: [result(fake.searched.length)], total: 219127, matched: 1, next: "" });
    },
    Entry: (id: number): Promise<Entry> => {
      fake.opened.push(id);
      return Promise.resolve(fake.word(id));
    },
    Examples: (_id: number, req: ListRequest): Promise<ListPage<Example>> => {
      fake.asked.push(req);
      return Promise.resolve({ items: [], total: fake.asked.length, matched: fake.asked.length, next: "" });
    },
  } satisfies LookupCalls & Record<string, unknown>;
  return fake;
}

describe("wordsLabel", () => {
  it.each([
    [0, "0 words"],
    [1, "1 word"],
    [219127, "219,127 words"],
  ])("%i is %s", (n, want) => {
    expect(wordsLabel(n)).toBe(want);
  });
});

describe("entryAsWord", () => {
  it("draws a word's page as a word of a song, with no meaning of a song's put first", () => {
    const w = entryAsWord(entry(1245290));
    expect(w).toMatchObject({
      lemma: "空",
      lemmaReading: "そら",
      lemmaRomaji: "sora",
      kind: WordKind.WordContent,
      entryId: 0,
      grammar: null,
    });
  });
});

describe("DictionaryLookup", () => {
  it("reads whether the dictionary is installed once", async () => {
    const fake = calls();
    const lookup = new DictionaryLookup(fake);
    await lookup.loadStatus();
    await lookup.loadStatus();
    expect(fake.statusRead).toBe(1);
    expect(lookup.status?.words).toBe(219127);
  });

  it("says when the status didn't load, and reads it again", async () => {
    let fail = true;
    const fake = calls();
    const lookup = new DictionaryLookup({
      ...fake,
      Status: () =>
        fail ? Promise.reject(new Error("down")) : Promise.resolve({ installed: false, words: 0, attribution: "" }),
    });
    await lookup.loadStatus();
    expect(lookup.status).toBeNull();
    expect(lookup.statusFailure).not.toBeNull();
    fail = false;
    await lookup.loadStatus();
    expect(lookup.status?.installed).toBe(false);
    expect(lookup.statusFailure).toBeNull();
  });

  it("looks a word up at once, best first, and keeps the results", async () => {
    const fake = calls();
    const lookup = new DictionaryLookup(fake);
    await lookup.lookUp("  sky ");
    expect(fake.searched[0]).toEqual({ query: "sky", sort: "best", limit: 0, cursor: "" });
    expect(lookup.results.items.map((r) => r.entryId)).toEqual([1]);

    // Coming back to it, the results show while they're read again.
    const reading = lookup.results.reload();
    expect(lookup.results.items.map((r) => r.entryId)).toEqual([1]);
    await reading;
    expect(lookup.results.items.map((r) => r.entryId)).toEqual([2]);
  });

  it("forgets one person's search for the next", async () => {
    const lookup = new DictionaryLookup(calls());
    lookup.start("hana");
    await lookup.lookUp("sky");
    lookup.start("kaze");
    expect(lookup.results.query).toBe("");
    expect(lookup.results.items).toEqual([]);
    await lookup.lookUp("star");
    lookup.reset();
    expect(lookup.results.query).toBe("");
  });

  it("opens a word seen before at once, while it's read afresh", async () => {
    const fake = calls();
    const lookup = new DictionaryLookup(fake);
    await lookup.open(1245290);
    expect(lookup.entry?.entryId).toBe(1245290);

    await lookup.open(1376310);
    fake.word = (id) => entry(id, { word: "宙" });
    const again = lookup.open(1245290);
    expect(lookup.entry?.word).toBe("空");
    await again;
    expect(lookup.entry?.word).toBe("宙");
    expect(fake.opened).toEqual([1245290, 1376310, 1245290]);
  });

  it("keeps only the newest word asked for, and says when one didn't load", async () => {
    const fake = calls();
    let fail = false;
    const lookup = new DictionaryLookup({
      ...fake,
      Entry: (id) => (fail ? Promise.reject(new Error("gone")) : Promise.resolve(entry(id))),
    });
    const first = lookup.open(1);
    const second = lookup.open(2);
    await Promise.all([first, second]);
    expect(lookup.entry?.entryId).toBe(2);

    fail = true;
    await lookup.open(3);
    expect(lookup.entry).toBeNull();
    expect(lookup.entryFailure).not.toBeNull();
  });

  it("shows a word's lines in your songs at once when it opens again", async () => {
    const fake = calls();
    const lookup = new DictionaryLookup(fake);
    lookup.start("hana");
    const first = lookup.examples(1245290);
    expect(first.loaded).toBe(false);
    await first.reload();
    expect(fake.asked[0]).toMatchObject({ sort: "song", cursor: "", query: "" });

    const again = lookup.examples(1245290);
    expect(again.loaded).toBe(true);
    expect(again.total).toBe(1);
    expect(lookup.examples(1376310).loaded).toBe(false);
    lookup.start("kaze");
    expect(lookup.examples(1245290).loaded).toBe(false);
  });

  it("counts each ask for the search field", () => {
    const lookup = new DictionaryLookup(calls());
    lookup.askFocus();
    lookup.askFocus();
    expect(lookup.focusAsked).toBe(2);
  });
});
