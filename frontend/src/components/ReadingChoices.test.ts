import { render } from "svelte/server";
import { afterEach, describe, expect, it } from "vitest";

import ReadingChoices from "./ReadingChoices.svelte";
import { defaultReading, reading } from "../lib/reading.svelte";

const html = (props: Record<string, unknown> = {}) =>
  render(ReadingChoices, { props: props as never }).body.replace(/<!--.*?-->/g, "");

afterEach(() => {
  reading.value = { ...defaultReading };
});

describe("ReadingChoices", () => {
  it("offers Japanese and English as choices of three, then Romaji as a switch, off", () => {
    const body = html();
    expect(body).toContain('aria-label="Japanese"');
    expect(body).toContain('aria-label="English"');
    for (const label of ["Furigana", "Kanji only", "Kana only", "Off", "Lines", "Word by word"]) {
      expect(body).toContain(`>${label}</button>`);
    }
    expect(body).toMatch(/role="switch"[^>]*aria-checked="false"[^>]*aria-label="Romaji"/);
    expect(body.indexOf('aria-label="English"')).toBeLessThan(body.indexOf('aria-label="Romaji"'));
    // The style only once romaji is on.
    expect(body).not.toContain("Romaji style");
  });

  it("shows the sample line as the choices write it", () => {
    expect(html()).toContain("<ruby>夜<rt>よる</rt></ruby>");
    reading.value = { japanese: "kana", english: "lines", romaji: true, romajiStyle: "spelled" };
    const body = html();
    expect(body).not.toContain("<ruby>");
    expect(body).toContain("よる");
    expect(body).toContain("Stars shine in the night sky");
    expect(body).toContain("yoru no sora ni hoshi ga hikaru");
    expect(body).toContain('aria-label="Romaji style"');
  });

  it("puts each word's English under it, word by word", () => {
    reading.value = { ...defaultReading, english: "words" };
    const body = html();
    expect(body).toContain("(subject)");
    expect(body).not.toContain("Stars shine in the night sky");
  });

  it("leaves the sample out when asked", () => {
    expect(html({ preview: false })).not.toContain("Sample line");
  });
});
