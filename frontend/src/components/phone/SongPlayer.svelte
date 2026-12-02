<script lang="ts">
  import ChevronUpIcon from "@lucide/svelte/icons/chevron-up";
  import PauseIcon from "@lucide/svelte/icons/pause";
  import PinIcon from "@lucide/svelte/icons/pin";
  import PlayIcon from "@lucide/svelte/icons/play";
  import SkipBackIcon from "@lucide/svelte/icons/skip-back";
  import SkipForwardIcon from "@lucide/svelte/icons/skip-forward";
  import TvMinimalPlayIcon from "@lucide/svelte/icons/tv-minimal-play";
  import { formatDuration } from "../../lib/sources";

  // The phone song view's player, at the bottom in thumb reach: how far through the song you are, the Reading button
  // showing what's on (it opens the Reading sheet), Pin line for the line you're on, and the transport: the previous
  // line, play or pause (the one accent button), the next line, and the video and player panel above, shown or
  // hidden. Play is the player's (Spotify or the song's YouTube video); without one, it's off.
  let {
    line,
    lines,
    elapsedMs = null,
    durationMs = 0,
    playerName = "",
    summary,
    onreading,
    pinned = false,
    pinBusy = false,
    canPin = true,
    onpin,
    canPlay = false,
    playing = false,
    onplay,
    onprev,
    onnext,
    panel = false,
    panelShown = true,
    onpanel,
  }: {
    // The line you're on (from 0) and how many there are.
    line: number;
    lines: number;
    // How far into the song, when that's known, and how long it is.
    elapsedMs?: number | null;
    durationMs?: number;
    // What the song plays along with, such as "YouTube".
    playerName?: string;
    // What's on, such as "Furigana · Lines".
    summary: string;
    onreading: () => void;
    pinned?: boolean;
    pinBusy?: boolean;
    canPin?: boolean;
    onpin: () => void;
    canPlay?: boolean;
    playing?: boolean;
    onplay: () => void;
    onprev: () => void;
    onnext: () => void;
    // Whether there's a video and player panel to show or hide, and whether it's shown.
    panel?: boolean;
    panelShown?: boolean;
    onpanel?: () => void;
  } = $props();

  const progress = $derived(
    elapsedMs !== null && durationMs > 0 ? Math.min(1, Math.max(0, elapsedMs / durationMs)) : null,
  );
  const where = $derived(
    [lines > 0 ? `Line ${line + 1} of ${lines}` : "", playerName].filter((s) => s !== "").join(" · "),
  );
</script>

<section class="player" aria-label="Player">
  <div class="progress">
    {#if progress !== null}
      <div class="track" aria-hidden="true"><div class="fill" style:width={`${progress * 100}%`}></div></div>
    {/if}
    <div class="times">
      <span class="time">{progress !== null ? formatDuration(elapsedMs ?? 0) || "0:00" : ""}</span>
      <span class="where">{where}</span>
      <span class="time end">{progress !== null ? formatDuration(durationMs) : ""}</span>
    </div>
  </div>

  <div class="row">
    <button type="button" class="pill reading" aria-haspopup="dialog" onclick={onreading}>
      <span class="label">Reading</span>
      <span class="summary">{summary}</span>
      <ChevronUpIcon size={16} class="chevron" />
    </button>
    <button type="button" class="pill" aria-pressed={pinned} disabled={pinBusy || !canPin} onclick={onpin}>
      <PinIcon size={18} fill={pinned ? "currentColor" : "none"} />
      {pinned ? "Pinned" : "Pin line"}
    </button>
  </div>

  <div class="transport">
    <span class="spacer"></span>
    <button type="button" class="round" aria-label="Previous line" disabled={line <= 0} onclick={onprev}>
      <SkipBackIcon size={22} fill="currentColor" />
    </button>
    <button type="button" class="play" aria-label={playing ? "Pause" : "Play"} disabled={!canPlay} onclick={onplay}>
      {#if playing}
        <PauseIcon size={28} fill="currentColor" />
      {:else}
        <PlayIcon size={28} fill="currentColor" />
      {/if}
    </button>
    <button type="button" class="round" aria-label="Next line" disabled={line >= lines - 1} onclick={onnext}>
      <SkipForwardIcon size={22} fill="currentColor" />
    </button>
    {#if panel}
      <button
        type="button"
        class="video"
        aria-label="Video and player"
        aria-pressed={panelShown}
        aria-controls="song-player-panel"
        onclick={onpanel}
      >
        <TvMinimalPlayIcon size={22} />
      </button>
    {:else}
      <span class="spacer"></span>
    {/if}
  </div>
</section>

<style>
  .player {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    padding: var(--space-4) 0 max(var(--space-5), env(safe-area-inset-bottom));
    border-top: 1px solid var(--hairline);
    background: var(--bg);
  }

  .progress {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .track {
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

  .times {
    display: flex;
    justify-content: space-between;
    gap: var(--space-2);
    font-size: var(--text-label);
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  .time {
    flex: 1;
  }

  .time.end {
    text-align: right;
  }

  .where {
    flex: none;
    white-space: nowrap;
  }

  .row {
    display: flex;
    gap: var(--space-2);
  }

  .pill {
    flex: none;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    height: var(--tap);
    padding: 0 var(--space-4);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-pill);
    background: var(--surface);
    color: var(--fg);
    font: inherit;
    font-size: var(--text-small);
    font-weight: 600;
  }

  .pill[aria-pressed="true"] {
    color: var(--link);
  }

  .pill:disabled {
    opacity: 0.6;
  }

  .reading {
    flex: 1;
    min-width: 0;
  }

  .reading .label {
    flex: none;
    font-weight: 650;
  }

  .summary {
    min-width: 0;
    overflow: hidden;
    color: var(--muted);
    font-weight: 400;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .reading :global(.chevron) {
    flex: none;
    margin-left: auto;
    color: var(--muted);
  }

  .transport {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .spacer {
    width: 48px;
  }

  .round,
  .play,
  .video {
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0;
    font: inherit;
  }

  .round {
    width: 56px;
    height: 56px;
    border: 1px solid var(--hairline);
    border-radius: 50%;
    background: var(--surface);
    color: var(--fg);
  }

  .play {
    width: 72px;
    height: 72px;
    border: 0;
    border-radius: 50%;
    background: var(--accent);
    color: var(--on-accent);
  }

  .round:disabled,
  .play:disabled {
    opacity: 0.45;
  }

  .video {
    width: 48px;
    height: 48px;
    border: 0;
    border-radius: 50%;
    background: transparent;
    color: var(--muted);
  }

  .video[aria-pressed="true"] {
    color: var(--link);
  }

  .round,
  .play,
  .video,
  .pill {
    transition:
      background var(--duration-quick) var(--ease-out),
      transform var(--duration-quick) var(--ease-out);
  }

  .round:active:not(:disabled),
  .play:active:not(:disabled),
  .pill:active:not(:disabled) {
    transform: scale(0.96);
  }
</style>
