import {
  Playlists as PlaylistService,
  type Playlist,
  type PlaylistChange,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import { account } from "./account.svelte";
import { PagedList, type FetchPage, type ListPage } from "./pagedList.svelte";
import { playlistsHref } from "./route";
import { toast, toastError } from "./toasts.svelte";

// Playlists: each person's own lists of songs from their library, in an order they choose (internal/features/songs,
// the Playlists service). Their list, read a page at a time, and what changes one, each with a toast that can undo
// it: making, renaming, deleting, adding songs, taking songs out, and moving them. Both interfaces use these: the
// phone's Playlists segment and playlist screen, and the desktop's sidebar, Playlists page, and playlist table. A
// playlist's songs are the songs list's (lib/songList.ts), with the filter playlist and the sort "playlist".

// Goes up with each change to a playlist anywhere, so what lists or counts them (the sidebar, a playlist's header)
// reads them again.
// gone is the playlist deleted last, until its Undo: a screen showing it is on its way off, and reads nothing more.
export const playlists = $state({ changed: 0, gone: 0 });

// A song as the toasts name it.
export type SongRef = { id: number; title: string };

// The playlists list's filter: the song whose playlists are marked with hasSong, or 0.
export type PlaylistFilters = { song: number };

export type PlaylistSort = "name" | "updated" | "created";

export const playlistSorts: { value: PlaylistSort; label: string }[] = [
  { value: "name", label: "Name" },
  { value: "updated", label: "Recently changed" },
  { value: "created", label: "Recently made" },
];

export function playlistSortLabel(sort: string): string {
  return playlistSorts.find((s) => s.value === sort)?.label ?? "Name";
}

// As long as a playlist's name may be, as the server checks it.
export const maxNameLength = 100;

// The bound calls, or stand-ins for a test.
export type PlaylistCalls = {
  list: FetchPage<Playlist, PlaylistFilters>;
  get: (id: number) => Promise<Playlist>;
  create: (name: string, songIds: number[]) => Promise<Playlist>;
  rename: (id: number, name: string) => Promise<Playlist>;
  remove: (id: number) => Promise<void>;
  restore: (id: number) => Promise<Playlist>;
  add: (change: PlaylistChange) => Promise<number[] | null>;
  move: (change: PlaylistChange) => Promise<void>;
  take: (id: number, songIds: number[]) => Promise<number>;
};

export const playlistCalls: PlaylistCalls = {
  list: (req, f) => PlaylistService.List(req, f.song),
  get: (id) => PlaylistService.Get(id),
  create: (name, songIds) => PlaylistService.Create({ name, songIds }),
  rename: (id, name) => PlaylistService.Rename(id, name),
  remove: (id) => PlaylistService.Delete(id),
  restore: (id) => PlaylistService.Restore(id),
  add: (change) => PlaylistService.Add(change),
  move: (change) => PlaylistService.Move(change),
  take: (id, songIds) => PlaylistService.Remove(id, songIds),
};

// Your playlists, in sort, with song's marked; nothing is read until its first reload.
export function playlistList(
  sort: PlaylistSort = "name",
  song = 0,
  fetch: FetchPage<Playlist, PlaylistFilters> = playlistCalls.list,
): PagedList<Playlist, PlaylistFilters> {
  return new PagedList<Playlist, PlaylistFilters>({ fetch, sort, filters: { song } });
}

// Your playlists as a list showed them last, by account, so the phone's Playlists segment and the desktop's Playlists
// page show them at once when they open again, while they're read afresh, instead of a skeleton every time.
let seenPlaylists: Record<string, ListPage<Playlist>> = {};

function who(): string {
  return account.me?.user ?? "";
}

// The playlists list as it opens: in its first sort, showing what it showed last, if anything. keep, as the screen
// goes, remembers what it shows for next time.
export function rememberedPlaylists(fetch: FetchPage<Playlist, PlaylistFilters> = playlistCalls.list): {
  list: PagedList<Playlist, PlaylistFilters>;
  keep: () => void;
} {
  const list = playlistList("name", 0, fetch);
  const before = seenPlaylists[who()];
  if (before) {
    list.show(before);
  }
  return {
    list,
    keep: () => {
      if (list.loaded && !list.failure && list.pristine) {
        seenPlaylists[who()] = list.shown;
      }
    },
  };
}

// Reads your playlists ahead, once, for a Playlists segment a tap away.
export function prefetchPlaylists(calls: PlaylistCalls = playlistCalls): void {
  if (who() in seenPlaylists) {
    return;
  }
  const { list, keep } = rememberedPlaylists(calls.list);
  void list.reload().then(keep);
}

// Forgets what the lists showed, for tests.
export function forgetSeenPlaylists(): void {
  seenPlaylists = {};
}

// "1 song", "12 songs", "Morning commute": what a toast calls the songs it's about.
export function songsNamed(songs: readonly SongRef[]): string {
  if (songs.length === 1 && songs[0]) {
    return songs[0].title;
  }
  return `${songs.length.toLocaleString()} songs`;
}

// The songs a playlist's songs list holds, in order, as a move of ids just before the song before (0 for the end)
// leaves them. A before among ids, or not in the list, leaves it as it is.
export function moved<T extends { id: number }>(items: readonly T[], ids: readonly number[], before: number): T[] {
  if (ids.includes(before)) {
    return [...items];
  }
  const picked = ids.map((id) => items.find((s) => s.id === id)).filter((s): s is T => s !== undefined);
  const rest = items.filter((s) => !ids.includes(s.id));
  const at = before === 0 ? rest.length : rest.findIndex((s) => s.id === before);
  if (at < 0) {
    return [...items];
  }
  return [...rest.slice(0, at), ...picked, ...rest.slice(at)];
}

// Where moving the selected songs one place up (step -1) or down (step 1) puts them: just before which song, 0 for
// the end, or null when they can't go further, or the song past them isn't read yet (more of the list to come).
export function stepTarget(
  items: readonly { id: number }[],
  ids: readonly number[],
  step: -1 | 1,
  hasMore: boolean,
): number | null {
  const at = items.map((s, i) => (ids.includes(s.id) ? i : -1)).filter((i) => i >= 0);
  const first = at[0];
  const last = at[at.length - 1];
  if (first === undefined || last === undefined) {
    return null;
  }
  if (step < 0) {
    // Just before the first song above the selection that isn't in it.
    for (let i = first - 1; i >= 0; i--) {
      const s = items[i];
      if (s && !ids.includes(s.id)) {
        return s.id;
      }
    }
    return null;
  }
  // Past the first song below the selection that isn't in it: just before the one after that.
  let past = -1;
  for (let i = last + 1; i < items.length; i++) {
    const s = items[i];
    if (s && !ids.includes(s.id)) {
      past = i;
      break;
    }
  }
  if (past < 0) {
    return null;
  }
  for (let i = past + 1; i < items.length; i++) {
    const s = items[i];
    if (s && !ids.includes(s.id)) {
      return s.id;
    }
  }
  return hasMore ? null : 0;
}

// The runs of ids in the list's order, each with the song after it that stays, for an Undo of taking them out that
// puts each run back where it was: before that song, or at the end (0).
export function runsOf(items: readonly { id: number }[], ids: readonly number[]): { ids: number[]; before: number }[] {
  const runs: { ids: number[]; before: number }[] = [];
  let run: number[] = [];
  for (const s of items) {
    if (ids.includes(s.id)) {
      run.push(s.id);
    } else if (run.length > 0) {
      runs.push({ ids: run, before: s.id });
      run = [];
    }
  }
  if (run.length > 0) {
    runs.push({ ids: run, before: 0 });
  }
  // Any not in the list read so far go at the end.
  const shown = items.map((s) => s.id);
  const unseen = ids.filter((id) => !shown.includes(id));
  if (unseen.length > 0) {
    runs.push({ ids: unseen, before: 0 });
  }
  return runs;
}

function changed() {
  playlists.changed++;
}

// Makes a playlist named name with songs in it, if any. Resolves to it, or null with a toast when it couldn't be.
export async function createPlaylist(
  name: string,
  songs: readonly SongRef[] = [],
  calls: PlaylistCalls = playlistCalls,
): Promise<Playlist | null> {
  try {
    const made = await calls.create(
      name.trim(),
      songs.map((s) => s.id),
    );
    changed();
    toast.success(songs.length > 0 ? `Made ${made.name} with ${songsNamed(songs)}` : `Made ${made.name}`);
    return made;
  } catch (err) {
    toastError(err);
    return null;
  }
}

export async function renamePlaylist(
  pl: Pick<Playlist, "id" | "name">,
  name: string,
  calls: PlaylistCalls = playlistCalls,
): Promise<Playlist | null> {
  try {
    const renamed = await calls.rename(pl.id, name.trim());
    changed();
    return renamed;
  } catch (err) {
    toastError(err);
    return null;
  }
}

// Deletes a playlist at once, with Undo. leave is where to go if you're on it, as it goes; Undo comes back to it.
export async function deletePlaylist(
  pl: Pick<Playlist, "id" | "name">,
  calls: PlaylistCalls = playlistCalls,
  leave?: { from: string; to?: string },
): Promise<boolean> {
  try {
    await calls.remove(pl.id);
  } catch (err) {
    toastError(err);
    return false;
  }
  playlists.gone = pl.id;
  changed();
  if (leave) {
    window.location.hash = leave.to ?? playlistsHref;
  }
  toast.undo(`Deleted ${pl.name}`, () => {
    calls
      .restore(pl.id)
      .then(() => {
        if (playlists.gone === pl.id) {
          playlists.gone = 0;
        }
        changed();
        if (leave) {
          window.location.hash = leave.from;
        }
      })
      .catch(toastError);
  });
  return true;
}

// Adds songs to a playlist, before the song before or at the end, with Undo, which takes out only the songs it added.
// Resolves to the IDs added.
export async function addToPlaylist(
  pl: Pick<Playlist, "id" | "name">,
  songs: readonly SongRef[],
  before = 0,
  calls: PlaylistCalls = playlistCalls,
): Promise<number[]> {
  let added: number[];
  try {
    added =
      (await calls.add({
        playlistId: pl.id,
        songIds: songs.map((s) => s.id),
        before,
      })) ?? [];
  } catch (err) {
    toastError(err);
    return [];
  }
  if (added.length === 0) {
    toast.info(songs.length === 1 ? `${songsNamed(songs)} is already in ${pl.name}` : `They're already in ${pl.name}`);
    return [];
  }
  changed();
  const these = songs.filter((s) => added.includes(s.id));
  toast.undo(`Added ${songsNamed(these)} to ${pl.name}`, () => {
    calls.take(pl.id, added).then(changed).catch(toastError);
  });
  return added;
}

// Takes songs out of a playlist, with Undo, which puts each back where it was. items are the playlist's songs as
// shown, in its order, for where that was.
export async function takeFromPlaylist(
  pl: Pick<Playlist, "id" | "name">,
  songs: readonly SongRef[],
  items: readonly { id: number }[],
  calls: PlaylistCalls = playlistCalls,
): Promise<boolean> {
  const ids = songs.map((s) => s.id);
  const runs = runsOf(items, ids);
  try {
    await calls.take(pl.id, ids);
  } catch (err) {
    toastError(err);
    return false;
  }
  changed();
  toast.undo(`Removed ${songsNamed(songs)} from ${pl.name}`, () => {
    void (async () => {
      try {
        // From the last run back, so the song each goes before is back already when it's one of them.
        for (const run of [...runs].reverse()) {
          await calls.add({ playlistId: pl.id, songIds: run.ids, before: run.before });
        }
        changed();
      } catch (err) {
        toastError(err);
      }
    })();
  });
  return true;
}

// Moves songs within a playlist, just before the song before (0 for the end). No toast: the move shows itself, and
// moving back is one more move.
export async function moveInPlaylist(
  pl: Pick<Playlist, "id">,
  ids: readonly number[],
  before: number,
  calls: PlaylistCalls = playlistCalls,
): Promise<boolean> {
  try {
    await calls.move({ playlistId: pl.id, songIds: [...ids], before });
    changed();
    return true;
  } catch (err) {
    toastError(err);
    return false;
  }
}

// Songs being dragged on the desktop, from the Library's table to a playlist in the sidebar or to another place in
// a playlist: the page's own drag, so only the app's own rows drop there.
export const dragged: { songs: SongRef[] } = $state({ songs: [] });

export const songsDragType = "application/x-utanabi-songs";

// Starts a drag of songs from a row: the browser drags their titles as text, and the page keeps which songs they are.
export function startSongDrag(event: DragEvent, songs: readonly SongRef[]): void {
  dragged.songs = [...songs];
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = "copyMove";
    event.dataTransfer.setData(songsDragType, JSON.stringify(songs.map((s) => s.id)));
    event.dataTransfer.setData("text/plain", songs.map((s) => s.title).join("\n"));
  }
}

export function endSongDrag(): void {
  dragged.songs = [];
}

// Whether a drag carries the app's songs.
export function carriesSongs(event: DragEvent): boolean {
  return dragged.songs.length > 0 && !!event.dataTransfer?.types.includes(songsDragType);
}
