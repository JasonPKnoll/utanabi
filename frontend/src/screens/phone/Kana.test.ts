import { render } from "svelte/server";
import { describe, expect, it } from "vitest";

import Kana from "./Kana.svelte";

// The markup without Svelte's comments and scoped class names.
const bare = (body: string) => body.replace(/<!--.*?-->/g, "").replace(/ svelte-[a-z0-9]+/g, "");

describe("phone Kana chart", () => {
  it("shows the three charts in hiragana under a back to Learn, with the script switch", () => {
    const body = bare(render(Kana).body);
    expect(body).toMatch(/<a class="icon-button" href="#\/learn" aria-label="Back to Learn">/);
    expect(body).toMatch(/<h1>Kana chart<\/h1>/);
    expect(body).toMatch(/role="radiogroup" aria-label="Script"[\s\S]*Hiragana[\s\S]*Katakana/);
    expect(body).toMatch(/Basic sounds[\s\S]*Dakuten and handakuten[\s\S]*Combinations/);
    expect(body).toMatch(/aria-label="し, shi"/);
    expect(body).toMatch(/aria-label="きゃ, kya"/);
    expect(body).not.toContain("シ");
  });
});
