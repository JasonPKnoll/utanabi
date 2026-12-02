import { describe, expect, it } from "vitest";

import css from "../app.css?raw";

// The custom properties a rule block sets, by name.
function block(selector: string): Map<string, string> {
  const start = css.indexOf(`${selector} {`);
  expect(start, selector).toBeGreaterThanOrEqual(0);
  const body = css.slice(css.indexOf("{", start) + 1, css.indexOf("}", start));
  const tokens = new Map<string, string>();
  for (const [, name, value] of body.matchAll(/(--[a-z0-9-]+):\s*([^;]+);/g)) {
    tokens.set(name ?? "", (value ?? "").trim());
  }
  return tokens;
}

describe("app.css tokens", () => {
  const root = block(":root");
  const desktop = block(':root[data-interface="desktop"]');

  it("spaces on the 4px scale, and only those", () => {
    const spaces = [...root].filter(([name]) => name.startsWith("--space-")).map(([, value]) => value);
    expect(spaces).toEqual(["4px", "8px", "12px", "16px", "24px", "32px", "48px", "64px"]);
  });

  it("has every type and corner token for the phone, and the desktop's denser ones", () => {
    for (const name of ["display", "title", "body", "small", "label"]) {
      expect(root.get(`--text-${name}`), name).toMatch(/^\d+px$/);
      expect(desktop.get(`--text-${name}`), name).toMatch(/^\d+px$/);
      expect(parseInt(desktop.get(`--text-${name}`) ?? "")).toBeLessThanOrEqual(
        parseInt(root.get(`--text-${name}`) ?? ""),
      );
    }
    expect(root.get("--text-body")).toBe("16px");
    for (const name of ["control", "card", "sheet", "pill"]) {
      expect(root.get(`--radius-${name}`), name).toMatch(/^\d+px$/);
    }
  });

  it("draws hairlines from the text colour, so every palette has them in both modes", () => {
    expect(root.get("--hairline")).toMatch(/^color-mix\(in srgb, var\(--fg\) \d+%, transparent\)$/);
    expect(root.get("--hairline-strong")).toMatch(/^color-mix\(in srgb, var\(--fg\) \d+%, transparent\)$/);
  });

  it("turns motion off with reduced motion", () => {
    const reduced = css.slice(css.indexOf("@media (prefers-reduced-motion: reduce)"));
    expect(reduced).toMatch(/--duration-quick: 0ms;[\s\S]*--duration-panel: 0ms;/);
  });
});
