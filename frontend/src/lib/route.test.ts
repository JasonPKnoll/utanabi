import { describe, expect, it } from "vitest";

import {
  learnHref,
  memberHref,
  parseRoute,
  pinnedHref,
  pinnedPracticeHref,
  playlistHref,
  quizHref,
  reviewHref,
  sharedHref,
  shortcutGuideHref,
  songHref,
  studyHref,
  wordsHref,
  grammarHref,
  grammarPointHref,
  kanaHref,
  dictionaryHref,
  dictionaryFor,
  dictionaryEntryHref,
} from "./route";

describe("parseRoute", () => {
  it.each([
    ["", { name: "home" }],
    ["#", { name: "home" }],
    ["#/", { name: "home" }],
    ["#/favourites", { name: "home", view: "favourites" }],
    ["#/recent", { name: "home", view: "recent" }],
    ["#/playlists", { name: "home", view: "playlists" }],
    ["#/playlist/12", { name: "playlist", id: 12 }],
    [playlistHref(4), { name: "playlist", id: 4 }],
    ["#/playlist/0", { name: "missing" }],
    ["#/playlist/x", { name: "missing" }],
    ["#/add", { name: "add" }],
    ["#/search", { name: "search" }],
    [
      "#/search?q=https%3A%2F%2Fopen.spotify.com%2Ftrack%2F3sY7Sdc9a5xP0M2YbS0Xx7%3Fsi%3Dx",
      {
        name: "search",
        query: "https://open.spotify.com/track/3sY7Sdc9a5xP0M2YbS0Xx7?si=x",
      },
    ],
    ["#/search?q=", { name: "search" }],
    ["#/about", { name: "about" }],
    ["#/learn", { name: "learnHub" }],
    ["#/learn/1", { name: "missing" }],
    [wordsHref, { name: "words" }],
    ["#/words/1", { name: "missing" }],
    [grammarHref, { name: "grammar" }],
    [kanaHref, { name: "kana" }],
    [dictionaryHref, { name: "dictionary" }],
    [dictionaryFor("空"), { name: "dictionary", query: "空" }],
    [dictionaryFor("to eat"), { name: "dictionary", query: "to eat" }],
    ["#/dictionary?q=", { name: "dictionary" }],
    [`#/dictionary?q=${"a".repeat(201)}`, { name: "dictionary" }],
    [dictionaryEntryHref(1245290), { name: "dictionary", id: 1245290 }],
    ["#/dictionary/0", { name: "missing" }],
    ["#/dictionary/sky", { name: "missing" }],
    ["#/kana/a", { name: "missing" }],
    [grammarPointHref("ga-subject"), { name: "grammar", id: "ga-subject" }],
    ["#/grammar/Ga", { name: "missing" }],
    ["#/grammar/ga/1", { name: "missing" }],
    [`#/grammar/${"a".repeat(65)}`, { name: "missing" }],
    ["#/settings", { name: "settings" }],
    ["#/song/12", { name: "song", id: 12 }],
    [songHref(7), { name: "song", id: 7 }],
    ["#/song/12/line/0", { name: "song", id: 12, line: 0 }],
    [songHref(7, 31), { name: "song", id: 7, line: 31 }],
    ["#/song/12/line/01", { name: "missing" }],
    ["#/song/12/line/", { name: "missing" }],
    ["#/pinned", { name: "pinned" }],
    [pinnedHref, { name: "pinned" }],
    ["#/pinned/3", { name: "missing" }],
    [pinnedPracticeHref, { name: "pinned", practise: true }],
    [reviewHref, { name: "review" }],
    ["#/review/1", { name: "missing" }],
    ["#/song/0", { name: "missing" }],
    ["#/song/-1", { name: "missing" }],
    ["#/song/abc", { name: "missing" }],
    ["#/song/12/edit", { name: "missing" }],
    ["#/song/12/study", { name: "study", id: 12 }],
    [studyHref(12), { name: "study", id: 12 }],
    ["#/song/12/study/34", { name: "study", id: 12, card: 34 }],
    [studyHref(12, 34), { name: "study", id: 12, card: 34 }],
    ["#/song/12/study/0", { name: "missing" }],
    ["#/song/12/study/x", { name: "missing" }],
    ["#/song/12/quiz", { name: "quiz", id: 12 }],
    [quizHref(12), { name: "quiz", id: 12 }],
    ["#/song/12/quiz/3", { name: "missing" }],
    ["#/song/12/learn", { name: "learn", id: 12 }],
    [learnHref(12), { name: "learn", id: 12 }],
    ["#/song/12/learn/3", { name: "missing" }],
    ["#/admin", { name: "admin" }],
    ["#/invites", { name: "invites" }],
    ["#/tools", { name: "tools" }],
    ["#/join/sszt-x59r-5rx2-emm7", { name: "join", code: "sszt-x59r-5rx2-emm7" }],
    ["#/join/", { name: "missing" }],
    ["#/join/<script>", { name: "missing" }],
    ["#/song/0/study", { name: "missing" }],
    ["#/nowhere", { name: "missing" }],
  ])("reads %j", (hash, want) => {
    expect(parseRoute(hash)).toEqual(want);
  });
});

describe("sharedHref", () => {
  it("turns a shared link into the search for it", () => {
    const link = "https://open.spotify.com/track/abc123?si=x1&context=y";
    const href = sharedHref(`?share=${encodeURIComponent(link)}`);
    expect(href).not.toBeNull();
    expect(parseRoute(href ?? "")).toEqual({ name: "search", query: link });
  });

  it("takes a link sent as it is, & and all", () => {
    const link = "https://open.spotify.com/track/abc123?si=x1&context=y";
    expect(parseRoute(sharedHref(`?share=${link}`) ?? "")).toEqual({ name: "search", query: link });
  });

  it("decodes a link whose query came encoded and whose address didn't, as Shortcuts sends it", () => {
    const link = "https://open.spotify.com/track/4AbcdEfghIjklMnopQrstU?si=x1Y_2&utm_source=native-share-menu";
    const sent =
      "?share=https://open.spotify.com/track/4AbcdEfghIjklMnopQrstU%3Fsi%3Dx1Y_2%26utm_source%3Dnative-share-menu";
    expect(parseRoute(sharedHref(sent) ?? "")).toEqual({ name: "search", query: link });
  });

  it("is null when nothing was shared", () => {
    expect(sharedHref("")).toBeNull();
    expect(sharedHref("?share=")).toBeNull();
    expect(sharedHref("?share=%20%20")).toBeNull();
    expect(sharedHref("?other=1")).toBeNull();
  });
});

describe("admin routes", () => {
  it("reads a member and the shortcut guide", () => {
    expect(parseRoute(memberHref(7))).toEqual({ name: "member", id: 7 });
    expect(parseRoute(shortcutGuideHref)).toEqual({ name: "shortcutGuide" });
    expect(parseRoute("#/admin/people/0")).toEqual({ name: "missing" });
    expect(parseRoute("#/admin/people/x")).toEqual({ name: "missing" });
  });
});
