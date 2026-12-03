import { render } from "svelte/server";
import { afterEach, describe, expect, it } from "vitest";

import type { Point } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/grammar";
import { grammar } from "../../lib/grammar.svelte";
import DesktopGrammar from "./Grammar.svelte";

// The markup without Svelte's comments and scoped class names.
const bare = (body: string) => body.replace(/<!--.*?-->/g, "").replace(/ svelte-[a-z0-9]+/g, "");

const points: Point[] = [
  {
    id: "ga-subject",
    kind: "particle",
    pattern: "が",
    title: "Subject marker",
    meaning: "Marks the subject.",
    explanation: "が comes after the subject: 星が光る, the stars shine.",
    formation: "",
    standardId: "",
  },
  {
    id: "teiru",
    kind: "conjugation",
    pattern: "〜ている",
    title: "Ongoing action or state",
    meaning: "Is doing.",
    explanation: "With an action verb it's in progress.",
    formation: "The te form plus いる.",
    standardId: "",
  },
  {
    id: "teru",
    kind: "conjugation",
    pattern: "〜てる",
    title: "Ongoing action (spoken)",
    meaning: "Is doing, spoken.",
    explanation: "The い drops out.",
    formation: "",
    standardId: "teiru",
  },
];

afterEach(() => {
  grammar.points = null;
  grammar.reset();
});

describe("desktop Grammar guide", () => {
  it("lists the points beside the one selected, marked current", () => {
    grammar.points = points;
    const body = bare(render(DesktopGrammar, { props: { id: "teru" } }).body);
    expect(body).toMatch(/<h1[^>]*>Grammar guide<\/h1> <span class="count">3 points<\/span>/);
    expect(body).toMatch(/<nav class="list" aria-label="Grammar points">/);
    expect(body).toMatch(/href="#\/grammar\/teru" data-point="teru" aria-current="page"/);
    expect(body).toMatch(/<h2 class="point-title">Ongoing action \(spoken\)<\/h2>/);
    expect(body).toMatch(/Standard form[\s\S]*href="#\/grammar\/teiru"/);
  });

  it("asks for a point when none is selected", () => {
    grammar.points = points;
    const body = bare(render(DesktopGrammar).body);
    expect(body).toContain("Choose a grammar point");
    expect(body).not.toContain('aria-current="page"');
  });
});
