// Kana only: the lyrics with every word that has a reading written in it, so kanji read as hiragana and katakana
// stays katakana. Without kanji a line is a long run of kana, so it's spaced the way books for children space it: a
// gap before each word with a meaning of its own, with particles and endings kept on the word before them, as in
// きみの こえが きこえる.

import type { Line, RubyPart } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";

// The parts with each reading in place of what it's written as.
export function asKana(parts: readonly RubyPart[]): RubyPart[] {
  return parts.map((p) => (p.reading ? { text: p.reading, reading: "" } : p));
}

export interface KanaPiece {
  ruby: RubyPart[];
  // A space comes before it.
  gap: boolean;
  // The word it is, by index into the line's words, or -1.
  word: number;
}

function blank(parts: readonly RubyPart[]): boolean {
  return parts.every((p) => p.text.trim() === "");
}

// The line in kana, piece by piece, with where the gaps go. A line not cut into words is one piece.
export function kanaPieces(line: Line): KanaPiece[] {
  const pieces = line.pieces ?? [];
  if (pieces.length === 0) {
    return [{ ruby: asKana(line.ruby ?? [{ text: line.text, reading: "" }]), gap: false, word: -1 }];
  }
  return pieces.map((piece, i) => {
    const kind = piece.word >= 0 ? line.words?.[piece.word]?.kind : undefined;
    const before = pieces[i - 1];
    const gap =
      before !== undefined &&
      !blank(before.ruby ?? []) &&
      !blank(piece.ruby ?? []) &&
      (kind === "content" || kind === "expression");
    return { ruby: asKana(piece.ruby ?? []), gap, word: piece.word };
  });
}
