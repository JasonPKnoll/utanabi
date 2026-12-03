<script lang="ts">
  import EighthNoteIcon from "@lucide/svelte/icons/eighth-note";
  import PauseIcon from "@lucide/svelte/icons/pause";
  import PlayIcon from "@lucide/svelte/icons/play";
  import { lineOf, type NowPlaying } from "../../lib/nowPlaying.svelte";
  import { songHref } from "../../lib/route";

  // The song playing, above the phone's tab bar, or with nothing playing the one you played last: a tap opens it at
  // the line you were on, and the button plays or pauses it. A YouTube video plays only in the song view, so there
  // (and for the song played last) the button opens the song to play it.
  let { song, ontoggle }: { song: NowPlaying; ontoggle: () => void } = $props();
</script>

<aside class="mini" aria-label="Now playing">
  <a class="open" href={songHref(song.songId, song.line)}>
    <span class="art" aria-hidden="true"><EighthNoteIcon size={20} /></span>
    <span class="text">
      <span class="title">{song.title}</span>
      <span class="sub"
        >{song.resumed
          ? [song.artist, lineOf(song)].filter((s) => s !== "").join(" · ")
          : song.artist || (song.playing ? "Playing" : "Paused")}</span
      >
    </span>
  </a>
  {#if song.player === "spotify"}
    <button type="button" class="control" aria-label={song.playing ? "Pause" : "Play"} onclick={ontoggle}>
      {#if song.playing}
        <PauseIcon size={22} fill="currentColor" />
      {:else}
        <PlayIcon size={22} fill="currentColor" />
      {/if}
    </button>
  {:else}
    <a
      class="control"
      href={songHref(song.songId, song.line)}
      aria-label={song.resumed ? "Continue where you left off" : "Play"}
    >
      <PlayIcon size={22} fill="currentColor" />
    </a>
  {/if}
</aside>

<style>
  .mini {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    min-height: 56px;
    padding: 0 var(--space-1) 0 var(--space-2);
    box-sizing: border-box;
    border: 1px solid var(--hairline);
    border-radius: var(--radius-card);
    background: var(--surface);
  }

  .open {
    flex: 1;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-width: 0;
    min-height: var(--tap);
    color: var(--fg);
    text-decoration: none;
  }

  .open:focus-visible,
  .control:focus-visible {
    outline-offset: calc(-1 * var(--focus-offset));
  }

  .art {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    border-radius: var(--radius-control);
    background: var(--surface-strong);
    color: var(--muted);
  }

  .text {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
  }

  .title,
  .sub {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .title {
    font-size: var(--text-body);
    font-weight: 650;
    line-height: var(--leading-title);
  }

  .sub {
    font-size: var(--text-label);
    color: var(--muted);
  }

  .control {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 48px;
    height: 48px;
    padding: 0;
    border: 0;
    border-radius: var(--radius-pill);
    background: transparent;
    color: var(--fg);
    transition: background-color var(--duration-quick) var(--ease-out);
  }

  .control:active {
    background: var(--surface-strong);
  }
</style>
