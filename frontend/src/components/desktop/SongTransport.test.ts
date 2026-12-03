import { render } from "svelte/server";
import { describe, expect, it } from "vitest";

import SongTransport from "./SongTransport.svelte";

const bare = (body: string) => body.replace(/<!--.*?-->/g, "");
const none = () => {};
const base = { title: "星の歌", line: 2, lines: 10, onplay: none, onprev: none, onnext: none };

describe("SongTransport", () => {
  it("says what plays and where you are, with how far through the song", () => {
    const body = bare(
      render(SongTransport, {
        props: { ...base, playerName: "YouTube", elapsedMs: 91_000, durationMs: 238_000, canPlay: true },
      }).body,
    );
    expect(body).toMatch(/<footer[^>]*aria-label="Player"/);
    expect(body).toContain("星の歌");
    expect(body).toContain("YouTube · Line 3 of 10");
    expect(body).toContain("1:31");
    expect(body).toContain("3:58");
    expect(body).toMatch(/class="fill[^"]*"[^>]*style="width: 38\.\d+%/);
    expect(body).toMatch(/<button[^>]*class="play[^"]*"[^>]*aria-label="Play"/);
    expect(body).not.toMatch(/class="play[^"]*"[^>]*disabled/);
  });

  it("has play off without a player, and no previous line on the first", () => {
    const body = bare(render(SongTransport, { props: { ...base, line: 0 } }).body);
    expect(body).toContain("Line 1 of 10");
    expect(body).toMatch(/<button[^>]*class="play[^"]*"[^>]*disabled/);
    expect(body).toMatch(/<button[^>]*aria-label="Previous line"[^>]*disabled|disabled[^>]*aria-label="Previous line"/);
    expect(body).not.toContain('class="fill');
  });

  it("says Pause while it plays", () => {
    const body = bare(render(SongTransport, { props: { ...base, canPlay: true, playing: true } }).body);
    expect(body).toMatch(/<button[^>]*aria-label="Pause"/);
  });

  it("shows Up next with the songs either side only for a song opened from a list", () => {
    expect(bare(render(SongTransport, { props: base }).body)).not.toContain("Up next");
    const body = bare(render(SongTransport, { props: { ...base, upNext: "次の歌", onsong: none } }).body);
    expect(body).toContain("Up next");
    expect(body).toContain("次の歌");
    expect(body).toMatch(/aria-label="Next song: 次の歌"/);
    expect(body).toMatch(/<button[^>]*disabled[^>]*aria-label="Previous song"|aria-label="Previous song"[^>]*disabled/);
  });

  it("says Nothing after this on the list's last song, and asks for Play when autoplay couldn't start", () => {
    const body = bare(
      render(SongTransport, { props: { ...base, previousSong: "前の歌", needsTap: true, playerName: "YouTube" } }).body,
    );
    expect(body).toContain("Nothing after this");
    expect(body).toMatch(/aria-label="Previous song: 前の歌"/);
    expect(body).toContain("YouTube · Press Play to start");
  });
});
