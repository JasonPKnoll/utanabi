import { describe, expect, it } from "vitest";

import { hasRomaji, inLatin } from "./readingAids";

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

describe("inLatin", () => {
  it.each([
    ["toukyou", "tōkyō", true, "tōkyō"],
    ["toukyou", "tōkyō", false, "toukyou"],
    ["toukyou", "", true, "toukyou"],
  ])("inLatin(%j, %j, %s) is %j", (spelled, withMacrons, macrons, want) => {
    expect(inLatin(spelled, withMacrons, macrons)).toBe(want);
  });
});
