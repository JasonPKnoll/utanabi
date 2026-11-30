import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { liveSearch, typingPauseMs, worthSearching } from "./liveSearch";

// A search that answers when told to, and records whether it was cancelled.
function deferred(query: string) {
  let resolve!: (v: string) => void;
  let reject!: (e: unknown) => void;
  const p = new Promise<string>((res, rej) => {
    resolve = res;
    reject = rej;
  }) as Promise<string> & { cancel: () => void; cancelled: boolean; query: string };
  p.cancelled = false;
  p.query = query;
  p.cancel = () => {
    p.cancelled = true;
    reject(new Error("cancelled"));
  };
  return { p, resolve: (v: string) => resolve(v), reject };
}

function setup() {
  const runs: ReturnType<typeof deferred>[] = [];
  const events: string[] = [];
  const s = liveSearch<string>({
    run: (q) => {
      const d = deferred(q);
      runs.push(d);
      return d.p;
    },
    onbusy: (b) => events.push(b ? "busy" : "idle"),
    onresult: (q, r) => events.push(`result ${q}: ${r}`),
    onerror: () => events.push("error"),
    onclear: () => events.push("clear"),
  });
  return { s, runs, events };
}

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  vi.useRealTimers();
});

describe("worthSearching", () => {
  it.each([
    ["", false],
    ["  ", false],
    ["a", false],
    ["ad", true],
    ["花", true],
    [" 花 ", true],
  ])("%j: %s", (q, want) => {
    expect(worthSearching(q)).toBe(want);
  });
});

describe("liveSearch", () => {
  it("waits for a pause in typing, then searches once, for the last query", async () => {
    const { s, runs, events } = setup();
    s.type("ad");
    vi.advanceTimersByTime(typingPauseMs - 100);
    s.type("ado");
    vi.advanceTimersByTime(typingPauseMs - 100);
    s.type("ado u");
    expect(runs).toHaveLength(0);
    vi.advanceTimersByTime(typingPauseMs);
    expect(runs.map((r) => r.p.query)).toEqual(["ado u"]);
    runs[0]?.resolve("3 songs");
    await vi.runAllTimersAsync();
    expect(events).toEqual(["busy", "result ado u: 3 songs", "idle"]);
  });

  it("cancels a search under way when a newer one starts, and never shows the older answer", async () => {
    const { s, runs, events } = setup();
    s.type("ado");
    vi.advanceTimersByTime(typingPauseMs);
    s.type("ado usseewa");
    vi.advanceTimersByTime(typingPauseMs);
    expect(runs[0]?.p.cancelled).toBe(true);
    runs[1]?.resolve("1 song");
    await vi.runAllTimersAsync();
    expect(events.filter((e) => e.startsWith("result"))).toEqual(["result ado usseewa: 1 song"]);
    expect(events).not.toContain("error");
  });

  it("ignores an old answer that comes after a newer one", async () => {
    const { s, runs, events } = setup();
    s.now("ado");
    // A run whose cancel does nothing, as a call already on the wire might.
    const first = runs[0];
    if (first) first.p.cancel = () => {};
    s.now("yoasobi");
    runs[1]?.resolve("new");
    first?.resolve("old");
    await vi.runAllTimersAsync();
    expect(events.filter((e) => e.startsWith("result"))).toEqual(["result yoasobi: new"]);
  });

  it("clears what's shown, and searches nothing, when the query gets too short", async () => {
    const { s, runs, events } = setup();
    s.type("ad");
    vi.advanceTimersByTime(typingPauseMs);
    s.type("a");
    vi.advanceTimersByTime(typingPauseMs * 2);
    expect(runs).toHaveLength(1);
    expect(runs[0]?.p.cancelled).toBe(true);
    await vi.runAllTimersAsync();
    expect(events).toEqual(["busy", "idle", "clear"]);
  });

  it("searches at once for Enter, even a short query, so the server can say what's missing", () => {
    const { s, runs } = setup();
    s.type("ad");
    s.now("");
    expect(runs.map((r) => r.p.query)).toEqual([""]);
    vi.advanceTimersByTime(typingPauseMs * 2);
    expect(runs).toHaveLength(1);
  });

  it("reports a failure of the newest search", async () => {
    const { s, runs, events } = setup();
    s.now("ado");
    runs[0]?.reject(new Error("down"));
    await vi.runAllTimersAsync();
    expect(events).toEqual(["busy", "error", "idle"]);
  });

  it("says nothing after it's stopped", async () => {
    const { s, runs, events } = setup();
    s.type("ado");
    vi.advanceTimersByTime(typingPauseMs);
    s.stop();
    runs[0]?.resolve("late");
    await vi.runAllTimersAsync();
    s.type("ado again");
    vi.advanceTimersByTime(typingPauseMs);
    expect(runs).toHaveLength(1);
    expect(events).toEqual(["busy"]);
  });
});
