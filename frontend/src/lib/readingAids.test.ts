import { describe, expect, it } from "vitest";

import {
  defaultReadingAids,
  hasRomaji,
  inLatin,
  loadReadingAids,
  romajiOf,
  saveReadingAids,
  scriptOf,
  withRomaji,
  withScript,
} from "./readingAids";

function memoryStore(initial: Record<string, string> = {}) {
  const items = new Map(Object.entries(initial));
  return {
    items,
    getItem: (key: string) => items.get(key) ?? null,
    setItem: (key: string, value: string) => void items.set(key, value),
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
  };
}

describe("loadReadingAids", () => {
  it("starts with furigana on, and kana only, romaji, words, and English off", () => {
    expect(loadReadingAids(() => memoryStore())).toEqual({
      furigana: true,
      kana: false,
      romaji: false,
      macrons: true,
      words: false,
      english: false,
    });
  });

  it("reads back what was saved", () => {
    const store = memoryStore();
    const aids = { furigana: false, kana: true, romaji: true, macrons: false, words: true, english: true };
    expect(saveReadingAids(aids, () => store)).toBe(true);
    expect(loadReadingAids(() => store)).toEqual(aids);
  });

  it.each([
    ["not JSON", "{"],
    ["not an object", "true"],
    ["null", "null"],
    ["wrong types", '{"furigana":"yes","romaji":1}'],
  ])("falls back to the defaults for %s", (_, raw) => {
    expect(loadReadingAids(() => memoryStore({ "utanabi.readingAids": raw }))).toEqual(defaultReadingAids);
  });

  it("keeps a saved choice and defaults the one that's missing", () => {
    const store = memoryStore({ "utanabi.readingAids": '{"romaji":true}' });
    expect(loadReadingAids(() => store)).toEqual({
      furigana: true,
      kana: false,
      romaji: true,
      macrons: true,
      words: false,
      english: false,
    });
  });

  it("falls back to the defaults when storage refuses", () => {
    expect(loadReadingAids(refusingStore)).toEqual(defaultReadingAids);
    expect(
      loadReadingAids(() => {
        throw new Error("no storage");
      }),
    ).toEqual(defaultReadingAids);
  });

  it("returns a copy, so changing it leaves the defaults alone", () => {
    loadReadingAids(() => memoryStore()).furigana = false;
    expect(defaultReadingAids.furigana).toBe(true);
  });
});

describe("saveReadingAids", () => {
  it("reports when storage refuses", () => {
    expect(
      saveReadingAids(
        { furigana: true, kana: false, romaji: true, macrons: true, words: true, english: false },
        refusingStore,
      ),
    ).toBe(false);
  });
});

describe("hasRomaji", () => {
  const line = {
    position: 0,
    stanza: 0,
    startMs: null,
    ruby: null,
    words: null,
    pieces: null,
    gloss: "",
    times: [],
    timesBy: "",
  };

  it.each([
    ["夜の空", "yoru no sora", true],
    ["夜の空", "", false],
    ["love you", "love you", false],
  ])("%j with romaji %j: %s", (text, romaji, want) => {
    expect(hasRomaji({ ...line, text, romaji, romajiMacrons: romaji })).toBe(want);
  });
});

describe("the script", () => {
  const off = { ...defaultReadingAids, furigana: false, kana: false };

  it("is read from the furigana and kana aids, kana first", () => {
    expect(scriptOf(off)).toBe("kanji");
    expect(scriptOf({ ...off, furigana: true })).toBe("furigana");
    expect(scriptOf({ ...off, kana: true })).toBe("kana");
    expect(scriptOf({ ...off, furigana: true, kana: true })).toBe("kana");
  });

  it("sets exactly one of them, leaving the other aids alone", () => {
    const aids = { ...off, words: true, furigana: true };
    expect(withScript(aids, "kana")).toEqual({ ...aids, furigana: false, kana: true });
    expect(withScript(aids, "kanji")).toEqual({ ...aids, furigana: false, kana: false });
    expect(scriptOf(withScript(off, "furigana"))).toBe("furigana");
  });
});

describe("romaji", () => {
  it.each([
    [{ romaji: false, macrons: true }, "off"],
    [{ romaji: true, macrons: true }, "macrons"],
    [{ romaji: true, macrons: false }, "spelled"],
  ] as const)("%j is %s", (aids, want) => {
    expect(romajiOf({ ...defaultReadingAids, ...aids })).toBe(want);
  });

  it("turning romaji off keeps how long vowels were written, for turning it on again", () => {
    const spelled = withRomaji(defaultReadingAids, "spelled");
    expect(spelled).toMatchObject({ romaji: true, macrons: false });
    const off = withRomaji(spelled, "off");
    expect(off).toMatchObject({ romaji: false, macrons: false });
    expect(withRomaji(off, "macrons")).toMatchObject({ romaji: true, macrons: true });
  });

  it.each([
    ["toukyou", "tōkyō", true, "tōkyō"],
    ["toukyou", "tōkyō", false, "toukyou"],
    ["toukyou", "", true, "toukyou"],
  ])("inLatin(%j, %j, %s) is %j", (spelled, withMacrons, macrons, want) => {
    expect(inLatin(spelled, withMacrons, macrons)).toBe(want);
  });
});
