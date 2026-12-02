import {
  Service as Songs,
  type Filters,
  type Summary,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import { PagedList, type FetchPage } from "./pagedList.svelte";

// The library's songs list, searched (by title, artist, or a pasted Spotify or YouTube link), filtered, sorted, and
// counted on the server (internal/features/songs, ListPage), for the Library screens and anything else that lists
// your songs.

// The list's sorts on the server: when each was added (newest first), by title, by artist, when you last played it (the
// latest first), or by length (shortest first); a playlist's songs also in the playlist's own order.
export type SongSort = "added" | "title" | "artist" | "played" | "length" | "playlist";

// No filter at all: every song in the library.
export const noFilters: Filters = {
  favourites: false,
  played: false,
  progress: "",
  synced: false,
  artist: "",
  addedFrom: 0,
  addedTo: 0,
  playlist: 0,
};

// The filters with only change's set.
export function songFilters(change: Partial<Filters> = {}): Filters {
  return { ...noFilters, ...change };
}

// A PagedList of your songs, in sort, narrowed by filters. It reads nothing until its first reload. fetch is the
// bound call, or a stand-in for a test.
export function songList(
  sort: SongSort = "added",
  filters: Partial<Filters> = {},
  fetch: FetchPage<Summary, Filters> = (req, f) => Songs.ListPage(req, f),
): PagedList<Summary, Filters> {
  return new PagedList<Summary, Filters>({ fetch, sort, filters: songFilters(filters) });
}
