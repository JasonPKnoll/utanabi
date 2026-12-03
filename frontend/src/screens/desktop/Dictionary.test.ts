import { render } from "svelte/server";
import { afterEach, describe, expect, it } from "vitest";

import type { Entry } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/lookup";
import { dictionary } from "../../lib/dictionary.svelte";
import DesktopDictionary from "./Dictionary.svelte";

// The markup without Svelte's comments and scoped class names.
const bare = (body: string) =>
  body
    .replace(/<!--.*?-->/g, "")
    .replace(/ class="svelte-[a-z0-9]+"/g, "")
    .replace(/ svelte-[a-z0-9]+/g, "");

const installed = { installed: true, words: 219127, attribution: "Word meanings come from JMdict." };

const sora: Entry = {
  installed: true,
  entryId: 1245290,
  word: "空",
  reading: "そら",
  romaji: "sora",
  romajiMacrons: "sora",
  common: true,
  spellings: [
    { text: "空", readings: ["そら"], common: true, notes: [] },
    { text: "宙", readings: ["そら"], common: false, notes: ["rarely used kanji form"] },
  ],
  readings: [{ text: "そら", readings: [], common: true, notes: [] }],
  senses: [{ index: 0, glosses: ["sky", "the air"], partsOfSpeech: ["noun"], notes: [] }],
  grammar: [],
  attribution: "Word meanings come from JMdict.",
};

afterEach(() => {
  dictionary.status = null;
  dictionary.entry = null;
  dictionary.reset();
});

describe("desktop Dictionary", () => {
  it("has the search in its toolbar, under a breadcrumb, with its shortcut", () => {
    dictionary.status = installed;
    const body = bare(render(DesktopDictionary).body);
    expect(body).toMatch(/<li><a href="#\/learn">Learn<\/a><\/li> <li aria-current="page"><h1>Dictionary<\/h1><\/li>/);
    expect(body).toContain('<span class="count">219,127 words</span>');
    expect(body).toMatch(/placeholder="Look up: 空, sora, or “sky”"[\s\S]*<kbd>(⌘D|Ctrl\+D)<\/kbd>/);
    expect(body).toContain("Look up any word");
    expect(body).toContain("Word meanings come from JMdict.");
  });

  it("lists the words found beside the one selected, with its spellings and lines to come", () => {
    dictionary.status = installed;
    dictionary.results.query = "sora";
    dictionary.results.show({
      items: [
        { entryId: 1245290, word: "空", reading: "そら", common: true, meaning: "sky; the air" },
        { entryId: 1245280, word: "空", reading: "から", common: true, meaning: "emptiness" },
      ],
      total: 219127,
      matched: 2,
      next: "",
    });
    dictionary.entry = sora;
    const body = bare(render(DesktopDictionary, { props: { id: 1245290 } }).body);
    expect(body).toMatch(/<p class="label" aria-live="polite">2 words<\/p>/);
    expect(body).toMatch(/<a class="result" href="#\/dictionary\/1245290" aria-current="page">/);
    expect(body).toMatch(/<a class="result" href="#\/dictionary\/1245280">/);
    expect(body).toMatch(/<h3>Spellings and readings<\/h3>[\s\S]*宙[\s\S]*rarely used kanji form/);
    expect(body).toMatch(/<h3>Meanings<\/h3>[\s\S]*sky; the air/);
    expect(body).toContain("In your songs");
  });

  it("says when the dictionary isn't installed, with no search", () => {
    dictionary.status = { installed: false, words: 0, attribution: "" };
    const body = bare(render(DesktopDictionary).body);
    expect(body).toContain("The dictionary isn't installed");
    expect(body).not.toContain('type="search"');
  });
});
