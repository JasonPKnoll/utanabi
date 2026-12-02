import { describe, expect, it } from "vitest";

import { expandedWidth, layout, watchLayout } from "./layout.svelte";

type Query = { matches: boolean; listener: (() => void) | null };

function fakeWindow(wide: boolean, fine: boolean) {
  const make = (matches: boolean): Query => ({ matches, listener: null });
  const queries: Record<string, Query> = {
    [`(min-width: ${expandedWidth}px)`]: make(wide),
    "(pointer: fine)": make(fine),
  };
  const win = {
    matchMedia: (q: string) => {
      const query = queries[q];
      if (!query) {
        throw new Error(`unexpected media query ${q}`);
      }
      return {
        get matches() {
          return query.matches;
        },
        addEventListener: (_: string, l: () => void) => (query.listener = l),
        removeEventListener: () => (query.listener = null),
      };
    },
  } as unknown as Window;
  const change = (q: string, matches: boolean) => {
    const query = queries[q];
    if (query) {
      query.matches = matches;
      query.listener?.();
    }
  };
  return {
    win,
    resize: (isWide: boolean) => change(`(min-width: ${expandedWidth}px)`, isWide),
    pointer: (isFine: boolean) => change("(pointer: fine)", isFine),
    listening: () => Object.values(queries).some((q) => q.listener !== null),
  };
}

function fakeRoot() {
  return { dataset: {} as Record<string, string> } as unknown as HTMLElement;
}

describe("watchLayout", () => {
  it("follows the window's width, and marks the page for CSS", () => {
    const root = fakeRoot();
    const w = fakeWindow(false, false);
    const stop = watchLayout(w.win, root);
    expect(layout.expanded).toBe(false);
    expect(root.dataset.layout).toBe("compact");
    w.resize(true);
    expect(layout.expanded).toBe(true);
    expect(root.dataset.layout).toBe("expanded");
    stop();
    expect(w.listening()).toBe(false);
  });

  it("picks the interface by the pointer, not the width", () => {
    const root = fakeRoot();
    const w = fakeWindow(true, false);
    const stop = watchLayout(w.win, root);
    expect(layout.interface).toBe("phone");
    expect(root.dataset.interface).toBe("phone");
    w.pointer(true);
    expect(layout.interface).toBe("desktop");
    expect(root.dataset.interface).toBe("desktop");
    w.resize(false);
    expect(layout.interface).toBe("desktop");
    stop();
  });
});
