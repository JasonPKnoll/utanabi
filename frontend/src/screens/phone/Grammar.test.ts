import { render } from "svelte/server";
import { afterEach, describe, expect, it } from "vitest";

import type { Point } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/grammar";
import { grammar } from "../../lib/grammar.svelte";
import PhoneGrammar from "./Grammar.svelte";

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

describe("phone Grammar guide", () => {
  it("lists every point in its group, each opening its page, under a back to Learn", () => {
    grammar.points = points;
    const body = bare(render(PhoneGrammar).body);
    expect(body).toMatch(/<a class="icon-button" href="#\/learn" aria-label="Back to Learn">/);
    expect(body).toMatch(/<h1>Grammar guide<\/h1> <p>3 points<\/p>/);
    expect(body).toMatch(/Particles <span class="of">· 1<\/span>[\s\S]*Conjugations <span class="of">· 2<\/span>/);
    expect(body).toMatch(/<a class="row" href="#\/grammar\/ga-subject">[\s\S]*が[\s\S]*Subject marker/);
    expect(body).not.toContain("Patterns");
  });

  it("says when nothing matches the search, with Clear", () => {
    grammar.points = points;
    grammar.query = "zzz";
    const body = bare(render(PhoneGrammar).body);
    expect(body).toContain("No results");
    expect(body).toContain("Clear");
  });

  it("draws a skeleton while the list first loads", () => {
    const body = bare(render(PhoneGrammar).body);
    expect(body).toContain("Loading the grammar guide");
    expect(body).toMatch(/class="group skeleton-wait"/);
  });

  it("shows a point under a back to the guide, with its other forms and your songs' lines to come", () => {
    grammar.points = points;
    const body = bare(render(PhoneGrammar, { props: { id: "teiru" } }).body);
    expect(body).toMatch(/href="#\/grammar" aria-label="Back to Grammar guide"/);
    expect(body).toMatch(/<h1>Ongoing action or state<\/h1>/);
    expect(body).toMatch(/class="pattern selectable" lang="ja">〜ている</);
    expect(body).toContain("How it's formed");
    expect(body).toMatch(/Other forms[\s\S]*href="#\/grammar\/teru"/);
    expect(body).toMatch(/In your songs[\s\S]*Finding it in your songs/);
  });

  it("says when a point isn't in the list", () => {
    grammar.points = points;
    const body = bare(render(PhoneGrammar, { props: { id: "gone" } }).body);
    expect(body).toContain("No such grammar point");
    expect(body).toMatch(/href="#\/grammar">See every grammar point/);
  });
});
