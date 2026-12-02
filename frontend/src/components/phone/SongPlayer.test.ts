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
    expect(body).toMatch(/<span class="label[^"]*">Reading<\/span>/);
    expect(body).toContain("Furigana · Lines");
    expect(body).toContain("Pin line");
    expect(body).toContain('aria-label="Previous line"');
    expect(body).toContain('aria-label="Play"');
    expect(body).toContain('aria-label="Next line"');
    expect(body).toContain("Line 1 of 12");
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
      playerName: "YouTube",
      canPlay: true,
      playing: true,
      panel: true,
      panelShown: false,
      pinned: true,
    });
    expect(body).toContain("1:31");
    expect(body).toContain("3:58");
    expect(body).toContain("Line 12 of 12 · YouTube");
    expect(body).toMatch(/aria-label="Next line"[^>]*disabled/);
    expect(body).toContain('aria-label="Pause"');
    expect(body).toMatch(
      /aria-label="Video and player"[^>]*aria-pressed="false"|aria-pressed="false"[^>]*aria-label="Video and player"/,
    );
    expect(body).toContain("Pinned");
  });
});
