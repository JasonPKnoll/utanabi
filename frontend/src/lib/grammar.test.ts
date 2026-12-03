import { describe, expect, it } from "vitest";

import type { Example, Point } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/grammar";
import {
  exampleText,
  GrammarGuide,
  grouped,
  kindLabel,
  lineCount,
  matches,
  pieceAs,
  pointCount,
  related,
  shownPoints,
  type GrammarCalls,
} from "./grammar.svelte";
import type { ListPage, ListRequest } from "./pagedList.svelte";

const point = (id: string, kind: string, pattern: string, title: string, change: Partial<Point> = {}): Point => ({
  id,
  kind,
  pattern,
  title,
  meaning: `${title}, in a line.`,
  explanation: "",
  formation: "",
  standardId: "",
  ...change,
});

const points: Point[] = [
  point("ga-subject", "particle", "が", "Subject marker"),
  point("kara-because", "particle", "から", "Because"),
  point("teiru", "conjugation", "〜ている", "Ongoing action or state"),
  point("teru", "conjugation", "〜てる", "Ongoing action (spoken)", { standardId: "teiru" }),
  point("you-da", "pattern", "〜ようだ / 〜ように / 〜ような", "Like, as if"),
];

describe("matches", () => {
  it.each([
    ["", ["ga-subject", "kara-because", "teiru", "teru", "you-da"]],
    ["subject", ["ga-subject"]],
    ["BECAUSE", ["kara-because"]],
    ["te-", []],
    ["teiru", ["teiru"]],
    ["が", ["ga-subject"]],
    ["ガ", ["ga-subject"]],
    ["ga", ["ga-subject"]],
    ["kara", ["kara-because"]],
    ["ている", ["teiru"]],
    ["〜てる", ["teru"]],
    ["youni", ["you-da"]],
    ["spoken", ["teru"]],
    ["nothing like it", []],
  ])("%s finds %j", (query, want) => {
    expect(points.filter((p) => matches(p, query)).map((p) => p.id)).toEqual(want);
  });
});

describe("grouped", () => {
  it("keeps the list's order in its groups, leaving out a group with none", () => {
    expect(grouped(points, "").map((g) => [g.label, g.points.length])).toEqual([
      ["Particles", 2],
      ["Conjugations", 2],
      ["Patterns", 1],
    ]);
    expect(grouped(points, "ongoing").map((g) => [g.kind, g.points.map((p) => p.id)])).toEqual([
      ["conjugation", ["teiru", "teru"]],
    ]);
    expect(grouped(points, "zzz")).toEqual([]);
  });

  it("lists what's shown in that order", () => {
    expect(shownPoints(points, "e").map((p) => p.id)).toEqual([
      "ga-subject",
      "kara-because",
      "teiru",
      "teru",
      "you-da",
    ]);
  });
});

describe("related", () => {
  it("finds the standard form and the forms that stand for it", () => {
    const [, , teiru, teru, youDa] = points as [Point, Point, Point, Point, Point];
    expect(related(points, teru)).toEqual({ standard: teiru, others: [] });
    expect(related(points, teiru)).toEqual({ standard: null, others: [teru] });
    expect(related(points, youDa)).toEqual({ standard: null, others: [] });
  });
});

describe("words", () => {
  it("names kinds and counts", () => {
    expect(kindLabel("particle")).toBe("Particle");
    expect(kindLabel("pattern")).toBe("Pattern");
    expect(kindLabel("new-kind")).toBe("Grammar");
    expect(pointCount(1)).toBe("1 point");
    expect(pointCount(104)).toBe("104 points");
    expect(lineCount(1)).toBe("1 line");
    expect(lineCount(1200)).toBe("1,200 lines");
  });
});

describe("pieceAs", () => {
  const kanji = { text: "星", reading: "ほし", mark: false };
  const kana = { text: "が", reading: "", mark: true };

  it.each([
    ["furigana", kanji, { text: "星", ruby: "ほし" }],
    ["kanji", kanji, { text: "星", ruby: "" }],
    ["kana", kanji, { text: "ほし", ruby: "" }],
    ["furigana", kana, { text: "が", ruby: "" }],
    ["kana", kana, { text: "が", ruby: "" }],
  ] as const)("writes a piece for %s", (japanese, piece, want) => {
    expect(pieceAs(piece, japanese)).toEqual(want);
  });

  it("names an example by its text", () => {
    const e: Example = { songId: 1, title: "夜", artist: "", position: 0, pieces: [kanji, kana] };
    expect(exampleText(e)).toBe("星が");
  });
});

describe("GrammarGuide", () => {
  const example = (position: number): Example => ({
    songId: 4,
    title: "夜",
    artist: "",
    position,
    pieces: [{ text: "星が光る", reading: "", mark: false }],
  });

  function calls(): GrammarCalls & { asked: ListRequest[]; read: number } {
    const fake = {
      asked: [] as ListRequest[],
      read: 0,
      Points: () => {
        fake.read++;
        return Promise.resolve(points);
      },
      Examples: (_id: string, req: ListRequest): Promise<ListPage<Example>> => {
        fake.asked.push(req);
        return Promise.resolve({ items: [example(fake.asked.length)], total: 9, matched: 9, next: "" });
      },
    };
    return fake;
  }

  it("reads the list once", async () => {
    const fake = calls();
    const guide = new GrammarGuide(fake);
    await guide.load();
    await guide.load();
    expect(fake.read).toBe(1);
    expect(guide.point("teru")?.title).toBe("Ongoing action (spoken)");
    expect(guide.point("nope")).toBeNull();
  });

  it("says when the list didn't load, and reads it on Try again", async () => {
    let fail = true;
    const guide = new GrammarGuide({
      Points: () => (fail ? Promise.reject(new Error("down")) : Promise.resolve(points)),
      Examples: () => Promise.reject(new Error("unused")),
    });
    await guide.load();
    expect(guide.points).toBeNull();
    expect(guide.failure).not.toBeNull();
    fail = false;
    await guide.load();
    expect(guide.points).toHaveLength(5);
    expect(guide.failure).toBeNull();
  });

  it("shows a point's examples at once when it opens again, while they're read afresh", async () => {
    const fake = calls();
    const guide = new GrammarGuide(fake);
    guide.start("hana");
    const first = guide.examples("ga-subject");
    expect(first.loaded).toBe(false);
    await first.reload();
    expect(first.items.map((e) => e.position)).toEqual([1]);
    expect(fake.asked[0]).toMatchObject({ sort: "song", cursor: "", query: "" });

    const again = guide.examples("ga-subject");
    expect(again.loaded).toBe(true);
    expect(again.items.map((e) => e.position)).toEqual([1]);
    expect(again.total).toBe(9);
    await again.reload();
    expect(again.items.map((e) => e.position)).toEqual([2]);

    // Another point has nothing kept, and nor has someone else.
    expect(guide.examples("teiru").loaded).toBe(false);
    guide.start("kaze");
    expect(guide.examples("ga-subject").loaded).toBe(false);
  });

  it("forgets the search and what it kept on sign-out", async () => {
    const guide = new GrammarGuide(calls());
    guide.start("hana");
    guide.query = "ga";
    await guide.examples("ga-subject").reload();
    guide.reset();
    expect(guide.query).toBe("");
    expect(guide.examples("ga-subject").loaded).toBe(false);
  });
});
