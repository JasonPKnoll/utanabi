// Which of a song's word cards the study list shows, and how a card steps to its neighbours in it.

export interface ListedCard {
  id: number;
  progress: { learned: boolean };
}

// "learn" shows the cards not learned yet, "all" every card.
export type Filter = "learn" | "all";

// The list opens on the words still to learn, or on all of them once every one is learned.
export function startFilter(cards: readonly ListedCard[]): Filter {
  return cards.some((c) => !c.progress.learned) ? "learn" : "all";
}

export function shownCards<T extends ListedCard>(cards: readonly T[], filter: Filter): T[] {
  return filter === "all" ? [...cards] : cards.filter((c) => !c.progress.learned);
}

export interface Place {
  // The card's place in the list, from 0, or -1 when it isn't in it.
  index: number;
  previous?: number;
  next?: number;
}

// Where a card is in the list, and the IDs of the cards before and after it.
export function placeOf(list: readonly ListedCard[], id: number): Place {
  const index = list.findIndex((c) => c.id === id);
  if (index < 0) {
    return { index };
  }
  return { index, previous: list[index - 1]?.id, next: list[index + 1]?.id };
}

export interface SungIn {
  line: string;
  wordStart: number;
  wordText: string;
}

// A card's line split around its word, by characters (wordStart counts runes, as Go does), for marking the word.
export function lineParts(c: SungIn): [string, string, string] {
  const chars = Array.from(c.line);
  const end = c.wordStart + Array.from(c.wordText).length;
  return [chars.slice(0, c.wordStart).join(""), chars.slice(c.wordStart, end).join(""), chars.slice(end).join("")];
}

// One piece of a line, with its furigana, as the song's lines give it.
export interface RubyPart {
  text: string;
  reading: string;
}

// A line's furigana pieces split around a word the way lineParts splits its text: before, the word, and after. Bare
// text is cut at the word's edges; a piece with furigana stays whole, with the word when any of it is.
export function rubyAround(
  pieces: readonly RubyPart[],
  start: number,
  length: number,
): [RubyPart[], RubyPart[], RubyPart[]] {
  const out: [RubyPart[], RubyPart[], RubyPart[]] = [[], [], []];
  const edges = [0, start, start + length, Infinity];
  let at = 0;
  for (const p of pieces) {
    const chars = Array.from(p.text);
    const from = at;
    at += chars.length;
    if (p.reading) {
      out[at <= start ? 0 : from >= start + length ? 2 : 1].push(p);
      continue;
    }
    for (let i = 0; i < 3; i++) {
      const lo = Math.max(edges[i] ?? 0, from);
      const hi = Math.min(edges[i + 1] ?? Infinity, at);
      if (hi > lo) {
        out[i]?.push({ text: chars.slice(lo - from, hi - from).join(""), reading: "" });
      }
    }
  }
  return out;
}

// A card's other meanings: the ones the word has outside the song, without the song's own.
export function otherMeanings(meaning: string, meanings: readonly string[]): string[] {
  const own = new Set(meaning.split("; "));
  return meanings.filter((m) => !own.has(m));
}

// What a word card asks: its reading, unless the word is written in kana alone, then its meaning, when it has one.
export type Question = "reading" | "meaning";

export function questionsOf(card: { askReading: boolean; meanings: string[] | null }): Question[] {
  const asked: Question[] = [];
  if (card.askReading) {
    asked.push("reading");
  }
  if ((card.meanings ?? []).length > 0) {
    asked.push("meaning");
  }
  return asked;
}
