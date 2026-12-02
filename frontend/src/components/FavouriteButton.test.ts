import { render } from "svelte/server";
import { describe, expect, it } from "vitest";

import FavouriteButton from "./FavouriteButton.svelte";

const html = (props: Record<string, unknown>) =>
  render(FavouriteButton, { props: { onclick: () => {}, ...props } as never }).body.replace(/<!--.*?-->/g, "");

describe("FavouriteButton", () => {
  it("is a toggle named for its song, pressed when the song is a favourite", () => {
    const off = html({ on: false, title: "夜に駆ける" });
    expect(off).toContain('aria-pressed="false"');
    expect(off).toContain('aria-label="Favourite: 夜に駆ける"');
    expect(off).toContain("lucide-heart");
    expect(off).toContain('fill="none"');

    const on = html({ on: true, title: "夜に駆ける" });
    expect(on).toContain('aria-pressed="true"');
    expect(on).toContain('fill="currentColor"');
  });

  it("says Favourite beside the heart when labelled, instead of an aria-label", () => {
    const body = html({ on: false, labelled: true, look: "bar" });
    expect(body).toContain("<span>Favourite</span>");
    expect(body).not.toContain("aria-label=");
  });

  it("has a tooltip trigger on the desktop", () => {
    const body = html({ on: false, desktop: true, title: "群青" });
    expect(body).toContain("data-tooltip-trigger");
    expect(body).toContain('aria-pressed="false"');
  });
});
