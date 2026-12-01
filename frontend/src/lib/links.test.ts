import { describe, expect, it } from "vitest";
import { bestFit, fittingFirst, fitsLength, linkKind } from "./links";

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

describe("bestFit", () => {
  const m = (title: string, durationMs: number, synced: boolean) => ({ title, durationMs, synced });

  it("takes the synced lyrics as long as the song", () => {
    const matches = [m("夜に駆ける", 261000, false), m("夜に駆ける", 300000, true), m("夜に駆ける", 260500, true)];
    expect(bestFit(matches, 261000)).toBe(matches[2]);
  });

  it("takes unsynced lyrics when they're the only ones that fit", () => {
    const matches = [m("夜に駆ける", 261000, false), m("夜に駆ける", 300000, true)];
    expect(bestFit(matches, 261500)).toBe(matches[0]);
  });

  it("never takes a version with no singing", () => {
    const matches = [m("夜に駆ける (inst)", 261000, true), m("夜に駆ける off vocal", 261000, true)];
    expect(bestFit(matches, 261000)).toBeNull();
  });

  it("leaves it to you without the song's length, or with nothing as long", () => {
    const matches = [m("夜に駆ける", 261000, true)];
    expect(bestFit(matches, 0)).toBeNull();
    expect(bestFit(matches, 200000)).toBeNull();
  });
});
