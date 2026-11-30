// Choosing a phrase to pin: a song's lines cut into the pieces the song view shows, each word one piece, and a run of
// them chosen with two taps, the first word and then the last. Places are counted in characters (code points), as the
// server counts them.

import type { Line, RubyPart } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import type { Phrase, PinRequest } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";

// A phrase holds four lines at most, as the server allows.
export const maxPhraseLines = 4;

export interface PinPiece {
  // Which of the lines shown it's in, and that line's position in the song.
  line: number;
  position: number;
  ruby: RubyPart[];
  // Where it starts and ends in its line, in characters.
  start: number;
  end: number;
  // Only spaces: shown, but not something to tap.
  blank: boolean;
}

// The run chosen, by index into the pieces, first and last, both included. anchor is the first word tapped while
// waiting for the last.
export interface PinChoice {
  first: number;
  last: number;
  anchor: number | null;
}

function length(text: string): number {
  return Array.from(text).length;
}

// The lines' pieces, in order. A line that hasn't been cut into words is one piece.
export function pinPieces(lines: readonly Line[]): PinPiece[] {
  const out: PinPiece[] = [];
  lines.forEach((line, k) => {
    const pieces = (line.pieces ?? []).map((p) => p.ruby ?? []);
    const parts = pieces.length > 0 ? pieces : [line.ruby ?? [{ text: line.text, reading: "" }]];
    let at = 0;
    for (const ruby of parts) {
      const text = ruby.map((r) => r.text).join("");
      const n = length(text);
      if (n > 0) {
        out.push({ line: k, position: line.position, ruby, start: at, end: at + n, blank: text.trim() === "" });
      }
      at += n;
    }
  });
  return out;
}

// Every word of the lines: what's chosen when the sheet opens, or when a line is added.
export function wholeLines(pieces: readonly PinPiece[]): PinChoice {
  const first = pieces.findIndex((p) => !p.blank);
  const last = pieces.findLastIndex((p) => !p.blank);
  return { first: Math.max(first, 0), last: Math.max(last, 0), anchor: null };
}

// The choice after a tap on piece i: the first tap picks the first word, the second the last (either way round), and
// the next starts again.
export function tapPiece(choice: PinChoice, i: number): PinChoice {
  if (choice.anchor === null) {
    return { first: i, last: i, anchor: i };
  }
  return { first: Math.min(choice.anchor, i), last: Math.max(choice.anchor, i), anchor: null };
}

// The choice once a line is added after the others: a first word tapped waits for its last, which may be in the new
// line; otherwise the choice stretches to the new line's last word, for a sentence that runs on.
export function afterAddingLine(choice: PinChoice, pieces: readonly PinPiece[]): PinChoice {
  if (choice.anchor !== null) {
    return choice;
  }
  return { first: choice.first, last: wholeLines(pieces).last, anchor: null };
}

// The choice once the last line is taken off: cut back to what's left, or the whole of it when nothing chosen is.
export function afterDroppingLine(choice: PinChoice, pieces: readonly PinPiece[]): PinChoice {
  const end = wholeLines(pieces).last;
  if (choice.first > end) {
    return wholeLines(pieces);
  }
  const anchor = choice.anchor !== null && choice.anchor <= end ? choice.anchor : null;
  return { first: choice.first, last: Math.min(choice.last, end), anchor };
}

export function chosen(choice: PinChoice, i: number): boolean {
  return i >= choice.first && i <= choice.last;
}

// What to ask the server to pin for the choice.
export function pinRequest(
  songId: number,
  pieces: readonly PinPiece[],
  choice: PinChoice,
  note: string,
): PinRequest | null {
  const first = pieces[choice.first];
  const last = pieces[choice.last];
  if (!first || !last) {
    return null;
  }
  return {
    songId,
    firstLine: first.position,
    firstChar: first.start,
    lastLine: last.position,
    endChar: last.end,
    note: note.trim(),
  };
}

// The positions of the lines that hold a pinned phrase, for the marks in the song view.
export function pinnedLines(phrases: readonly Phrase[]): Set<number> {
  const out = new Set<number>();
  for (const p of phrases) {
    for (let pos = p.firstLine; pos <= p.lastLine; pos++) {
      out.add(pos);
    }
  }
  return out;
}

// The phrases that hold any of the lines from first to last.
export function phrasesIn(phrases: readonly Phrase[], first: number, last: number): Phrase[] {
  return phrases.filter((p) => p.firstLine <= last && p.lastLine >= first);
}

// The phrases grouped by song, the groups in the order their songs first come.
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
