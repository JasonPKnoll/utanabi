import { describe, expect, it } from "vitest";

import type { Line } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import type { Phrase } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import {
  afterAddingLine,
  afterDroppingLine,
  bySong,
  phrasesIn,
  pinnedLines,
  pinPieces,
  pinRequest,
  tapPiece,
  wholeLines,
} from "./pins";

function line(position: number, pieces: string[][]): Line {
  return {
    position,
    text: pieces.map((p) => p.join("")).join(""),
    pieces: pieces.map((p) => ({ ruby: p.map((text) => ({ text, reading: "" })), word: 0 })),
  } as unknown as Line;
}

// Two made-up lines: 星が光った, and 君がいる 光る with a space in it.
const lines = [line(4, [["星"], ["が"], ["光", "った"]]), line(5, [["君"], ["が"], ["いる"], [" "], ["光る"]])];

describe("pinPieces", () => {
  it("counts each piece's place in its line in characters", () => {
    const pieces = pinPieces(lines);
    expect(pieces.map((p) => [p.position, p.start, p.end, p.blank])).toEqual([
      [4, 0, 1, false],
      [4, 1, 2, false],
      [4, 2, 5, false],
      [5, 0, 1, false],
      [5, 1, 2, false],
      [5, 2, 4, false],
      [5, 4, 5, true],
      [5, 5, 7, false],
    ]);
  });

  it("counts a character outside the basic plane as one", () => {
    const pieces = pinPieces([line(0, [["𠮷"], ["野"]])]);
    expect(pieces.map((p) => [p.start, p.end])).toEqual([
      [0, 1],
      [1, 2],
    ]);
  });

  it("makes a line without words one piece", () => {
    const plain = {
      position: 0,
      text: "ラララ",
      pieces: [],
      ruby: [{ text: "ラララ", reading: "" }],
    } as unknown as Line;
    expect(pinPieces([plain]).map((p) => [p.start, p.end])).toEqual([[0, 3]]);
  });
});

describe("choosing a run", () => {
  const pieces = pinPieces(lines);

  it("starts with every word of the lines", () => {
    expect(wholeLines(pieces)).toEqual({ first: 0, last: 7, anchor: null });
  });

  it("takes the first word, then the last, either way round, then starts again", () => {
    let choice = wholeLines(pieces);
    choice = tapPiece(choice, 5);
    expect(choice).toEqual({ first: 5, last: 5, anchor: 5 });
    choice = tapPiece(choice, 2);
    expect(choice).toEqual({ first: 2, last: 5, anchor: null });
    expect(tapPiece(choice, 7)).toEqual({ first: 7, last: 7, anchor: 7 });
  });

  it("keeps a first word tapped when a line is added, so the last can be in it", () => {
    const one = pinPieces(lines.slice(0, 1));
    const tapped = tapPiece(wholeLines(one), 1);
    expect(afterAddingLine(tapped, pieces)).toEqual(tapped);
    expect(tapPiece(afterAddingLine(tapped, pieces), 4)).toEqual({ first: 1, last: 4, anchor: null });
  });

  it("stretches a finished choice over a line that's added", () => {
    expect(afterAddingLine({ first: 1, last: 2, anchor: null }, pieces)).toEqual({ first: 1, last: 7, anchor: null });
  });

  it("cuts a choice back when the last line is taken off", () => {
    const one = pinPieces(lines.slice(0, 1));
    expect(afterDroppingLine({ first: 1, last: 5, anchor: null }, one)).toEqual({ first: 1, last: 2, anchor: null });
    expect(afterDroppingLine({ first: 5, last: 5, anchor: 5 }, one)).toEqual({ first: 0, last: 2, anchor: null });
    expect(afterDroppingLine({ first: 1, last: 1, anchor: 1 }, one)).toEqual({ first: 1, last: 1, anchor: 1 });
  });

  it("asks for the run from the first word's start to the last word's end", () => {
    expect(pinRequest(9, pieces, { first: 2, last: 5, anchor: null }, "  mine ")).toEqual({
      songId: 9,
      firstLine: 4,
      firstChar: 2,
      lastLine: 5,
      endChar: 4,
      note: "mine",
    });
    expect(pinRequest(9, [], { first: 0, last: 0, anchor: null }, "")).toBeNull();
  });
});

describe("pinned phrases", () => {
  const phrase = (id: number, songId: number, firstLine: number, lastLine: number) =>
    ({ id, songId, title: `song ${songId}`, firstLine, lastLine }) as Phrase;

  it("marks every line a phrase holds", () => {
    expect([...pinnedLines([phrase(1, 1, 2, 4), phrase(2, 1, 9, 9)])].sort((a, b) => a - b)).toEqual([2, 3, 4, 9]);
  });

  it("finds the phrases that touch the lines", () => {
    const all = [phrase(1, 1, 2, 4), phrase(2, 1, 9, 9)];
    expect(phrasesIn(all, 4, 5).map((p) => p.id)).toEqual([1]);
    expect(phrasesIn(all, 5, 8)).toEqual([]);
  });

  it("groups them by song, in the order their songs come", () => {
    const groups = bySong([phrase(1, 2, 0, 0), phrase(2, 1, 0, 0), phrase(3, 2, 1, 1)]);
    expect(groups.map((g) => [g.songId, g.phrases.map((p) => p.id)])).toEqual([
      [2, [1, 3]],
      [1, [2]],
    ]);
  });
});
