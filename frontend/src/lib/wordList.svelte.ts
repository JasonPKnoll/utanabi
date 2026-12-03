import {
  Service as Study,
  type ListedWord,
  type WordCounts,
  type WordFilters,
  type WordPage,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import { account } from "./account.svelte";
import { PagedList, type FetchPage, type ListPage } from "./pagedList.svelte";

// Your words, for Learn › Words: every word meaning sung in your songs, and every word you've practised, searched (by
// word, reading in either kana script or romaji, or English meaning), filtered, sorted, and counted by status on the
// server (internal/features/study, WordPage). The phone's segments and the desktop's table both draw this.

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

export const noWordFilters: WordFilters = { status: "", songId: 0, partOfSpeech: "" };

export const noCounts: WordCounts = { new: 0, learning: 0, learned: 0, due: 0 };

// The filters with only change's set.
export function wordFilters(change: Partial<WordFilters> = {}): WordFilters {
  return { ...noWordFilters, ...change };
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

const numbers = new Intl.NumberFormat("en");

// A count as the segments show it: 4,120.
export function formatCount(n: number): string {
  return numbers.format(n);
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
  // Whether it started as the Words screen opens, due first with no filter: only that list is kept.
  readonly #usual: boolean;

  constructor(
    sort: WordSort = "due",
    filters: Partial<WordFilters> = {},
    fetch: FetchPage<ListedWord, WordFilters, WordPage> = (req, f) => Study.WordPage(req, f),
  ) {
    this.list = new PagedList<ListedWord, WordFilters, WordPage>({
      fetch,
      sort,
      filters: wordFilters(filters),
      onPage: (page) => (this.counts = page.counts),
    });
    this.#usual = sort === "due" && Object.values(filters).every((v) => !v);
    const before = seen[who()];
    if (before && this.#usual) {
      this.list.show(before);
      this.counts = before.counts;
    }
  }

  // Reads the first page; the rows shown before stay until it comes.
  load(): Promise<void> {
    return this.list.reload().then(() => this.#keep());
  }

  setStatus(status: WordStatus): Promise<void> {
    return this.list.setFilters({ status });
  }

  stop(): void {
    this.#keep();
    this.list.stop();
  }

  #keep(): void {
    const l = this.list;
    if (this.#usual && l.loaded && !l.failure && l.pristine) {
      const page: ListPage<ListedWord> = l.shown;
      seen[who()] = { ...page, items: page.items ?? [], counts: this.counts };
    }
  }
}
