import { describe, expect, it } from "vitest";

import type { Filters, Summary } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import type { ListPage, ListRequest } from "./pagedList.svelte";
import { noFilters, songFilters, songList } from "./songList";

function recorder() {
  const asked: { req: ListRequest; filters: Filters }[] = [];
  const fetch = (req: ListRequest, filters: Filters) => {
    asked.push({ req, filters });
    return Promise.resolve<ListPage<Summary>>({ items: [], total: 0, matched: 0, next: "" });
  };
  return { asked, fetch };
}

describe("songFilters", () => {
  it("fills in every filter the server takes, off but for the ones given", () => {
    expect(songFilters()).toEqual(noFilters);
    expect(songFilters({ synced: true, progress: "studying" })).toEqual({
      favourites: false,
      played: false,
      progress: "studying",
      synced: true,
      artist: "",
      addedFrom: 0,
      addedTo: 0,
      playlist: 0,
    });
  });
});

describe("songList", () => {
  it("asks for its sort and filters, and nothing until it's read", async () => {
    const { asked, fetch } = recorder();
    const list = songList("title", { artist: "YOASOBI" }, fetch);
    expect(asked).toHaveLength(0);

    await list.reload();
    expect(asked[0]?.req).toEqual({ query: "", sort: "title", limit: 0, cursor: "" });
    expect(asked[0]?.filters).toEqual(songFilters({ artist: "YOASOBI" }));
  });

  it("passes a changed filter on, and Clear goes back to the ones it started with", async () => {
    const { asked, fetch } = recorder();
    const list = songList("added", {}, fetch);
    await list.setFilters({ synced: true });
    expect(asked.at(-1)?.filters).toEqual(songFilters({ synced: true }));
    expect(list.filtered).toBe(true);

    await list.clear();
    expect(asked.at(-1)?.filters).toEqual(noFilters);
    expect(list.filtered).toBe(false);
  });
});
