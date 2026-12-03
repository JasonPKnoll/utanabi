// The app's screens, read from the URL hash so the back button and reloads work without a router library.
export type Route =
  | { name: "home"; view?: LibraryView }
  | { name: "search"; query?: string }
  | { name: "add" }
  | { name: "settings" }
  | { name: "about" }
  | { name: "song"; id: number; line?: number }
  | { name: "playlist"; id: number }
  | { name: "pinned"; practise?: boolean }
  | { name: "learnHub" }
  | { name: "review" }
  | { name: "words" }
  | { name: "grammar"; id?: string }
  | { name: "kana" }
  | { name: "dictionary"; id?: number; query?: string }
  | { name: "study"; id: number; card?: number }
  | { name: "quiz"; id: number }
  | { name: "learn"; id: number }
  | { name: "admin" }
  | { name: "member"; id: number }
  | { name: "shortcutGuide" }
  | { name: "invites" }
  | { name: "tools" }
  | { name: "join"; code: string }
  | { name: "missing" };

// What the Library shows: every song, only your favourites, the songs you played, the latest first, or your
// playlists.
export type LibraryView = "favourites" | "recent" | "playlists";

export const homeHref = "#/";
export const favouritesHref = "#/favourites";
export const recentHref = "#/recent";
export const playlistsHref = "#/playlists";

// One of your playlists, its songs in its order.
export function playlistHref(id: number): string {
  return `#/playlist/${id}`;
}
export const searchHref = "#/search";

// A song search for query, run on arrival.
export function searchFor(query: string): string {
  return `#/search?${new URLSearchParams({ q: query }).toString()}`;
}
// The search a link shared in from another app asks for: the iPhone shortcut opens /?share=<link>. It rides in the
// query, not the hash, since the shortcut passes a query through as written. share is the last thing in the query,
// so everything after share= is the link, & and all: the shortcut may send it encoded, partly encoded, or as it is.
// Null when nothing was shared.
export function sharedHref(search: string): string | null {
  const at = search.search(/[?&]share=/);
  if (at < 0) {
    return null;
  }
  const raw = search.slice(search.indexOf("=", at) + 1);
  // Decoded once, however much of it came encoded: Shortcuts' URL Encode leaves https:// and its slashes as they
  // are but encodes ?, =, and &, so a link can arrive as https://open.spotify.com/track/<id>%3Fsi%3D…. A + is a
  // space only in a fully encoded link; in one sent as it is, it's a +.
  let shared: string;
  try {
    shared = decodeURIComponent(/^https?:\/\//i.test(raw) ? raw : raw.replace(/\+/g, " "));
  } catch {
    shared = raw;
  }
  shared = shared.trim();
  return shared === "" ? null : searchFor(shared);
}

export const addHref = "#/add";
export const settingsHref = "#/settings";
export const aboutHref = "#/about";
export const adminHref = "#/admin";
export const shortcutGuideHref = "#/admin/shortcut";

// One account on the Admin page, with what an admin can do about it.
export function memberHref(id: number): string {
  return `#/admin/people/${id}`;
}
export const invitesHref = "#/invites";
export const toolsHref = "#/tools";
export const pinnedHref = "#/pinned";
// Your pinned lines, practising them from the start: the rest of today's review once its words are done.
export const pinnedPracticeHref = "#/pinned/practice";
// Today's review: the word cards due across your songs.
export const reviewHref = "#/review";
// Learn, the space for studying, which the phone's Learn tab opens.
export const learnHubHref = "#/learn";
// Your words, for Learn › Words: every word in your songs, by status, searched and filtered.
export const wordsHref = "#/words";
// The grammar guide, for Learn › Grammar guide: every grammar point, each with the lines of your songs that use it.
export const grammarHref = "#/grammar";

// The kana chart, for Learn › Kana chart: hiragana and katakana with their readings.
export const kanaHref = "#/kana";

// The dictionary, for looking up any word: Learn's tool, which Ctrl or Cmd+D opens on the desktop.
export const dictionaryHref = "#/dictionary";

// The dictionary looking up query, run on arrival.
export function dictionaryFor(query: string): string {
  return `#/dictionary?${new URLSearchParams({ q: query }).toString()}`;
}

// A word's page in the dictionary, by its JMdict entry number, which never changes.
export function dictionaryEntryHref(id: number): string {
  return `#/dictionary/${id}`;
}

// One grammar point of the guide, by its ID in the grammar list (internal/dictionary/grammar.json), which never
// changes.
export function grammarPointHref(id: string): string {
  return `#/grammar/${id}`;
}

// An invite link: the code rides in the hash, so it's never sent to the server or written in its logs.
export function joinHref(code: string): string {
  return `#/join/${encodeURIComponent(code)}`;
}

// A song, opened at the line in position line when it's given.
export function songHref(id: number, line?: number): string {
  return line === undefined ? `#/song/${id}` : `#/song/${id}/line/${line}`;
}

// A song's words to study, as a list, or one of them as a card when cardId is given.
export function studyHref(songId: number, cardId?: number): string {
  return cardId === undefined ? `#/song/${songId}/study` : `#/song/${songId}/study/${cardId}`;
}

// A song learned a line at a time, chorus first.
export function learnHref(songId: number): string {
  return `#/song/${songId}/learn`;
}

export function quizHref(songId: number): string {
  return `#/song/${songId}/quiz`;
}

export function parseRoute(hash: string): Route {
  const path = hash.replace(/^#/, "") || "/";
  if (path === "/") {
    return { name: "home" };
  }
  if (path === "/favourites") {
    return { name: "home", view: "favourites" };
  }
  if (path === "/recent") {
    return { name: "home", view: "recent" };
  }
  if (path === "/playlists") {
    return { name: "home", view: "playlists" };
  }
  const playlist = /^\/playlist\/([1-9]\d{0,14})$/.exec(path)?.[1];
  if (playlist !== undefined) {
    return { name: "playlist", id: Number(playlist) };
  }
  if (path === "/search") {
    return { name: "search" };
  }
  // A song search to run on arrival, such as a YouTube or Spotify link shared to Utanabi from another app.
  if (path.startsWith("/search?")) {
    const query = new URLSearchParams(path.slice("/search?".length)).get("q")?.trim() ?? "";
    return query === "" || query.length > 500 ? { name: "search" } : { name: "search", query };
  }
  if (path === "/add") {
    return { name: "add" };
  }
  if (path === "/settings") {
    return { name: "settings" };
  }
  if (path === "/about") {
    return { name: "about" };
  }
  if (path === "/admin") {
    return { name: "admin" };
  }
  if (path === "/admin/shortcut") {
    return { name: "shortcutGuide" };
  }
  const member = /^\/admin\/people\/([1-9][0-9]{0,15})$/.exec(path);
  if (member) {
    return { name: "member", id: Number(member[1]) };
  }
  if (path === "/invites") {
    return { name: "invites" };
  }
  if (path === "/tools") {
    return { name: "tools" };
  }
  if (path === "/pinned") {
    return { name: "pinned" };
  }
  if (path === "/pinned/practice") {
    return { name: "pinned", practise: true };
  }
  if (path === "/review") {
    return { name: "review" };
  }
  if (path === "/learn") {
    return { name: "learnHub" };
  }
  if (path === "/words") {
    return { name: "words" };
  }
  if (path === "/kana") {
    return { name: "kana" };
  }
  if (path === "/dictionary") {
    return { name: "dictionary" };
  }
  if (path.startsWith("/dictionary?")) {
    const query = new URLSearchParams(path.slice("/dictionary?".length)).get("q")?.trim() ?? "";
    return query === "" || query.length > 200 ? { name: "dictionary" } : { name: "dictionary", query };
  }
  const entry = /^\/dictionary\/([1-9]\d{0,14})$/.exec(path)?.[1];
  if (entry !== undefined) {
    return { name: "dictionary", id: Number(entry) };
  }
  if (path === "/grammar") {
    return { name: "grammar" };
  }
  const point = /^\/grammar\/([a-z0-9-]{1,64})$/.exec(path)?.[1];
  if (point !== undefined) {
    return { name: "grammar", id: point };
  }
  const join = /^\/join\/([A-Za-z0-9-]{1,64})$/.exec(path)?.[1];
  if (join !== undefined) {
    return { name: "join", code: join };
  }
  const at = /^\/song\/([1-9]\d{0,14})\/line\/(0|[1-9]\d{0,5})$/.exec(path);
  if (at?.[1] !== undefined && at[2] !== undefined) {
    return { name: "song", id: Number(at[1]), line: Number(at[2]) };
  }
  const song = /^\/song\/([1-9]\d{0,14})(?:\/(study|quiz|learn)(?:\/([1-9]\d{0,14}))?)?$/.exec(path);
  if (song?.[1] !== undefined) {
    const id = Number(song[1]);
    if (song[2] === "study") {
      return song[3] === undefined ? { name: "study", id } : { name: "study", id, card: Number(song[3]) };
    }
    if (song[2] === "quiz") {
      return song[3] === undefined ? { name: "quiz", id } : { name: "missing" };
    }
    if (song[2] === "learn") {
      return song[3] === undefined ? { name: "learn", id } : { name: "missing" };
    }
    return { name: "song", id };
  }
  return { name: "missing" };
}
