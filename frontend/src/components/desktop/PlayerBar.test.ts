import { render } from "svelte/server";
import { afterEach, describe, expect, it } from "vitest";

import { fromSongView, nowPlaying } from "../../lib/nowPlaying.svelte";
import PlayerBar from "./PlayerBar.svelte";

const bare = (body: string) => body.replace(/<!--.*?-->/g, "");
const song = { songId: 3, title: "星の歌", artist: "Demo", player: "spotify" as const, line: 4 };

afterEach(() => {
  nowPlaying.song = null;
  nowPlaying.dismissed = 0;
});

describe("PlayerBar", () => {
  it("shows nothing while nothing is loaded", () => {
    expect(bare(render(PlayerBar).body)).not.toContain('aria-label="Player"');
  });

  it("shows the song, pause, and a way back to it at its line", () => {
    fromSongView(song, true);
    const body = bare(render(PlayerBar).body);
    expect(body).toMatch(/<section[^>]*aria-label="Player"/);
    expect(body).toContain("星の歌");
    expect(body).toContain("Demo");
    expect(body).toContain("Playing on Spotify");
    expect(body).toMatch(/<button[^>]*aria-label="Pause"/);
    expect(body).toMatch(/<a[^>]*href="#\/song\/3\/line\/4"[^>]*>Open song<\/a>/);
    expect(body).toMatch(/<button[^>]*aria-label="Hide"/);
  });

  it("opens a YouTube song to play it, since its video plays only in the song view", () => {
    fromSongView({ ...song, player: "youtube" }, true);
    nowPlaying.song = nowPlaying.song && { ...nowPlaying.song, playing: false };
    const body = bare(render(PlayerBar).body);
    expect(body).toContain("Paused");
    expect(body).toMatch(/<a[^>]*href="#\/song\/3\/line\/4"[^>]*aria-label="Play in the song view"/);
    expect(body).not.toMatch(/<button[^>]*aria-label="Pause"/);
  });
});
