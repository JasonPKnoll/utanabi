import {
  Service as RecentsService,
  type Search,
  type Song,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/recents";
import { toast, toastError } from "./toasts.svelte";

// Your recent searches and the songs you opened lately, kept per account on the server (internal/features/recents),
// for the desktop's search palette and the phone's search screen to offer before you type. They're only a help: a
// failure to read them leaves them empty, and one to keep one says nothing, since search itself still works.

// The bound calls, so a test can stand in for them.
export interface RecentsCalls {
  Searches(): Promise<Search[] | null>;
  Songs(): Promise<Song[] | null>;
  AddSearch(query: string): Promise<void>;
  ClearSearches(): Promise<void>;
}

// A search as it's kept: trimmed, with its spaces collapsed, as the server keeps it.
export function cleanSearch(query: string): string {
  return query.trim().split(/\s+/).join(" ");
}

export class Recents {
  searches = $state<Search[]>([]);
  songs = $state<Song[]>([]);
  // Whether the first answer is in, so the lists don't flash "nothing yet" while they load.
  loaded = $state(false);
  readonly #calls: RecentsCalls;

  constructor(calls: RecentsCalls = RecentsService) {
    this.#calls = calls;
  }

  async load(): Promise<void> {
    const [searches, songs] = await Promise.allSettled([this.#calls.Searches(), this.#calls.Songs()]);
    this.searches = searches.status === "fulfilled" ? (searches.value ?? []) : [];
    this.songs = songs.status === "fulfilled" ? (songs.value ?? []) : [];
    this.loaded = true;
  }

  // Keeps a search you ran, at the top here at once and on the server after.
  add(query: string): void {
    const q = cleanSearch(query);
    if (q === "") {
      return;
    }
    this.searches = [{ query: q, usedAt: Date.now() }, ...this.searches.filter((s) => s.query !== q)];
    this.#calls.AddSearch(q).catch(() => {});
  }

  // Forgets every recent search at once, with Undo, which keeps them again in the order they were in.
  clear(): void {
    const before = this.searches;
    if (before.length === 0) {
      return;
    }
    this.searches = [];
    this.#calls.ClearSearches().then(
      () =>
        toast.undo("Recent searches cleared", () => {
          void this.#restore(before);
        }),
      (err: unknown) => {
        this.searches = before;
        toastError(err);
      },
    );
  }

  async #restore(list: Search[]): Promise<void> {
    this.searches = list;
    // Oldest first, so the newest ends up on top again.
    for (const s of [...list].reverse()) {
      await this.#calls.AddSearch(s.query).catch(() => {});
    }
  }
}

// The song view says it opened a song, so it's first among your recent songs.
export function songOpened(id: number): void {
  RecentsService.OpenedSong(id).catch(() => {});
}
