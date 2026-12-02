import { afterEach, describe, expect, it } from "vitest";

import type { Filters, Summary } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import {
  addedRange,
  addedSince,
  counted,
  filterNames,
  forgetSeen,
  formatLength,
  LibraryScreen,
  segments,
  songMeta,
  sortLabel,
  type LibraryCalls,
} from "./library.svelte";
import { songFilters } from "./songList";
import type { ListPage, ListRequest } from "./pagedList.svelte";
import { toasts } from "./toasts.svelte";

afterEach(() => {
  toasts.list = [];
  forgetSeen();
});

const song = (id: number, change: Partial<Summary> = {}): Summary => ({
  id,
  title: `Song ${id}`,
  artist: "",
  synced: false,
  addedAt: 1,
  favourite: false,
  playedAt: 0,
  durationMs: 0,
  ...change,
});

// A server with the songs given, answering every read at once, and keeping what it was asked.
function calls(items: Summary[], change: Partial<LibraryCalls> = {}) {
  const asked: { req: ListRequest; filters: Filters }[] = [];
  const fetch = (req: ListRequest, filters: Filters) => {
    asked.push({ req, filters });
    const shown = filters.favourites ? items.filter((s) => s.favourite) : items;
    return Promise.resolve<ListPage<Summary>>({ items: shown, total: items.length, matched: shown.length, next: "" });
  };
  return { asked, calls: { fetch, ...change } };
}

describe("formatLength", () => {
  it("reads like a clock, and says nothing for a length not known", () => {
    expect(formatLength(238_000)).toBe("3:58");
    expect(formatLength(62_400)).toBe("1:02");
    expect(formatLength(3_725_000)).toBe("1:02:05");
    expect(formatLength(0)).toBe("");
  });
});

describe("songMeta", () => {
  it("names the artist and the length, as far as they're known", () => {
    expect(songMeta({ artist: "星野リン", durationMs: 238_000 })).toBe("星野リン · 3:58");
    expect(songMeta({ artist: "", durationMs: 0 })).toBe("Unknown artist");
  });
});

describe("counted", () => {
  it("counts one and many", () => {
    expect(counted(1, "song")).toBe("1 song");
    expect(counted(38, "song")).toBe("38 songs");
    expect(counted(0, "favourite")).toBe("0 favourites");
  });
});

describe("sortLabel and segments", () => {
  it("name the sorts and the segments", () => {
    expect(sortLabel("played")).toBe("Recently played");
    expect(sortLabel("title")).toBe("Title");
    expect(sortLabel("playlist")).toBe("Playlist order");
    expect(segments.map((s) => s.label)).toEqual(["Songs", "Favourites", "Playlists"]);
  });
});

describe("filters in words", () => {
  const now = Date.UTC(2026, 11, 2);
  const base = songFilters({ favourites: true });

  it("names what narrows the list beyond its view, the first capitalised", () => {
    const f = songFilters({ favourites: true, progress: "studying", synced: true, artist: "星野リン" });
    expect(filterNames(f, base, now)).toEqual(["Studying", "synced lyrics", "by 星野リン"]);
    expect(filterNames(songFilters({ played: true }), songFilters(), now)).toEqual(["Played"]);
  });

  it("counts a date range back from now, and reads it back", () => {
    const f = addedSince(30, now);
    expect(f.addedFrom).toBe(now - 30 * 24 * 60 * 60 * 1000);
    expect(addedRange(f.addedFrom, now)?.label).toBe("Past 30 days");
    expect(addedSince(0, now).addedFrom).toBe(0);
    expect(addedRange(0, now)).toBeUndefined();
    expect(filterNames(songFilters(f), songFilters(), now)).toEqual(["Added past 30 days"]);
  });
});

describe("LibraryScreen", () => {
  it("starts the phone's songs with the ones played last, and the desktop's newest first", async () => {
    const phone = calls([song(1)]);
    const p = new LibraryScreen(undefined, "phone", phone.calls);
    await p.load();
    expect(phone.asked[0]?.req.sort).toBe("played");
    expect(p.hasSongs).toBe(true);

    const desktop = calls([song(1)]);
    await new LibraryScreen(undefined, "desktop", desktop.calls).load();
    expect(desktop.asked[0]?.req.sort).toBe("added");
  });

  it("reads only favourites, or only the songs played, for those views", async () => {
    const fav = calls([song(1, { favourite: true }), song(2)]);
    const f = new LibraryScreen("favourites", "phone", fav.calls);
    await f.load();
    expect(f.onlyFavourites).toBe(true);
    expect(fav.asked[0]?.filters.favourites).toBe(true);
    expect(f.list.items.map((s) => s.id)).toEqual([1]);

    const played = calls([]);
    const r = new LibraryScreen("recent", "desktop", played.calls);
    await r.load();
    expect(r.recent).toBe(true);
    expect(played.asked[0]?.filters.played).toBe(true);
    expect(played.asked[0]?.req.sort).toBe("played");
    expect(r.hasSongs).toBe(false);
  });

  it("counts favourites, finds the song to continue, and the progress by song", async () => {
    const server = calls([song(1, { favourite: true }), song(2, { favourite: true }), song(3)], {
      resume: () => Promise.resolve({ id: 3, title: "Song 3", artist: "", line: 4, lines: 10, playedAt: 5 }),
      progress: () => Promise.resolve([{ songId: 1, words: 10, wordsLearned: 4 }]),
      sources: () => Promise.resolve([]),
    });
    const s = new LibraryScreen(undefined, "phone", server.calls);
    await Promise.all([s.countFavourites(), s.loadResume(), s.loadProgress(), s.loadSearchOn()]);
    expect(s.favouriteCount).toBe(2);
    expect(s.resume?.line).toBe(4);
    expect(s.progress[1]?.wordsLearned).toBe(4);
    expect(s.searchOn).toBe(false);
  });

  it("leaves out what it can't read, without failing the screen", async () => {
    const fail = () => Promise.reject(new Error("down"));
    const s = new LibraryScreen(undefined, "phone", {
      fetch: () => Promise.reject(new Error("down")),
      resume: fail,
      progress: fail,
      sources: fail,
    });
    await Promise.all([s.countFavourites(), s.loadResume(), s.loadProgress(), s.loadSearchOn()]);
    expect(s.favouriteCount).toBeNull();
    expect(s.resume).toBeNull();
    expect(s.progress).toEqual({});
    expect(s.searchOn).toBe(true);
  });

  it("selects rows as a table does, and keeps only those still shown", async () => {
    const server = calls([song(1), song(2), song(3), song(4)]);
    const s = new LibraryScreen(undefined, "desktop", server.calls);
    await s.load();
    s.select(2);
    s.select(4, { shift: true });
    expect(s.selected.map((x) => x.id)).toEqual([2, 3, 4]);
    expect(s.current?.id).toBe(4);
    s.move(-1);
    expect(s.selected.map((x) => x.id)).toEqual([3]);
    s.selectAll();
    expect(s.selection.ids).toEqual([1, 2, 3, 4]);
    s.list.items = s.list.items.filter((x) => x.id !== 3);
    s.prune();
    expect(s.selection.ids).toEqual([1, 2, 4]);
  });

  it("favourites a selection at once, with Undo", async () => {
    const asked: [number, boolean][] = [];
    const server = calls([song(1), song(2, { favourite: true }), song(3)], {
      favourite: (id, on) => {
        asked.push([id, on]);
        return Promise.resolve();
      },
    });
    const s = new LibraryScreen(undefined, "desktop", server.calls);
    await s.load();
    await s.setFavourites([1, 2, 3], true);
    expect(asked).toEqual([
      [1, true],
      [3, true],
    ]);
    expect(s.list.items.every((x) => x.favourite)).toBe(true);
    const shown = toasts.list.at(-1);
    expect(shown?.text).toBe("Added 2 songs to favourites");
    const action = shown?.action;
    if (action && "run" in action) {
      action.run();
    }
    await new Promise((r) => setTimeout(r, 0));
    expect(s.list.items.map((x) => x.favourite)).toEqual([false, true, false]);
  });

  it("shows a heart at once, and puts it back if the server says no", async () => {
    const server = calls([song(1)], { favourite: () => Promise.reject(new Error("no")) });
    const s = new LibraryScreen(undefined, "phone", server.calls);
    await s.load();
    const first = s.list.items[0];
    if (!first) {
      throw new Error("no song");
    }
    const done = s.toggleFavourite(first);
    expect(s.list.items[0]?.favourite).toBe(true);
    expect(await done).toBe(false);
    expect(s.list.items[0]?.favourite).toBe(false);
    expect(toasts.list.length).toBe(1);
  });

  it("shows what a view showed last at once when it opens again, then reads it afresh", async () => {
    const server = calls([song(1), song(2, { favourite: true })]);
    const first = new LibraryScreen(undefined, "phone", server.calls);
    expect(first.list.loaded).toBe(false);
    await first.load();
    first.stop();

    const again = new LibraryScreen(undefined, "phone", server.calls);
    expect(again.list.loaded).toBe(true);
    expect(again.list.items.map((s) => s.id)).toEqual([1, 2]);
    const asked = server.asked.length;
    await again.load();
    expect(server.asked.length).toBeGreaterThan(asked);
  });

  it("reads the places a tap away as it loads, so moving there shows their songs at once", async () => {
    const server = calls([song(1), song(2, { favourite: true })]);
    await new LibraryScreen(undefined, "phone", server.calls).load();
    const favourites = new LibraryScreen("favourites", "phone", server.calls);
    expect(favourites.list.loaded).toBe(true);
    expect(favourites.list.items.map((s) => s.id)).toEqual([2]);

    await new LibraryScreen(undefined, "desktop", server.calls).load();
    expect(new LibraryScreen("recent", "desktop", server.calls).list.loaded).toBe(true);
  });

  it("keeps only a list as it started: a search, filter, or sort isn't shown the next time", async () => {
    const server = calls([song(1), song(2)]);
    const first = new LibraryScreen(undefined, "desktop", server.calls);
    await first.load();
    forgetSeen();
    await first.list.setSort("title");
    first.stop();
    expect(new LibraryScreen(undefined, "desktop", server.calls).list.loaded).toBe(false);
  });

  it("brings back the Continue card and the favourites count as they were", async () => {
    const server = calls([song(1, { favourite: true })], {
      resume: () => Promise.resolve({ id: 1, title: "Song 1", artist: "", line: 2, lines: 9, playedAt: 1 }),
    });
    const first = new LibraryScreen(undefined, "phone", server.calls);
    await Promise.all([first.loadResume(), first.countFavourites()]);
    const again = new LibraryScreen(undefined, "phone", server.calls);
    expect(again.resume?.id).toBe(1);
    expect(again.favouriteCount).toBe(1);
  });
});
