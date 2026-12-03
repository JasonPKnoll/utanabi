import { render } from "svelte/server";
import { afterEach, describe, expect, it } from "vitest";

import type { Entry } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/lookup";
import { dictionary } from "../../lib/dictionary.svelte";
import PhoneDictionary from "./Dictionary.svelte";

// The markup without Svelte's comments and scoped class names.
const bare = (body: string) =>
  body
    .replace(/<!--.*?-->/g, "")
    .replace(/ class="svelte-[a-z0-9]+"/g, "")
    .replace(/ svelte-[a-z0-9]+/g, "");

const installed = { installed: true, words: 219127, attribution: "Word meanings come from JMdict." };

const ni: Entry = {
  installed: true,
  entryId: 2028990,
  word: "に",
  reading: "に",
  romaji: "ni",
  romajiMacrons: "ni",
  common: true,
  spellings: [],
  readings: [{ text: "に", readings: [], common: true, notes: [] }],
  senses: [
    { index: 0, glosses: ["at", "in", "on"], partsOfSpeech: ["particle"], notes: [] },
    { index: 1, glosses: ["to", "towards"], partsOfSpeech: ["particle"], notes: [] },
  ],
  grammar: [{ id: "ni-place", title: "Place of being", pattern: "に", meaning: "Where something is." }],
  attribution: "Word meanings come from JMdict.",
};

afterEach(() => {
  dictionary.status = null;
  dictionary.entry = null;
  dictionary.reset();
});

describe("phone Dictionary", () => {
  it("asks what to look up, under a back to Learn, with the dictionary's size and credit", () => {
    dictionary.status = installed;
    const body = bare(render(PhoneDictionary).body);
    expect(body).toMatch(/<a class="icon-button" href="#\/learn" aria-label="Back to Learn">/);
    expect(body).toMatch(/<h1>Dictionary<\/h1> <p>219,127 words<\/p>/);
    expect(body).toContain('placeholder="Look up: 空, sora, or “sky”"');
    expect(body).toContain("Look up any word");
    expect(body).toContain("Word meanings come from JMdict.");
    expect(body).toMatch(/href="#\/about">Sources<\/a>/);
  });

  it("lists the words found, each opening its page", () => {
    dictionary.status = installed;
    dictionary.results.query = "sora";
    dictionary.results.show({
      items: [{ entryId: 1245290, word: "空", reading: "そら", common: true, meaning: "sky; the air" }],
      total: 219127,
      matched: 74,
      next: "more",
    });
    const body = bare(render(PhoneDictionary).body);
    expect(body).toMatch(/<h2 class="label" aria-live="polite">74 words<\/h2>/);
    expect(body).toMatch(/<a class="result" href="#\/dictionary\/1245290">[\s\S]*空[\s\S]*そら[\s\S]*sky; the air/);
  });

  it("says when nothing matches, with Clear", () => {
    dictionary.status = installed;
    dictionary.results.query = "zzz";
    dictionary.results.show({ items: [], total: 219127, matched: 0, next: "" });
    const body = bare(render(PhoneDictionary).body);
    expect(body).toContain("No results");
    expect(body).toContain("Nothing matches “zzz”.");
  });

  it("says when the dictionary isn't installed, with no search", () => {
    dictionary.status = { installed: false, words: 0, attribution: "" };
    const body = bare(render(PhoneDictionary).body);
    expect(body).toContain("The dictionary isn't installed");
    expect(body).not.toContain('type="search"');
  });

  it("shows a word's page under a back to the results: its grammar, meanings, and your songs' lines to come", () => {
    dictionary.status = installed;
    dictionary.entry = ni;
    const body = bare(render(PhoneDictionary, { props: { id: 2028990 } }).body);
    expect(body).toMatch(/href="#\/dictionary" aria-label="Back to Dictionary"/);
    expect(body).toMatch(/<h2 id="dictionary-word" lang="ja">に<\/h2>/);
    expect(body).toMatch(/<h3>Grammar<\/h3>[\s\S]*href="#\/grammar\/ni-place"[\s\S]*Place of being/);
    expect(body).toMatch(/<h3>Meanings<\/h3>[\s\S]*at; in; on[\s\S]*to; towards/);
    expect(body).not.toContain("Spellings and readings");
    expect(body).toContain("In your songs");
    expect(body).toContain("Word meanings come from JMdict.");
  });
});
