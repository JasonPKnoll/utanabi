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
import { setFavourite } from "./favourites.svelte";
import type { Interface } from "./layout.svelte";
import type { FetchPage, PagedList } from "./pagedList.svelte";
import type { LibraryView } from "./route";
import { songFilters, songList, type SongSort } from "./songList";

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
];

export function sortLabel(sort: string): string {
  return sorts.find((s) => s.value === sort)?.label ?? "Recently added";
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

export class LibraryScreen {
  readonly view: LibraryView | undefined;
  readonly list: PagedList<Summary, Filters>;
  readonly #calls: LibraryCalls;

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
  // Whether the library has any songs at all, once it's known.
  hasSongs = $derived.by(() => this.list.loaded && this.list.total > 0);

  // The phone's list starts with the songs you played last, as its mockup has it; the desktop's table, newest first.
  constructor(view: LibraryView | undefined, ui: Interface, calls: Partial<LibraryCalls> = {}) {
    this.view = view;
    this.onlyFavourites = view === "favourites";
    this.recent = view === "recent";
    this.#calls = { ...boundCalls, ...calls };
    const fetch = this.#calls.fetch;
    this.list =
      view === "recent"
        ? songList("played", { played: true }, fetch)
        : songList(ui === "phone" ? "played" : "added", { favourites: view === "favourites" }, fetch);
  }

  // Reads the first page; the screen calls stop as it goes.
  load(): Promise<void> {
    return this.list.reload();
  }

  stop(): void {
    this.list.stop();
  }

  // The song to continue, for the phone's Songs segment. A failure leaves the card off: it's a shortcut, not the list.
  loadResume(): Promise<void> {
    return this.#calls
      .resume()
      .then((c) => {
        this.resume = c;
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

  #show(id: number, on: boolean) {
    this.list.items = this.list.items.map((s) => (s.id === id ? { ...s, favourite: on } : s));
  }
}
