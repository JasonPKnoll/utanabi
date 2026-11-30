// Pinned lines: a song's lines you keep to practise, pinned whole from Learn line by line (one line, or two when a
// short one is learned with the next). The server keeps a pin as a run of characters, so these helpers make the run
// that is the lines whole, and find the pin that is.

import type { Phrase, PinRequest } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";

interface PinnableLine {
  position: number;
  text: string;
}

function length(text: string): number {
  return Array.from(text).length;
}

// What to ask the server to pin the lines whole, or null for no lines.
export function linesPin(songId: number, lines: readonly PinnableLine[]): PinRequest | null {
  const first = lines[0];
  const last = lines[lines.length - 1];
  if (!first || !last || length(last.text) === 0) {
    return null;
  }
  return {
    songId,
    firstLine: first.position,
    firstChar: 0,
    lastLine: last.position,
    endChar: length(last.text),
    note: "",
  };
}

// The pin that is the lines whole, if they're pinned.
export function pinOfLines(
  pins: readonly Phrase[],
  songId: number,
  lines: readonly PinnableLine[],
): Phrase | undefined {
  const req = linesPin(songId, lines);
  if (!req) {
    return undefined;
  }
  return pins.find(
    (p) =>
      p.songId === req.songId &&
      p.firstLine === req.firstLine &&
      p.firstChar === 0 &&
      p.lastLine === req.lastLine &&
      p.endChar === req.endChar,
  );
}

// The pins grouped by song, the groups in the order their songs first come.
export function bySong(phrases: readonly Phrase[]): { songId: number; title: string; phrases: Phrase[] }[] {
  const groups = new Map<number, { songId: number; title: string; phrases: Phrase[] }>();
  for (const p of phrases) {
    let g = groups.get(p.songId);
    if (!g) {
      g = { songId: p.songId, title: p.title, phrases: [] };
      groups.set(p.songId, g);
    }
    g.phrases.push(p);
  }
  return [...groups.values()];
}
