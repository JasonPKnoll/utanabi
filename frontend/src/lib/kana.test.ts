import { describe, expect, it } from "vitest";

import type { Line } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import { asKana, kanaPieces } from "./kana";

describe("asKana", () => {
  it("writes each reading in place of its kanji and keeps kana as it is", () => {
    expect(
      asKana([
        { text: "光", reading: "ひか" },
        { text: "る", reading: "" },
        { text: "羅針盤", reading: "コンパス" },
        { text: "ネオン", reading: "" },
      ]),
    ).toEqual([
      { text: "ひか", reading: "" },
      { text: "る", reading: "" },
      { text: "コンパス", reading: "" },
      { text: "ネオン", reading: "" },
    ]);
  });
});

describe("kanaPieces", () => {
  // A made-up line, 君の声が 聞こえる: words, particles, and a space.
  const line = {
    text: "君の声が 聞こえる",
    words: [{ kind: "content" }, { kind: "particle" }, { kind: "content" }, { kind: "particle" }, { kind: "content" }],
    pieces: [
      { ruby: [{ text: "君", reading: "きみ" }], word: 0 },
      { ruby: [{ text: "の", reading: "" }], word: 1 },
      { ruby: [{ text: "声", reading: "こえ" }], word: 2 },
      { ruby: [{ text: "が", reading: "" }], word: 3 },
      { ruby: [{ text: " ", reading: "" }], word: -1 },
      {
        ruby: [
          { text: "聞", reading: "き" },
          { text: "こえる", reading: "" },
        ],
        word: 4,
      },
    ],
  } as unknown as Line;

  it("puts a gap before each word with a meaning, and none before a particle or after a space", () => {
    const got = kanaPieces(line);
    expect(got.map((p) => [p.ruby.map((r) => r.text).join(""), p.gap])).toEqual([
      ["きみ", false],
      ["の", false],
      ["こえ", true],
      ["が", false],
      [" ", false],
      ["きこえる", false],
    ]);
  });

  it("keeps a line not cut into words as one piece", () => {
    const plain = { text: "空", pieces: [], ruby: [{ text: "空", reading: "そら" }] } as unknown as Line;
    expect(kanaPieces(plain)).toEqual([{ ruby: [{ text: "そら", reading: "" }], gap: false, word: -1 }]);
  });
});
