// A song found from a pasted link: a YouTube or YouTube Music video, or a Spotify track. The online search screen
// looks the link up, searches lyrics for the song it's of, and once a song is added, makes the link its video or
// track.

export type LinkKind = "youtube" | "spotify";

// What a query is a link to, or null for a plain query. Only links, never a bare ID: an eleven-letter title isn't a
// video.
export function linkKind(query: string): LinkKind | null {
  const q = query.trim();
  if (/^(https?:\/\/)?((www|m|music)\.)?(youtube\.com|youtu\.be|youtube-nocookie\.com)\/\S+$/i.test(q)) {
    return "youtube";
  }
  if (/^(https?:\/\/)?open\.spotify\.com\/\S+$/i.test(q) || /^spotify:track:\S+$/i.test(q)) {
    return "spotify";
  }
  return null;
}

export const linkNames: Record<LinkKind, string> = { youtube: "YouTube", spotify: "Spotify" };

// How close in length lyrics must be to a linked song's video or track to be timed for it.
export const sameLengthMs = 3000;

// Whether lyrics of durationMs fit a linked song of linkedMs. Unknown lengths never fit.
export function fitsLength(durationMs: number, linkedMs: number): boolean {
  return durationMs > 0 && linkedMs > 0 && Math.abs(durationMs - linkedMs) <= sameLengthMs;
}

// The lyrics that fit the linked song's length first, keeping the source's order otherwise.
export function fittingFirst<T extends { durationMs: number }>(matches: T[], linkedMs: number): T[] {
  if (linkedMs <= 0) {
    return matches;
  }
  return [
    ...matches.filter((m) => fitsLength(m.durationMs, linkedMs)),
    ...matches.filter((m) => !fitsLength(m.durationMs, linkedMs)),
  ];
}
