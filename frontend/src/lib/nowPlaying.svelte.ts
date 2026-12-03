// The song you were listening to, so the other screens can take you back to it. The song view keeps it up to date
// while its lyrics follow Spotify or YouTube, with the line you're on; off the song view a bar shows it (the phone's
// mini player in its tab bar, or ReturnBar, and the desktop's PlayerBar), plays and pauses it (togglePlay), and asks
// Spotify now and then what's playing (watchSpotify), so it shows a song of yours started in the Spotify app too,
// and goes when the music does. YouTube's player lives in the song view, so its video stops when you leave, and the
// bar says so.

import { Service as Songs, type Continue } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import { Service as Spotify } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/spotify";
import type { Player } from "./players";

export interface NowPlaying {
  songId: number;
  title: string;
  artist: string;
  player: Player;
  // Whether it's still playing, as far as the app knows.
  playing: boolean;
  // The position of the line you were on, to open the song at; undefined to open it at the top.
  line?: number;
  // For the song you played last, shown while nothing plays (resumeLast): how many lines it has.
  lines?: number;
  resumed?: boolean;
}

export const nowPlaying: { song: NowPlaying | null; dismissed: number } = $state({ song: null, dismissed: 0 });

// The song view's word on what's playing: following, the lyrics follow a player; otherwise nothing is.
export function fromSongView(song: Omit<NowPlaying, "playing">, following: boolean): void {
  if (following) {
    nowPlaying.song = { ...song, playing: true };
    nowPlaying.dismissed = 0;
  } else if (nowPlaying.song?.songId === song.songId) {
    nowPlaying.song = null;
  }
}

// What leaving the song view means for it: Spotify plays on, YouTube's video stops with the song view.
export function leftSongView(): void {
  if (nowPlaying.song?.player === "youtube") {
    nowPlaying.song = { ...nowPlaying.song, playing: false };
  }
}

// What Spotify says is playing: songId, a song of yours (0 for none, or nothing at all), and whether it's playing.
// Another song of yours replaces the one shown, keeping nothing of it; a YouTube song is left as it is.
export function fromSpotify(
  songId: number,
  playing: boolean,
  find: (id: number) => { title: string; artist: string } | undefined,
): void {
  const shown = nowPlaying.song;
  if (shown && shown.player !== "spotify" && !shown.resumed) {
    return;
  }
  if (songId <= 0) {
    if (!shown?.resumed) {
      nowPlaying.song = null;
    }
    return;
  }
  if (shown?.songId === songId) {
    nowPlaying.song = { ...shown, playing };
    return;
  }
  const found = find(songId);
  // A paused song you didn't start here isn't worth a bar of its own.
  nowPlaying.song = found && playing ? { songId, ...found, player: "spotify", playing } : shown?.resumed ? shown : null;
}

// While nothing plays, the song you played last, back at the line you were on (Songs.Continue), so the bars always
// offer the way back to it; anything that plays takes its place. A song you've hidden stays hidden.
export async function resumeLast(load: () => Promise<Continue | null> = () => Songs.Continue()): Promise<void> {
  if (nowPlaying.song) {
    return;
  }
  try {
    const last = await load();
    if (last && !nowPlaying.song && last.id !== nowPlaying.dismissed) {
      nowPlaying.song = {
        songId: last.id,
        title: last.title,
        artist: last.artist,
        player: "youtube",
        playing: false,
        line: last.line,
        lines: last.lines,
        resumed: true,
      };
    }
  } catch {
    // Only a way back: without it, the bar waits for something to play.
  }
}

// "line 12 of 38", for the song you played last.
export function lineOf(song: NowPlaying): string {
  return song.lines ? `line ${Math.min((song.line ?? 0) + 1, song.lines)} of ${song.lines}` : "";
}

// Signed out: nothing of the last account's stays on screen.
export function forget(): void {
  nowPlaying.song = null;
  nowPlaying.dismissed = 0;
}

// Hides the bar for this song, until another plays or you go back into it.
export function dismiss(): void {
  nowPlaying.dismissed = nowPlaying.song?.songId ?? 0;
}

export function shown(): NowPlaying | null {
  const song = nowPlaying.song;
  return song && song.songId !== nowPlaying.dismissed ? song : null;
}

// What the bars ask of Spotify: the bound service, or a stand-in in tests.
export interface SpotifyPlayback {
  Status(): Promise<{ enabled: boolean; connected: boolean }>;
  PlayingSong(): Promise<{ songId: number }>;
  NowPlaying(songId: number): Promise<{ playing: boolean }>;
  Pause(): Promise<void>;
  Resume(): Promise<void>;
}

type Titles = () => Promise<{ id: number; title: string; artist: string }[] | null>;

// Keeps the song shown up with Spotify while a bar is on screen: once Spotify is connected, it asks what's playing
// every 15 seconds, whenever you move to another screen, and when the page comes back into view. It returns the way
// to stop.
export function watchSpotify(spotify: SpotifyPlayback = Spotify, list: Titles = Songs.List): () => void {
  let titles: Record<number, { title: string; artist: string }> = {};
  const titleOf = async (id: number) => {
    if (!(id in titles)) {
      titles = Object.fromEntries(((await list()) ?? []).map((s) => [s.id, { title: s.title, artist: s.artist }]));
    }
    return titles[id];
  };
  const check = async () => {
    if (document.hidden) {
      return;
    }
    try {
      const playing = await spotify.PlayingSong();
      const now = playing.songId > 0 ? await spotify.NowPlaying(playing.songId) : null;
      const found = playing.songId > 0 ? await titleOf(playing.songId) : undefined;
      fromSpotify(playing.songId, now?.playing ?? false, () => found);
    } catch {
      // Only a hint: when Spotify can't be asked, the bar stays as it was.
    }
  };

  let timer = 0;
  let connected = false;
  let stopped = false;
  const onChange = () => {
    if (connected) {
      void check();
    }
  };
  spotify
    .Status()
    .then((s) => {
      if (stopped || !s.enabled || !s.connected) {
        return;
      }
      connected = true;
      void check();
      timer = window.setInterval(onChange, 15_000);
    })
    .catch(() => undefined);
  document.addEventListener("visibilitychange", onChange);
  window.addEventListener("hashchange", onChange);
  return () => {
    stopped = true;
    window.clearInterval(timer);
    document.removeEventListener("visibilitychange", onChange);
    window.removeEventListener("hashchange", onChange);
  };
}

// Whether the song shown can be played or paused from any screen: a Spotify song can; YouTube's video plays only in
// the song view.
export function canToggle(song: NowPlaying | null): boolean {
  return song?.player === "spotify";
}

// Plays or pauses the Spotify song shown, saying so at once and taking it back if Spotify refuses, whose error it
// passes on to show.
export async function togglePlay(spotify: Pick<SpotifyPlayback, "Pause" | "Resume"> = Spotify): Promise<void> {
  const song = nowPlaying.song;
  if (!song || !canToggle(song)) {
    return;
  }
  const was = song.playing;
  nowPlaying.song = { ...song, playing: !was };
  try {
    await (was ? spotify.Pause() : spotify.Resume());
  } catch (err) {
    if (nowPlaying.song?.songId === song.songId) {
      nowPlaying.song = { ...nowPlaying.song, playing: was };
    }
    throw err;
  }
}
