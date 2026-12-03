import { render } from "svelte/server";
import { describe, expect, it } from "vitest";

import Review from "./Review.svelte";

const bare = (body: string) => body.replace(/<!--.*?-->/g, "").replace(/ svelte-[a-z0-9]+/g, "");
const review = (desktop: boolean) => bare(render(Review, { props: { desktop } }).body);

describe("Review", () => {
  it("is in Learn on the desktop, under a breadcrumb", () => {
    const body = review(true);
    expect(body).toMatch(
      /<nav[^>]*aria-label="Breadcrumb"[\s\S]*<a href="#\/learn"[^>]*>Learn<\/a>[\s\S]*aria-current="page"[^>]*><h1[^>]*>Today's review<\/h1>/,
    );
    expect(body).not.toContain('class="topbar"');
  });

  it("goes back to Learn on the phone", () => {
    const body = review(false);
    expect(body).toMatch(/<a class="icon-button" href="#\/learn" aria-label="Back to Learn"/);
    expect(body).toMatch(/<h1>Today's review<\/h1>/);
  });

  it("says it's loading until the cards come", () => {
    expect(review(false)).toContain("Loading today's review");
  });
});
