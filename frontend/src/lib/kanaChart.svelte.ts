// The kana chart, Learn's table of hiragana and katakana with their readings: the phone's page
// (screens/phone/Kana.svelte) and the desktop's (screens/desktop/Kana.svelte) share it. The chart is fixed, so it's a
// table here, not a call: the basic sounds (gojūon), those with dakuten and handakuten, and the combinations (yōon),
// each read in modified Hepburn romaji as the app writes it (internal/common/jtext): shi, chi, tsu, fu, ji, zu, and を
// said o.

export type Script = "hiragana" | "katakana";

export const scripts: { value: Script; label: string }[] = [
  { value: "hiragana", label: "Hiragana" },
  { value: "katakana", label: "Katakana" },
];

// One kana, in hiragana, with its reading.
export interface Kana {
  kana: string;
  romaji: string;
}

// A row of the chart, its cells in its columns: null where the row has no kana (yi, ye, wu).
export interface Row {
  name: string;
  cells: (Kana | null)[];
}

export interface Chart {
  id: string;
  title: string;
  about: string;
  columns: string[];
  rows: Row[];
}

const k = (kana: string, romaji: string): Kana => ({ kana, romaji });

const vowels = ["a", "i", "u", "e", "o"];

export const charts: Chart[] = [
  {
    id: "basic",
    title: "Basic sounds",
    about: "Gojūon, the 46 kana every other sound is built from.",
    columns: vowels,
    rows: [
      { name: "", cells: [k("あ", "a"), k("い", "i"), k("う", "u"), k("え", "e"), k("お", "o")] },
      { name: "k", cells: [k("か", "ka"), k("き", "ki"), k("く", "ku"), k("け", "ke"), k("こ", "ko")] },
      { name: "s", cells: [k("さ", "sa"), k("し", "shi"), k("す", "su"), k("せ", "se"), k("そ", "so")] },
      { name: "t", cells: [k("た", "ta"), k("ち", "chi"), k("つ", "tsu"), k("て", "te"), k("と", "to")] },
      { name: "n", cells: [k("な", "na"), k("に", "ni"), k("ぬ", "nu"), k("ね", "ne"), k("の", "no")] },
      { name: "h", cells: [k("は", "ha"), k("ひ", "hi"), k("ふ", "fu"), k("へ", "he"), k("ほ", "ho")] },
      { name: "m", cells: [k("ま", "ma"), k("み", "mi"), k("む", "mu"), k("め", "me"), k("も", "mo")] },
      { name: "y", cells: [k("や", "ya"), null, k("ゆ", "yu"), null, k("よ", "yo")] },
      { name: "r", cells: [k("ら", "ra"), k("り", "ri"), k("る", "ru"), k("れ", "re"), k("ろ", "ro")] },
      { name: "w", cells: [k("わ", "wa"), null, null, null, k("を", "o")] },
      { name: "", cells: [k("ん", "n"), null, null, null, null] },
    ],
  },
  {
    id: "voiced",
    title: "Dakuten and handakuten",
    about: "Two marks change a sound: dakuten voices it (か ka, が ga), and handakuten makes h a p (は ha, ぱ pa).",
    columns: vowels,
    rows: [
      { name: "g", cells: [k("が", "ga"), k("ぎ", "gi"), k("ぐ", "gu"), k("げ", "ge"), k("ご", "go")] },
      { name: "z", cells: [k("ざ", "za"), k("じ", "ji"), k("ず", "zu"), k("ぜ", "ze"), k("ぞ", "zo")] },
      { name: "d", cells: [k("だ", "da"), k("ぢ", "ji"), k("づ", "zu"), k("で", "de"), k("ど", "do")] },
      { name: "b", cells: [k("ば", "ba"), k("び", "bi"), k("ぶ", "bu"), k("べ", "be"), k("ぼ", "bo")] },
      { name: "p", cells: [k("ぱ", "pa"), k("ぴ", "pi"), k("ぷ", "pu"), k("ぺ", "pe"), k("ぽ", "po")] },
    ],
  },
  {
    id: "combined",
    title: "Combinations",
    about: "Yōon: a kana ending in i, then a small ゃ, ゅ, or ょ, sung as one sound.",
    columns: ["ya", "yu", "yo"],
    rows: [
      { name: "k", cells: [k("きゃ", "kya"), k("きゅ", "kyu"), k("きょ", "kyo")] },
      { name: "s", cells: [k("しゃ", "sha"), k("しゅ", "shu"), k("しょ", "sho")] },
      { name: "t", cells: [k("ちゃ", "cha"), k("ちゅ", "chu"), k("ちょ", "cho")] },
      { name: "n", cells: [k("にゃ", "nya"), k("にゅ", "nyu"), k("にょ", "nyo")] },
      { name: "h", cells: [k("ひゃ", "hya"), k("ひゅ", "hyu"), k("ひょ", "hyo")] },
      { name: "m", cells: [k("みゃ", "mya"), k("みゅ", "myu"), k("みょ", "myo")] },
      { name: "r", cells: [k("りゃ", "rya"), k("りゅ", "ryu"), k("りょ", "ryo")] },
      { name: "g", cells: [k("ぎゃ", "gya"), k("ぎゅ", "gyu"), k("ぎょ", "gyo")] },
      { name: "j", cells: [k("じゃ", "ja"), k("じゅ", "ju"), k("じょ", "jo")] },
      { name: "b", cells: [k("びゃ", "bya"), k("びゅ", "byu"), k("びょ", "byo")] },
      { name: "p", cells: [k("ぴゃ", "pya"), k("ぴゅ", "pyu"), k("ぴょ", "pyo")] },
    ],
  },
];

// Hiragana as katakana: each is the same sound 0x60 code points on.
export function toKatakana(hiragana: string): string {
  return [...hiragana]
    .map((c) => {
      const code = c.codePointAt(0) ?? 0;
      return code >= 0x3041 && code <= 0x3096 ? String.fromCodePoint(code + 0x60) : c;
    })
    .join("");
}

// A kana in the script chosen.
export function written(k: Kana, script: Script): string {
  return script === "katakana" ? toKatakana(k.kana) : k.kana;
}

// A note on a kana whose reading needs one, or "".
export function noteOn(k: Kana): string {
  switch (k.kana) {
    case "を":
      return "Said o, as お is. It's used only as a particle, marking the object.";
    case "ぢ":
      return "Said ji, as じ is. It's rare, mostly where ち is voiced in a compound.";
    case "づ":
      return "Said zu, as ず is. It's rare, mostly where つ is voiced in a compound.";
    case "ん":
      return "The only kana that's a consonant alone. Before b, p, or m it's said nearer m.";
    case "は":
      return "Said wa when it's the particle は.";
    case "へ":
      return "Said e when it's the particle へ.";
    default:
      return "";
  }
}

const storageKey = "utanabi.kanaScript";

// The script shown, remembered on this device; hiragana when storage is blocked or nothing was chosen.
export class KanaChart {
  script = $state<Script>("hiragana");
  // The kana shown large, or null.
  open = $state<Kana | null>(null);
  readonly #store: () => Storage;

  constructor(store: () => Storage = () => window.localStorage) {
    this.#store = store;
    try {
      const saved = store().getItem(storageKey);
      if (saved === "hiragana" || saved === "katakana") {
        this.script = saved;
      }
    } catch {
      // Storage blocked: hiragana.
    }
  }

  choose(script: Script): void {
    this.script = script;
    try {
      this.#store().setItem(storageKey, script);
    } catch {
      // Storage blocked: chosen for now only.
    }
  }
}
