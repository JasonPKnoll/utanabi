import { describe, expect, it } from "vitest";

import type { About } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/app";
import { AboutScreen } from "./about.svelte";
import { placeholderAbout } from "./placeholders";

const about = { name: "Utanabi", version: "1.2.3", platform: "desktop", credits: [] } as unknown as About;

describe("AboutScreen", () => {
  it("shows stand-in credits while it loads, then the app's own", async () => {
    let answer: (a: About) => void = () => undefined;
    const screen = new AboutScreen(() => new Promise<About>((resolve) => (answer = resolve)));
    expect(screen.loading).toBe(true);
    expect(screen.shown).toBe(placeholderAbout);
    answer(about);
    await Promise.resolve();
    expect(screen.loading).toBe(false);
    expect(screen.shown.version).toBe("1.2.3");
  });

  it("keeps the failure to show", async () => {
    const screen = new AboutScreen(() => Promise.reject(new Error("no")));
    await Promise.resolve();
    await Promise.resolve();
    expect(screen.failure).not.toBeNull();
  });
});
