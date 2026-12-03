import { describe, expect, it } from "vitest";

import { parseRoute } from "./route";
import { formatCount, isRail, placeKeys, placeOf, sidebarWidth, studiedSong } from "./sidebar";
import { matches } from "./shortcuts.svelte";

describe("placeOf", () => {
  const tests = [
    { hash: "#/", want: "songs" },
    { hash: "#/favourites", want: "favourites" },
    { hash: "#/recent", want: "recent" },
    { hash: "#/playlists", want: "playlists" },
    { hash: "#/playlist/3", want: "playlists" },
    { hash: "#/song/4", want: "songs" },
    { hash: "#/song/4/line/2", want: "songs" },
    { hash: "#/add", want: "songs" },
    { hash: "#/search", want: "search" },
    { hash: "#/pinned", want: "pinned" },
    { hash: "#/pinned/practice", want: "pinned" },
    { hash: "#/learn", want: "today" },
    { hash: "#/review", want: "today" },
    { hash: "#/words", want: "words" },
    { hash: "#/grammar", want: "grammar" },
    { hash: "#/grammar/teiru", want: "grammar" },
    { hash: "#/kana", want: "kana" },
    { hash: "#/dictionary?q=sky", want: "today" },
    { hash: "#/dictionary/1245290", want: "today" },
    { hash: "#/song/4/study", want: "study" },
    { hash: "#/song/4/study/9", want: "study" },
    { hash: "#/song/4/learn", want: "learn" },
    { hash: "#/song/4/quiz", want: "quiz" },
    { hash: "#/settings", want: "settings" },
    { hash: "#/about", want: "settings" },
    { hash: "#/admin", want: "settings" },
    { hash: "#/admin/people/3", want: "settings" },
    { hash: "#/nowhere", want: null },
  ];
  for (const tt of tests) {
    it(`marks ${tt.hash} as ${tt.want}`, () => {
      expect(placeOf(parseRoute(tt.hash))).toBe(tt.want);
    });
  }
});

describe("studiedSong", () => {
  it("is the song of a study screen, and nothing elsewhere", () => {
    expect(studiedSong(parseRoute("#/song/7/learn"))).toBe(7);
    expect(studiedSong(parseRoute("#/song/7/study/2"))).toBe(7);
    expect(studiedSong(parseRoute("#/song/7"))).toBeNull();
    expect(studiedSong(parseRoute("#/pinned"))).toBeNull();
  });
});

describe("isRail", () => {
  it("is a rail on a song and its lessons, and on a narrow desktop window", () => {
    expect(isRail(parseRoute("#/song/1"), true, true)).toBe(true);
    expect(isRail(parseRoute("#/song/1/quiz"), true, false)).toBe(true);
    expect(isRail(parseRoute("#/"), true, true)).toBe(false);
    expect(isRail(parseRoute("#/"), false, true)).toBe(true);
    expect(isRail(parseRoute("#/"), true, false)).toBe(false);
  });
});

describe("sidebarWidth", () => {
  it("is none without a sidebar, a rail's width, or the whole sidebar's", () => {
    expect(sidebarWidth(false, false, false)).toBe("0px");
    expect(sidebarWidth(true, true, true)).toBe("64px");
    expect(sidebarWidth(true, true, false)).toBe("72px");
    expect(sidebarWidth(true, false, true)).toBe("248px");
  });
});

describe("formatCount", () => {
  it("groups thousands", () => {
    expect(formatCount(10240, "en-US")).toBe("10,240");
    expect(formatCount(7, "en-US")).toBe("7");
  });
});

describe("placeKeys", () => {
  it("are shortcuts the registry reads, one each", () => {
    const keys = Object.values(placeKeys);
    expect(new Set(keys).size).toBe(keys.length);
    const press = { key: "1", code: "Digit1", ctrlKey: false, metaKey: true, altKey: false, shiftKey: false };
    expect(matches(placeKeys.songs, press, true)).toBe(true);
    expect(matches(placeKeys.pinned, press, true)).toBe(false);
  });
});
