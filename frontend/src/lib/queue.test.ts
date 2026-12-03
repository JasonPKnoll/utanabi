import { describe, expect, it, vi } from "vitest";

import type { Filters, Song, Summary } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import type { ListPage, ListRequest } from "./pagedList.svelte";
import { loadAutoplay, playNext, Queue, saveAutoplay, type QueueFrom } from "./queue.svelte";
import { songFilters } from "./songList";

function summary(id: number): Summary {
  return { id, title: `Song ${id}`, artist: "Artist" } as Summary;
}

function from(ids: number[], next = "", fetch?: QueueFrom["fetch"]): QueueFrom {
  return {
    name: "Favourites",
    query: " 夜 ",
    sort: "title",
    filters: songFilters({ favourites: true }),
    items: ids.map(summary),
    next,
    fetch,
  };
}

const nowhere = () => {};
const flush = () => new Promise((resolve) => setTimeout(resolve, 0));

describe("Queue", () => {
  it("is the list a song was opened from, at that song", () => {
    const q = new Queue();
    q.start(from([1, 2, 3]), 2);
    q.opened(2);
    expect(q.active).toBe(true);
    expect(q.name).toBe("Favourites");
    expect(q.previous?.id).toBe(1);
    expect(q.next?.id).toBe(3);
  });

  it("has nothing either side at the ends of the list", () => {
    const q = new Queue();
    q.start(from([1, 2]), 1);
    q.opened(1);
    expect(q.previous).toBeNull();
    q.go(1, false, nowhere);
    q.opened(2);
    expect(q.next).toBeNull();
    expect(q.go(1, true, nowhere)).toBe(false);
  });

  it("ends when another song opens, one not from the list", () => {
    const q = new Queue();
    q.start(from([1, 2, 3]), 1);
    q.opened(1);
    q.opened(3);
    expect(q.active).toBe(false);
    expect(q.next).toBeNull();
  });

  it("keeps going when the song it's on opens again, as back from its study screen", () => {
    const q = new Queue();
    q.start(from([1, 2, 3]), 2);
    q.opened(2);
    q.opened(2);
    expect(q.next?.id).toBe(3);
  });

  it("has no queue for a song the list didn't have", () => {
    const q = new Queue();
    q.start(from([1, 2]), 9);
    q.opened(9);
    expect(q.active).toBe(false);
  });

  it("opens the next song, and plays it only when asked to", () => {
    const q = new Queue();
    const went: string[] = [];
    q.start(from([4, 5, 6]), 4);
    q.opened(4);
    expect(q.go(1, true, (h) => went.push(h))).toBe(true);
    expect(went).toEqual(["#/song/5"]);
    q.opened(5);
    expect(q.takeAutoplay(5)).toBe(true);
    expect(q.takeAutoplay(5)).toBe(false);
    q.go(-1, false, (h) => went.push(h));
    q.opened(4);
    expect(went).toEqual(["#/song/5", "#/song/4"]);
    expect(q.takeAutoplay(4)).toBe(false);
    expect(q.next?.id).toBe(5);
  });

  it("reads the list's next page with the same request and its cursor as it nears the end", async () => {
    const asked: { req: ListRequest; filters: Filters }[] = [];
    const fetch = (req: ListRequest, filters: Filters): Promise<ListPage<Summary>> => {
      asked.push({ req, filters });
      return Promise.resolve({ items: [summary(3), summary(4)], total: 4, matched: 4, next: "" });
    };
    const q = new Queue();
    q.start(from([1, 2], "cursor-2", fetch), 1);
    q.opened(1);
    await q.more();
    expect(asked).toEqual([
      {
        req: { query: "夜", sort: "title", limit: 0, cursor: "cursor-2" },
        filters: songFilters({ favourites: true }),
      },
    ]);
    expect(q.songs.map((s) => s.id)).toEqual([1, 2, 3, 4]);
    await q.more();
    expect(asked).toHaveLength(1);
  });

  it("leaves out a song it already has, when the list moved under it", async () => {
    const fetch = () => Promise.resolve({ items: [summary(2), summary(3)], total: 3, matched: 3, next: "" });
    const q = new Queue();
    q.start(from([1, 2], "c", fetch), 2);
    q.opened(2);
    await q.more();
    expect(q.songs.map((s) => s.id)).toEqual([1, 2, 3]);
    expect(q.next?.id).toBe(3);
  });

  it("reads the next song ahead, for it to open at once, and hands it over once", async () => {
    const get = vi.fn((id: number) => Promise.resolve({ id, title: `Song ${id}` } as Song));
    const q = new Queue(get);
    q.start(from([1, 2]), 1);
    q.opened(1);
    q.readAhead();
    q.readAhead();
    await flush();
    expect(get).toHaveBeenCalledTimes(1);
    expect(q.takeAhead(3)).toBeNull();
    q.readAhead();
    await flush();
    expect(q.takeAhead(2)?.id).toBe(2);
    expect(q.takeAhead(2)).toBeNull();
  });
});

describe("playNext", () => {
  it("opens the next song, playing, when autoplay is on", () => {
    const q = new Queue();
    q.start(from([1, 2]), 1);
    q.opened(1);
    const go = vi.spyOn(q, "go").mockReturnValue(true);
    expect(playNext(q, true)).toBe(true);
    expect(go).toHaveBeenCalledWith(1, true);
  });

  it("does nothing when autoplay is off", () => {
    const q = new Queue();
    q.start(from([1, 2]), 1);
    q.opened(1);
    const go = vi.spyOn(q, "go");
    expect(playNext(q, false)).toBe(false);
    expect(go).not.toHaveBeenCalled();
  });

  it("does nothing without a queue", () => {
    expect(playNext(new Queue(), true)).toBe(false);
  });
});

describe("autoplay", () => {
  function memory(): Pick<Storage, "getItem" | "setItem"> {
    const kept: Record<string, string> = {};
    return { getItem: (k) => kept[k] ?? null, setItem: (k, v) => void (kept[k] = v) };
  }

  it("is on until switched off, and remembered", () => {
    const store = memory();
    expect(loadAutoplay(() => store)).toBe(true);
    expect(saveAutoplay(false, () => store)).toBe(true);
    expect(loadAutoplay(() => store)).toBe(false);
    saveAutoplay(true, () => store);
    expect(loadAutoplay(() => store)).toBe(true);
  });

  it("stays on when storage refuses", () => {
    const refusing = () => {
      throw new Error("no storage");
    };
    expect(loadAutoplay(refusing)).toBe(true);
    expect(saveAutoplay(false, refusing)).toBe(false);
  });
});
