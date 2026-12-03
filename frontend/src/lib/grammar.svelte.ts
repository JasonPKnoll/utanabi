import { toHiragana } from "wanakana";
import {
  Service as Grammar,
  type Example,
  type Piece,
  type Point,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/grammar";
import { toAppError, type AppError } from "./errors";
import { PagedList, type ListPage, type ListRequest } from "./pagedList.svelte";
import type { Japanese } from "./reading.svelte";

// The grammar guide, Learn's list of every grammar point (internal/features/grammar): the phone's list and point pages
// (screens/phone/Grammar.svelte) and the desktop's list beside the point (screens/desktop/Grammar.svelte) share this.
// The points are the grammar list built into the app, about a hundred that grow only by hand, so they're read once and
// searched here; each point's examples, the lines of your songs that use it, can run to thousands, so they're read
// from the server a page at a time.

export type Kind = "particle" | "conjugation" | "pattern";

// The list's groups, in the order grammar.json keeps them.
export const kinds: { value: Kind; label: string; one: string }[] = [
  { value: "particle", label: "Particles", one: "Particle" },
  { value: "conjugation", label: "Conjugations", one: "Conjugation" },
  { value: "pattern", label: "Patterns", one: "Pattern" },
];

// A point's kind as a word: "Particle".
export function kindLabel(kind: string): string {
  return kinds.find((k) => k.value === kind)?.one ?? "Grammar";
}

// "104 points", "1 point".
export function pointCount(n: number): string {
  return n === 1 ? "1 point" : `${n} points`;
}

// "12 lines", "1 line": how many of your songs' lines use a point.
export function lineCount(n: number): string {
  return n === 1 ? "1 line" : `${new Intl.NumberFormat().format(n)} lines`;
}

function plain(s: string): string {
  return toHiragana(s.normalize("NFKC"), { passRomaji: true }).toLowerCase();
}

// Whether a point matches a search: its title, meaning, or ID in English ("subject", "te-form"), or its pattern in
// either kana script or in romaji ("ga" finds が, "teiru" finds 〜ている).
export function matches(p: Point, query: string): boolean {
  const q = query.trim().toLowerCase();
  if (q === "") {
    return true;
  }
  const english = `${p.title} ${p.meaning} ${p.id}`.toLowerCase();
  if (english.includes(q)) {
    return true;
  }
  const pattern = plain(p.pattern).replace(/[〜~]/g, "");
  const kana = toHiragana(q.normalize("NFKC")).replace(/[〜~\s]/g, "");
  return kana !== "" && /^[぀-ゟ]+$/.test(kana) && pattern.includes(kana);
}

export interface Group {
  kind: Kind;
  label: string;
  points: Point[];
}

// The points that match a search, in their groups, leaving out a group with none.
export function grouped(points: readonly Point[], query: string): Group[] {
  return kinds
    .map((k) => ({
      kind: k.value,
      label: k.label,
      points: points.filter((p) => p.kind === k.value && matches(p, query)),
    }))
    .filter((g) => g.points.length > 0);
}

// The points that match a search, in the order the list shows them.
export function shownPoints(points: readonly Point[], query: string): Point[] {
  return grouped(points, query).flatMap((g) => g.points);
}

// A point's other forms: the standard form a spoken, short, or old one stands for (teru's is teiru), and the ones that
// stand for it (teiru's is teru).
export function related(points: readonly Point[], p: Point): { standard: Point | null; others: Point[] } {
  return {
    standard: p.standardId ? (points.find((o) => o.id === p.standardId) ?? null) : null,
    others: points.filter((o) => o.standardId === p.id),
  };
}

// A piece of an example line as the reading setting writes it: its furigana over it (Furigana), the text alone (Kanji
// only), or the kanji in their hiragana (Kana only).
export function pieceAs(piece: Piece, japanese: Japanese): { text: string; ruby: string } {
  if (piece.reading === "") {
    return { text: piece.text, ruby: "" };
  }
  if (japanese === "kana") {
    return { text: piece.reading, ruby: "" };
  }
  return { text: piece.text, ruby: japanese === "furigana" ? piece.reading : "" };
}

// An example line as plain text, for a screen reader's name of its link: "星が光る".
export function exampleText(e: Example): string {
  return (e.pieces ?? []).map((p) => p.text).join("");
}

export interface GrammarCalls {
  Points: () => Promise<Point[] | null>;
  Examples: (id: string, req: ListRequest) => Promise<ListPage<Example>> & { cancel?: () => void };
}

export class GrammarGuide {
  // The grammar list, once read. It's built into the app, so one read lasts while the page is open.
  points = $state.raw<Point[] | null>(null);
  failure = $state<AppError | null>(null);
  // The list's search, kept while you go from the list to a point and back.
  query = $state("");

  readonly #calls: GrammarCalls;
  #who = "";
  // What each point's examples showed last, for whoever's in, so a point opened again shows them at once while
  // they're read afresh.
  #kept: Partial<Record<string, ListPage<Example>>> = {};

  constructor(calls: GrammarCalls = Grammar) {
    this.#calls = calls;
  }

  // Whoever's in now: the examples kept for anyone else are forgotten. The points are everyone's.
  start(who: string): void {
    if (who !== this.#who) {
      this.#who = who;
      this.#kept = {};
    }
  }

  // Signed out: nothing is kept for the next one in.
  reset(): void {
    this.#who = "";
    this.#kept = {};
    this.query = "";
  }

  // Reads the list, unless it's here already.
  async load(): Promise<void> {
    if (this.points !== null) {
      return;
    }
    try {
      this.points = (await this.#calls.Points()) ?? [];
      this.failure = null;
    } catch (err) {
      this.failure = toAppError(err);
    }
  }

  point(id: string): Point | null {
    return this.points?.find((p) => p.id === id) ?? null;
  }

  // A point's examples, read a page at a time: what they showed last at once, then the first page afresh.
  examples(id: string): PagedList<Example> {
    const who = this.#who;
    const list: PagedList<Example> = new PagedList<Example>({
      fetch: (req) => this.#calls.Examples(id, req),
      sort: "song",
      filters: {},
      onPage: () => {
        if (who === this.#who) {
          this.#kept[id] = list.shown;
        }
      },
    });
    const kept = this.#kept[id];
    if (kept) {
      list.show(kept);
    }
    return list;
  }
}

export const grammar = new GrammarGuide();
