import { render } from "svelte/server";
import { describe, expect, it } from "vitest";

import SongPlayer from "./SongPlayer.svelte";

const noop = () => {};
const html = (props: Record<string, unknown>) =>
  render(SongPlayer, {
    props: {
      line: 0,
      lines: 12,
      summary: "Furigana · Lines",
      onreading: noop,
      onpin: noop,
      onplay: noop,
      onprev: noop,
      onnext: noop,
      ...props,
    } as never,
  }).body.replace(/<!--.*?-->/g, "");

describe("SongPlayer", () => {
  it("has the Reading button showing what's on, Pin line, and the transport", () => {
    const body = html({});
    expect(body).toContain('aria-label="Player"');
    expect(body).toContain('aria-label="Reading: Furigana, Lines"');
    expect(body).toMatch(/<span class="label[^"]*">Furigana<\/span>/);
    expect(body).toMatch(/<span class="summary[^"]*">Lines<\/span>/);
    expect(body).toContain("Pin line");
    expect(body).toContain('aria-label="Previous line"');
    expect(body).toContain('aria-label="Play"');
    expect(body).toContain('aria-label="Next line"');
    expect(body).not.toContain('role="slider"');
  });

  it("can't go back from the first line, or play without a player, or show a video there isn't", () => {
    const body = html({});
    expect(body).toMatch(/aria-label="Previous line"[^>]*disabled/);
    expect(body).toMatch(/aria-label="Play"[^>]*disabled/);
    expect(body).not.toContain("Video and player");
  });

  it("shows the time and the player while there's one", () => {
    const body = html({
      line: 11,
      elapsedMs: 91_000,
      durationMs: 238_000,
      canPlay: true,
      playing: true,
      panel: true,
      panelShown: false,
      pinned: true,
    });
    expect(body).toContain("1:31");
    expect(body).toContain("3:58");
    expect(body).toContain('role="slider"');
    expect(body).toContain('aria-valuetext="1:31 of 3:58, line 12 of 12"');
    expect(body).toMatch(/aria-label="Next line"[^>]*disabled/);
    expect(body).toContain('aria-label="Pause"');
    expect(body).toMatch(
      /aria-label="Video and player"[^>]*aria-pressed="false"|aria-pressed="false"[^>]*aria-label="Video and player"/,
    );
    expect(body).toMatch(/aria-label="Pin line"[^>]*aria-pressed="true"/);
  });

  it("shows how far along the song is, but can't seek without a player to move", () => {
    const body = html({ elapsedMs: 30_000, durationMs: 120_000, onseek: noop });
    expect(body).toContain('role="slider"');
    expect(body).toContain('aria-disabled="true"');
    expect(body).not.toContain('class="thumb"');
  });

  it("says English is off when only the Japanese is chosen", () => {
    expect(html({ summary: "Kana only" })).toMatch(/<span class="summary[^"]*">English off<\/span>/);
  });

  it("says what plays next, with Skip, only when the song has a list to go on with", () => {
    expect(html({})).not.toContain("Up next");
    const body = html({ upNext: "星の歌", onskip: noop });
    expect(body).toMatch(/<span class="next-label[^"]*">Up next<\/span>/);
    expect(body).toMatch(/<span class="next-title[^"]*">星の歌<\/span>/);
    expect(body).toMatch(/<button[^>]*aria-label="Skip to 星の歌"[^>]*>Skip<\/button>/);
  });

  it("asks for a tap on Play when the next song couldn't start by itself", () => {
    const body = html({ needsTap: true });
    expect(body).toContain("Tap Play to start this song");
    expect(body).not.toContain("Skip");
  });
});
