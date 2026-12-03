import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { PagedList, type ListPage, type ListRequest } from "./pagedList.svelte";

type Filters = { synced: boolean };

// A server that answers each read only when the test says so, and remembers what it was asked.
function server() {
  const calls: {
    req: ListRequest;
    filters: Filters;
    answer: (p: ListPage<string>) => void;
    fail: (err: unknown) => void;
    cancelled: boolean;
  }[] = [];
  const fetch = (req: ListRequest, filters: Filters) => {
    let answer: (p: ListPage<string>) => void = () => undefined;
    let fail: (err: unknown) => void = () => undefined;
    const p = new Promise<ListPage<string>>((resolve, reject) => {
      answer = resolve;
      fail = reject;
    }) as Promise<ListPage<string>> & { cancel: () => void };
    const call = { req, filters, answer, fail, cancelled: false };
    p.cancel = () => (call.cancelled = true);
    calls.push(call);
    return p;
  };
  const at = (i: number) => {
    const call = calls[i];
    if (!call) {
      throw new Error(`no read ${i}`);
    }
    return call;
  };
  return { calls, at, fetch };
}

const page = (items: string[], next = "", total = 10, matched = total): ListPage<string> => ({
  items,
  total,
  matched,
  next,
});

const settle = () => new Promise((resolve) => setTimeout(resolve, 0));

function list(s: ReturnType<typeof server>, wait = 0) {
  return new PagedList<string, Filters>({ fetch: s.fetch, sort: "added", filters: { synced: false }, wait });
}

describe("PagedList", () => {
  it("reads the first page, then the next, and stops at the end", async () => {
    const s = server();
    const l = list(s);
    const first = l.reload();
    expect(l.loading).toBe(true);
    expect(s.at(0).req).toEqual({ query: "", sort: "added", limit: 0, cursor: "" });
    s.at(0).answer(page(["a", "b"], "c1", 3));
    await first;
    expect(l.loading).toBe(false);
    expect(l.items).toEqual(["a", "b"]);
    expect(l.hasMore).toBe(true);

    const more = l.loadMore();
    expect(l.loadingMore).toBe(true);
    expect(s.at(1).req.cursor).toBe("c1");
    s.at(1).answer(page(["c"], "", 3));
    await more;
    expect(l.items).toEqual(["a", "b", "c"]);
    expect(l.loadingMore).toBe(false);
    expect(l.hasMore).toBe(false);

    await l.loadMore();
    expect(s.calls).toHaveLength(2);
  });

  it("hands on each page it takes, and not an older search's", async () => {
    const s = server();
    const taken: string[][] = [];
    const l = new PagedList<string, Filters>({
      fetch: s.fetch,
      sort: "added",
      filters: { synced: false },
      wait: 0,
      onPage: (p) => taken.push(p.items ?? []),
    });
    const stale = l.reload();
    const first = l.reload();
    s.at(1).answer(page(["a"], "c1"));
    s.at(0).answer(page(["old"]));
    await Promise.all([stale, first]);
    const more = l.loadMore();
    s.at(2).answer(page(["b"]));
    await more;
    expect(taken).toEqual([["a"], ["b"]]);
  });

  it("asks once when asked for more again while more is on its way", async () => {
    const s = server();
    const l = list(s);
    const first = l.reload();
    s.at(0).answer(page(["a"], "c1"));
    await first;

    const one = l.loadMore();
    const two = l.loadMore();
    expect(two).toBe(one);
    expect(s.calls).toHaveLength(2);
    s.at(1).answer(page(["b"], "c2"));
    await one;
    expect(l.items).toEqual(["a", "b"]);
  });

  it("reads no more before the first page is back", async () => {
    const s = server();
    const l = list(s);
    void l.reload();
    await l.loadMore();
    expect(s.calls).toHaveLength(1);
  });

  it("lets a newer search win over an older one answered late", async () => {
    vi.useFakeTimers();
    try {
      const s = server();
      const l = list(s, 200);
      l.search("夜");
      expect(l.loading).toBe(true);
      expect(s.calls).toHaveLength(0);
      vi.advanceTimersByTime(200);
      expect(s.at(0).req.query).toBe("夜");

      l.search("夜に");
      expect(s.at(0).cancelled).toBe(true);
      vi.advanceTimersByTime(200);
      expect(s.at(1).req.query).toBe("夜に");

      s.at(1).answer(page(["夜に駆ける"], "", 10, 1));
      s.at(0).answer(page(["夜の歌", "夜に駆ける"], "", 10, 2));
      await vi.runAllTimersAsync();
      expect(l.items).toEqual(["夜に駆ける"]);
      expect(l.matched).toBe(1);
      expect(l.loading).toBe(false);
    } finally {
      vi.useRealTimers();
    }
  });

  it("waits for a pause in typing before it searches", () => {
    vi.useFakeTimers();
    try {
      const s = server();
      const l = list(s, 200);
      l.search("y");
      vi.advanceTimersByTime(100);
      l.search("yo");
      vi.advanceTimersByTime(100);
      l.search("yoru");
      vi.advanceTimersByTime(200);
      expect(s.calls.map((c) => c.req.query)).toEqual(["yoru"]);
    } finally {
      vi.useRealTimers();
    }
  });

  it("drops a late page of the search before", async () => {
    const s = server();
    const l = list(s);
    const first = l.reload();
    s.at(0).answer(page(["a"], "c1"));
    await first;

    const more = l.loadMore();
    const sorted = l.setSort("title");
    expect(s.at(1).cancelled).toBe(true);
    expect(l.loadingMore).toBe(false);
    s.at(2).answer(page(["z"], ""));
    s.at(1).answer(page(["b"], "c2"));
    await Promise.all([more, sorted]);
    expect(l.items).toEqual(["z"]);
    expect(s.at(2).req.sort).toBe("title");
  });

  it("passes the filters, and says when the list is narrowed", async () => {
    const s = server();
    const l = list(s);
    expect(l.narrowed).toBe(false);
    void l.setFilters({ synced: true });
    expect(s.at(0).filters).toEqual({ synced: true });
    expect(l.narrowed).toBe(true);
  });

  it("says no results when nothing matches, and Clear resets the search and filters but not the sort", async () => {
    const s = server();
    const l = list(s);
    void l.setSort("title");
    l.query = "雨";
    void l.setFilters({ synced: true });
    s.at(1).answer(page([], "", 5, 0));
    await settle();
    expect(l.noResults).toBe(true);
    expect(l.empty).toBe(false);

    const cleared = l.clear();
    expect(s.at(2).req).toEqual({ query: "", sort: "title", limit: 0, cursor: "" });
    expect(s.at(2).filters).toEqual({ synced: false });
    expect(l.narrowed).toBe(false);
    s.at(2).answer(page(["a"], "", 5));
    await cleared;
    expect(l.noResults).toBe(false);
  });

  it("is empty, not without results, when the list has nothing at all", async () => {
    const s = server();
    const l = list(s);
    const first = l.reload();
    s.at(0).answer({ items: null, total: 0, matched: 0, next: "" });
    await first;
    expect(l.items).toEqual([]);
    expect(l.empty).toBe(true);
    expect(l.noResults).toBe(false);
  });

  describe("failures", () => {
    beforeEach(() => vi.spyOn(console, "error").mockImplementation(() => undefined));
    afterEach(() => vi.restoreAllMocks());

    it("keeps the rows read before, and tries again on the next ask", async () => {
      const s = server();
      const l = list(s);
      const first = l.reload();
      s.at(0).answer(page(["a"], "c1"));
      await first;

      const more = l.loadMore();
      s.at(1).fail(new Error("offline"));
      await more;
      expect(l.failure?.code).toBe("internal");
      expect(l.items).toEqual(["a"]);
      expect(l.loadingMore).toBe(false);

      const again = l.loadMore();
      expect(l.failure).toBeNull();
      expect(s.at(2).req.cursor).toBe("c1");
      s.at(2).answer(page(["b"], ""));
      await again;
      expect(l.items).toEqual(["a", "b"]);
    });

    it("drops nothing new after it stops", async () => {
      const s = server();
      const l = list(s);
      const first = l.reload();
      l.stop();
      expect(s.at(0).cancelled).toBe(true);
      s.at(0).answer(page(["a"]));
      await first;
      expect(l.items).toEqual([]);
      expect(l.loading).toBe(false);
    });
  });
});
