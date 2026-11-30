import { describe, expect, it } from "vitest";

import type { Phrase } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import { bySong, linesPin, pinOfLines } from "./pins";

// Two made-up lines, one with a character outside the basic plane, counted as one.
const lines = [
  { position: 4, text: "星が光った" },
  { position: 5, text: "𠮷野の空" },
];

describe("linesPin", () => {
  it("pins the lines whole, from the first character of the first to the end of the last", () => {
    expect(linesPin(9, lines)).toEqual({ songId: 9, firstLine: 4, firstChar: 0, lastLine: 5, endChar: 4, note: "" });
    expect(linesPin(9, lines.slice(0, 1))).toMatchObject({ firstLine: 4, lastLine: 4, endChar: 5 });
  });

  it("has nothing to pin without lines", () => {
    expect(linesPin(9, [])).toBeNull();
  });
});

describe("pinOfLines", () => {
  const pin = (id: number, fields: Partial<Phrase>) =>
    ({ id, songId: 9, firstLine: 4, firstChar: 0, lastLine: 5, endChar: 4, ...fields }) as Phrase;

  it("finds the pin that is exactly the lines", () => {
    const pins = [pin(1, { firstChar: 2 }), pin(2, {}), pin(3, { songId: 8 })];
    expect(pinOfLines(pins, 9, lines)?.id).toBe(2);
  });

  it("finds none when only part of them is pinned", () => {
    expect(pinOfLines([pin(1, { lastLine: 4, endChar: 5 })], 9, lines)).toBeUndefined();
  });
});

describe("bySong", () => {
  it("groups the pins by song, in the order their songs come", () => {
    const p = (id: number, songId: number) => ({ id, songId, title: `song ${songId}` }) as Phrase;
    expect(bySong([p(1, 2), p(2, 1), p(3, 2)]).map((g) => [g.songId, g.phrases.map((x) => x.id)])).toEqual([
      [2, [1, 3]],
      [1, [2]],
    ]);
  });
});
