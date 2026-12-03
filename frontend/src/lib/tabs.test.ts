import { describe, expect, it } from "vitest";

import { parseRoute } from "./route";
import { showsTabBar, tabOf, tabs } from "./tabs.svelte";

const nameOf = (hash: string) => parseRoute(hash).name;

describe("the tab bar", () => {
  it("has Library, Learn, and You, in that order", () => {
    expect(tabs.map((t) => t.label)).toEqual(["Library", "Learn", "You"]);
    expect(tabs.map((t) => parseRoute(t.href).name)).toEqual(["home", "learnHub", "settings"]);
  });

  it.each([
    ["#/", "library"],
    ["#/search", "library"],
    ["#/add", "library"],
    ["#/learn", "learn"],
    ["#/pinned", "learn"],
    ["#/words", "learn"],
    ["#/grammar", "learn"],
    ["#/grammar/ga-subject", "learn"],
    ["#/kana", "learn"],
    ["#/dictionary", "learn"],
    ["#/dictionary/1245290", "learn"],
    ["#/settings", "you"],
    ["#/about", "you"],
    ["#/admin", "you"],
    ["#/admin/people/4", "you"],
    ["#/invites", "you"],
    ["#/tools", "you"],
    ["#/nowhere", undefined],
  ])("puts %s under %s", (hash, tab) => {
    expect(tabOf(nameOf(hash))).toBe(tab);
  });

  it("goes on the song and its lessons, and shows everywhere else", () => {
    for (const hash of ["#/song/3", "#/song/3/line/2", "#/song/3/study", "#/song/3/study/9", "#/song/3/learn"]) {
      expect(showsTabBar(nameOf(hash)), hash).toBe(false);
    }
    expect(showsTabBar(nameOf("#/song/3/quiz"))).toBe(false);
    for (const hash of ["#/", "#/learn", "#/pinned", "#/settings", "#/admin", "#/nowhere"]) {
      expect(showsTabBar(nameOf(hash)), hash).toBe(true);
    }
  });
});
