import {
  Service as Songs,
  type Filters,
  type Song,
  type Summary,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import type { FetchPage, ListRequest } from "./pagedList.svelte";
import { songHref } from "./route";

// What plays next: the list a song was opened from (the Library as it was sorted, searched, and filtered, Favourites,
// Recently played, or a playlist), so when a song ends the next one in that list opens and plays, and the player can
// skip to the next or previous song. The queue holds the rows the list had read, and reads further pages the way the
// list does, with the same request and its keyset cursor, only as it needs them (docs/ui.md, "Built for scale"). A
// song opened any other way (search, a link, a pinned line) has no queue, and nothing plays after it (decision 0031).
//
// Autoplay, on unless switched off, is remembered on this device, like the player you chose.

export interface QueuedSong {
  id: number;
  title: string;
  artist: string;
}

// The list a song is opened from, as it stands: its name ("Favourites", a playlist's), its request and filters, the
// rows it has read, and its cursor for the next page ("" when it has read them all).
export interface QueueFrom {
  name: string;
  query: string;
  sort: string;
  filters: Filters;
  items: readonly Summary[];
  next: string;
  fetch?: FetchPage<Summary, Filters>;
}

const autoplayKey = "utanabi.autoplay";

type Store = Pick<Storage, "getItem" | "setItem">;

export function loadAutoplay(store: () => Store = () => window.localStorage): boolean {
  try {
    return store().getItem(autoplayKey) !== "off";
  } catch {
    return true;
  }
}

// Remembers the choice on this device. It returns false when storage refuses, and the choice then lasts only until
// the page closes.
export function saveAutoplay(on: boolean, store: () => Store = () => window.localStorage): boolean {
  try {
    store().setItem(autoplayKey, on ? "on" : "off");
    return true;
  } catch {
    return false;
  }
}

export const autoplay = $state({ on: loadAutoplay() });

export function setAutoplay(on: boolean): void {
  autoplay.on = on;
  saveAutoplay(on);
}

const boundFetch: FetchPage<Summary, Filters> = (req, f) => Songs.ListPage(req, f);

function queued(s: Summary): QueuedSong {
  return { id: s.id, title: s.title, artist: s.artist };
}

export class Queue {
  // The list's name, its songs read so far, and where in them the song open now is (-1: no queue).
  name = $state("");
  songs = $state.raw<QueuedSong[]>([]);
  at = $state(-1);

  active = $derived(this.at >= 0);
  previous = $derived(this.at > 0 ? (this.songs[this.at - 1] ?? null) : null);
  next = $derived(this.at >= 0 ? (this.songs[this.at + 1] ?? null) : null);

  #request: ListRequest = { query: "", sort: "", limit: 0, cursor: "" };
  #filters: Filters | null = null;
  #fetch: FetchPage<Summary, Filters> = boundFetch;
  #more: Promise<void> | null = null;
  // The song about to open from the queue (a tap on a list's row, a skip, the end of a song), and the one to start
  // playing as it opens.
  #pending = 0;
  #autoplay = 0;
  // The next song, read ahead so it opens without a wait.
  #ahead: Song | null = null;
  #reading = 0;
  #get: (id: number) => Promise<Song> = (id) => Songs.Get(id);

  constructor(get?: (id: number) => Promise<Song>) {
    if (get) {
      this.#get = get;
    }
  }

  // A song opened from a list: the list becomes the queue, at that song.
  start(from: QueueFrom, id: number): void {
    const songs = from.items.map(queued);
    const at = songs.findIndex((s) => s.id === id);
    if (at < 0) {
      this.clear();
      return;
    }
    this.name = from.name;
    this.songs = songs;
    this.at = at;
    this.#request = { query: from.query.trim(), sort: from.sort, limit: 0, cursor: from.next };
    this.#filters = from.filters;
    this.#fetch = from.fetch ?? boundFetch;
    this.#more = null;
    this.#ahead = null;
    this.#pending = id;
    this.#autoplay = 0;
  }

  // The song view opening song id: the song a list or the queue just opened, or the one the queue is on (back from
  // its study screen, or the player bar's way back to it), keeps the queue; any other song ends it.
  opened(id: number): void {
    const pending = this.#pending;
    this.#pending = 0;
    if (this.at < 0) {
      return;
    }
    const at = this.songs.findIndex((s) => s.id === id);
    if (at < 0 || (id !== pending && at !== this.at)) {
      this.clear();
      return;
    }
    this.at = at;
    if (this.at >= this.songs.length - 2) {
      void this.more();
    }
  }

  // Whether song id was opened to play at once, as the next song at the end of one; asked once.
  takeAutoplay(id: number): boolean {
    const yes = this.#autoplay === id;
    this.#autoplay = 0;
    return yes;
  }

  // The next song, read ahead of time, when it's the one opening; asked once.
  takeAhead(id: number): Song | null {
    const ahead = this.#ahead?.id === id ? this.#ahead : null;
    this.#ahead = null;
    return ahead;
  }

  // Reads the next song now, so moving on to it shows it at once rather than a wait.
  readAhead(): void {
    const next = this.next;
    if (!next || this.#ahead?.id === next.id || this.#reading === next.id) {
      return;
    }
    this.#reading = next.id;
    this.#get(next.id)
      .then((song) => {
        if (this.next?.id === song.id) {
          this.#ahead = song;
        }
      })
      .catch(() => undefined)
      .finally(() => {
        if (this.#reading === next.id) {
          this.#reading = 0;
        }
      });
  }

  // Reads the list's next page, once at a time, when there's one.
  more(): Promise<void> {
    if (this.#more) {
      return this.#more;
    }
    if (this.#request.cursor === "" || this.#filters === null) {
      return Promise.resolve();
    }
    const request = this.#request;
    this.#more = this.#fetch(request, this.#filters)
      .then((page) => {
        if (this.#request !== request) {
          return;
        }
        const have: Record<number, true> = Object.fromEntries(this.songs.map((s) => [s.id, true]));
        this.songs = [...this.songs, ...(page.items ?? []).filter((s) => !have[s.id]).map(queued)];
        this.#request = { ...request, cursor: page.next };
      })
      .catch(() => undefined)
      .finally(() => {
        this.#more = null;
      });
    return this.#more;
  }

  // Opens the next song (by 1) or the previous one (by -1), playing it at once when play is true. False when there's
  // none that way.
  go(by: 1 | -1, play: boolean, navigate: (hash: string) => void = (h) => (window.location.hash = h)): boolean {
    const to = by > 0 ? this.next : this.previous;
    if (!to) {
      return false;
    }
    this.#pending = to.id;
    this.#autoplay = play ? to.id : 0;
    navigate(songHref(to.id));
    return true;
  }

  clear(): void {
    this.name = "";
    this.songs = [];
    this.at = -1;
    this.#filters = null;
    this.#request = { query: "", sort: "", limit: 0, cursor: "" };
    this.#more = null;
    this.#ahead = null;
    this.#pending = 0;
    this.#autoplay = 0;
  }
}

export const queue = new Queue();

// What the end of a song does: opens the next song in the queue and plays it, when autoplay is on and there's one.
// True when it did.
export function playNext(q: Queue = queue, on = autoplay.on): boolean {
  return on && q.go(1, true);
}
