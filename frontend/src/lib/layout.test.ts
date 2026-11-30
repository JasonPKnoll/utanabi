import { describe, expect, it } from "vitest";

import { expandedWidth, layout, watchLayout } from "./layout.svelte";

function fakeWindow(matches: boolean) {
  let listener: (() => void) | null = null;
  const query = {
    matches,
    addEventListener: (_: string, l: () => void) => (listener = l),
    removeEventListener: () => (listener = null),
  };
  return {
    win: { matchMedia: (q: string) => (q === `(min-width: ${expandedWidth}px)` ? query : null) } as unknown as Window,
    resize: (wide: boolean) => {
      query.matches = wide;
      listener?.();
    },
    listening: () => listener !== null,
  };
}

describe("watchLayout", () => {
  it("follows the window's width, and marks the page for CSS", () => {
    const root = { dataset: {} as Record<string, string> } as unknown as HTMLElement;
    const w = fakeWindow(false);
    const stop = watchLayout(w.win, root);
    expect(layout.expanded).toBe(false);
    expect(root.dataset.layout).toBe("compact");
    w.resize(true);
    expect(layout.expanded).toBe(true);
    expect(root.dataset.layout).toBe("expanded");
    stop();
    expect(w.listening()).toBe(false);
  });
});
