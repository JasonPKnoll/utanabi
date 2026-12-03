// The phone's tab bar: its three spaces, Library, Learn, and You (docs/ui.md), which screens belong to each, and
// where it doesn't show. App.svelte shows it on the phone interface and keeps tabBar.shown up with it, so a screen
// under a tab can drop its own way to the other spaces (Home's Settings, Settings' back to the library).

import { homeHref, learnHubHref, settingsHref, type Route } from "./route";

export type Tab = "library" | "learn" | "you";

export const tabs: { id: Tab; label: string; href: string }[] = [
  { id: "library", label: "Library", href: homeHref },
  { id: "learn", label: "Learn", href: learnHubHref },
  { id: "you", label: "You", href: settingsHref },
];

const spaces: Partial<Record<Route["name"], Tab>> = {
  home: "library",
  playlist: "library",
  join: "library",
  search: "library",
  add: "library",
  learnHub: "learn",
  review: "learn",
  words: "learn",
  grammar: "learn",
  kana: "learn",
  dictionary: "learn",
  pinned: "learn",
  settings: "you",
  about: "you",
  admin: "you",
  member: "you",
  shortcutGuide: "you",
  invites: "you",
  tools: "you",
};

// The song and its lessons are full screen: the song has its own player, and a lesson (today's review among them)
// has your whole attention.
const fullScreen: Route["name"][] = ["song", "study", "learn", "quiz", "review"];

// The tab a screen is under, to mark as current; undefined for one under none, such as a page that doesn't exist.
export function tabOf(name: Route["name"]): Tab | undefined {
  return spaces[name];
}

// Whether the tab bar shows on a screen.
export function showsTabBar(name: Route["name"]): boolean {
  return !fullScreen.includes(name);
}

export const tabBar: { shown: boolean } = $state({ shown: false });
