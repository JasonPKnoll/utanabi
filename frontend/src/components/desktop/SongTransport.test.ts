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
});
