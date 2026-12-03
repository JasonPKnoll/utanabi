import { describe, expect, it } from "vitest";

import { stepWord, wordPieces, type WordPlace } from "./song.svelte";

// A line's pieces, each a word (its index in words) or not (-1), as the song's lines have them.
function line(...pieces: number[]) {
  const words = Math.max(-1, ...pieces) + 1;
  return {
    pieces: pieces.map((word) => ({ text: "", word, ruby: [] })),
    words: Array.from({ length: words }, (_, i) => ({ text: `w${i}` })),
  } as unknown as Parameters<typeof wordPieces>[0] & object;
}

describe("wordPieces", () => {
  it("is the pieces that are words, in order", () => {
    expect(wordPieces(line(0, -1, 1, 2, -1))).toEqual([0, 2, 3]);
  });

  it("is none for a line without words, or no line", () => {
    expect(wordPieces(line(-1, -1))).toEqual([]);
    expect(wordPieces(undefined)).toEqual([]);
  });
});

describe("stepWord", () => {
  const lines = [line(0, -1, 1), line(-1), line(0, 1, -1, 2)];
  const at = (l: number, piece: number): WordPlace => ({ line: l, piece });

  it.each([
    ["the current line's first word, from none", 0, null, 1, at(0, 0)],
    ["its last word, going back from none", 0, null, -1, at(0, 2)],
    ["the next word of the line", 0, at(0, 0), 1, at(0, 2)],
    ["the previous word of the line", 2, at(2, 3), -1, at(2, 1)],
    ["the next line with words, past the last word", 0, at(0, 2), 1, at(2, 0)],
    ["the line before's last word, past the first", 2, at(2, 0), -1, at(0, 2)],
    ["the current line's first word, from a word on another line", 2, at(0, 0), 1, at(2, 0)],
    ["the word it's on, at the end of the song", 2, at(2, 3), 1, at(2, 3)],
    ["the word it's on, at the start of the song", 0, at(0, 0), -1, at(0, 0)],
  ] as const)("goes to %s", (_, current, from, by, want) => {
    expect(stepWord(lines, current, from, by)).toEqual(want);
  });

  it("goes on to a line with words from a line without", () => {
    expect(stepWord(lines, 1, null, 1)).toEqual(at(2, 0));
    expect(stepWord(lines, 1, null, -1)).toEqual(at(0, 2));
  });
});
