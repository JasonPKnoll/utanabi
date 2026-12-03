import { render } from "svelte/server";
import { describe, expect, it } from "vitest";

import Kana from "./Kana.svelte";

// The markup without Svelte's comments and scoped class names.
const bare = (body: string) => body.replace(/<!--.*?-->/g, "").replace(/ svelte-[a-z0-9]+/g, "");

describe("desktop Kana chart", () => {
  it("has the script switch in its toolbar, the charts, and a pane for the kana picked", () => {
    const body = bare(render(Kana).body);
    expect(body).toMatch(/<header class="toolbar"><h1[^>]*>Kana chart<\/h1>[\s\S]*aria-label="Script"/);
    expect(body).toMatch(/Basic sounds[\s\S]*Dakuten and handakuten[\s\S]*Combinations/);
    expect(body).toMatch(/aria-label="つ, tsu" aria-pressed="false"/);
    expect(body).toMatch(/<aside class="details" aria-label="Kana">[\s\S]*No kana selected/);
  });
});
