import { afterEach, describe, expect, it } from "vitest";

import type {
  Filters,
  Playlist,
  PlaylistChange,
  Summary,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import { forgetSeen, LibraryScreen } from "./library.svelte";
import type { ListPage, ListRequest } from "./pagedList.svelte";
import {
  addToPlaylist,
  createPlaylist,
  deletePlaylist,
  forgetSeenPlaylists,
  moved,
  playlists,
  rememberedPlaylists,
  runsOf,
  songsNamed,
  stepTarget,
  takeFromPlaylist,
  type PlaylistCalls,
} from "./playlists.svelte";
import { toasts, type Toast } from "./toasts.svelte";

afterEach(() => {
  toasts.list = [];
  forgetSeen();
  forgetSeenPlaylists();
});

const rows = (...ids: number[]) => ids.map((id) => ({ id }));
const ids = (items: readonly { id: number }[]) => items.map((s) => s.id);

const playlist = (change: Partial<Playlist> = {}): Playlist => ({
  id: 7,
  name: "Drive",
  songs: 0,
  createdAt: 1,
  updatedAt: 1,
  hasSong: false,
  ...change,
});

// A server's playlist calls, each answering at once and keeping what it was asked.
function server(change: Partial<PlaylistCalls> = {}) {
  const asked: { call: string; args: unknown[] }[] = [];
  const note =
    <A extends unknown[], R>(call: string, answer: (...args: A) => R) =>
    (...args: A): Promise<R> => {
      asked.push({ call, args });
      return Promise.resolve(answer(...args));
    };
  const calls: PlaylistCalls = {
    list: note("list", () => ({ items: [], total: 0, matched: 0, next: "" })),
    get: note("get", () => playlist()),
    create: note("create", (name: string) => playlist({ name })),
    rename: note("rename", (_id: number, name: string) => playlist({ name })),
    remove: note("remove", () => undefined),
    restore: note("restore", () => playlist()),
    add: note("add", (c: PlaylistChange) => c.songIds ?? []),
    move: note("move", () => undefined),
    take: note("take", (_id: number, songIds: number[]) => songIds.length),
    ...change,
  };
  return { asked, calls };
}

function runUndo(t: Toast | undefined) {
  const action = t?.action;
  if (!action || !("run" in action)) {
    throw new Error(`no Undo on ${t?.text}`);
  }
  action.run();
}

const settle = () => new Promise((r) => setTimeout(r, 0));

describe("moved", () => {
  it("puts the songs, in the order given, just before another or at the end", () => {
    expect(ids(moved(rows(1, 2, 3, 4, 5), [4], 2))).toEqual([1, 4, 2, 3, 5]);
    expect(ids(moved(rows(1, 2, 3, 4, 5), [5, 1], 3))).toEqual([2, 5, 1, 3, 4]);
    expect(ids(moved(rows(1, 2, 3), [1], 0))).toEqual([2, 3, 1]);
  });

  it("leaves the list as it is for a place among the songs moved, or not in it", () => {
    expect(ids(moved(rows(1, 2, 3), [1, 2], 2))).toEqual([1, 2, 3]);
    expect(ids(moved(rows(1, 2, 3), [1], 9))).toEqual([1, 2, 3]);
  });
});

describe("stepTarget", () => {
  it("moves up past the song above the selection", () => {
    expect(stepTarget(rows(1, 2, 3, 4), [3], -1, false)).toBe(2);
    expect(stepTarget(rows(1, 2, 3, 4), [2, 3], -1, false)).toBe(1);
    expect(stepTarget(rows(1, 2, 3, 4), [1], -1, false)).toBeNull();
  });

  it("moves down past the song below it, to the end after the last", () => {
    expect(stepTarget(rows(1, 2, 3, 4), [2], 1, false)).toBe(4);
    expect(stepTarget(rows(1, 2, 3, 4), [3], 1, false)).toBe(0);
    expect(stepTarget(rows(1, 2, 3, 4), [4], 1, false)).toBeNull();
  });

  it("waits for more of the list before moving past the last song read", () => {
    expect(stepTarget(rows(1, 2, 3, 4), [3], 1, true)).toBeNull();
    expect(stepTarget(rows(1, 2, 3), [], 1, false)).toBeNull();
  });
});

describe("runsOf", () => {
  it("finds each run of songs taken out and the song that follows it", () => {
    expect(runsOf(rows(1, 2, 3, 4, 5), [2, 3, 5])).toEqual([
      { ids: [2, 3], before: 4 },
      { ids: [5], before: 0 },
    ]);
    expect(runsOf(rows(1, 2), [9])).toEqual([{ ids: [9], before: 0 }]);
  });
});

describe("songsNamed", () => {
  it("names one song, and counts several", () => {
    expect(songsNamed([{ id: 1, title: "夜に駆ける" }])).toBe("夜に駆ける");
    expect(
      songsNamed([
        { id: 1, title: "a" },
        { id: 2, title: "b" },
      ]),
    ).toBe("2 songs");
  });
});

describe("playlist changes", () => {
  it("makes a playlist with songs, and says so", async () => {
    const { asked, calls } = server();
    const before = playlists.changed;
    const made = await createPlaylist("  Drive ", [{ id: 3, title: "群青" }], calls);
    expect(made?.name).toBe("Drive");
    expect(asked).toEqual([{ call: "create", args: ["Drive", [3]] }]);
    expect(playlists.changed).toBe(before + 1);
    expect(toasts.list.at(-1)?.text).toBe("Made Drive with 群青");
  });

  it("adds songs with an Undo that takes out only those it added", async () => {
    const { asked, calls } = server({
      add: (c) => {
        asked.push({ call: "add", args: [c] });
        return Promise.resolve((c.songIds ?? []).filter((id) => id !== 2));
      },
    });
    const songs = [
      { id: 1, title: "一" },
      { id: 2, title: "二" },
      { id: 3, title: "三" },
    ];
    expect(await addToPlaylist(playlist(), songs, 0, calls)).toEqual([1, 3]);
    expect(toasts.list.at(-1)?.text).toBe("Added 2 songs to Drive");
    runUndo(toasts.list.at(-1));
    await settle();
    expect(asked.at(-1)).toEqual({ call: "take", args: [7, [1, 3]] });
  });

  it("says so when every song was in the playlist already, with nothing to undo", async () => {
    const { calls } = server({ add: () => Promise.resolve([]) });
    expect(await addToPlaylist(playlist(), [{ id: 1, title: "一" }], 0, calls)).toEqual([]);
    expect(toasts.list.at(-1)?.text).toBe("一 is already in Drive");
    expect(toasts.list.at(-1)?.action).toBeUndefined();
  });

  it("takes songs out with an Undo that puts each run back where it was, the last first", async () => {
    const { asked, calls } = server();
    const songs = [
      { id: 2, title: "二" },
      { id: 4, title: "四" },
    ];
    expect(await takeFromPlaylist(playlist(), songs, rows(1, 2, 3, 4), calls)).toBe(true);
    expect(asked).toEqual([{ call: "take", args: [7, [2, 4]] }]);
    runUndo(toasts.list.at(-1));
    await settle();
    expect(asked.slice(1)).toEqual([
      { call: "add", args: [{ playlistId: 7, songIds: [4], before: 0 }] },
      { call: "add", args: [{ playlistId: 7, songIds: [2], before: 3 }] },
    ]);
  });

  it("deletes a playlist with an Undo that brings it back", async () => {
    const { asked, calls } = server();
    expect(await deletePlaylist(playlist(), calls)).toBe(true);
    expect(toasts.list.at(-1)?.text).toBe("Deleted Drive");
    runUndo(toasts.list.at(-1));
    await settle();
    expect(asked.map((a) => a.call)).toEqual(["remove", "restore"]);
  });

  it("says why a change failed, and changes nothing", async () => {
    const { calls } = server({ remove: () => Promise.reject(new Error("gone")) });
    const before = playlists.changed;
    expect(await deletePlaylist(playlist(), calls)).toBe(false);
    expect(playlists.changed).toBe(before);
    expect(toasts.list.at(-1)?.kind).toBe("error");
  });
});

describe("a playlist's LibraryScreen", () => {
  const song = (id: number): Summary => ({
    id,
    title: `Song ${id}`,
    artist: "",
    synced: false,
    addedAt: 1,
    favourite: false,
    playedAt: 0,
    durationMs: 0,
  });

  function screen(change: Partial<PlaylistCalls> = {}) {
    const items = [song(1), song(2), song(3)];
    const asked: Filters[] = [];
    const fetch = (_req: ListRequest, filters: Filters) => {
      asked.push(filters);
      return Promise.resolve<ListPage<Summary>>({ items, total: 3, matched: 3, next: "" });
    };
    const backend = server(change);
    const s = new LibraryScreen(undefined, "desktop", { fetch, playlists: backend.calls }, 7);
    return { s, asked, backend };
  }

  it("reads the playlist's songs in its own order", async () => {
    const { s, asked } = screen();
    await Promise.all([s.load(), s.loadPlaylist()]);
    expect(s.list.sort).toBe("playlist");
    expect(asked[0]?.playlist).toBe(7);
    expect(s.playlist?.name).toBe("Drive");
    expect(s.canReorder).toBe(true);
  });

  it("moves the selection at once, and puts it back if the server says no", async () => {
    const { s, backend } = screen({ move: () => Promise.reject(new Error("no")) });
    await s.load();
    s.select(3);
    const done = s.step(-1);
    expect(ids(s.list.items)).toEqual([1, 3, 2]);
    expect(await done).toBe(false);
    expect(ids(s.list.items)).toEqual([1, 2, 3]);
    expect(backend.asked).toEqual([]);
  });

  it("moves songs it can, and not past either end", async () => {
    const { s, backend } = screen();
    await s.load();
    s.select(1);
    expect(await s.step(-1)).toBe(false);
    expect(await s.step(1)).toBe(true);
    expect(ids(s.list.items)).toEqual([2, 1, 3]);
    expect(backend.asked).toEqual([{ call: "move", args: [{ playlistId: 7, songIds: [1], before: 3 }] }]);
  });

  it("doesn't move songs while the list is searched or in another sort", async () => {
    const { s } = screen();
    await s.load();
    await s.list.setSort("title");
    s.select(2);
    expect(s.canReorder).toBe(false);
    expect(await s.step(-1)).toBe(false);
  });

  it("takes songs out of the list it shows, with the counts", async () => {
    const { s } = screen();
    await Promise.all([s.load(), s.loadPlaylist()]);
    s.playlist = playlist({ songs: 3 });
    expect(await s.takeOut([song(2)])).toBe(true);
    expect(ids(s.list.items)).toEqual([1, 3]);
    expect(s.list.total).toBe(2);
    expect(s.playlist?.songs).toBe(2);
    expect(toasts.list.at(-1)?.text).toBe("Removed Song 2 from Drive");
  });

  it("says a playlist that's gone is missing", async () => {
    const { s } = screen({ get: () => Promise.reject(new Error("not found")) });
    await s.loadPlaylist();
    expect(s.playlistMissing).toBe(true);
  });
});

describe("rememberedPlaylists", () => {
  it("shows the playlists it showed last at once, while it reads them again", async () => {
    const page = { items: [playlist()], total: 1, matched: 1, next: "" };
    const fetch = () => Promise.resolve(page);
    const first = rememberedPlaylists(fetch);
    expect(first.list.loaded).toBe(false);
    await first.list.reload();
    first.keep();
    const again = rememberedPlaylists(fetch);
    expect(again.list.loaded).toBe(true);
    expect(again.list.items.map((p) => p.name)).toEqual(["Drive"]);
  });

  it("doesn't keep a searched list as the one to show next time", async () => {
    const fetch = () => Promise.resolve({ items: [playlist()], total: 1, matched: 1, next: "" });
    const first = rememberedPlaylists(fetch);
    first.list.search("dr");
    await first.list.reload();
    first.keep();
    expect(rememberedPlaylists(fetch).list.loaded).toBe(false);
  });
});

describe("a playlist's songs, opened again", () => {
  it("show at once what they showed last", async () => {
    const items: Summary[] = [1, 2].map((id) => ({
      id,
      title: `Song ${id}`,
      artist: "",
      synced: false,
      addedAt: 1,
      favourite: false,
      playedAt: 0,
      durationMs: 0,
    }));
    const fetch = () => Promise.resolve<ListPage<Summary>>({ items, total: 2, matched: 2, next: "" });
    const first = new LibraryScreen(undefined, "phone", { fetch }, 9);
    await first.load();
    first.stop();
    const again = new LibraryScreen(undefined, "phone", { fetch }, 9);
    expect(ids(again.list.items)).toEqual([1, 2]);
    expect(new LibraryScreen(undefined, "phone", { fetch }, 10).list.loaded).toBe(false);
  });
});
