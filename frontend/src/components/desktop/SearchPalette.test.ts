import { render } from "svelte/server";
import { afterEach, describe, expect, it } from "vitest";

import { palette } from "../../lib/palette.svelte";
import SearchPalette from "./SearchPalette.svelte";

afterEach(() => {
  palette.open = false;
});

describe("SearchPalette", () => {
  it("shows nothing until it's opened", () => {
    expect(render(SearchPalette).body).not.toContain("<dialog");
  });

  it("is a dialog with a field over one list of options, the arrows' option named for screen readers", () => {
    palette.open = true;
    const { body } = render(SearchPalette);
    expect(body).toMatch(/<dialog[^>]*class="palette[^"]*"[^>]*aria-label="Search or add songs"/);
    expect(body).toMatch(/<input[^>]*role="combobox"[^>]*aria-controls="[^"]+-list"/);
    expect(body).toMatch(/<input[^>]*aria-activedescendant="[^"]+-online"/);
    expect(body).toMatch(/role="listbox"[\s\S]*role="option"[^>]*aria-selected="true"[\s\S]*Search online/);
    expect(body).toMatch(
      /role="option"[^>]*aria-selected="false"[\s\S]*Add your own lyrics[\s\S]*When a song can't be found/,
    );
    expect(body).toContain("Esc</kbd> to close");
  });
});
