import { render } from "svelte/server";
import { describe, expect, it } from "vitest";

import { parseRoute } from "../lib/route";
import Sidebar from "./Sidebar.svelte";

const bare = (body: string) => body.replace(/<!--.*?-->/g, "");
const sidebar = (hash: string, props: { rail?: boolean; desktop?: boolean } = {}) =>
  bare(render(Sidebar, { props: { route: parseRoute(hash), ...props } }).body);

describe("Sidebar", () => {
  it("groups its places under Library and Learn, with Settings at the foot", () => {
    const body = sidebar("#/", { desktop: true });
    expect(body).toMatch(/<nav[^>]*aria-label="Main"/);
    expect(body).toMatch(
      /role="group" aria-labelledby="nav-library"[\s\S]*Songs[\s\S]*Favourites[\s\S]*Recently played[\s\S]*nav-learn[\s\S]*Today[\s\S]*Words[\s\S]*Pinned lines[\s\S]*Grammar guide[\s\S]*Kana chart/,
    );
    expect(body).toContain('href="#/favourites"');
    expect(body).toContain('href="#/recent"');
    expect(body).toMatch(/<a[^>]*href="#\/words"/);
    expect(body).toMatch(/Pinned lines[\s\S]*class="space[\s\S]*Settings/);
  });

  it("has a group of playlists under Library: all of them, then New playlist", () => {
    const body = sidebar("#/", { desktop: true });
    expect(body).toMatch(
      /nav-library[\s\S]*Recently played[\s\S]*role="group" aria-labelledby="nav-playlists"[\s\S]*All playlists[\s\S]*New playlist…[\s\S]*nav-learn/,
    );
    expect(body).toContain('href="#/playlists"');
    expect(sidebar("#/playlists", { desktop: true })).toMatch(/<a[^>]*href="#\/playlists"[^>]*aria-current="page"/);
    // On the rail it's the one Playlists icon.
    const rail = sidebar("#/song/5", { rail: true, desktop: true });
    expect(rail).toMatch(/<a[^>]*href="#\/playlists"[^>]*aria-label="Playlists"/);
    expect(rail).not.toContain("New playlist");
  });

  it("marks the place the screen belongs to, and only that one", () => {
    const body = sidebar("#/song/3", { desktop: true });
    expect(body.match(/aria-current="page"/g)).toHaveLength(1);
    expect(body).toMatch(/<a[^>]*href="#\/"[^>]*aria-current="page"/);
    expect(sidebar("#/admin")).toMatch(/<a[^>]*href="#\/settings"[^>]*aria-current="page"/);
  });

  it("lists a song's study screens in Learn while you're on one", () => {
    const body = sidebar("#/song/5/learn", { desktop: true });
    expect(body).toContain('href="#/song/5/study"');
    expect(body).toMatch(/<a[^>]*href="#\/song\/5\/learn"[^>]*aria-current="page"/);
    expect(body).toContain('href="#/song/5/quiz"');
    expect(sidebar("#/song/5", { desktop: true })).not.toContain('href="#/song/5/quiz"');
  });

  it("names each icon on the rail, with a tooltip for it on the desktop", () => {
    const body = sidebar("#/song/5", { rail: true, desktop: true });
    expect(body).toMatch(/<nav[^>]*class="sidebar[^"]*rail/);
    expect(body).toMatch(/<a[^>]*data-tooltip-trigger[^>]*aria-label="Songs"/);
    expect(body).toMatch(/<a[^>]*aria-label="Settings"/);
    // The group labels stay for screen readers.
    expect(body).toMatch(/class="label[^"]*visually-hidden"[^>]*>Library/);
  });

  it("opens the search palette from its search on the desktop, with the shortcut beside it", () => {
    const body = sidebar("#/", { desktop: true });
    expect(body).toMatch(/<button[^>]*type="button"[^>]*class="item[^"]*field[\s\S]*?Search or add songs/);
    expect(body).toMatch(/Search or add songs<\/span>\s*<kbd[^>]*>(⌘K|Ctrl\+K)<\/kbd>/);
    expect(body).not.toContain('href="#/search"');
  });

  it("goes to the search screen from its search on a phone", () => {
    expect(sidebar("#/song/5", { rail: true })).toMatch(/<a[^>]*href="#\/search"[^>]*aria-label="Search or add songs"/);
  });

  it("has no tooltips on the phone, whose wide window shows labels", () => {
    const body = sidebar("#/song/5", { rail: true });
    expect(body).not.toContain("data-tooltip-trigger");
    expect(body).toMatch(/<a[^>]*aria-label="Songs"/);
  });
});
