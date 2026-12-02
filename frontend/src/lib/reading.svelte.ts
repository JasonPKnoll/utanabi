import {
  Service as ReadingService,
  type Saved,
  type Settings,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/reading";
import type { ReadingAids } from "./readingAids";
import { toastError } from "./toasts.svelte";

// Your reading settings: how a song's Japanese is written, how much English shows, and romaji. It's one saved
// setting, kept per account on the server (internal/features/reading), and this one controller holds it for every
// screen: the song's Reading sheet and You › Reading change the same value, and a change in either is a change to
// both. The device keeps a copy, so a song opens with the right aids at once, before the server answers.

// How the Japanese is written: readings over the kanji, kanji only, or kana only, the kanji written in hiragana.
export type Japanese = "furigana" | "kanji" | "kana";
// How much English shows: none, each line as a sentence, or each word's English under it.
export type English = "off" | "lines" | "words";
// How romaji writes a long vowel: with a line over it (tōkyō), or spelled kana by kana (toukyou).
export type RomajiStyle = "macrons" | "spelled";

export interface Reading {
  japanese: Japanese;
  english: English;
  romaji: boolean;
  romajiStyle: RomajiStyle;
}

// Until someone chooses: furigana, no English, and no romaji, which is off for everyone until they turn it on.
export const defaultReading: Reading = { japanese: "furigana", english: "off", romaji: false, romajiStyle: "macrons" };

export interface Choice<T extends string> {
  value: T;
  label: string;
  hint: string;
}

export const japaneseChoices: Choice<Japanese>[] = [
  { value: "furigana", label: "Furigana", hint: "Readings above the kanji, until you know them." },
  { value: "kanji", label: "Kanji only", hint: "As it's written, with no readings." },
  { value: "kana", label: "Kana only", hint: "Kanji written in hiragana, with a space between words." },
];

export const englishChoices: Choice<English>[] = [
  { value: "off", label: "Off", hint: "Just the Japanese." },
  { value: "lines", label: "Lines", hint: "Each line's meaning, machine translated." },
  { value: "words", label: "Word by word", hint: "Each word's meaning, under it." },
];

export const romajiStyles: Choice<RomajiStyle>[] = [
  { value: "macrons", label: "Tōkyō", hint: "Long vowels marked" },
  { value: "spelled", label: "Toukyou", hint: "Spelled kana by kana" },
];

// Why romaji is off unless you turn it on, wherever its switch is.
export const romajiHint = "Off by default: reading the kana yourself is how it sticks.";

function isOneOf<T extends string>(choices: Choice<T>[], value: unknown): value is T {
  return choices.some((c) => c.value === value);
}

// The settings in x, or null when x isn't settings: from the server, or from the device's copy.
export function readingFrom(x: unknown): Reading | null {
  if (typeof x !== "object" || x === null) {
    return null;
  }
  const { japanese, english, romaji, romajiStyle } = x as Record<string, unknown>;
  if (
    !isOneOf(japaneseChoices, japanese) ||
    !isOneOf(englishChoices, english) ||
    typeof romaji !== "boolean" ||
    !isOneOf(romajiStyles, romajiStyle)
  ) {
    return null;
  }
  return { japanese, english, romaji, romajiStyle };
}

// What a device remembered before the settings were kept on the server: six switches, some of which could contradict
// each other. Kana wins over furigana, as it did on screen; word by word wins over lines, since it's the most
// English; romaji keeps its style.
export function fromAids(aids: Partial<Record<keyof ReadingAids, unknown>>): Reading {
  const on = (v: unknown, otherwise: boolean) => (typeof v === "boolean" ? v : otherwise);
  return {
    japanese: on(aids.kana, false) ? "kana" : on(aids.furigana, true) ? "furigana" : "kanji",
    english: on(aids.words, false) ? "words" : on(aids.english, false) ? "lines" : "off",
    romaji: on(aids.romaji, false),
    romajiStyle: on(aids.macrons, true) ? "macrons" : "spelled",
  };
}

// The switches the song view and its pieces read, from the settings.
export function aidsOf(r: Reading): ReadingAids {
  return {
    furigana: r.japanese === "furigana",
    kana: r.japanese === "kana",
    romaji: r.romaji,
    macrons: r.romajiStyle === "macrons",
    words: r.english === "words",
    english: r.english === "lines",
  };
}

// What's on, in a few words, for the song's Reading button: "Furigana · Lines".
export function readingSummary(r: Reading): string {
  const japanese = japaneseChoices.find((c) => c.value === r.japanese)?.label ?? "";
  const english = r.english === "off" ? "" : (englishChoices.find((c) => c.value === r.english)?.label ?? "");
  return [japanese, english, r.romaji ? "Romaji" : ""].filter((s) => s !== "").join(" · ");
}

export const cacheKey = "utanabi.reading";
export const legacyKey = "utanabi.readingAids";

type Store = Pick<Storage, "getItem" | "setItem" | "removeItem">;

// The bound calls, so a test can stand in for them.
export interface ReadingCalls {
  Get(): Promise<Saved>;
  Set(settings: Settings): Promise<void>;
}

// Storage can be missing or refuse access (a private window, blocked site data), so every access is guarded, and the
// settings still hold until the page closes.
function read(store: () => Store, key: string): unknown {
  try {
    const raw = store().getItem(key);
    return raw === null ? null : (JSON.parse(raw) as unknown);
  } catch {
    return null;
  }
}

function write(store: () => Store, key: string, value: Reading): void {
  try {
    store().setItem(key, JSON.stringify(value));
  } catch {
    // The settings are on the server; the device's copy is only for a quick start.
  }
}

function forget(store: () => Store, key: string): void {
  try {
    store().removeItem(key);
  } catch {
    // Nothing to do: a store that refuses has nothing kept either.
  }
}

function legacy(store: () => Store): Reading | null {
  const old = read(store, legacyKey);
  return typeof old === "object" && old !== null ? fromAids(old) : null;
}

function same(a: Reading, b: Reading): boolean {
  return (
    a.japanese === b.japanese && a.english === b.english && a.romaji === b.romaji && a.romajiStyle === b.romajiStyle
  );
}

export class ReadingSettings {
  value = $state<Reading>({ ...defaultReading });
  // Whether the server's answer is in for whoever's using the app.
  loaded = $state(false);
  readonly #calls: ReadingCalls;
  readonly #store: () => Store;
  #loadedFor: string | null = null;
  // Counts changes, so an answer to a load that a change overtook doesn't undo it.
  #changes = 0;

  constructor(calls: ReadingCalls = ReadingService, store: () => Store = () => window.localStorage) {
    this.#calls = calls;
    this.#store = store;
    this.value = readingFrom(read(store, cacheKey)) ?? legacy(store) ?? { ...defaultReading };
  }

  // Reads the settings of who (a signed-in name, or "" for the device), once each. With none saved yet, what this
  // device remembered from before is carried over and saved, once; otherwise it's the defaults, so a new account
  // starts with romaji off whatever someone else chose on this device.
  async load(who: string): Promise<void> {
    if (this.#loadedFor === who) {
      return;
    }
    this.#loadedFor = who;
    const changes = this.#changes;
    let saved: Saved;
    try {
      saved = await this.#calls.Get();
    } catch {
      // The device's copy stands in; the next load tries again.
      this.#loadedFor = null;
      return;
    }
    if (this.#loadedFor !== who) {
      return;
    }
    if (changes !== this.#changes) {
      // You changed them while this was read, and that change is on its way to the server.
      this.loaded = true;
      return;
    }
    const theirs = saved.saved ? readingFrom(saved) : null;
    if (theirs !== null) {
      this.#apply(theirs);
      forget(this.#store, legacyKey);
    } else {
      const old = legacy(this.#store);
      this.#apply(old ?? { ...defaultReading });
      if (old !== null) {
        try {
          await this.#calls.Set(old);
          forget(this.#store, legacyKey);
        } catch {
          // Kept on the device, to carry over at the next load.
        }
      }
    }
    this.loaded = true;
  }

  // Changes the settings at once, here and in every screen, then on the server; a failure puts them back and says so.
  set(next: Reading): void {
    const before = this.value;
    if (same(before, next)) {
      return;
    }
    this.#changes++;
    this.#apply(next);
    this.#calls.Set(next).catch((err: unknown) => {
      if (same(this.value, next)) {
        this.#apply(before);
      }
      toastError(err);
    });
  }

  setJapanese(japanese: Japanese): void {
    this.set({ ...this.value, japanese });
  }

  setEnglish(english: English): void {
    this.set({ ...this.value, english });
  }

  setRomaji(romaji: boolean): void {
    this.set({ ...this.value, romaji });
  }

  setRomajiStyle(romajiStyle: RomajiStyle): void {
    this.set({ ...this.value, romajiStyle });
  }

  // Signed out: the next one in reads their own.
  reset(): void {
    this.#loadedFor = null;
    this.loaded = false;
  }

  #apply(r: Reading): void {
    this.value = { ...r };
    write(this.#store, cacheKey, this.value);
  }
}

export const reading = new ReadingSettings();
