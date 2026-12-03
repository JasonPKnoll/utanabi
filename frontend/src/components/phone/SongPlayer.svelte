<script lang="ts">
  import PauseIcon from "@lucide/svelte/icons/pause";
  import PinIcon from "@lucide/svelte/icons/pin";
  import PlayIcon from "@lucide/svelte/icons/play";
  import SkipBackIcon from "@lucide/svelte/icons/skip-back";
  import SkipForwardIcon from "@lucide/svelte/icons/skip-forward";
  import TvMinimalPlayIcon from "@lucide/svelte/icons/tv-minimal-play";
  import { formatDuration } from "../../lib/sources";

  // The phone song view's player, at the bottom in thumb reach, kept short so the lyrics have the room: a seek bar
  // that a thumb drags anywhere along (or taps), and one row under it, the Reading button showing what's on (it opens
  // the Reading sheet), the previous line, play or pause (the one accent button), the next line, Pin line for the line
  // you're on, and the video shown or hidden. Play is the player's (Spotify or the song's YouTube video); without one,
  // it's off, and so is seeking. Over it all, for a song opened from a list, one line says what plays next, with Skip.
  let {
    line,
    lines,
    elapsedMs = null,
    durationMs = 0,
    summary,
    onreading,
    pinned = false,
    pinBusy = false,
    canPin = true,
    onpin,
    canPlay = false,
    playing = false,
    onplay,
    onseek,
    onprev,
    onnext,
    panel = false,
    panelShown = true,
    onpanel,
    upNext = "",
    onskip,
    needsTap = false,
  }: {
    // The line you're on (from 0) and how many there are.
    line: number;
    lines: number;
    // How far into the song, when that's known, and how long it is.
    elapsedMs?: number | null;
    durationMs?: number;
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
    // Moves the song to ms, in the lyrics' own time.
    onseek?: (ms: number) => void;
    onprev: () => void;
    onnext: () => void;
    // Whether there's a video and player panel to show or hide, and whether it's shown.
    panel?: boolean;
    panelShown?: boolean;
    onpanel?: () => void;
    // The next song in the list this one was opened from, by its title, and skipping to it; "" when none plays next.
    upNext?: string;
    onskip?: () => void;
    // The song opened to play by itself, and the browser wouldn't start it: Play needs a tap.
    needsTap?: boolean;
  } = $props();

  // Where a thumb is dragging the bar to, shown until it lets go; then the song moves there.
  let dragMs = $state<number | null>(null);
  let bar: HTMLElement | undefined = $state();

  const known = $derived(elapsedMs !== null && durationMs > 0);
  const shownMs = $derived(dragMs ?? Math.min(durationMs, Math.max(0, elapsedMs ?? 0)));
  const progress = $derived(known ? shownMs / durationMs : 0);
  const seekable = $derived(known && canPlay && !!onseek);
  const where = $derived(lines > 0 ? `line ${line + 1} of ${lines}` : "");
  // What's on in two short lines, the Japanese over the rest, so it fits beside the transport on a narrow phone.
  const parts = $derived(summary.split(" · "));
  const japanese = $derived(parts[0] ?? "");
  const rest = $derived(parts.slice(1).join(" · ") || "English off");

  function at(event: PointerEvent): number {
    const box = bar!.getBoundingClientRect();
    const part = Math.min(1, Math.max(0, (event.clientX - box.left) / box.width));
    return Math.round(part * durationMs);
  }

  function down(event: PointerEvent) {
    if (!seekable) {
      return;
    }
    bar!.setPointerCapture(event.pointerId);
    dragMs = at(event);
  }

  function drag(event: PointerEvent) {
    if (dragMs !== null) {
      dragMs = at(event);
    }
  }

  function up() {
    if (dragMs !== null) {
      onseek?.(dragMs);
      dragMs = null;
    }
  }

  function key(event: KeyboardEvent) {
    if (!seekable) {
      return;
    }
    const steps: Record<string, number> = { ArrowLeft: -5000, ArrowDown: -5000, ArrowRight: 5000, ArrowUp: 5000 };
    const step = steps[event.key];
    let to: number | null = null;
    if (step !== undefined) {
      to = shownMs + step;
    } else if (event.key === "Home") {
      to = 0;
    } else if (event.key === "End") {
      to = durationMs;
    }
    if (to !== null) {
      event.preventDefault();
      onseek?.(Math.min(durationMs, Math.max(0, to)));
    }
  }
</script>

<section class="player" aria-label="Player">
  {#if upNext || needsTap}
    <!-- What plays next, in one line over the seek bar, with Skip; the previous song is in the More sheet, since the
         row below is full. -->
    <div class="next">
      <p class="next-text" role="status">
        {#if needsTap}
          <span class="tap-note">Tap Play to start this song</span>
        {:else}
          <span class="next-label">Up next</span>
          <span class="next-title">{upNext}</span>
        {/if}
      </p>
      {#if upNext && onskip}
        <button type="button" class="skip" aria-label={`Skip to ${upNext}`} onclick={onskip}>Skip</button>
      {/if}
    </div>
  {/if}
  {#if known}
    <div class="seek" class:dragging={dragMs !== null}>
      <span class="time">{formatDuration(shownMs) || "0:00"}</span>
      <div
        bind:this={bar}
        class="bar"
        class:off={!seekable}
        role="slider"
        tabindex={seekable ? 0 : -1}
        aria-label="Seek"
        aria-disabled={!seekable}
        aria-valuemin={0}
        aria-valuemax={Math.round(durationMs / 1000)}
        aria-valuenow={Math.round(shownMs / 1000)}
        aria-valuetext={[`${formatDuration(shownMs) || "0:00"} of ${formatDuration(durationMs)}`, where]
          .filter((s) => s !== "")
          .join(", ")}
        onpointerdown={down}
        onpointermove={drag}
        onpointerup={up}
        onpointercancel={() => (dragMs = null)}
        onkeydown={key}
      >
        <div class="track"><div class="fill" style:width={`${progress * 100}%`}></div></div>
        {#if seekable}<div class="thumb" style:left={`${progress * 100}%`}></div>{/if}
      </div>
      <span class="time">{formatDuration(durationMs)}</span>
    </div>
  {/if}

  <div class="row">
    <button
      type="button"
      class="reading"
      aria-haspopup="dialog"
      aria-label={`Reading: ${[japanese, rest].join(", ")}`}
      onclick={onreading}
    >
      <span class="label">{japanese}</span>
      <span class="summary">{rest}</span>
    </button>
    <button type="button" class="icon" aria-label="Previous line" disabled={line <= 0} onclick={onprev}>
      <SkipBackIcon size={20} fill="currentColor" />
    </button>
    <button type="button" class="play" aria-label={playing ? "Pause" : "Play"} disabled={!canPlay} onclick={onplay}>
      {#if playing}
        <PauseIcon size={22} fill="currentColor" />
      {:else}
        <PlayIcon size={22} fill="currentColor" />
      {/if}
    </button>
    <button type="button" class="icon" aria-label="Next line" disabled={line >= lines - 1} onclick={onnext}>
      <SkipForwardIcon size={20} fill="currentColor" />
    </button>
    <button
      type="button"
      class="icon"
      aria-label="Pin line"
      aria-pressed={pinned}
      disabled={pinBusy || !canPin}
      onclick={onpin}
    >
      <PinIcon size={20} fill={pinned ? "currentColor" : "none"} />
    </button>
    {#if panel}
      <button
        type="button"
        class="icon"
        aria-label="Video and player"
        aria-pressed={panelShown}
        aria-controls="song-player-panel"
        onclick={onpanel}
      >
        <TvMinimalPlayIcon size={20} />
      </button>
    {/if}
  </div>
</section>

<style>
  .player {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    padding: var(--space-1) 0 max(var(--space-3), env(safe-area-inset-bottom));
    border-top: 1px solid var(--hairline);
    background: var(--bg);
    user-select: none;
    -webkit-user-select: none;
  }

  /* Up next: one short line, so the lyrics keep their room. Skip draws 32px tall and answers a thumb 6px further each
     way, a full tap target. */
  .next {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: 32px;
    padding-top: var(--space-1);
  }

  .next-text {
    flex: 1;
    min-width: 0;
    display: flex;
    gap: var(--space-2);
    margin: 0;
    font-size: var(--text-small);
    white-space: nowrap;
  }

  .next-label {
    flex: none;
    color: var(--muted);
  }

  .next-title {
    overflow: hidden;
    text-overflow: ellipsis;
    font-weight: 600;
  }

  .tap-note {
    overflow: hidden;
    text-overflow: ellipsis;
    font-weight: 600;
  }

  .skip {
    position: relative;
    flex: none;
    height: 32px;
    padding: 0 var(--space-4);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-pill);
    background: var(--surface);
    color: var(--fg);
    font: inherit;
    font-size: var(--text-small);
    font-weight: 600;
  }

  .skip::after {
    content: "";
    position: absolute;
    inset: -6px -4px;
  }

  .seek {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    font-size: var(--text-label);
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  .time {
    flex: none;
    min-width: 4ch;
  }

  .time:last-child {
    text-align: right;
  }

  /* The bar answers a thumb across a tap target's height, though it draws only a thin track. */
  .bar {
    position: relative;
    flex: 1;
    height: var(--tap);
    display: flex;
    align-items: center;
    touch-action: none;
    cursor: pointer;
  }

  .bar.off {
    cursor: default;
  }

  .track {
    width: 100%;
    height: 4px;
    border-radius: var(--radius-pill);
    background: var(--surface-strong);
    overflow: hidden;
  }

  .fill {
    height: 100%;
    background: var(--accent);
  }

  .thumb {
    position: absolute;
    top: 50%;
    width: 16px;
    height: 16px;
    border-radius: 50%;
    background: var(--accent);
    transform: translate(-50%, -50%);
    transition: transform var(--duration-quick) var(--ease-out);
  }

  .dragging .thumb {
    transform: translate(-50%, -50%) scale(1.25);
  }

  .bar:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
    border-radius: var(--radius-pill);
  }

  /* No gaps between the buttons: each is already a full tap target, and the room goes to the Reading button. */
  .row {
    display: flex;
    align-items: center;
  }

  .reading {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    justify-content: center;
    height: var(--tap);
    margin-right: var(--space-1);
    padding: 0 var(--space-3);
    line-height: 1.2;
    border: 1px solid var(--hairline);
    border-radius: var(--radius-pill);
    background: var(--surface);
    color: var(--fg);
    font: inherit;
    text-align: left;
  }

  .label,
  .summary {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .label {
    font-size: var(--text-label);
    font-weight: 650;
  }

  .summary {
    font-size: var(--text-label);
    color: var(--muted);
  }

  .icon,
  .play {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: var(--tap);
    height: var(--tap);
    padding: 0;
    border: 0;
    border-radius: 50%;
    font: inherit;
  }

  .icon {
    background: transparent;
    color: var(--fg);
  }

  .icon[aria-pressed="true"] {
    color: var(--link);
  }

  .play {
    background: var(--accent);
    color: var(--on-accent);
  }

  .icon:disabled,
  .play:disabled {
    opacity: 0.45;
  }

  .icon,
  .play,
  .reading,
  .skip {
    transition:
      background var(--duration-quick) var(--ease-out),
      transform var(--duration-quick) var(--ease-out);
  }

  .icon:active:not(:disabled),
  .play:active:not(:disabled),
  .reading:active,
  .skip:active {
    transform: scale(0.94);
  }

  .icon:active:not(:disabled) {
    background: var(--surface);
  }
</style>
