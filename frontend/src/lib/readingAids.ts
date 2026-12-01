import type { Line } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";

// What the song view shows with each line: furigana over the kanji, or kana only, the kanji written in their
// readings, romaji under the line, the word-by-word gloss under that, and the line in English, as a translation model
// put it. macrons is how romaji writes a long vowel: with a line over it (tōkyō), or spelled kana by kana (toukyou).
export interface ReadingAids {
  furigana: boolean;
  kana: boolean;
  romaji: boolean;
  macrons: boolean;
  words: boolean;
  english: boolean;
}

export const defaultReadingAids: ReadingAids = {
  furigana: true,
  kana: false,
  romaji: false,
  macrons: true,
  words: false,
  english: false,
};

const storageKey = "utanabi.readingAids";

type Store = Pick<Storage, "getItem" | "setItem">;

// The reading aids remembered on this device, or the defaults. Storage can be missing or refuse access (a private
// window, blocked site data), so every access is guarded and the defaults stand in.
export function loadReadingAids(store: () => Store = () => window.localStorage): ReadingAids {
  try {
    const raw = store().getItem(storageKey);
    if (raw === null) {
      return { ...defaultReadingAids };
    }
    const saved: unknown = JSON.parse(raw);
    if (typeof saved !== "object" || saved === null) {
      return { ...defaultReadingAids };
    }
    const { furigana, kana, romaji, macrons, words, english } = saved as Partial<Record<keyof ReadingAids, unknown>>;
    return {
      furigana: typeof furigana === "boolean" ? furigana : defaultReadingAids.furigana,
      kana: typeof kana === "boolean" ? kana : defaultReadingAids.kana,
      romaji: typeof romaji === "boolean" ? romaji : defaultReadingAids.romaji,
      macrons: typeof macrons === "boolean" ? macrons : defaultReadingAids.macrons,
      words: typeof words === "boolean" ? words : defaultReadingAids.words,
      english: typeof english === "boolean" ? english : defaultReadingAids.english,
    };
  } catch {
    return { ...defaultReadingAids };
  }
}

// Remembers the reading aids on this device. It returns false when storage refuses, and the choice then lasts only
// until the screen closes.
export function saveReadingAids(aids: ReadingAids, store: () => Store = () => window.localStorage): boolean {
  try {
    store().setItem(storageKey, JSON.stringify(aids));
    return true;
  } catch {
    return false;
  }
}

// Whether a line's romaji adds anything: a line already in Latin letters reads the same.
export function hasRomaji(line: Line): boolean {
  return line.romaji !== "" && line.romaji !== line.text;
}

// How the Japanese is written, one of three: kanji as they are, kanji with furigana over them, or kana only, the
// kanji written in their readings. Kept as the furigana and kana aids, so a choice saved before still reads the same.
export type Script = "kanji" | "furigana" | "kana";

export const scripts: { value: Script; label: string; hint: string }[] = [
  { value: "kanji", label: "Kanji", hint: "As it's written, with no readings" },
  { value: "furigana", label: "Furigana", hint: "Readings over the kanji" },
  { value: "kana", label: "Kana", hint: "Kanji written in hiragana, with a space between words" },
];

export function scriptOf(aids: ReadingAids): Script {
  if (aids.kana) {
    return "kana";
  }
  return aids.furigana ? "furigana" : "kanji";
}

export function withScript(aids: ReadingAids, script: Script): ReadingAids {
  return { ...aids, furigana: script === "furigana", kana: script === "kana" };
}

// Romaji, one of three: none, with long vowels marked (tōkyō), or spelled kana by kana (toukyou). Kept as the romaji
// and macrons aids, so romaji saved as on before reads with macrons.
export type RomajiChoice = "off" | "macrons" | "spelled";

export const romajiChoices: { value: RomajiChoice; label: string; hint: string }[] = [
  { value: "off", label: "Off", hint: "No Latin letters" },
  { value: "macrons", label: "Tōkyō", hint: "Each line in Latin letters, long vowels marked" },
  { value: "spelled", label: "Toukyou", hint: "Each line in Latin letters, spelled kana by kana" },
];

export function romajiOf(aids: ReadingAids): RomajiChoice {
  if (!aids.romaji) {
    return "off";
  }
  return aids.macrons ? "macrons" : "spelled";
}

export function withRomaji(aids: ReadingAids, choice: RomajiChoice): ReadingAids {
  return { ...aids, romaji: choice !== "off", macrons: choice === "off" ? aids.macrons : choice === "macrons" };
}

// The romaji to show: with macrons when they're chosen and there are any, else spelled kana by kana.
export function inLatin(spelled: string, withMacrons: string, macrons: boolean): string {
  return macrons && withMacrons ? withMacrons : spelled;
}
