import {
  Service as Songs,
  type Continue,
  type Filters,
  type Playlist,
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
import {
  moved,
  moveInPlaylist,
  playlistCalls,
  playlists,
  prefetchPlaylists,
  stepTarget,
  takeFromPlaylist,
  type PlaylistCalls,
} from "./playlists.svelte";
import type { LibraryView } from "./route";
import { click, jump, keep, move, noSelection, selectAll, type ClickKeys, type Selection } from "./selection";
import { songFilters, songList, type SongSort } from "./songList";
import { deleteSongs, type SongCalls } from "./deleting.svelte";
import { toast } from "./toasts.svelte";

// The Library screen's state, shared by its phone and desktop layouts (screens/phone/Library.svelte and
// screens/desktop/Library.svelte): the songs list, read a page at a time from the server, which searches, filters,
// sorts, and counts it (lib/songList.ts); how many favourites there are; the song you played last, for the phone's
// Continue card; how far you've got with each song's words, for the desktop's Studied column; and whether online
// search is on. view is what it shows: every song, only your favourites, or the songs you've played, the latest
// first. With a playlist, it's that playlist's songs, in its order, which can be moved and taken out.

// The phone's segments over the list.
export type LibrarySegment = "songs" | "favourites" | "playlists";
export const segments: { value: LibrarySegment; label: string }[] = [
  { value: "songs", label: "Songs" },
  { value: "favourites", label: "Favourites" },
  { value: "playlists", label: "Playlists" },
];

// A playlist's songs sort in its own order first; the rest of the sorts follow.
export const playlistOrder: { value: SongSort; label: string } = { value: "playlist", label: "Playlist order" };

// The list's sorts, as the phone's sort menu names them.
export const sorts: { value: SongSort; label: string }[] = [
  { value: "played", label: "Recently played" },
  { value: "added", label: "Recently added" },
  { value: "title", label: "Title" },
  { value: "artist", label: "Artist" },
  { value: "length", label: "Length" },
];

export function sortLabel(sort: string): string {
  return [playlistOrder, ...sorts].find((s) => s.value === sort)?.label ?? "Recently added";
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
  playlists: PlaylistCalls;
} & SongCalls;

const boundCalls: LibraryCalls = {
  fetch: (req, f) => Songs.ListPage(req, f),
  resume: () => Songs.Continue(),
  progress: () => Study.LibraryProgress(),
  sources: () => Songs.SearchSources(),
  favourite: (id, on) => Songs.SetFavourite(id, on),
  playlists: playlistCalls,
  remove: (ids) => Songs.Delete(ids),
  restore: (ids) => Songs.Restore(ids),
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

// place is a view, or a playlist's own key.
function seenKey(place: string | undefined, ui: Interface): string {
  return `${who()}|${ui}|${place ?? "songs"}`;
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
  readonly #place: string | undefined;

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

  // The playlist whose songs these are, or 0 for the library; and the playlist itself, once read.
  readonly playlistId: number;
  playlist = $state<Playlist | null>(null);
  playlistMissing = $state(false);
  // Songs can be moved only where the list shows the whole playlist in its own order.
  canReorder = $derived.by(
    () => this.playlistId > 0 && this.list.sort === "playlist" && !this.list.narrowed && this.list.loaded,
  );
  // playlists.changed as of this screen's own last change, so it reads the list again only for someone else's.
  #seen = playlists.changed;

  // The phone's list starts with the songs you played last, as its mockup has it; the desktop's table, newest first; a
  // playlist, in its own order.
  constructor(view: LibraryView | undefined, ui: Interface, calls: Partial<LibraryCalls> = {}, playlistId = 0) {
    this.view = view;
    this.onlyFavourites = view === "favourites";
    this.recent = view === "recent";
    this.playlistId = playlistId;
    this.#ui = ui;
    this.#place = playlistId > 0 ? `playlist-${playlistId}` : view;
    this.#calls = { ...boundCalls, ...calls };
    this.list =
      playlistId > 0
        ? songList("playlist", { playlist: playlistId }, this.#calls.fetch)
        : viewList(view, ui, this.#calls.fetch);
    this.base = this.list.filters;
    const before = seen[seenKey(this.#place, ui)];
    if (before) {
      this.list.show(before);
    }
    this.resume = seenResume[who()] ?? null;
    this.favouriteCount = seenFavourites[who()] ?? null;
  }

  // The playlist's name and count; a playlist that's gone (deleted, or never yours) says so.
  loadPlaylist(): Promise<void> {
    if (this.playlistId <= 0) {
      return Promise.resolve();
    }
    return this.#calls.playlists
      .get(this.playlistId)
      .then((pl) => {
        this.playlist = pl;
        this.playlistMissing = false;
      })
      .catch(() => {
        this.playlistMissing = true;
      });
  }

  // After a change somewhere else (another screen, or an Undo), the playlist and its songs are read again.
  refresh(): void {
    if (playlists.changed === this.#seen) {
      return;
    }
    this.#seen = playlists.changed;
    if (this.playlistId > 0 && playlists.gone === this.playlistId) {
      return;
    }
    void this.loadPlaylist();
    void this.list.reload();
  }

  #mine(): void {
    this.#seen = playlists.changed;
  }

  // Moves the selected songs one place up or down the playlist, the desktop's Alt+arrow and the phone's Move up and
  // Move down. The list shows the move at once, and goes back if the server says no.
  step(direction: -1 | 1, ids: readonly number[] = this.selection.ids): Promise<boolean> {
    if (!this.canReorder || ids.length === 0) {
      return Promise.resolve(false);
    }
    const before = stepTarget(this.list.items, ids, direction, this.list.hasMore);
    return before === null ? Promise.resolve(false) : this.moveTo(ids, before);
  }

  // Moves songs to just before the song before, 0 for the end: a drag, or a step.
  async moveTo(ids: readonly number[], before: number): Promise<boolean> {
    if (!this.canReorder || ids.length === 0 || ids.includes(before)) {
      return false;
    }
    const was = this.list.items;
    this.list.items = moved(was, ids, before);
    const ok = await moveInPlaylist({ id: this.playlistId }, ids, before, this.#calls.playlists);
    this.#mine();
    if (!ok) {
      this.list.items = was;
    }
    return ok;
  }

  // Takes songs out of the playlist, with Undo; they stay in the library.
  async takeOut(songs: readonly Summary[]): Promise<boolean> {
    const pl = this.playlist ?? { id: this.playlistId, name: "the playlist" };
    if (this.playlistId <= 0 || songs.length === 0) {
      return false;
    }
    const ids = songs.map((s) => s.id);
    const ok = await takeFromPlaylist(pl, songs, this.list.items, this.#calls.playlists);
    this.#mine();
    if (ok) {
      this.list.items = this.list.items.filter((s) => !ids.includes(s.id));
      this.list.total = Math.max(0, this.list.total - ids.length);
      this.list.matched = Math.max(0, this.list.matched - ids.length);
      this.selection = keep(this.selection, this.#ids());
      if (this.playlist) {
        this.playlist = { ...this.playlist, songs: Math.max(0, this.playlist.songs - ids.length) };
      }
    }
    return ok;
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
    if (this.list.failure || this.playlistId > 0) {
      return;
    }
    // The phone's Playlists segment is a tap away too.
    if (this.#ui === "phone") {
      prefetchPlaylists(this.#calls.playlists);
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
      seen[seenKey(this.#place, this.#ui)] = this.list.shown;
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
  // Deletes songs from the library at once: they leave the list, with a toast whose Undo brings them back, with
  // everything that was yours of them, and reads the list again. If the server says no, they come back at once.
  async deleteSongs(songs: readonly Summary[]): Promise<boolean> {
    if (songs.length === 0) {
      return false;
    }
    const ids = songs.map((s) => s.id);
    const was = { items: this.list.items, total: this.list.total, matched: this.list.matched };
    const shown = this.list.items.filter((s) => ids.includes(s.id)).length;
    this.list.items = this.list.items.filter((s) => !ids.includes(s.id));
    this.list.total = Math.max(0, this.list.total - shown);
    this.list.matched = Math.max(0, this.list.matched - shown);
    this.selection = keep(this.selection, this.#ids());
    const ok = await deleteSongs(songs, this.#calls, () => void this.list.reload());
    if (!ok) {
      this.list.items = was.items;
      this.list.total = was.total;
      this.list.matched = was.matched;
    }
    return ok;
  }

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
