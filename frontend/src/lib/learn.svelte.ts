import {
  Service as Study,
  type Overview,
  type StudiedSong,
  type WeekCount,
  type WordCounts,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import { toAppError, type AppError } from "./errors";
import { dictionaryHref, grammarHref, kanaHref, pinnedHref, pinnedPracticeHref, reviewHref } from "./route";
import { reviewIn } from "./studyQueue";

// Learn, the space for studying (docs/ui.md): its phone hub (screens/phone/Learn.svelte) and the desktop's Learn ›
// Today share this. It reads Learn's summary (internal/features/study, Overview): your words by status, your pinned
// lines, and the songs you're studying; today's streak line is lib/studyDay.svelte.ts's. Today's review is everything
// due: the word cards due across your songs (#/review), then the pinned lines due (#/pinned/practice).

export interface LearnCalls {
  Overview: () => Promise<Overview>;
}

// How much is due today: word cards and pinned lines.
export function dueCount(o: Pick<Overview, "words" | "pins">): number {
  return o.words.due + o.pins.due;
}

// Where Start review goes: the word cards first, then the pinned lines once no word is due; null with nothing due.
export function reviewTarget(o: Pick<Overview, "words" | "pins">): string | null {
  if (o.words.due > 0) {
    return reviewHref;
  }
  return o.pins.due > 0 ? pinnedPracticeHref : null;
}

// "1 card" or "32 cards".
export function cards(n: number): string {
  return n === 1 ? "1 card" : `${n} cards`;
}

// Your words as the bar shows them: learned, learning, and new, each its share of the whole, in that order. All
// zero with no words yet.
export function wordShares(c: WordCounts): { learned: number; learning: number; fresh: number } {
  const total = c.learned + c.learning + c.new;
  if (total === 0) {
    return { learned: 0, learning: 0, fresh: 0 };
  }
  return { learned: c.learned / total, learning: c.learning / total, fresh: c.new / total };
}

// How far through a song's words you are: "41 of 96 words".
export function songWords(s: StudiedSong): string {
  return `${s.wordsLearned} of ${s.words} ${s.words === 1 ? "word" : "words"}`;
}

// A song's share of its words learned, from 0 to 1.
export function songShare(s: StudiedSong): number {
  return s.words === 0 ? 0 : s.wordsLearned / s.words;
}

// When a song's words next need you: "14 due now", "Review in 3 days" ("Review tomorrow"), or "Nothing learned yet"
// for a song with no word learned and none due.
export function songNext(s: StudiedSong, now = Date.now()): string {
  if (s.wordsDue > 0) {
    return `${s.wordsDue} due now`;
  }
  if (s.nextDueAt > 0) {
    return `Review ${reviewIn(s.nextDueAt, now)}`;
  }
  return s.wordsLearned > 0 ? "Nothing due" : "Nothing learned yet";
}

// A resource or tool, as Learn lists them: its name, a line about it, and where it goes. Only what exists is listed;
// the dictionary joins when it's made.
export interface Tool {
  name: string;
  about: string;
  href: string;
}

export function tools(o: Pick<Overview, "pins">): Tool[] {
  const p = o.pins;
  const about =
    p.pinned === 0 ? "Pin a line from a song" : p.due > 0 ? `${p.due} to practise` : `${p.pinned} pinned, none due`;
  return [
    { name: "Pinned lines", about, href: pinnedHref },
    { name: "Grammar guide", about: "Every point, with your songs' lines", href: grammarHref },
    { name: "Kana chart", about: "Hiragana and katakana, with readings", href: kanaHref },
    { name: "Dictionary", about: "Look up any word", href: dictionaryHref },
  ];
}

// Where today's review's words come from, as far as the songs shown say: "From 夜明けのメロディ (14), 雨上がりの街
// (10), and your pinned lines." Words due in songs not shown, or in songs no longer in the library, are "other songs".
export function reviewFrom(o: Pick<Overview, "words" | "pins" | "songs">): string {
  const songs = (o.songs ?? []).filter((s) => s.wordsDue > 0);
  const parts = songs.map((s) => `${s.title} (${s.wordsDue})`);
  const shown = songs.reduce((n, s) => n + s.wordsDue, 0);
  if (o.words.due > shown) {
    parts.push(parts.length > 0 ? "other songs" : "your songs");
  }
  if (o.pins.due > 0) {
    parts.push("your pinned lines");
  }
  if (parts.length === 0) {
    return "";
  }
  const last = parts.pop() as string;
  return `From ${parts.length > 0 ? `${parts.join(", ")}${parts.length > 1 ? "," : ""} and ${last}` : last}.`;
}

// The words learned each week as the chart draws them: each week's share of the most in a week, oldest first.
export function weekHeights(weeks: readonly WeekCount[]): number[] {
  const most = Math.max(0, ...weeks.map((w) => w.learned));
  return weeks.map((w) => (most === 0 ? 0 : w.learned / most));
}

// The line under the chart: "34 this week, your best yet", "12 this week", or how it fills.
export function weekSummary(weeks: readonly WeekCount[]): string {
  const now = weeks.at(-1)?.learned ?? 0;
  const before = weeks.slice(0, -1).map((w) => w.learned);
  if (now === 0 && before.every((n) => n === 0)) {
    return "Words you learn show here, week by week";
  }
  const words = now === 1 ? "1 this week" : `${now} this week`;
  return now > 0 && before.length > 0 && now > Math.max(...before) ? `${words}, your best yet` : words;
}

// The chart for a screen reader: "Words learned each week for 8 weeks, oldest first: 0, 3, …, and 34 this week".
export function weekDescription(weeks: readonly WeekCount[]): string {
  const counts = weeks.map((w) => w.learned);
  const last = counts.pop() ?? 0;
  const head = `Words learned each week for ${weeks.length} weeks`;
  return counts.length > 0 ? `${head}, oldest first: ${counts.join(", ")}, and ${last} this week` : `${head}: ${last}`;
}

// Today's date as Learn › Today shows it: "Thursday, December 3".
export function todayDate(now = Date.now()): string {
  return new Intl.DateTimeFormat("en", { weekday: "long", month: "long", day: "numeric" }).format(now);
}

export class LearnScreen {
  // Learn's summary, once read: kept for whoever's in, so Learn shows it at once when it opens again while it's read
  // afresh (docs/design.md, "A list seen before shows at once").
  overview = $state<Overview | null>(null);
  failure = $state<AppError | null>(null);
  readonly #calls: LearnCalls;
  #who = "";
  #asked = false;

  constructor(calls: LearnCalls = Study) {
    this.#calls = calls;
  }

  // Whoever's in now: what was kept for anyone else is forgotten, and read again for them if Learn asked for it.
  start(who: string): void {
    if (who === this.#who) {
      return;
    }
    this.#who = who;
    this.overview = null;
    this.failure = null;
    if (this.#asked) {
      void this.load();
    }
  }

  // Reads the summary again. A failure with something already shown keeps it and says nothing, as it's a summary;
  // with nothing shown, it's the failure to show, with Try again.
  async load(): Promise<void> {
    this.#asked = true;
    const who = this.#who;
    try {
      const o = await this.#calls.Overview();
      if (who === this.#who) {
        this.overview = { ...o, songs: o.songs ?? [], weeks: o.weeks ?? [] };
        this.failure = null;
      }
    } catch (err) {
      if (who === this.#who && this.overview === null) {
        this.failure = toAppError(err);
      }
    }
  }

  // Signed out: nothing is kept for the next one in.
  reset(): void {
    this.overview = null;
    this.failure = null;
    this.#who = "";
    this.#asked = false;
  }
}

export const learn = new LearnScreen();
