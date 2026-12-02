import { render } from "svelte/server";
import { afterEach, describe, expect, it } from "vitest";

import { register, shortcuts } from "../../lib/shortcuts.svelte";
import ShortcutSheet from "./ShortcutSheet.svelte";

afterEach(() => {
  shortcuts.list = [];
});

describe("ShortcutSheet", () => {
  it("shows nothing until it's opened", () => {
    expect(render(ShortcutSheet).body).not.toContain("<dialog");
  });

  it("lists every registered shortcut under its group, with its keys", () => {
    register("search", "Mod+K", "Search songs", "General", () => {});
    register("play", "Space", "Play or pause", "Song", () => {});
    const { body } = render(ShortcutSheet, { props: { open: true } });
    expect(body).toMatch(/<dialog[^>]*class="shortcuts/);
    expect(body).toContain("Keyboard shortcuts");
    expect(body).toMatch(/<h3[^>]*>General<\/h3>[\s\S]*Search songs[\s\S]*<kbd[^>]*>(⌘K|Ctrl\+K)<\/kbd>/);
    expect(body).toMatch(/<h3[^>]*>Song<\/h3>[\s\S]*Play or pause[\s\S]*<kbd[^>]*>Space<\/kbd>/);
  });
});
