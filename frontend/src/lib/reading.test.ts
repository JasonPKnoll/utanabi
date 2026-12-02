import { describe, expect, it, vi } from "vitest";

import type { Saved, Settings } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/reading";
import {
  aidsOf,
  cacheKey,
  defaultReading,
  fromAids,
  legacyKey,
  readingFrom,
  ReadingSettings,
  readingSummary,
  type Reading,
  type ReadingCalls,
} from "./reading.svelte";

vi.mock("./toasts.svelte", () => ({ toastError: vi.fn() }));

function memoryStore(initial: Record<string, string> = {}) {
  const items = new Map(Object.entries(initial));
  return {
    items,
    getItem: (key: string) => items.get(key) ?? null,
    setItem: (key: string, value: string) => void items.set(key, value),
    removeItem: (key: string) => void items.delete(key),
  };
}

function refusingStore() {
  return {
    getItem: (): string | null => {
      throw new Error("SecurityError");
    },
    setItem: (): void => {
      throw new Error("QuotaExceededError");
    },
    removeItem: (): void => {
      throw new Error("SecurityError");
    },
  };
}

// The server, in memory: what it has saved, if anything, and every Set it was asked.
function server(saved: Settings | null = null) {
  const sets: Settings[] = [];
  let failSet: unknown = null;
  const calls: ReadingCalls = {
    Get: () => Promise.resolve<Saved>(saved ? { ...saved, saved: true } : { ...defaultReading, saved: false }),
    Set: (s) => {
      if (failSet) {
        return Promise.reject(failSet);
      }
      sets.push({ ...s });
      saved = { ...s };
      return Promise.resolve();
    },
  };
  return { calls, sets, failNextSets: (err: unknown) => (failSet = err) };
}

const kanaWords: Reading = { japanese: "kana", english: "words", romaji: true, romajiStyle: "spelled" };

describe("fromAids, the switches a device kept before", () => {
  it.each([
    ["nothing chosen", {}, defaultReading],
    [
      "the old defaults",
      { furigana: true, kana: false, romaji: false, macrons: true, words: false, english: false },
      defaultReading,
    ],
    ["kanji with no readings", { furigana: false }, { ...defaultReading, japanese: "kanji" }],
    ["kana over furigana", { furigana: true, kana: true }, { ...defaultReading, japanese: "kana" }],
    ["English lines", { english: true }, { ...defaultReading, english: "lines" }],
    ["words and lines both on", { english: true, words: true }, { ...defaultReading, english: "words" }],
    ["romaji spelled", { romaji: true, macrons: false }, { ...defaultReading, romaji: true, romajiStyle: "spelled" }],
    ["romaji off, its style kept", { romaji: false, macrons: false }, { ...defaultReading, romajiStyle: "spelled" }],
    ["wrong types", { furigana: "yes", romaji: 1 }, defaultReading],
  ] as const)("%s", (_, aids, want) => {
    expect(fromAids(aids)).toEqual(want);
  });
});

describe("aidsOf", () => {
  it.each([
    [defaultReading, { furigana: true, kana: false, romaji: false, macrons: true, words: false, english: false }],
    [kanaWords, { furigana: false, kana: true, romaji: true, macrons: false, words: true, english: false }],
    [
      { japanese: "kanji", english: "lines", romaji: false, romajiStyle: "macrons" } as Reading,
      { furigana: false, kana: false, romaji: false, macrons: true, words: false, english: true },
    ],
  ])("%j", (r, want) => {
    expect(aidsOf(r)).toEqual(want);
  });

  it("round-trips through the old switches", () => {
    for (const japanese of ["furigana", "kanji", "kana"] as const) {
      for (const english of ["off", "lines", "words"] as const) {
        const r: Reading = { japanese, english, romaji: true, romajiStyle: "spelled" };
        expect(fromAids(aidsOf(r))).toEqual(r);
      }
    }
  });
});

describe("readingFrom", () => {
  it("reads settings", () => {
    expect(readingFrom({ ...kanaWords, saved: true })).toEqual(kanaWords);
  });

  it.each([null, "furigana", {}, { ...kanaWords, english: "on" }, { ...kanaWords, romaji: "yes" }])(
    "refuses %j",
    (x) => {
      expect(readingFrom(x)).toBeNull();
    },
  );
});

describe("readingSummary", () => {
  it.each([
    [defaultReading, "Furigana"],
    [{ ...defaultReading, english: "lines" } as Reading, "Furigana · Lines"],
    [kanaWords, "Kana only · Word by word · Romaji"],
  ])("%j is %j", (r, want) => {
    expect(readingSummary(r)).toBe(want);
  });
});

describe("ReadingSettings", () => {
  it("starts from the device's copy, so a song opens with the right aids at once", () => {
    const store = memoryStore({ [cacheKey]: JSON.stringify(kanaWords) });
    expect(new ReadingSettings(server().calls, () => store).value).toEqual(kanaWords);
  });

  it("starts from the old switches when there's no copy, and the defaults when there's neither", () => {
    const old = memoryStore({ [legacyKey]: JSON.stringify({ kana: true, english: true }) });
    expect(new ReadingSettings(server().calls, () => old).value).toEqual({
      ...defaultReading,
      japanese: "kana",
      english: "lines",
    });
    expect(new ReadingSettings(server().calls, () => memoryStore()).value).toEqual(defaultReading);
    expect(new ReadingSettings(server().calls, refusingStore).value).toEqual(defaultReading);
  });

  it("takes the account's saved settings, and keeps a copy", async () => {
    const store = memoryStore({ [legacyKey]: JSON.stringify({ romaji: true }) });
    const s = server(kanaWords);
    const r = new ReadingSettings(s.calls, () => store);
    await r.load("hana");
    expect(r.value).toEqual(kanaWords);
    expect(r.loaded).toBe(true);
    expect(JSON.parse(store.items.get(cacheKey) ?? "")).toEqual(kanaWords);
    // The account had its own, so the device's old switches are dropped, not carried over.
    expect(s.sets).toEqual([]);
    expect(store.items.has(legacyKey)).toBe(false);
  });

  it("carries the device's old switches over to an account with nothing saved, once", async () => {
    const store = memoryStore({ [legacyKey]: JSON.stringify({ furigana: false, words: true, romaji: true }) });
    const s = server();
    const r = new ReadingSettings(s.calls, () => store);
    await r.load("hana");
    const want: Reading = { japanese: "kanji", english: "words", romaji: true, romajiStyle: "macrons" };
    expect(r.value).toEqual(want);
    expect(s.sets).toEqual([want]);
    expect(store.items.has(legacyKey)).toBe(false);
  });

  it("keeps the old switches to carry over later when saving them fails", async () => {
    const store = memoryStore({ [legacyKey]: JSON.stringify({ kana: true }) });
    const s = server();
    s.failNextSets(new Error("offline"));
    const r = new ReadingSettings(s.calls, () => store);
    await r.load("hana");
    expect(r.value.japanese).toBe("kana");
    expect(store.items.has(legacyKey)).toBe(true);
  });

  it("gives a new account the defaults, romaji off, whatever this device showed before", async () => {
    const store = memoryStore({ [cacheKey]: JSON.stringify(kanaWords) });
    const r = new ReadingSettings(server().calls, () => store);
    await r.load("kaze");
    expect(r.value).toEqual(defaultReading);
  });

  it("reads each account once, and again after signing out", async () => {
    const s = server(kanaWords);
    const get = vi.spyOn(s.calls, "Get");
    const r = new ReadingSettings(s.calls, () => memoryStore());
    await r.load("hana");
    await r.load("hana");
    expect(get).toHaveBeenCalledTimes(1);
    r.reset();
    await r.load("hana");
    expect(get).toHaveBeenCalledTimes(2);
  });

  it("keeps a change made while loading", async () => {
    const s = server(kanaWords);
    const r = new ReadingSettings(s.calls, () => memoryStore());
    const loading = r.load("hana");
    r.setEnglish("lines");
    await loading;
    expect(r.value.english).toBe("lines");
  });

  it("changes at once and saves every setting together", async () => {
    const store = memoryStore();
    const s = server();
    const r = new ReadingSettings(s.calls, () => store);
    r.setJapanese("kana");
    r.setRomaji(true);
    r.setRomajiStyle("spelled");
    r.setEnglish("words");
    expect(r.value).toEqual(kanaWords);
    await Promise.resolve();
    expect(s.sets.at(-1)).toEqual(kanaWords);
    expect(s.sets).toHaveLength(4);
    expect(JSON.parse(store.items.get(cacheKey) ?? "")).toEqual(kanaWords);
  });

  it("asks nothing for a choice that's already made", () => {
    const s = server();
    const r = new ReadingSettings(s.calls, () => memoryStore());
    r.setJapanese("furigana");
    expect(s.sets).toEqual([]);
  });

  it("puts a change back when it can't be saved", async () => {
    const s = server();
    s.failNextSets(new Error("offline"));
    const r = new ReadingSettings(s.calls, () => memoryStore());
    r.setRomaji(true);
    expect(r.value.romaji).toBe(true);
    await vi.waitFor(() => expect(r.value.romaji).toBe(false));
  });

  it("keeps working when storage refuses", async () => {
    const s = server();
    const r = new ReadingSettings(s.calls, refusingStore);
    r.setEnglish("lines");
    await r.load("hana");
    expect(r.value.english).toBe("lines");
  });
});
