import {
  Service as Songs,
  type Continue,
  type Filters,
  type Summary,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import {
  Service as Study,
  type SongProgress,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import { account } from "./account.svelte";
import { setFavourite } from "./favourites.svelte";
import type { Interface } from "./layout.svelte";
import type { FetchPage, ListPage, PagedList } from "./pagedList.svelte";
import type { LibraryView } from "./route";
import { click, jump, keep, move, noSelection, selectAll, type ClickKeys, type Selection } from "./selection";
import { songFilters, songList, type SongSort } from "./songList";
import { toast } from "./toasts.svelte";

// The Library screen's state, shared by its phone and desktop layouts (screens/phone/Library.svelte and
// screens/desktop/Library.svelte): the songs list, read a page at a time from the server, which searches, filters,
// sorts, and counts it (lib/songList.ts); how many favourites there are; the song you played last, for the phone's
// Continue card; how far you've got with each song's words, for the desktop's Studied column; and whether online
// search is on. view is what it shows: every song, only your favourites, or the songs you've played, the latest
// first.

// The phone's segments over the list. Playlists joins them when there are playlists (R2.7); Segmented makes room.
export type LibrarySegment = "songs" | "favourites";
export const segments: { value: LibrarySegment; label: string }[] = [
  { value: "songs", label: "Songs" },
  { value: "favourites", label: "Favourites" },
];

// The list's sorts, as the phone's sort menu names them.
export const sorts: { value: SongSort; label: string }[] = [
  { value: "played", label: "Recently played" },
  { value: "added", label: "Recently added" },
  { value: "title", label: "Title" },
  { value: "artist", label: "Artist" },
  { value: "length", label: "Length" },
];

export function sortLabel(sort: string): string {
  return sorts.find((s) => s.value === sort)?.label ?? "Recently added";
}

// The desktop table's filters (beyond its view's own), as chips: how far you are with a song, its lyrics, and when
// it was added. The date ranges count back from now.
export const addedRanges: { days: number; label: string }[] = [
  { days: 0, label: "Any time" },
  { days: 7, label: "Past 7 days" },
  { days: 30, label: "Past 30 days" },
  { days: 365, label: "Past year" },
];

const dayMs = 24 * 60 * 60 * 1000;

// The filter for songs added in the past days, counted from now; 0 for any time.
export function addedSince(days: number, now = Date.now()): Pick<Filters, "addedFrom" | "addedTo"> {
  return { addedFrom: days > 0 ? now - days * dayMs : 0, addedTo: 0 };
}

// The range a filter's addedFrom is, as near as the ranges go, or undefined for none.
export function addedRange(addedFrom: number, now = Date.now()): { days: number; label: string } | undefined {
  if (addedFrom <= 0) {
    return undefined;
  }
  const days = Math.round((now - addedFrom) / dayMs);
  return addedRanges.find((r) => r.days === days) ?? { days, label: `Past ${days} days` };
}

// What narrows the list beyond what its view starts with, in words, for the line beside the chips: "Studying, synced".
export function filterNames(filters: Filters, base: Filters, now = Date.now()): string[] {
  const names: string[] = [];
  if (filters.favourites && !base.favourites) {
    names.push("Favourites");
  }
  if (filters.played && !base.played) {
    names.push("Played");
  }
  if (filters.progress === "studying") {
    names.push("Studying");
  } else if (filters.progress === "not-started") {
    names.push("Not started");
  }
  if (filters.synced) {
    names.push("Synced lyrics");
  }
  if (filters.artist) {
    names.push(`by ${filters.artist}`);
  }
  const added = addedRange(filters.addedFrom, now);
  if (added) {
    names.push(`added ${added.label.toLowerCase()}`);
  }
  return names.map((n, i) => (i === 0 ? n.charAt(0).toUpperCase() : n.charAt(0).toLowerCase()) + n.slice(1));
}

// A song's length as a clock shows it: 3:58, or 1:02:05 past an hour. Empty when it isn't known.
export function formatLength(ms: number): string {
  if (!(ms > 0)) {
    return "";
  }
  const total = Math.round(ms / 1000);
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = String(total % 60).padStart(2, "0");
  return h > 0 ? `${h}:${String(m).padStart(2, "0")}:${s}` : `${m}:${s}`;
}

// The line under a song's title: its artist and length, as many as are known.
export function songMeta(song: Pick<Summary, "artist" | "durationMs">): string {
  return [song.artist || "Unknown artist", formatLength(song.durationMs)].filter(Boolean).join(" · ");
}

// "1 song", "38 songs".
export function counted(n: number, one: string, many = `${one}s`): string {
  return `${n.toLocaleString()} ${n === 1 ? one : many}`;
}

// What the screen reads, each a bound call by default, or a stand-in for a test.
export type LibraryCalls = {
  fetch: FetchPage<Summary, Filters>;
  resume: () => Promise<Continue | null>;
  progress: () => Promise<SongProgress[] | null>;
  sources: () => Promise<string[] | null>;
  favourite: (id: number, on: boolean) => Promise<void>;
};

const boundCalls: LibraryCalls = {
  fetch: (req, f) => Songs.ListPage(req, f),
  resume: () => Songs.Continue(),
  progress: () => Study.LibraryProgress(),
  sources: () => Songs.SearchSources(),
  favourite: (id, on) => Songs.SetFavourite(id, on),
};

// What each of the Library's lists showed last, and the Continue card and favourites count, kept while the page is
// open so going back to the Library, or between its segments and places, shows them at once while they're read again,
// instead of a skeleton every time. Kept per signed-in account, so nobody is shown someone else's songs.
let seen: Record<string, ListPage<Summary>> = {};
let seenResume: Record<string, Continue | null> = {};
let seenFavourites: Record<string, number> = {};

function who(): string {
  return account.me?.user ?? "";
}

function seenKey(view: LibraryView | undefined, ui: Interface): string {
  return `${who()}|${ui}|${view ?? "songs"}`;
}

// The views each interface moves between in one tap: the phone's segments, the desktop sidebar's Library places.
function neighbours(ui: Interface): (LibraryView | undefined)[] {
  return ui === "phone" ? [undefined, "favourites"] : [undefined, "favourites", "recent"];
}

function viewList(view: LibraryView | undefined, ui: Interface, fetch: FetchPage<Summary, Filters>) {
  return view === "recent"
    ? songList("played", { played: true }, fetch)
    : songList(ui === "phone" ? "played" : "added", { favourites: view === "favourites" }, fetch);
}

// Forgets what the Library showed, for tests.
export function forgetSeen(): void {
  seen = {};
  seenResume = {};
  seenFavourites = {};
}

export class LibraryScreen {
  readonly view: LibraryView | undefined;
  readonly list: PagedList<Summary, Filters>;
  readonly #calls: LibraryCalls;
  readonly #ui: Interface;

  // The song you played last, back at the line you were on, for the phone's Continue card.
  resume = $state<Continue | null>(null);
  // How many favourites you have, for the phone's header; null until counted, or when it can't be.
  favouriteCount = $state<number | null>(null);
  // Online search can be switched off in settings. Until the answer arrives, assume it's on, the usual case.
  searchOn = $state(true);
  // How far you've got with each song's words, by song ID, for the desktop's Studied column.
  progress = $state.raw<Record<number, SongProgress>>({});

  readonly onlyFavourites: boolean;
  readonly recent: boolean;
  // The filters its view starts with, which Clear goes back to.
  readonly base: Filters;
  // Whether the library has any songs at all, once it's known.
  hasSongs = $derived.by(() => this.list.loaded && this.list.total > 0);

  // The desktop table's selected rows (lib/selection.ts), and the songs they are, in the order shown.
  selection = $state.raw<Selection>(noSelection);
  selected = $derived.by(() => {
    const picked: Record<number, true> = Object.fromEntries(this.selection.ids.map((id) => [id, true]));
    return this.list.items.filter((s) => picked[s.id]);
  });
  // The row the keyboard is on, which Enter opens.
  current = $derived.by(() => this.list.items.find((s) => s.id === this.selection.focus));

  // The phone's list starts with the songs you played last, as its mockup has it; the desktop's table, newest first.
  constructor(view: LibraryView | undefined, ui: Interface, calls: Partial<LibraryCalls> = {}) {
    this.view = view;
    this.onlyFavourites = view === "favourites";
    this.recent = view === "recent";
    this.#ui = ui;
    this.#calls = { ...boundCalls, ...calls };
    this.list = viewList(view, ui, this.#calls.fetch);
    this.base = this.list.filters;
    const before = seen[seenKey(view, ui)];
    if (before) {
      this.list.show(before);
    }
    this.resume = seenResume[who()] ?? null;
    this.favouriteCount = seenFavourites[who()] ?? null;
  }

  #ids(): number[] {
    return this.list.items.map((s) => s.id);
  }

  select(id: number, keys: ClickKeys = {}): void {
    this.selection = click(this.selection, this.#ids(), id, keys);
  }

  move(step: number, widen = false): void {
    this.selection = move(this.selection, this.#ids(), step, widen);
  }

  jump(end: boolean, widen = false): void {
    this.selection = jump(this.selection, this.#ids(), end, widen);
  }

  selectAll(): void {
    this.selection = selectAll(this.selection, this.#ids());
  }

  selectNone(): void {
    this.selection = noSelection;
  }

  // Keeps only the selected rows still shown, after a new search, filter, or sort.
  prune(): void {
    this.selection = keep(this.selection, this.#ids());
  }

  // Reads the first page, then the first page of each place a tap away that hasn't been seen yet, so moving there
  // shows its songs at once. The screen calls stop as it goes.
  async load(): Promise<void> {
    await this.list.reload();
    this.#keep();
    if (this.list.failure) {
      return;
    }
    await Promise.all(
      neighbours(this.#ui)
        .filter((v) => v !== this.view && !(seenKey(v, this.#ui) in seen))
        .map((v) => {
          const other = viewList(v, this.#ui, this.#calls.fetch);
          return other.reload().then(() => {
            if (!other.failure) {
              seen[seenKey(v, this.#ui)] = other.shown;
            }
          });
        }),
    );
  }

  stop(): void {
    this.#keep();
    this.list.stop();
  }

  // Keeps what the list shows, as it started, for the next time it opens.
  #keep(): void {
    if (this.list.loaded && !this.list.failure && this.list.pristine) {
      seen[seenKey(this.view, this.#ui)] = this.list.shown;
    }
  }

  // The song to continue, for the phone's Songs segment. A failure leaves the card off: it's a shortcut, not the list.
  loadResume(): Promise<void> {
    return this.#calls
      .resume()
      .then((c) => {
        this.resume = c;
        seenResume[who()] = c;
      })
      .catch(() => {
        this.resume = null;
      });
  }

  countFavourites(): Promise<void> {
    return this.#calls
      .fetch({ query: "", sort: "", limit: 1, cursor: "" }, songFilters({ favourites: true }))
      .then((page) => {
        this.favouriteCount = page.matched;
        seenFavourites[who()] = page.matched;
      })
      .catch(() => {
        this.favouriteCount = null;
      });
  }

  loadProgress(): Promise<void> {
    return this.#calls
      .progress()
      .then((list) => {
        this.progress = Object.fromEntries((list ?? []).map((p) => [p.songId, p]));
      })
      .catch(() => {
        this.progress = {};
      });
  }

  // Only whether search shows, so a failure keeps it: the search screen reports its own errors.
  loadSearchOn(): Promise<void> {
    return this.#calls
      .sources()
      .then((names) => {
        this.searchOn = (names ?? []).length > 0;
      })
      .catch(() => {
        this.searchOn = true;
      });
  }

  // A row's heart: the row shows the change at once, and goes back, with a toast, if the server says no.
  toggleFavourite(song: Summary): Promise<boolean> {
    return this.setFavourite(song.id, !song.favourite);
  }

  setFavourite(id: number, on: boolean): Promise<boolean> {
    return setFavourite(id, on, (now) => this.#show(id, now), this.#calls.favourite);
  }

  // Several songs' hearts at once, the desktop's action on a selection: each shows at once and goes back on its own if
  // the server says no; what changed can be undone from the toast.
  async setFavourites(ids: readonly number[], on: boolean, undoable = true): Promise<void> {
    const changing = this.list.items.filter((s) => ids.includes(s.id) && s.favourite !== on);
    if (changing.length === 0) {
      return;
    }
    const left = await Promise.all(changing.map((s) => this.setFavourite(s.id, on)));
    const done = changing.filter((_, i) => left[i] === on);
    if (!undoable || done.length === 0) {
      return;
    }
    const what = done.length === 1 ? (done[0]?.title ?? "1 song") : counted(done.length, "song");
    toast.undo(on ? `Added ${what} to favourites` : `Removed ${what} from favourites`, () => {
      void this.setFavourites(
        done.map((s) => s.id),
        !on,
        false,
      );
    });
  }

  #show(id: number, on: boolean) {
    this.list.items = this.list.items.map((s) => (s.id === id ? { ...s, favourite: on } : s));
  }
}
