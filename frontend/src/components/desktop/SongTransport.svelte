<script lang="ts">
  import PauseIcon from "@lucide/svelte/icons/pause";
  import PlayIcon from "@lucide/svelte/icons/play";
  import SkipBackIcon from "@lucide/svelte/icons/skip-back";
  import SkipForwardIcon from "@lucide/svelte/icons/skip-forward";
  import StepBackIcon from "@lucide/svelte/icons/step-back";
  import StepForwardIcon from "@lucide/svelte/icons/step-forward";
  import type { Snippet } from "svelte";
  import { initial } from "../../lib/lyrics";
  import { formatKeys } from "../../lib/shortcuts.svelte";
  import { formatDuration } from "../../lib/sources";
  import Tooltip from "../kit/Tooltip.svelte";

  // The desktop song view's own player bar, across the bottom of the window (the desktop's PlayerBar is for every
  // other screen): the song with where you are in it ("YouTube · Line 12 of 38"), then the previous line, play or
  // pause (the one accent button, the player's own: Spotify or the song's video, off without one), and the next line
  // over how far through the song you are, and the keys that drive it. For a song opened from a list, Previous song,
  // Up next, and Next song come before actions, the bar's own buttons at the end, such as Pin line.
  let {
    title,
    line,
    lines,
    elapsedMs = null,
    durationMs = 0,
    playerName = "",
    canPlay = false,
    playing = false,
    onplay,
    onprev,
    onnext,
    actions,
    upNext = "",
    previousSong = "",
    onsong,
    needsTap = false,
  }: {
    title: string;
    // The line you're on (from 0) and how many there are.
    line: number;
    lines: number;
    elapsedMs?: number | null;
    durationMs?: number;
    // What the song plays along with, such as "YouTube".
    playerName?: string;
    canPlay?: boolean;
    playing?: boolean;
    onplay: () => void;
    onprev: () => void;
    onnext: () => void;
    actions?: Snippet;
    // The songs either side of this one in the list it was opened from, by title ("" for none), and opening one.
    upNext?: string;
    previousSong?: string;
    onsong?: (by: 1 | -1) => void;
    // The song opened to play by itself, and the browser wouldn't start it: Play needs a press.
    needsTap?: boolean;
  } = $props();

  const progress = $derived(
    elapsedMs !== null && durationMs > 0 ? Math.min(1, Math.max(0, elapsedMs / durationMs)) : null,
  );
  const where = $derived(
    [playerName, needsTap ? "Press Play to start" : lines > 0 ? `Line ${line + 1} of ${lines}` : ""]
      .filter((s) => s !== "")
      .join(" · "),
  );
  const queued = $derived(upNext !== "" || previousSong !== "");
</script>

<footer class="transport" aria-label="Player">
  <div class="now">
    <span class="tile" aria-hidden="true">{initial(title)}</span>
    <span class="text">
      <span class="title selectable">{title}</span>
      <span class="where">{where}</span>
    </span>
  </div>

  <div class="middle">
    <div class="buttons">
      <Tooltip text="Previous line" shortcut={formatKeys("ArrowUp")} side="top" disabled={line <= 0} onclick={onprev}>
        <SkipBackIcon size={16} fill="currentColor" />
      </Tooltip>
      <Tooltip text={playing ? "Pause" : "Play"} shortcut={formatKeys("Space")} side="top">
        {#snippet trigger({ props })}
          <button
            {...props}
            type="button"
            class="play"
            aria-label={playing ? "Pause" : "Play"}
            disabled={!canPlay}
            onclick={onplay}
          >
            {#if playing}<PauseIcon size={18} fill="currentColor" />{:else}<PlayIcon
                size={18}
                fill="currentColor"
              />{/if}
          </button>
        {/snippet}
      </Tooltip>
      <Tooltip
        text="Next line"
        shortcut={formatKeys("ArrowDown")}
        side="top"
        disabled={line >= lines - 1}
        onclick={onnext}
      >
        <SkipForwardIcon size={16} fill="currentColor" />
      </Tooltip>
    </div>
    <div class="progress">
      <span class="time">{progress !== null ? formatDuration(elapsedMs ?? 0) || "0:00" : ""}</span>
      <div class="track" aria-hidden="true">
        {#if progress !== null}<div class="fill" style:width={`${progress * 100}%`}></div>{/if}
      </div>
      <span class="time end">{progress !== null ? formatDuration(durationMs) : ""}</span>
    </div>
  </div>

  <div class="end">
    {#if queued}
      <!-- What plays next, from the list the song was opened from, with the songs either side a click away. -->
      <div class="queue">
        <Tooltip
          text={previousSong ? `Previous song: ${previousSong}` : "Previous song"}
          shortcut={formatKeys("Shift+P")}
          side="top"
          disabled={!previousSong}
          onclick={() => onsong?.(-1)}
        >
          <StepBackIcon size={16} />
        </Tooltip>
        <span class="text">
          <span class="label">Up next</span>
          <span class="title selectable" class:none={!upNext}>{upNext || "Nothing after this"}</span>
        </span>
        <Tooltip
          text={upNext ? `Next song: ${upNext}` : "Next song"}
          shortcut={formatKeys("Shift+N")}
          side="top"
          disabled={!upNext}
          onclick={() => onsong?.(1)}
        >
          <StepForwardIcon size={16} />
        </Tooltip>
      </div>
    {/if}
    {@render actions?.()}
  </div>
</footer>

<style>
  .transport {
    box-sizing: border-box;
    display: grid;
    grid-template-columns: minmax(200px, 1fr) minmax(240px, 480px) minmax(0, 1fr);
    align-items: center;
    gap: var(--space-5);
    height: 72px;
    padding: 0 var(--space-5);
    border-top: 1px solid var(--hairline);
    background: color-mix(in srgb, var(--surface) 55%, var(--bg));
    font-size: var(--text-body);
    user-select: none;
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
  .where {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .title {
    font-weight: 650;
  }

  .where {
    color: var(--muted);
    font-size: var(--text-label);
    font-variant-numeric: tabular-nums;
  }

  .middle {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-1);
  }

  .buttons {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }

  .transport .buttons :global(.k-button.quiet) {
    width: 32px;
    min-height: 32px;
    padding: 0;
    border-radius: var(--radius-pill);
  }

  .play {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    padding: 0;
    border: 0;
    border-radius: var(--radius-pill);
    background: var(--accent);
    color: var(--on-accent);
    transition: background var(--duration-quick) var(--ease-out);
  }

  .play:hover:not(:disabled) {
    background: var(--accent-strong);
  }

  .play:disabled {
    opacity: 0.45;
  }

  .progress {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    width: 100%;
    color: var(--muted);
    font-size: var(--text-label);
    font-variant-numeric: tabular-nums;
  }

  .time {
    width: 40px;
  }

  .time.end {
    text-align: right;
  }

  .track {
    flex: 1;
    height: 4px;
    border-radius: var(--radius-pill);
    background: var(--surface-strong);
    overflow: hidden;
  }

  .fill {
    height: 100%;
    border-radius: var(--radius-pill);
    background: var(--accent);
  }

  .queue {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
  }

  .queue :global(.k-button.quiet) {
    flex: none;
    width: 32px;
    min-height: 32px;
    padding: 0;
    border-radius: var(--radius-pill);
  }

  .queue .text {
    min-width: 96px;
    max-width: 200px;
  }

  .label {
    color: var(--muted);
    font-size: var(--text-label);
  }

  .queue .title {
    overflow: hidden;
    font-weight: 600;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .queue .title.none {
    color: var(--muted);
    font-weight: 400;
  }

  .end {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: var(--space-2);
    min-width: 0;
  }
</style>
