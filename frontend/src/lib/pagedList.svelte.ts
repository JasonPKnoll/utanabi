import { toAppError, type AppError } from "./errors";

// A list that can grow (songs, words, people, pins), searched, filtered, sorted, and counted on the server, and read a
// page at a time (docs/ui.md, "Built for scale"). The Go side is internal/common/page; a slice's bound method takes
// its Request and returns its Page. This controller holds the search, sort, filters, the rows read so far, the
// counts, and whether it's loading, for a phone layout and a desktop one to draw; kit/VirtualList draws the rows.
//
// Only the newest search counts: a new search, sort, or filter cancels what's under way, and a late answer to an
// older one is dropped. Asking for more while more is on its way asks once.

// What a list's bound method takes: internal/common/page's Request.
export interface ListRequest {
  query: string;
  sort: string;
  limit: number;
  cursor: string;
}

// What it returns: internal/common/page's Page.
export interface ListPage<T> {
  items: T[] | null;
  total: number;
  matched: number;
  next: string;
}

// A bound call returns a promise Wails can cancel.
type Cancellable<T> = Promise<T> & { cancel?: () => void };

// Reads one page. filters are the list's own, for its bound method to pass on with the request. A list's page can
// carry more than ListPage, such as the words list's counts by status.
export type FetchPage<T, F, P extends ListPage<T> = ListPage<T>> = (req: ListRequest, filters: F) => Cancellable<P>;

// How long typing has to pause before it searches. The search runs on this device or the app's own server, so it
// can be quick; it only spares a call at every keystroke.
export const searchPauseMs = 250;

export interface PagedListOptions<T, F, P extends ListPage<T> = ListPage<T>> {
  fetch: FetchPage<T, F, P>;
  // The sort it starts in, and goes back to on Clear: one of the list's sorts on the server.
  sort: string;
  // The filters it starts with, and goes back to on Clear.
  filters: F;
  // How many rows a page holds, or 0 for the server's default.
  limit?: number;
  wait?: number;
  // Called with each page the list takes (an answer to an older search is dropped first), for what a page carries
  // beyond its rows and counts.
  onPage?: (page: P) => void;
}

export class PagedList<T, F extends object = Record<string, never>, P extends ListPage<T> = ListPage<T>> {
  readonly #fetch: FetchPage<T, F, P>;
  readonly #onPage: (page: P) => void;
  readonly #defaults: { sort: string; filters: F };
  readonly #limit: number;
  readonly #wait: number;
  // Each first-page read gets a number; an answer whose number isn't the newest is dropped.
  #generation = 0;
  #first: Cancellable<P> | null = null;
  #moreCall: Cancellable<P> | null = null;
  #more: Promise<void> | null = null;
  #timer: ReturnType<typeof setTimeout> | undefined;

  query = $state("");
  sort = $state("");
  filters = $state.raw<F>({} as F);
  // The rows read so far, in order. Raw: a page replaces the array, rows aren't changed in place.
  items = $state.raw<T[]>([]);
  // The whole list's size, whatever the search, and how many rows match it.
  total = $state(0);
  matched = $state(0);
  // The cursor for the next page, or "" when every matching row is read.
  next = $state("");
  // The first page is on its way (a new search, sort, or filter), or another page is.
  loading = $state(false);
  loadingMore = $state(false);
  // What went wrong with the last read. The rows read before it stay.
  failure = $state<AppError | null>(null);
  // Whether a first page has come back yet: until it has, the counts mean nothing.
  loaded = $state(false);

  hasMore = $derived(this.next !== "");
  // Whether filters other than the ones it started with narrow the list, and whether they or a search do.
  filtered = $derived.by(() => !sameFilters(this.filters, this.#defaults.filters));
  narrowed = $derived(this.query.trim() !== "" || this.filtered);
  // As it started: no search, and the sort and filters it began with. Rows read like this can stand in for the list
  // the next time it opens.
  pristine = $derived.by(() => !this.narrowed && this.sort === this.#defaults.sort);
  // Nothing at all yet: the list's own empty state, with the action that fills it.
  empty = $derived(this.loaded && this.total === 0);
  // There are rows, but none match: "No results", with Clear.
  noResults = $derived(this.loaded && this.total > 0 && this.matched === 0);

  constructor(opts: PagedListOptions<T, F, P>) {
    this.#fetch = opts.fetch;
    this.#onPage = opts.onPage ?? (() => undefined);
    this.#defaults = { sort: opts.sort, filters: opts.filters };
    this.#limit = opts.limit ?? 0;
    this.#wait = opts.wait ?? searchPauseMs;
    this.sort = opts.sort;
    this.filters = opts.filters;
  }

  // The search as you type it: it runs once you pause. Until then the list says it's loading, and an answer to the
  // search before is dropped.
  search(query: string): void {
    this.query = query;
    this.#drop();
    this.loading = true;
    this.#timer = setTimeout(() => void this.reload(), this.#wait);
  }

  setSort(sort: string): Promise<void> {
    this.sort = sort;
    return this.reload();
  }

  // Changes some of the filters, keeping the rest.
  setFilters(change: Partial<F>): Promise<void> {
    this.filters = { ...this.filters, ...change };
    return this.reload();
  }

  // Clear: no search, and the filters it started with. The sort stays, as people choose it on purpose.
  clear(): Promise<void> {
    this.query = "";
    this.filters = this.#defaults.filters;
    return this.reload();
  }

  // Shows rows read before, at once, as if they were the first page; the next reload replaces them. A list that opens
  // again shows what it showed last while it reads the rows afresh, rather than a skeleton.
  show(page: ListPage<T>): void {
    this.items = page.items ?? [];
    this.total = page.total;
    this.matched = page.matched;
    this.next = page.next;
    this.loaded = true;
  }

  // The rows and counts it shows now, for show to bring back.
  get shown(): ListPage<T> {
    return { items: this.items, total: this.total, matched: this.matched, next: this.next };
  }

  // Reads the first page again for the search, sort, and filters as they are now.
  reload(): Promise<void> {
    this.#drop();
    const generation = this.#generation;
    this.loading = true;
    this.failure = null;
    const call = this.#fetch(this.#request(""), this.filters);
    this.#first = call;
    return call.then(
      (page) => {
        if (generation !== this.#generation) {
          return;
        }
        this.items = page.items ?? [];
        this.total = page.total;
        this.matched = page.matched;
        this.next = page.next;
        this.loaded = true;
        this.loading = false;
        this.#first = null;
        this.#onPage(page);
      },
      (err: unknown) => {
        if (generation !== this.#generation) {
          return;
        }
        this.failure = toAppError(err);
        this.loading = false;
        this.#first = null;
      },
    );
  }

  // Reads the page after the rows so far. Asked again while that's on its way, it waits for the same read; with
  // nothing more to read, or the first page still coming, it does nothing.
  loadMore(): Promise<void> {
    if (this.#more) {
      return this.#more;
    }
    if (!this.loaded || this.loading || this.next === "") {
      return Promise.resolve();
    }
    const generation = this.#generation;
    this.loadingMore = true;
    this.failure = null;
    const call = this.#fetch(this.#request(this.next), this.filters);
    this.#moreCall = call;
    const done = () => {
      this.loadingMore = false;
      this.#more = null;
      this.#moreCall = null;
    };
    this.#more = call.then(
      (page) => {
        if (generation !== this.#generation) {
          return;
        }
        this.items = [...this.items, ...(page.items ?? [])];
        this.total = page.total;
        this.matched = page.matched;
        this.next = page.next;
        done();
        this.#onPage(page);
      },
      (err: unknown) => {
        if (generation !== this.#generation) {
          return;
        }
        this.failure = toAppError(err);
        done();
      },
    );
    return this.#more;
  }

  // Leaving the screen: nothing more is read, and no answer still on its way changes anything.
  stop(): void {
    this.#drop();
    this.loading = false;
  }

  #request(cursor: string): ListRequest {
    return { query: this.query.trim(), sort: this.sort, limit: this.#limit, cursor };
  }

  // Cancels the search waiting for a pause and every read under way, and makes any answer to them stale.
  #drop(): void {
    clearTimeout(this.#timer);
    this.#timer = undefined;
    this.#generation++;
    this.#first?.cancel?.();
    this.#moreCall?.cancel?.();
    this.#first = null;
    this.#moreCall = null;
    this.#more = null;
    this.loadingMore = false;
  }
}

function sameFilters(a: object, b: object): boolean {
  const keys = new Set([...Object.keys(a), ...Object.keys(b)]);
  for (const k of keys) {
    if ((a as Record<string, unknown>)[k] !== (b as Record<string, unknown>)[k]) {
      return false;
    }
  }
  return true;
}
