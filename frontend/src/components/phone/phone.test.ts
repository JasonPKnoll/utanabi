import { render } from "svelte/server";
import { afterEach, describe, expect, it } from "vitest";

import { nowPlaying } from "../../lib/nowPlaying.svelte";
import MiniPlayer from "./MiniPlayer.svelte";
import TabBar from "./TabBar.svelte";

const song = { songId: 3, title: "星の歌", artist: "Demo", player: "spotify" as const, playing: true, line: 4 };
const noop = () => undefined;

describe("TabBar", () => {
  afterEach(() => {
    nowPlaying.song = null;
  });

  it("links the three spaces, with labels, marking the current one", () => {
    const { body } = render(TabBar, { props: { route: { name: "pinned" } } });
    expect(body).toMatch(/<nav[^>]*aria-label="Main"/);
    const links = [...body.matchAll(/<a[^>]*href="([^"]+)"[^>]*>/g)].map((m) => m[0]);
    expect(links).toHaveLength(3);
    expect(links.map((a) => /href="([^"]+)"/.exec(a)?.[1])).toEqual(["#/", "#/learn", "#/settings"]);
    expect(links.map((a) => a.includes('aria-current="page"'))).toEqual([false, true, false]);
    for (const label of ["Library", "Learn", "You"]) {
      expect(body).toContain(label);
    }
  });

  it("marks no tab on a page under none", () => {
    expect(render(TabBar, { props: { route: { name: "missing" } } }).body).not.toContain("aria-current");
  });

  it("shows the mini player only while there's a song", () => {
    expect(render(TabBar, { props: { route: { name: "home" } } }).body).not.toContain("Now playing");
    nowPlaying.song = song;
    expect(render(TabBar, { props: { route: { name: "home" } } }).body).toContain("Now playing");
  });
});

describe("MiniPlayer", () => {
  it("opens the song at its line, with its title and artist, and pauses it while it plays", () => {
    const { body } = render(MiniPlayer, { props: { song, ontoggle: noop } });
    expect(body).toMatch(/<a[^>]*href="#\/song\/3\/line\/4"/);
    expect(body).toContain("星の歌");
    expect(body).toContain("Demo");
    expect(body).toMatch(/<button[^>]*aria-label="Pause"/);
  });

  it("plays a paused Spotify song", () => {
    const { body } = render(MiniPlayer, { props: { song: { ...song, playing: false }, ontoggle: noop } });
    expect(body).toMatch(/<button[^>]*aria-label="Play"/);
  });

  it("opens a YouTube song to play it, since its video plays only there", () => {
    const { body } = render(MiniPlayer, {
      props: { song: { ...song, player: "youtube", playing: false }, ontoggle: noop },
    });
    expect(body).not.toContain("<button");
    expect(body).toMatch(/<a[^>]*href="#\/song\/3\/line\/4"[^>]*aria-label="Play"/);
  });
});
