import { describe, expect, it } from "vitest";
import { fittingFirst, fitsLength, linkKind } from "./links";

describe("linkKind", () => {
  it.each([
    ["https://www.youtube.com/watch?v=dQw4w9WgXcQ", "youtube"],
    ["https://youtu.be/dQw4w9WgXcQ?si=abc", "youtube"],
    ["music.youtube.com/watch?v=dQw4w9WgXcQ", "youtube"],
    ["https://m.youtube.com/shorts/dQw4w9WgXcQ", "youtube"],
    ["https://open.spotify.com/track/3sY7Sdc9a5xP0M2YbS0Xx7?si=x", "spotify"],
    ["spotify:track:3sY7Sdc9a5xP0M2YbS0Xx7", "spotify"],
    ["dQw4w9WgXcQ", null],
    ["Fujii Kaze", null],
    ["youtube", null],
    ["https://example.com/watch?v=dQw4w9WgXcQ", null],
  ])("%j is %j", (query, want) => {
    expect(linkKind(query)).toBe(want);
  });
});

describe("fittingFirst", () => {
  it("puts the lyrics as long as the linked song first, and keeps the rest in order", () => {
    const matches = [{ durationMs: 200000 }, { durationMs: 185000 }, { durationMs: 0 }, { durationMs: 187000 }];
    expect(fittingFirst(matches, 185500).map((m) => m.durationMs)).toEqual([185000, 187000, 200000, 0]);
  });

  it("leaves the order alone without a length", () => {
    const matches = [{ durationMs: 2 }, { durationMs: 1 }];
    expect(fittingFirst(matches, 0)).toBe(matches);
  });

  it("never fits an unknown length", () => {
    expect(fitsLength(0, 0)).toBe(false);
    expect(fitsLength(185000, 0)).toBe(false);
  });
});
