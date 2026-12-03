import { render } from "svelte/server";
import { afterEach, describe, expect, it, vi } from "vitest";

import { dismissToast, toast, toasts } from "../lib/toasts.svelte";
import ListRow from "./kit/ListRow.svelte";
import ToastList from "./ToastList.svelte";

const sources = import.meta.glob("/src/**/*.svelte", { query: "?raw", import: "default", eager: true }) as Record<
  string,
  string
>;

// Drawings, not icons: the Firework loader.
const drawings = ["/src/components/Firework.svelte"];

describe("icons", () => {
  it("are all Lucide, with no hand-drawn SVG outside the drawings", () => {
    expect(Object.keys(sources)).toContain("/src/screens/desktop/Song.svelte");
    const drawn = Object.entries(sources)
      .filter(([file, src]) => !drawings.includes(file) && src.includes("<svg"))
      .map(([file]) => file);
    expect(drawn).toEqual([]);
  });

  it("come one per import, never from the whole set", () => {
    for (const [file, src] of Object.entries(sources)) {
      for (const [, from] of src.matchAll(/from "(@lucide\/svelte[^"]*)"/g)) {
        expect(from, file).toMatch(/^@lucide\/svelte\/icons\/[a-z0-9-]+$/);
      }
    }
  });

  it("draw in the text colour with a 2px stroke, hidden from screen readers when the control names them", () => {
    const row = render(ListRow, { props: { label: "Account", href: "#/account" } }).body;
    const svg = row.match(/<svg[^>]*>/)?.[0] ?? "";
    expect(svg).toContain('stroke="currentColor"');
    expect(svg).toContain('stroke-width="2"');
    expect(svg).toContain('aria-hidden="true"');
    expect(svg).toContain("chevron");
  });
});

describe("ToastList", () => {
  afterEach(() => {
    for (const t of toasts.list) {
      dismissToast(t.id);
    }
    vi.useRealTimers();
  });

  it("marks each kind with its own icon, and the Dismiss button names its x", () => {
    vi.useFakeTimers();
    toast.success("Saved");
    toast.error("Offline");
    toast.info("Pinned");
    const body = render(ToastList).body;
    expect(body).toContain("lucide-circle-check");
    expect(body).toContain("lucide-circle-exclamation-point");
    expect(body).toContain("lucide-info");
    expect(body).toMatch(/aria-label="Dismiss"[^>]*>\s*(<!--[^>]*-->)?\s*<svg[^>]*lucide-x[^>]*aria-hidden="true"/);
  });
});
