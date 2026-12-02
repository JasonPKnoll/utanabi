import { Service as Songs } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import { Service as Spotify } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/spotify";
import { fromSpotify, type SpotifyControls } from "./nowPlaying.svelte";

// Off the song view, what's playing on your Spotify, for the bar that shows it (the desktop's bar back to the song,
// the phone's mini player). While Spotify is connected it asks every 15 seconds, and whenever you move to another
// screen or the page comes back into view, so the bar says whether the song still plays, shows a song of yours
// started in the Spotify app, and goes when the music stops. Returns the way to stop.
export function followSpotify(): () => void {
  let titles: Map<number, { title: string; artist: string }> | null = null;

  async function titleOf(id: number) {
    if (!titles?.has(id)) {
      titles = new Map(((await Songs.List()) ?? []).map((s) => [s.id, { title: s.title, artist: s.artist }]));
    }
    return titles.get(id);
  }

  async function check() {
    if (document.hidden) {
      return;
    }
    try {
      const playing = await Spotify.PlayingSong();
      const now = playing.songId > 0 ? await Spotify.NowPlaying(playing.songId) : null;
      const found = playing.songId > 0 ? await titleOf(playing.songId) : undefined;
      fromSpotify(playing.songId, now?.playing ?? false, () => found);
    } catch {
      // Only a hint: when Spotify can't be asked, the bar stays as it was.
    }
  }

  let timer = 0;
  let connected = false;
  let stopped = false;
  const onChange = () => {
    if (connected) {
      void check();
    }
  };
  void Spotify.Status()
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

export const spotifyControls: SpotifyControls = {
  pause: () => Spotify.Pause(),
  resume: () => Spotify.Resume(),
};
