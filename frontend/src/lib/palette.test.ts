import { describe, expect, it } from "vitest";

import { matchesShown, moveActive, optionHref, paletteGroups, recentShown, type PaletteInput } from "./palette.svelte";
import { parseRoute } from "./route";

const base: PaletteInput = { query: "", searches: [], recentSongs: [], matches: null, searchOn: true };
const songs = (n: number) => Array.from({ length: n }, (_, i) => ({ id: i + 1, title: `Song ${i + 1}`, artist: "" }));
const shape = (input: Partial<PaletteInput>) =>
  paletteGroups({ ...base, ...input }).map((g) => [g.label, g.options.map((o) => o.kind)]);

describe("the search palette's options", () => {
  it("offers searching online and adding a song before anything's been searched or opened", () => {
    expect(shape({})).toEqual([["Add songs", ["online", "add"]]]);
  });

  it("leaves online search out when it's off", () => {
    expect(shape({ searchOn: false })).toEqual([["Add songs", ["add"]]]);
    expect(shape({ query: "yoru", searchOn: false })).toEqual([
      ["Dictionary", ["lookup"]],
      ["Add songs", ["add"]],
    ]);
  });

  it("shows recent searches, with Clear, then recent songs, before you type", () => {
    const groups = paletteGroups({
      ...base,
      searches: Array.from({ length: 9 }, (_, i) => ({ query: `q${i}` })),
      recentSongs: songs(9),
    });
    expect(groups.map((g) => g.label)).toEqual(["Recent searches", "Recent songs", "Add songs"]);
    expect(groups[0]?.options).toHaveLength(recentShown + 1);
    expect(groups[0]?.options.at(-1)?.kind).toBe("clear");
    expect(groups[0]?.options[0]).toMatchObject({ kind: "recent", query: "q0" });
    expect(groups[1]?.options).toHaveLength(recentShown);
    expect(groups[1]?.options[0]).toMatchObject({ kind: "song", songId: 1, title: "Song 1" });
  });

  it("shows your songs that match as you type, then looking it up in the dictionary, then searching online", () => {
    const groups = paletteGroups({ ...base, query: "  song ", matches: songs(12), searches: [{ query: "x" }] });
    expect(groups.map((g) => g.label)).toEqual(["Your songs", "Dictionary", "Add songs"]);
    expect(groups[0]?.options).toHaveLength(matchesShown);
    expect(groups[1]?.options).toEqual([{ kind: "lookup", id: "lookup", query: "song" }]);
    expect(groups[2]?.options[0]).toEqual({ kind: "online", id: "online", query: "song" });
  });

  it("gives every option its own id", () => {
    const ids = paletteGroups({ ...base, searches: [{ query: "a" }], recentSongs: songs(3) })
      .flatMap((g) => g.options)
      .map((o) => o.id);
    expect(new Set(ids).size).toBe(ids.length);
  });
});

describe("where an option goes", () => {
  it("searches online on the search screen, for what was typed", () => {
    expect(parseRoute(optionHref({ kind: "online", id: "o", query: "夜に駆ける" }) ?? "")).toEqual({
      name: "search",
      query: "夜に駆ける",
    });
    expect(parseRoute(optionHref({ kind: "online", id: "o", query: "" }) ?? "")).toEqual({ name: "search" });
  });

  it("looks what was typed up in the dictionary", () => {
    expect(parseRoute(optionHref({ kind: "lookup", id: "l", query: "空" }) ?? "")).toEqual({
      name: "dictionary",
      query: "空",
    });
  });

  it("adds a song with your own lyrics", () => {
    expect(optionHref({ kind: "add", id: "a" })).toBe("#/add");
  });

  it("has nowhere to go for an option the palette handles itself", () => {
    expect(optionHref({ kind: "clear", id: "c" })).toBeNull();
    expect(optionHref({ kind: "recent", id: "r", query: "x" })).toBeNull();
  });
});

describe("moving through the options", () => {
  it.each([
    [0, 3, 1, 1],
    [2, 3, 1, 0],
    [0, 3, -1, 2],
    [1, 3, -1, 0],
    [0, 0, 1, -1],
  ] as const)("from %i of %i by %i goes to %i", (from, count, by, want) => {
    expect(moveActive(from, count, by)).toBe(want);
  });
});
