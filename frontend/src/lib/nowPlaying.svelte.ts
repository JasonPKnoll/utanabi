// The song you were listening to, so the other screens can take you back to it. The song view keeps it up to date
// while its lyrics follow Spotify or YouTube, with the line you're on; off the song view a slim bar shows it, and asks
// Spotify now and then what's playing, so it shows a song of yours started in the Spotify app too, and goes when the
// music does. YouTube's player lives in the song view, so its video stops when you leave, and the bar says so.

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
  if (shown && shown.player !== "spotify") {
    return;
  }
  if (songId <= 0) {
    nowPlaying.song = null;
    return;
  }
  if (shown?.songId === songId) {
    nowPlaying.song = { ...shown, playing };
    return;
  }
  const found = find(songId);
  // A paused song you didn't start here isn't worth a bar of its own.
  nowPlaying.song = found && playing ? { songId, ...found, player: "spotify", playing } : null;
}

export interface SpotifyControls {
  pause(): Promise<void>;
  resume(): Promise<void>;
}

// Plays or pauses a Spotify song from off the song view, such as the phone's mini player: shown at once, and put back
// when Spotify refuses, with the error passed on for the caller to say. A YouTube video plays only in the song view,
// so it's left alone.
export async function togglePlaying(controls: SpotifyControls): Promise<void> {
  const song = nowPlaying.song;
  if (!song || song.player !== "spotify") {
    return;
  }
  const playing = !song.playing;
  nowPlaying.song = { ...song, playing };
  try {
    await (playing ? controls.resume() : controls.pause());
  } catch (err) {
    if (nowPlaying.song?.songId === song.songId) {
      nowPlaying.song = { ...nowPlaying.song, playing: song.playing };
    }
    throw err;
  }
}

// Hides the bar for this song, until another plays or you go back into it.
export function dismiss(): void {
  nowPlaying.dismissed = nowPlaying.song?.songId ?? 0;
}

export function shown(): NowPlaying | null {
  const song = nowPlaying.song;
  return song && song.songId !== nowPlaying.dismissed ? song : null;
}
