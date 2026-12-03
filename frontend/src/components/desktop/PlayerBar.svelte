<script lang="ts">
  import PauseIcon from "@lucide/svelte/icons/pause";
  import PlayIcon from "@lucide/svelte/icons/play";
  import XIcon from "@lucide/svelte/icons/x";
  import { toAppError } from "../../lib/errors";
  import { initial } from "../../lib/lyrics";
  import { canToggle, dismiss, lineOf, resumeLast, shown, togglePlay, watchSpotify } from "../../lib/nowPlaying.svelte";
  import { songHref } from "../../lib/route";
  import { toast } from "../../lib/toasts.svelte";
  import Button from "../kit/Button.svelte";
  import Tooltip from "../kit/Tooltip.svelte";

  // The desktop's player bar, across the bottom of the window on every screen but the song view (which has its own
  // player) while a song is playing or paused: its title and artist, play and pause, and Open song, which takes you
  // back to it at the line you were on. A Spotify song plays and pauses from here; YouTube's video plays only in the
  // song view, so its Play opens the song. It goes when the music does, or with Hide. Its height is --return-bar on
  // the page, as the phone's ReturnBar's is, so the screens and the sidebar leave room for it.
  let song = $derived(shown());
  let height = $state(0);

  $effect(() => {
    const root = document.documentElement;
    root.style.setProperty("--return-bar", song ? `${height}px` : "0px");
    return () => root.style.setProperty("--return-bar", "0px");
  });

  $effect(() => watchSpotify());

  // With nothing playing, the bar offers the song you played last, at its line.
  $effect(() => {
    if (!song) {
      void resumeLast();
    }
  });

  async function toggle() {
    const open = song ? songHref(song.songId, song.line) : undefined;
    try {
      await togglePlay();
    } catch (err) {
      toast.error(toAppError(err).message, open ? { label: "Open song", href: open } : undefined);
    }
  }

  const where = (s: NonNullable<typeof song>) =>
    s.resumed
      ? `Played last, ${lineOf(s)}`.replace(/, $/, "")
      : s.playing
        ? `Playing on ${s.player === "spotify" ? "Spotify" : "YouTube"}`
        : "Paused";
</script>

{#if song}
  {@const open = songHref(song.songId, song.line)}
  <section class="player" aria-label="Player" bind:clientHeight={height}>
    <div class="now">
      <span class="tile" aria-hidden="true">{initial(song.title)}</span>
      <span class="text">
        <span class="title selectable">{song.title}</span>
        <span class="sub"><span class="selectable">{song.artist || "Unknown artist"}</span> · {where(song)}</span>
      </span>
    </div>

    <div class="controls">
      {#if canToggle(song)}
        <Tooltip text={song.playing ? "Pause" : "Play"} side="top" variant="secondary" onclick={toggle}>
          {#if song.playing}<PauseIcon size={16} />{:else}<PlayIcon size={16} />{/if}
        </Tooltip>
      {:else}
        <Tooltip text="Play in the song view" side="top">
          {#snippet trigger({ props })}
            <a {...props} class="play" href={open} aria-label="Play in the song view"><PlayIcon size={16} /></a>
          {/snippet}
        </Tooltip>
      {/if}
    </div>

    <div class="end">
      <Button href={open}>Open song</Button>
      <Tooltip text="Hide" side="top" onclick={dismiss}><XIcon size={16} /></Tooltip>
    </div>
  </section>
{/if}

<style>
  .player {
    position: fixed;
    right: 0;
    bottom: 0;
    left: 0;
    z-index: 20;
    box-sizing: border-box;
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
    align-items: center;
    gap: var(--space-5);
    height: var(--space-8);
    padding: 0 var(--space-5);
    border-top: 1px solid var(--hairline);
    background: color-mix(in srgb, var(--surface) 55%, var(--bg));
    font-size: var(--text-body);
  }

  .now {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-width: 0;
  }

  .tile {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    border-radius: var(--radius-control);
    background: var(--surface-strong);
    font-weight: 700;
  }

  .text {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  .title,
  .sub {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .title {
    font-weight: 650;
  }

  .sub {
    color: var(--muted);
    font-size: var(--text-small);
  }

  .controls {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }

  /* Play and pause, round, as a player's are. */
  .controls :global(.k-button),
  .play {
    box-sizing: border-box;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    min-height: 36px;
    padding: 0;
    border: 1px solid var(--hairline-strong);
    border-radius: var(--radius-pill);
    background: var(--surface);
    color: var(--fg);
  }

  .play:hover {
    background: var(--surface-strong);
  }

  .end {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: var(--space-2);
  }

  .end :global(.k-button.quiet) {
    width: var(--space-6);
    padding: 0;
    color: var(--muted);
  }
</style>
