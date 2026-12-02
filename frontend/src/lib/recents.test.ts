import { afterEach, describe, expect, it, vi } from "vitest";

import { cleanSearch, Recents, type RecentsCalls } from "./recents.svelte";
import { runToastAction, toasts } from "./toasts.svelte";

function calls(over: Partial<RecentsCalls> = {}): RecentsCalls & { added: string[] } {
  const added: string[] = [];
  return {
    added,
    Searches: () =>
      Promise.resolve([
        { query: "yoru", usedAt: 2 },
        { query: "matsuri", usedAt: 1 },
      ]),
    Songs: () => Promise.resolve([{ id: 3, title: "夜に駆ける", artist: "YOASOBI", openedAt: 1 }]),
    AddSearch: (q) => {
      added.push(q);
      return Promise.resolve();
    },
    ClearSearches: () => Promise.resolve(),
    ...over,
  };
}

afterEach(() => {
  toasts.list = [];
});

describe("cleanSearch", () => {
  it("keeps a search as the server does, trimmed, with its spaces collapsed", () => {
    expect(cleanSearch("  yoru \t ni  kakeru ")).toBe("yoru ni kakeru");
    expect(cleanSearch("   ")).toBe("");
  });
});

describe("Recents", () => {
  it("loads your recent searches and songs", async () => {
    const recents = new Recents(calls());
    expect(recents.loaded).toBe(false);
    await recents.load();
    expect(recents.loaded).toBe(true);
    expect(recents.searches.map((s) => s.query)).toEqual(["yoru", "matsuri"]);
    expect(recents.songs.map((s) => s.id)).toEqual([3]);
  });

  it("leaves a list that can't be had empty, and still shows the other", async () => {
    const recents = new Recents(calls({ Searches: () => Promise.reject(new Error("down")) }));
    await recents.load();
    expect(recents.searches).toEqual([]);
    expect(recents.songs).toHaveLength(1);
  });

  it("puts a search on top at once, once, and keeps it on the server", async () => {
    const c = calls();
    const recents = new Recents(c);
    await recents.load();
    recents.add(" matsuri ");
    expect(recents.searches.map((s) => s.query)).toEqual(["matsuri", "yoru"]);
    expect(c.added).toEqual(["matsuri"]);
    recents.add("  ");
    expect(c.added).toEqual(["matsuri"]);
  });

  it("clears your searches with Undo, which keeps them again in their order", async () => {
    const c = calls();
    const recents = new Recents(c);
    await recents.load();
    recents.clear();
    expect(recents.searches).toEqual([]);
    await vi.waitFor(() => expect(toasts.list).toHaveLength(1));
    const t = toasts.list[0];
    expect(t?.text).toBe("Recent searches cleared");
    if (t) {
      runToastAction(t);
    }
    expect(recents.searches.map((s) => s.query)).toEqual(["yoru", "matsuri"]);
    await vi.waitFor(() => expect(c.added).toEqual(["matsuri", "yoru"]));
  });

  it("puts your searches back, and says why, when clearing them fails", async () => {
    const recents = new Recents(calls({ ClearSearches: () => Promise.reject(new Error("down")) }));
    await recents.load();
    recents.clear();
    await vi.waitFor(() => expect(recents.searches).toHaveLength(2));
    expect(toasts.list[0]?.kind).toBe("error");
  });
});
