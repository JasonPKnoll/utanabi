import { afterEach, describe, expect, it } from "vitest";

import type { Summary } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import { deleteSongs, songChanges, type SongCalls } from "./deleting.svelte";
import { forgetSeen, LibraryScreen } from "./library.svelte";
import type { ListPage } from "./pagedList.svelte";
import { toasts, type Toast } from "./toasts.svelte";

afterEach(() => {
  toasts.list = [];
  forgetSeen();
});

function server(change: Partial<SongCalls> = {}) {
  const asked: { call: string; ids: number[] }[] = [];
  const calls: SongCalls = {
    remove: (ids) => {
      asked.push({ call: "remove", ids });
      return Promise.resolve();
    },
    restore: (ids) => {
      asked.push({ call: "restore", ids });
      return Promise.resolve();
    },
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

describe("deleteSongs", () => {
  it("deletes at once, with an Undo that brings the songs back", async () => {
    const { asked, calls } = server();
    const before = songChanges.changed;
    let back = false;
    const songs = [
      { id: 1, title: "夜に駆ける" },
      { id: 2, title: "群青" },
    ];
    expect(await deleteSongs(songs, calls, () => (back = true))).toBe(true);
    expect(songChanges.changed).toBe(before + 1);
    const shown = toasts.list.at(-1);
    expect(shown?.text).toBe("Deleted 2 songs");
    expect(shown?.ms).toBe(8000);
    runUndo(shown);
    await settle();
    expect(asked).toEqual([
      { call: "remove", ids: [1, 2] },
      { call: "restore", ids: [1, 2] },
    ]);
    expect(back).toBe(true);
  });

  it("says why when the server says no, with nothing to undo", async () => {
    const { calls } = server({ remove: () => Promise.reject(new Error("no")) });
    expect(await deleteSongs([{ id: 1, title: "a" }], calls)).toBe(false);
    expect(toasts.list.at(-1)?.kind).toBe("error");
  });
});

describe("LibraryScreen.deleteSongs", () => {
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

  function screen(change: Partial<SongCalls> = {}) {
    const items = [song(1), song(2), song(3)];
    const fetch = () => Promise.resolve<ListPage<Summary>>({ items, total: 3, matched: 3, next: "" });
    const backend = server(change);
    return new LibraryScreen(undefined, "desktop", { fetch, ...backend.calls });
  }

  it("takes the songs out of the list at once, with the counts and the selection", async () => {
    const s = screen();
    await s.load();
    s.select(2);
    expect(await s.deleteSongs([song(2)])).toBe(true);
    expect(s.list.items.map((x) => x.id)).toEqual([1, 3]);
    expect(s.list.total).toBe(2);
    expect(s.selection.ids).toEqual([]);
    expect(toasts.list.at(-1)?.text).toBe("Deleted Song 2");
  });

  it("puts them back if the server says no", async () => {
    const s = screen({ remove: () => Promise.reject(new Error("no")) });
    await s.load();
    expect(await s.deleteSongs([song(1)])).toBe(false);
    expect(s.list.items.map((x) => x.id)).toEqual([1, 2, 3]);
    expect(s.list.total).toBe(3);
  });
});
