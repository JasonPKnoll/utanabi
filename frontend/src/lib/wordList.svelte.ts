import {
  Service as Songs,
  WordKind,
  type Filters as SongFilters,
  type RubyPart,
  type Summary,
  type Word,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import {
  Service as Study,
  type ListedWord,
  type WordCounts,
  type WordFilters,
  type WordPage,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import { account } from "./account.svelte";
import { PagedList, type FetchPage, type ListPage } from "./pagedList.svelte";
import { noFilters as noSongFilters } from "./songList";

// Your words, for Learn › Words: every word meaning sung in your songs, and every word you've practised, searched (by
// word, reading in either kana script or romaji, or English meaning), filtered, sorted, and counted by status on the
// server (internal/features/study, WordPage). The phone's list (screens/phone/Words.svelte) and the desktop's table
// (screens/desktop/Words.svelte) both draw this.

// The list's sorts on the server: due first (due longest ago, then the next to come due, new words last), or by
// reading in kana order.
export type WordSort = "due" | "word";

// A word is new until you first answer its card, then learning, then learned once its streak reaches the goal. Due is
// the words to practise now (those learning, and those learned whose review has come), so it overlaps the others.
export type WordStatus = "" | "new" | "learning" | "learned" | "due";

export type PartOfSpeech = "" | "noun" | "verb" | "adjective" | "adverb" | "other";

export const sorts: { value: WordSort; label: string }[] = [
  { value: "due", label: "Due first" },
  { value: "word", label: "Reading" },
];

// The status segments, in the mockups' order, each with its count.
export const statuses: { value: Exclude<WordStatus, "" | "due">; label: string }[] = [
  { value: "learning", label: "Learning" },
  { value: "learned", label: "Learned" },
  { value: "new", label: "New" },
];

export const parts: { value: Exclude<PartOfSpeech, "">; label: string }[] = [
  { value: "noun", label: "Nouns" },
  { value: "verb", label: "Verbs" },
  { value: "adjective", label: "Adjectives" },
  { value: "adverb", label: "Adverbs" },
  { value: "other", label: "Other" },
];

// One word's part of speech, as its row says it.
const partNames: Record<Exclude<PartOfSpeech, "">, string> = {
  noun: "Noun",
  verb: "Verb",
  adjective: "Adjective",
  adverb: "Adverb",
  other: "Other",
};

export function partLabel(part: string): string {
  return partNames[part as Exclude<PartOfSpeech, "">] ?? "";
}

export const noWordFilters: WordFilters = { status: "", songId: 0, partOfSpeech: "" };

export const noCounts: WordCounts = { new: 0, learning: 0, learned: 0, due: 0 };

// The filters with only change's set.
export function wordFilters(change: Partial<WordFilters> = {}): WordFilters {
  return { ...noWordFilters, ...change };
}

// The segments, All first, each with its count: the Words screen's main choice on both interfaces.
export function segments(c: WordCounts): { value: Exclude<WordStatus, "due">; label: string; detail: string }[] {
  return [
    { value: "", label: "All", detail: formatCount(c.new + c.learning + c.learned) },
    ...statuses.map((s) => ({ ...s, detail: formatCount(c[s.value]) })),
  ];
}

const dayMs = 24 * 60 * 60 * 1000;

// When a word comes up next, as its row says it: "New", "Due now", "In 1 day", or "In 6 days", rounding up.
export function dueLabel(word: Pick<ListedWord, "status" | "progress">, now = Date.now()): string {
  if (word.status === "new") {
    return "New";
  }
  if (word.progress.due || word.progress.dueAt <= now) {
    return "Due now";
  }
  const days = Math.max(1, Math.ceil((word.progress.dueAt - now) / dayMs));
  return days === 1 ? "In 1 day" : `In ${days} days`;
}

// A word's step toward learned, as its dots draw it: of dots, filled of them, and whether it's learned (green) or
// being learned (the accent). label says it in words, for screen readers and the details: "New", "2 of 3 in a row",
// or "Learned"; short is the table's "2/3".
export function stepOf(
  word: Pick<ListedWord, "status" | "progress">,
  goal: number,
): { filled: number; of: number; learned: boolean; label: string; short: string } {
  const of = Math.max(1, goal);
  if (word.status === "learned") {
    return { filled: of, of, learned: true, label: "Learned", short: `${of}/${of}` };
  }
  if (word.status === "new") {
    return { filled: 0, of, learned: false, label: "New", short: `0/${of}` };
  }
  const filled = Math.min(Math.max(0, word.progress.streak), of);
  return { filled, of, learned: false, label: `${filled} of ${of} in a row`, short: `${filled}/${of}` };
}

// What a word's details say of your progress on it: its status, step, next review, and answers.
export function standing(word: ListedWord, goal: number, now = Date.now()): { term: string; value: string }[] {
  const p = word.progress;
  const rows = [{ term: "Step", value: stepOf(word, goal).label }];
  if (word.status !== "new") {
    rows.push({ term: "Next review", value: dueLabel(word, now) });
    rows.push({ term: "Answers", value: `${p.right} right · ${p.wrong} wrong` });
  }
  const part = partLabel(word.partOfSpeech);
  if (part) {
    rows.push({ term: "Part of speech", value: part });
  }
  return rows;
}

const numbers = new Intl.NumberFormat("en");

// A count as the segments show it: 4,120.
export function formatCount(n: number): string {
  return numbers.format(n);
}

// "1 word" or "4,120 words".
export function wordCount(n: number): string {
  return n === 1 ? "1 word" : `${formatCount(n)} words`;
}

// The one action: practise the words due now, in today's review (#/review), across all your songs. Narrowed to a song,
// a part of speech, or a search, the count still covers every song, and says so.
export function practiseLabel(due: number, narrowed: boolean): string {
  return narrowed ? `Practise all ${formatCount(due)} due now` : `Practise the ${formatCount(due)} due now`;
}

const kana = /^[぀-ヿ]$/;

// The furigana over a word on the list: its reading over the kanji, with kana it starts or ends with left bare, as
// 探す is さが over 探 and す alone. A word all in kana, or one whose reading doesn't line up, has it over the whole.
export function rubyFor(label: string, reading: string): RubyPart[] {
  const chars = [...label];
  if (!reading || reading === label || chars.every((c) => kana.test(c))) {
    return [{ text: label, reading: "" }];
  }
  const sounds = [...reading];
  let head = 0;
  while (head < chars.length - 1 && kana.test(chars[head] ?? "") && chars[head] === sounds[head]) {
    head++;
  }
  let tail = 0;
  while (
    tail < chars.length - head - 1 &&
    kana.test(chars[chars.length - 1 - tail] ?? "") &&
    chars[chars.length - 1 - tail] === sounds[sounds.length - 1 - tail]
  ) {
    tail++;
  }
  const core = sounds.slice(head, sounds.length - tail).join("");
  if (core === "") {
    return [{ text: label, reading }];
  }
  const parts: RubyPart[] = [];
  if (head > 0) {
    parts.push({ text: chars.slice(0, head).join(""), reading: "" });
  }
  parts.push({ text: chars.slice(head, chars.length - tail).join(""), reading: core });
  if (tail > 0) {
    parts.push({ text: chars.slice(chars.length - tail).join(""), reading: "" });
  }
  return parts;
}

// A word on the list as the word sheet and pane draw a word of a song: its dictionary form, reading, and the meaning
// it has in your songs, looked up in the dictionary by its entry.
export function asWord(w: ListedWord): Word {
  return {
    firstToken: 0,
    lastToken: 0,
    text: w.label,
    lemma: w.label,
    lemmaReading: w.reading,
    lemmaRomaji: "",
    lemmaRomajiMacrons: "",
    romaji: "",
    romajiMacrons: "",
    kind: WordKind.WordContent,
    conjClass: "",
    entryId: w.entryId,
    senseIndex: w.senseIndex,
    gloss: w.meaning,
    short: "",
    grammar: null,
    steps: [],
    form: "",
    sung: "",
    sungRomaji: "",
    sungRomajiMacrons: "",
  };
}

// The songs to choose from for the song filter: your library by title, searched on the server, a page at a time.
export function songChoices(
  fetch: FetchPage<Summary, SongFilters> = (req, f) => Songs.ListPage(req, f),
): PagedList<Summary, SongFilters> {
  return new PagedList<Summary, SongFilters>({ fetch, sort: "title", filters: noSongFilters, limit: 30 });
}

// What the list showed last as it started (no search, filter, or other sort), with its counts, kept while the page
// is open so the screen shows it at once when it opens again (docs/design.md, "A list seen before shows at once").
// Kept per signed-in account, so nobody is shown someone else's words.
let seen: Record<string, WordPage> = {};

function who(): string {
  return account.me?.user ?? "";
}

// Forgets what the list showed, for tests.
export function forgetSeenWords(): void {
  seen = {};
}

export class WordList {
  readonly list: PagedList<ListedWord, WordFilters, WordPage>;
  // How many words there are of each status, under the search and the other filters.
  counts = $state.raw<WordCounts>(noCounts);
  // How many right answers in a row learn a word, which each word's step counts toward.
  goal = $state(3);
  // How many words are due now across all your songs, whatever's searched or filtered: what Practise practises.
  // Null until a page read without a search, song, or part of speech says.
  allDue = $state<number | null>(null);
  // The word selected, by its key: the desktop's details pane shows it.
  selected = $state<number | null>(null);
  // Whether it started as the Words screen opens, due first with no filter: only that list is kept.
  readonly #usual: boolean;
  // The title of the song the list is filtered to, as it was chosen.
  #songTitle = $state("");

  constructor(
    sort: WordSort = "due",
    filters: Partial<WordFilters> = {},
    fetch: FetchPage<ListedWord, WordFilters, WordPage> = (req, f) => Study.WordPage(req, f),
  ) {
    this.list = new PagedList<ListedWord, WordFilters, WordPage>({
      fetch,
      sort,
      filters: wordFilters(filters),
      onPage: (page) => this.#took(page),
    });
    this.#usual = sort === "due" && Object.values(filters).every((v) => !v);
    const before = seen[who()];
    if (before && this.#usual) {
      this.list.show(before);
      this.#took(before);
    }
  }

  // Whether a search, a song, or a part of speech narrows the list, which the counts follow. The status doesn't.
  get narrowed(): boolean {
    const f = this.list.filters;
    return this.list.query.trim() !== "" || f.songId !== 0 || f.partOfSpeech !== "";
  }

  // The song chip's name: the song chosen, or "Song" for any.
  get songLabel(): string {
    return this.list.filters.songId !== 0 && this.#songTitle ? this.#songTitle : "Song";
  }

  // The word selected, when it's among the rows read.
  get current(): ListedWord | undefined {
    return this.selected === null ? undefined : this.list.items.find((w) => w.key === this.selected);
  }

  // Reads the first page; the rows shown before stay until it comes.
  load(): Promise<void> {
    return this.list.reload().then(() => this.#keep());
  }

  setStatus(status: WordStatus): Promise<void> {
    return this.list.setFilters({ status });
  }

  // Only the words sung in song, or in any song with null.
  setSong(song: Pick<Summary, "id" | "title"> | null): Promise<void> {
    this.#songTitle = song?.title ?? "";
    return this.list.setFilters({ songId: song?.id ?? 0 });
  }

  setPart(part: PartOfSpeech): Promise<void> {
    return this.list.setFilters({ partOfSpeech: part });
  }

  select(key: number | null): void {
    this.selected = key;
  }

  // Moves the selection by step rows, from the first row when nothing's selected; it stops at either end.
  move(step: number): void {
    const items = this.list.items;
    if (items.length === 0) {
      return;
    }
    const at = items.findIndex((w) => w.key === this.selected);
    const next = at < 0 ? (step > 0 ? 0 : items.length - 1) : Math.min(items.length - 1, Math.max(0, at + step));
    this.selected = items[next]?.key ?? null;
  }

  // Selects the first row, or the last read so far.
  jump(last: boolean): void {
    const items = this.list.items;
    this.selected = (last ? items.at(-1) : items[0])?.key ?? null;
  }

  stop(): void {
    this.#keep();
    this.list.stop();
  }

  #took(page: WordPage): void {
    this.counts = page.counts;
    this.goal = page.goal > 0 ? page.goal : 3;
    if (!this.narrowed) {
      this.allDue = page.counts.due;
    }
  }

  #keep(): void {
    const l = this.list;
    if (this.#usual && l.loaded && !l.failure && l.pristine) {
      const page: ListPage<ListedWord> = l.shown;
      seen[who()] = { ...page, items: page.items ?? [], counts: this.counts, goal: this.goal };
    }
  }
}
