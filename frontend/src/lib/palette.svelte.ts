import { addHref, dictionaryFor, searchFor, searchHref } from "./route";

// The desktop's search palette (components/desktop/SearchPalette.svelte), which Ctrl or Cmd+K and the sidebar's
// search open from anywhere: whether it's open, and what it offers. Before you type, your recent searches, the songs
// you opened lately, and the ways to add a song; as you type, the songs of your library that match, looking what you
// typed up in the dictionary (#/dictionary?q=), then searching online for it (on its own screen, #/search) and adding
// a song. The phone has no palette: its Library's
// search field opens the search screen, which offers the same.

export const palette: { open: boolean } = $state({ open: false });

export function openPalette(): void {
  palette.open = true;
}

export function togglePalette(): void {
  palette.open = !palette.open;
}

// How many of each the palette shows.
export const recentShown = 5;
export const matchesShown = 8;

export type PaletteOption =
  // A recent search: choosing it searches it again, in the palette's field.
  | { kind: "recent"; id: string; query: string }
  // A song in your library, opened lately or matching what you typed.
  | { kind: "song"; id: string; songId: number; title: string; artist: string }
  | { kind: "clear"; id: string }
  // Search online for query, or open the search screen when it's empty.
  | { kind: "online"; id: string; query: string }
  // Look query up in the dictionary.
  | { kind: "lookup"; id: string; query: string }
  | { kind: "add"; id: string };

export interface PaletteGroup {
  id: string;
  label: string;
  options: PaletteOption[];
}

type SongRow = { id: number; title: string; artist: string };

export interface PaletteInput {
  query: string;
  searches: { query: string }[];
  recentSongs: SongRow[];
  // The library's songs that match query, once they're in; null while there are none to show.
  matches: SongRow[] | null;
  // Whether online lyrics search is on.
  searchOn: boolean;
}

const song = (group: string, s: SongRow): PaletteOption => ({
  kind: "song",
  id: `${group}-${s.id}`,
  songId: s.id,
  title: s.title,
  artist: s.artist,
});

// The palette's options, in groups, in the order the arrow keys move through them.
export function paletteGroups({ query, searches, recentSongs, matches, searchOn }: PaletteInput): PaletteGroup[] {
  const q = query.trim();
  const groups: PaletteGroup[] = [];
  const actions: PaletteOption[] = [];
  if (q === "") {
    if (searches.length > 0) {
      groups.push({
        id: "searches",
        label: "Recent searches",
        options: [
          ...searches
            .slice(0, recentShown)
            .map((s, i): PaletteOption => ({ kind: "recent", id: `search-${i}`, query: s.query })),
          { kind: "clear", id: "clear" },
        ],
      });
    }
    if (recentSongs.length > 0) {
      groups.push({
        id: "recent",
        label: "Recent songs",
        options: recentSongs.slice(0, recentShown).map((s) => song("recent", s)),
      });
    }
    if (searchOn) {
      actions.push({ kind: "online", id: "online", query: "" });
    }
  } else {
    if (matches && matches.length > 0) {
      groups.push({
        id: "songs",
        label: "Your songs",
        options: matches.slice(0, matchesShown).map((s) => song("song", s)),
      });
    }
    groups.push({ id: "dictionary", label: "Dictionary", options: [{ kind: "lookup", id: "lookup", query: q }] });
    if (searchOn) {
      actions.push({ kind: "online", id: "online", query: q });
    }
  }
  actions.push({ kind: "add", id: "add" });
  groups.push({ id: "actions", label: "Add songs", options: actions });
  return groups;
}

// Where an option goes, for the ones that go somewhere.
export function optionHref(option: PaletteOption): string | null {
  switch (option.kind) {
    case "online":
      return option.query === "" ? searchHref : searchFor(option.query);
    case "lookup":
      return dictionaryFor(option.query);
    case "add":
      return addHref;
    default:
      return null;
  }
}

// The next option's index for an arrow key, wrapping round at either end; -1 when there are none.
export function moveActive(active: number, count: number, by: 1 | -1): number {
  if (count === 0) {
    return -1;
  }
  return (((active + by) % count) + count) % count;
}
