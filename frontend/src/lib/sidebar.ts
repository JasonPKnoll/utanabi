import type { Route } from "./route";

// The sidebar's places (components/Sidebar.svelte): which one a screen belongs to, when the sidebar is a rail, and the
// desktop's shortcuts to them, which App.svelte registers and the sidebar's tooltips show.

export type Place =
  | "search"
  | "songs"
  | "favourites"
  | "recent"
  | "playlists"
  | "today"
  | "words"
  | "pinned"
  | "grammar"
  | "kana"
  | "study"
  | "learn"
  | "quiz"
  | "settings";

export const placeKeys = {
  search: "Mod+K",
  songs: "Mod+1",
  today: "Mod+2",
  words: "Mod+3",
  pinned: "Mod+4",
  grammar: "Mod+5",
  kana: "Mod+6",
  settings: "Mod+,",
} as const satisfies Partial<Record<Place, string>>;

// The place marked current for a screen: a song and adding one are in Library's Songs, today's review and the
// dictionary in Learn's Today (the dictionary has no place of its own, the Learn group being full: Today's tools, Ctrl
// or Cmd+D, and the search palette reach it), a song's study screens in Learn, and the admins' pages in Settings,
// where Server is reached from.
export function placeOf(route: Route): Place | null {
  switch (route.name) {
    case "home":
      return route.view ?? "songs";
    case "playlist":
      return "playlists";
    case "join":
    case "song":
    case "add":
      return "songs";
    case "learnHub":
    case "review":
    case "dictionary":
      return "today";
    case "words":
    case "grammar":
    case "kana":
    case "search":
    case "pinned":
    case "study":
    case "learn":
    case "quiz":
      return route.name;
    case "settings":
    case "about":
    case "admin":
    case "member":
    case "shortcutGuide":
    case "invites":
    case "tools":
      return "settings";
    default:
      return null;
  }
}

// The song whose study screens Learn lists, while you're on one of them.
export function studiedSong(route: Route): number | null {
  return route.name === "study" || route.name === "learn" || route.name === "quiz" ? route.id : null;
}

// The screens where the sidebar is a rail, so the lyrics and lessons get the room. On the desktop it's a rail in a
// narrow window too, where the phone, which has no sidebar there, has its own navigation.
const railed: Route["name"][] = ["song", "study", "learn", "quiz", "review"];

export function isRail(route: Route, wide: boolean, desktop: boolean): boolean {
  return railed.includes(route.name) || (desktop && !wide);
}

// How wide the sidebar is: none when there isn't one (a phone in a narrow window), a rail of icons, or the whole of
// it. The phone's rail keeps room for its bigger targets.
export function sidebarWidth(shown: boolean, rail: boolean, desktop: boolean): string {
  if (!shown) {
    return "0px";
  }
  if (rail) {
    return desktop ? "64px" : "72px";
  }
  return "248px";
}

// A count as the sidebar shows it, grouped by thousands: 10,240.
export function formatCount(n: number, locale?: string): string {
  return new Intl.NumberFormat(locale).format(n);
}
