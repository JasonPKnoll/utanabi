import { describe, expect, it } from "vitest";

import { placeholderCards, placeholderLines, placeholderSections } from "./placeholders";

describe("placeholderLines", () => {
  const lines = placeholderLines();

  it("is shaped like a song's lines, so the song view draws it the way it draws a song", () => {
    for (const line of lines) {
      const words = line.words ?? [];
      const pieces = line.pieces ?? [];
      expect(pieces.length).toBe(words.length);
      pieces.forEach((piece, i) => expect(piece.word).toBe(i));
      expect((line.ruby ?? []).map((p) => p.text).join("")).toBe(line.text);
      expect(line.romaji).not.toBe("");
    }
  });

  it("is long enough to fill a phone's screen, with lines as long as a song's", () => {
    expect(lines.length).toBeGreaterThanOrEqual(16);
    for (const line of lines) {
      expect(line.text.length).toBeGreaterThanOrEqual(11);
      expect(line.text.length).toBeLessThanOrEqual(20);
    }
    expect(new Set(lines.map((l) => l.text.length)).size).toBeGreaterThan(5);
  });

  it("has a part over each stanza, covering every line once", () => {
    const sections = placeholderSections();
    expect(sections.map((s) => s.label)).toEqual(["Verse 1", "Chorus", "Verse 2", "Chorus"]);
    sections.forEach((s) => {
      const stanza = lines.filter((l) => l.position >= s.firstLine && l.position <= s.lastLine);
      expect(new Set(stanza.map((l) => l.stanza)).size).toBe(1);
    });
    expect(sections.at(-1)?.lastLine).toBe(lines.length - 1);
  });

  it("is the same every time", () => {
    expect(placeholderLines()).toEqual(lines);
  });
});

describe("placeholderCards", () => {
  it("has IDs no real card has", () => {
    expect(placeholderCards().every((c) => c.id < 0)).toBe(true);
  });
});
