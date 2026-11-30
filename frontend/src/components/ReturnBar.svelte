<script lang="ts">
  import { Service as Songs } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import { Service as Spotify } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/spotify";
  import { initial } from "../lib/lyrics";
  import { dismiss, fromSpotify, shown } from "../lib/nowPlaying.svelte";
  import { songHref } from "../lib/route";

  // A slim bar at the bottom of every screen but the song view, for the song you were listening to: a tap takes you
  // back to it, at the line you were on. While Spotify is connected it asks every 15 seconds, and whenever you move to
  // another screen or the page comes back into view, what's playing, so it says whether the song still plays, shows a song of yours started in
  // the Spotify app, and goes when the music stops. Its height is --return-bar on the page, so the screens' own bottom
  // bars sit above it.
  let song = $derived(shown());
  let height = $state(0);

  $effect(() => {
    const root = document.documentElement;
    root.style.setProperty("--return-bar", song ? `${height}px` : "0px");
    return () => root.style.setProperty("--return-bar", "0px");
  });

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

  $effect(() => {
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
  });
</script>

{#if song}
  <aside class="return" aria-label="The song you were listening to" bind:clientHeight={height}>
    <div class="bar">
      <a class="back" href={songHref(song.songId, song.line)}>
        <span class="tile" aria-hidden="true">
          {#if song.playing}
            <span class="eq"><span></span><span></span><span></span></span>
          {:else}
            {initial(song.title)}
          {/if}
        </span>
        <span class="text">
          <span class="title"><span class="visually-hidden">Back to </span>{song.title}</span>
          <span class="sub">
            {song.playing ? `Playing on ${song.player === "spotify" ? "Spotify" : "YouTube"}` : "Paused"}
          </span>
        </span>
        <svg
          class="go"
          width="20"
          height="20"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"><polyline points="9 18 15 12 9 6" /></svg
        >
      </a>
      <button type="button" class="icon-button close" aria-label="Hide" onclick={dismiss}>
        <svg
          width="20"
          height="20"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          aria-hidden="true"><line x1="6" y1="6" x2="18" y2="18" /><line x1="18" y1="6" x2="6" y2="18" /></svg
        >
      </button>
    </div>
  </aside>
{/if}

<style>
  .return {
    position: fixed;
    right: 0;
    bottom: 0;
    /* Beside the sidebar, in the expanded layout. */
    left: var(--sidebar-width, 0px);
    z-index: 20;
    padding: 0 max(12px, env(safe-area-inset-right)) max(10px, env(safe-area-inset-bottom))
      max(12px, env(safe-area-inset-left));
    pointer-events: none;
  }

  .bar {
    display: flex;
    align-items: center;
    gap: 4px;
    max-width: 616px;
    margin: 0 auto;
    padding: 6px 6px 6px 8px;
    border: 1px solid var(--border);
    border-radius: 18px;
    background: var(--surface-strong);
    box-shadow: 0 6px 24px rgb(0 0 0 / 22%);
    pointer-events: auto;
  }

  .back {
    flex: 1;
    display: flex;
    align-items: center;
    gap: 12px;
    min-width: 0;
    min-height: var(--tap);
    color: var(--fg);
    text-decoration: none;
  }

  .tile {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    border-radius: 12px;
    background: var(--accent);
    color: var(--on-accent);
    font-weight: 700;
  }

  /* Three bars that rise and fall while the song plays. */
  .eq {
    display: flex;
    align-items: flex-end;
    gap: 3px;
    height: 16px;
  }

  .eq span {
    width: 4px;
    height: 100%;
    border-radius: 2px;
    background: currentColor;
    animation: eq 0.9s ease-in-out infinite alternate;
  }

  .eq span:nth-child(2) {
    animation-delay: -0.3s;
  }

  .eq span:nth-child(3) {
    animation-delay: -0.6s;
  }

  @keyframes eq {
    from {
      transform: scaleY(0.35);
    }
    to {
      transform: scaleY(1);
    }
  }

  .eq span {
    transform-origin: bottom;
  }

  .text {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  .go {
    flex: none;
    color: var(--muted);
  }

  .title,
  .sub {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .title {
    font-weight: 700;
  }

  .sub {
    color: var(--muted);
    font-size: 0.8125rem;
  }

  .close {
    color: var(--muted);
  }

  @media (prefers-reduced-motion: reduce) {
    .eq span {
      animation: none;
    }
  }
</style>
