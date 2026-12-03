import { describe, expect, it } from "vitest";
import { toRomaji } from "wanakana";

import { charts, KanaChart, noteOn, toKatakana, written, type Kana } from "./kanaChart.svelte";

const every: Kana[] = charts.flatMap((c) => c.rows.flatMap((r) => r.cells.filter((k): k is Kana => k !== null)));

describe("charts", () => {
  it("has the 46 basic kana, 25 with marks, and 33 combinations, none twice", () => {
    const count = (id: string) =>
      charts.find((c) => c.id === id)?.rows.flatMap((r) => r.cells.filter(Boolean)).length ?? 0;
    expect([count("basic"), count("voiced"), count("combined")]).toEqual([46, 25, 33]);
    expect(new Set(every.map((k) => k.kana)).size).toBe(every.length);
  });

  it("gives each row a cell per column", () => {
    for (const c of charts) {
      for (const r of c.rows) {
        expect(r.cells).toHaveLength(c.columns.length);
      }
    }
  });

  it("reads each kana in modified Hepburn, as the app's romaji does", () => {
    // を is o, as the app writes the particle; ぢ and づ are ji and zu, as じ and ず are.
    const own: Record<string, string> = { を: "o", ぢ: "ji", づ: "zu" };
    for (const k of every) {
      expect(k.romaji, k.kana).toBe(own[k.kana] ?? toRomaji(k.kana));
    }
  });
});

describe("toKatakana", () => {
  it.each([
    ["あ", "ア"],
    ["きゃ", "キャ"],
    ["を", "ヲ"],
    ["ん", "ン"],
    ["ぢ", "ヂ"],
    ["ab", "ab"],
  ])("writes %s as %s", (hiragana, want) => {
    expect(toKatakana(hiragana)).toBe(want);
  });

  it("writes a kana in the script chosen", () => {
    expect(written({ kana: "しゃ", romaji: "sha" }, "hiragana")).toBe("しゃ");
    expect(written({ kana: "しゃ", romaji: "sha" }, "katakana")).toBe("シャ");
  });
});

describe("noteOn", () => {
  it("notes only the kana whose reading needs it", () => {
    expect(noteOn({ kana: "を", romaji: "o" })).toContain("Said o");
    expect(noteOn({ kana: "か", romaji: "ka" })).toBe("");
  });
});

describe("KanaChart", () => {
  function memory(start: Record<string, string> = {}): () => Storage {
    const items = new Map(Object.entries(start));
    const store = {
      getItem: (key: string) => items.get(key) ?? null,
      setItem: (key: string, value: string) => void items.set(key, value),
    } as unknown as Storage;
    return () => store;
  }

  it("starts with hiragana and remembers the script chosen", () => {
    const store = memory();
    const chart = new KanaChart(store);
    expect(chart.script).toBe("hiragana");
    chart.choose("katakana");
    expect(new KanaChart(store).script).toBe("katakana");
  });

  it("ignores what it can't read, and works with storage blocked", () => {
    expect(new KanaChart(memory({ "utanabi.kanaScript": "romaji" })).script).toBe("hiragana");
    const blocked = () => {
      throw new Error("blocked");
    };
    const chart = new KanaChart(blocked);
    chart.choose("katakana");
    expect(chart.script).toBe("katakana");
  });
});
