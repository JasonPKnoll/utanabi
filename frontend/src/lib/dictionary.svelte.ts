import {
  Service as Lookup,
  type Entry,
  type Example,
  type Result,
  type Status,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/lookup";
import { WordKind, type Word } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import { toAppError, type AppError } from "./errors";
import { PagedList, type ListPage, type ListRequest } from "./pagedList.svelte";
import { formatCount } from "./sidebar";

// The dictionary lookup, Learn's tool for looking up any word, in your songs or not (internal/features/lookup): the
// phone's search and word pages (screens/phone/Dictionary.svelte) and the desktop's results beside the word
// (screens/desktop/Dictionary.svelte) share this. JMdict has some 200,000 words, so it's searched on the server a page
// at a time, best match first. What it showed last stays while the app is open, so it shows at once when you come
// back: the search and its results, and each word seen.

// A word's page as the word sheet and pane draw a word of a song (components/WordDetails): its usual spelling, its
// reading and romaji, and the dictionary's own entry, with no meaning of a song's to put first.
export function entryAsWord(e: Entry): Word {
  return {
    firstToken: 0,
    lastToken: 0,
    text: e.word,
    lemma: e.word,
    lemmaReading: e.reading,
    lemmaRomaji: e.romaji,
    lemmaRomajiMacrons: e.romajiMacrons,
    romaji: e.romaji,
    romajiMacrons: e.romajiMacrons,
    kind: WordKind.WordContent,
    conjClass: "",
    entryId: 0,
    senseIndex: 0,
    gloss: "",
    short: "",
    grammar: null,
    steps: [],
    form: "",
    sung: "",
    sungRomaji: "",
    sungRomajiMacrons: "",
  };
}

// The desktop's shortcut to the dictionary, which App.svelte registers.
export const lookupKeys = "Mod+D";

// "219,127 words", "1 word": the dictionary's size, or how many words match.
export function wordsLabel(n: number): string {
  return n === 1 ? "1 word" : `${formatCount(n)} words`;
}

export interface LookupCalls {
  Status: () => Promise<Status>;
  Search: (req: ListRequest) => Promise<ListPage<Result>> & { cancel?: () => void };
  Entry: (id: number) => Promise<Entry>;
  Examples: (id: number, req: ListRequest) => Promise<ListPage<Example>> & { cancel?: () => void };
}

// How many words seen it keeps, the oldest dropped first.
const keptEntries = 200;

export class DictionaryLookup {
  // Whether the dictionary is installed, and how many words it has. It doesn't change while the app runs, so it's
  // read once.
  status = $state.raw<Status | null>(null);
  statusFailure = $state<AppError | null>(null);
  // The search and its results, kept while you go from a result to its word and back.
  results = $state.raw<PagedList<Result>>(null as unknown as PagedList<Result>);
  // The word open now, and what went wrong reading it.
  entry = $state.raw<Entry | null>(null);
  entryFailure = $state<AppError | null>(null);
  // Counts each time Ctrl or Cmd+D asks for the search field, which the screen then focuses.
  focusAsked = $state(0);

  readonly #calls: LookupCalls;
  #who = "";
  // Not state: only what's open is shown, and that's entry.
  // eslint-disable-next-line svelte/prefer-svelte-reactivity
  #entries = new Map<number, Entry>();
  #opening = 0;
  // What each word's lines in your songs showed last, for whoever's in.
  #kept: Partial<Record<number, ListPage<Example>>> = {};

  constructor(calls: LookupCalls = Lookup) {
    this.#calls = calls;
    this.results = this.#newResults();
  }

  #newResults(): PagedList<Result> {
    return new PagedList<Result>({ fetch: (req) => this.#calls.Search(req), sort: "best", filters: {} });
  }

  // Whoever's in now: their search and the lines kept for anyone else are forgotten. The dictionary is everyone's.
  start(who: string): void {
    if (who !== this.#who) {
      this.#who = who;
      this.#kept = {};
      this.results.stop();
      this.results = this.#newResults();
    }
  }

  // Signed out: nothing is kept for the next one in.
  reset(): void {
    this.start("");
  }

  // Reads whether the dictionary is installed, unless that's known already.
  async loadStatus(): Promise<void> {
    if (this.status !== null) {
      return;
    }
    try {
      this.status = await this.#calls.Status();
      this.statusFailure = null;
    } catch (err) {
      this.statusFailure = toAppError(err);
    }
  }

  // Looks up query at once, as a link to the dictionary asks. The results kept show meanwhile, which for the same
  // search are its own.
  lookUp(query: string): Promise<void> {
    this.results.query = query.trim();
    return this.results.reload();
  }

  // The search as you type it, run once you pause.
  search(query: string): void {
    this.results.search(query);
  }

  // Opens the word with JMdict entry number id: at once if it was seen before, while it's read afresh.
  async open(id: number): Promise<void> {
    const opening = ++this.#opening;
    this.entry = this.#entries.get(id) ?? null;
    this.entryFailure = null;
    try {
      const found = await this.#calls.Entry(id);
      if (opening !== this.#opening) {
        return;
      }
      this.entry = found;
      this.#entries.delete(id);
      this.#entries.set(id, found);
      if (this.#entries.size > keptEntries) {
        const oldest = this.#entries.keys().next();
        if (!oldest.done) {
          this.#entries.delete(oldest.value);
        }
      }
    } catch (err) {
      if (opening === this.#opening) {
        this.entryFailure = toAppError(err);
      }
    }
  }

  // A word's lines in your songs, read a page at a time: what they showed last at once, then the first page afresh.
  examples(id: number): PagedList<Example> {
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

  // Ctrl or Cmd+D: the search field, wherever the dictionary is.
  askFocus(): void {
    this.focusAsked++;
  }
}

export const dictionary = new DictionaryLookup();
