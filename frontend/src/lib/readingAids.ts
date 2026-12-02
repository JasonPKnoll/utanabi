import type { Line } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";

// What the song view shows with each line, as switches its pieces read: furigana over the kanji, or kana only, the
// kanji written in their readings, romaji under the line, the word-by-word gloss under that, or the line in English,
// as a translation model put it. macrons is how romaji writes a long vowel: with a line over it (tōkyō), or spelled
// kana by kana (toukyou). They come from your reading settings (aidsOf in lib/reading.svelte.ts), which never turn on
// two that contradict each other.
export interface ReadingAids {
  furigana: boolean;
  kana: boolean;
  romaji: boolean;
  macrons: boolean;
  words: boolean;
  english: boolean;
}

// Whether a line's romaji adds anything: a line already in Latin letters reads the same.
export function hasRomaji(line: Line): boolean {
  return line.romaji !== "" && line.romaji !== line.text;
}

// The romaji to show: with macrons when they're chosen and there are any, else spelled kana by kana.
export function inLatin(spelled: string, withMacrons: string, macrons: boolean): string {
  return macrons && withMacrons ? withMacrons : spelled;
}
