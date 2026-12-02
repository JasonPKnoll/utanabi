import { render } from "svelte/server";
import { describe, expect, it } from "vitest";

import Pinned from "./Pinned.svelte";

const bare = (body: string) => body.replace(/<!--.*?-->/g, "");
const pinned = (desktop: boolean) => bare(render(Pinned, { props: { desktop } }).body);

describe("Pinned", () => {
  it("is in Learn on the desktop, under a breadcrumb", () => {
    const body = pinned(true);
    expect(body).toMatch(
      /<nav[^>]*aria-label="Breadcrumb"[\s\S]*<a href="#\/learn"[^>]*>Learn<\/a>[\s\S]*aria-current="page"[^>]*><h1[^>]*>Pinned lines<\/h1>/,
    );
    expect(body).not.toContain("Back to Learn");
    expect(body).not.toContain('class="topbar"');
  });

  it("goes back to Learn on the phone", () => {
    const body = pinned(false);
    expect(body).toMatch(/<a class="icon-button" href="#\/learn" aria-label="Back to Learn"/);
    expect(body).toMatch(/<h1>Pinned lines<\/h1>/);
    expect(body).not.toContain("Breadcrumb");
  });

  it("never leads back to the library from its top bar", () => {
    expect(pinned(false)).not.toContain('aria-label="Back to your songs"');
    expect(pinned(true)).not.toContain('href="#/"');
  });
});
