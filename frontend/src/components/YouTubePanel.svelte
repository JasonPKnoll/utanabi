<script lang="ts">
  import LinkIcon from "@lucide/svelte/icons/link";
  import PauseIcon from "@lucide/svelte/icons/pause";
  import PlayIcon from "@lucide/svelte/icons/play";
  import TimerIcon from "@lucide/svelte/icons/timer";
  import type { Line } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import {
    Service as YouTube,
    type Video,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/youtube";
  import { toAppError, type AppError } from "../lib/errors";
  import { clockAt, hasTimes, lineAt, lyricsTime, steer, trackTime, type Clock } from "../lib/follow";
  import {
    buffering,
    cued,
    embedURL,
    ended,
    errorNote,
    loadYouTube,
    pausedState,
    playingState,
    unstarted,
    type YouTubePlayer,
  } from "../lib/youtube";
  import TimingSheet from "./TimingSheet.svelte";
  import YouTubeVideoSheet from "./YouTubeVideoSheet.svelte";

  // The song's YouTube video, playing in the page, with its controls under it within thumb reach: the lyrics follow
  // it, read from the player every frame. Play starts it from the line you're on; a tap on a line jumps it there.
  // The video is yours for this song: found by search when the server can, or a link you paste.
  let {
    songId,
    lines,
    startMs,
    searchable,
    query,
    oncurrent,
    following = $bindable(false),
    onplaystate,
    transport = true,
    quiet = false,
    switchTo = "",
    onswitch,
    autoplay = false,
    onended,
  }: {
    songId: number;
    lines: Line[];
    // Where Play starts: the line you're on.
    startMs: number;
    searchable: boolean;
    // What to search YouTube for: the song's artist and title.
    query: string;
    oncurrent: (index: number) => void;
    following?: boolean;
    // Whether it's playing, and whether there's something to play, for a play button of the screen's own.
    onplaystate?: (playing: boolean, canPlay: boolean) => void;
    // Whether the bar has its own play button: the phone's song view has one in its player instead.
    transport?: boolean;
    // Whether the status row under the video shows only when it has something to say (no video, an error, lyrics
    // without times): the phone's song view, short of room, puts the row's buttons in its More sheet (actions).
    quiet?: boolean;
    // The other player the song can play along with, such as "YouTube", and switching to it; none when there's none.
    switchTo?: string;
    onswitch?: () => void;
    // Whether to start the video as soon as its player is ready, from the top: the next song, at the end of the one
    // before. A browser that won't start a video by itself (an iPhone's) leaves it for a tap on Play.
    autoplay?: boolean;
    // The video came to its end.
    onended?: () => void;
  } = $props();

  let video = $state<Video | null>(null);
  let looked = $state(false);
  let failure = $state<AppError | null>(null);
  let playerError = $state("");
  let frame: HTMLIFrameElement | undefined = $state();
  let player: YouTubePlayer | null = null;
  let playerState = $state(unstarted);
  // The video's clock, read from the player and steered smoothly between its readings.
  let clock: Clock | null = null;
  let timing = $state(false);
  let choosing = $state(false);
  // Autoplay starts the video once, when its player is first ready.
  let autoStarted = false;

  let synced = $derived(hasTimes(lines));
  let offset = $derived(video?.offsetMs ?? 0);
  let playing = $derived(playerState === playingState);
  $effect(() => {
    onplaystate?.(playing, !!video?.id && !playerError);
  });

  async function look() {
    try {
      video = await YouTube.Video(songId);
      failure = null;
    } catch (err) {
      failure = toAppError(err);
    } finally {
      looked = true;
    }
  }
  void look();

  // A player for each video, once its frame is on the page. The frame goes with the video, and the player with it.
  $effect(() => {
    const el = frame;
    if (!el) {
      return;
    }
    let gone = false;
    playerError = "";
    loadYouTube()
      .then((api) => {
        if (gone) {
          return;
        }
        const made = new api.Player(el, {
          events: {
            onReady: () => {
              player = made;
              if (autoplay && !autoStarted) {
                autoStarted = true;
                made.playVideo();
              }
            },
            onStateChange: (event) => changed(event.data),
            onError: (event) => (playerError = errorNote(event.data)),
          },
        });
      })
      .catch(() => (playerError = "YouTube's player didn't load."));
    return () => {
      gone = true;
      player = null;
      clock = null;
      following = false;
      playerState = unstarted;
    };
  });

  function changed(state: number) {
    const was = playerState;
    playerState = state;
    if (state === playingState || state === pausedState || state === buffering || state === ended) {
      following = true;
    }
    clock = { at: performance.now(), ms: (player?.getCurrentTime() ?? 0) * 1000, rate: 1, playing: playing };
    if (state === ended && was !== ended) {
      onended?.();
    }
  }

  // Every frame while it follows: read the player, steer the clock to it, and move the sung line with the song.
  $effect(() => {
    if (!following) {
      return;
    }
    let frameId = 0;
    let read = -1;
    let last = -2;
    const tick = () => {
      if (player) {
        const ms = player.getCurrentTime() * 1000;
        // The player says where it is a few times a second; in between, the clock counts on.
        if (ms !== read) {
          read = ms;
          clock = steer(clock, ms, playing, performance.now());
        }
        if (synced && clock) {
          const at = lineAt(lines, lyricsTime(clockAt(clock, performance.now()), offset));
          if (at >= 0 && at !== last) {
            last = at;
            oncurrent(at);
          }
        }
      }
      frameId = requestAnimationFrame(tick);
    };
    frameId = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(frameId);
  });

  // Where the video is in the lyrics' own time, offset taken off, while they follow it; null otherwise.
  export function lyricsNow(): number | null {
    return following && clock ? lyricsTime(clockAt(clock, performance.now()), offset) : null;
  }

  // Plays or pauses, as the play button does: Space in the song view on a computer.
  export function togglePlay() {
    if (video?.id && !playerError) {
      tap();
    }
  }

  // The status row's buttons, for a screen that keeps them elsewhere when the panel is quiet.
  export function actions(): { label: string; run: () => void }[] {
    const list: { label: string; run: () => void }[] = [];
    if (video?.id && following && synced) {
      list.push({ label: "Lyrics timing", run: () => (timing = true) });
    }
    list.push({ label: "Choose the video", run: () => (choosing = true) });
    return list;
  }

  // Jumps the video to ms, such as the start of a line tapped while the lyrics follow.
  export function seek(ms: number) {
    if (!player) {
      return;
    }
    const to = trackTime(Math.max(0, ms), offset);
    player.seekTo(to / 1000, true);
    clock = { at: performance.now(), ms: to, rate: 1, playing };
  }

  function tap() {
    if (!player) {
      return;
    }
    if (playing) {
      player.pauseVideo();
      return;
    }
    if (playerState === unstarted || playerState === cued || playerState === ended) {
      // Not started yet: from the line you're on.
      player.seekTo(trackTime(Math.max(0, startMs), offset) / 1000, true);
    }
    player.playVideo();
  }

  // Your timing while you slide it, before it's saved, and once you let go.
  function previewOffset(ms: number) {
    if (video) {
      video = { ...video, offsetMs: ms };
    }
  }

  async function setOffset(ms: number) {
    previewOffset(ms);
    try {
      await YouTube.SetOffset(songId, ms);
    } catch (err) {
      failure = toAppError(err);
    }
  }

  async function saveLink(link: string) {
    video = await YouTube.SetVideo(songId, link);
    failure = null;
  }

  async function searchAgain() {
    await YouTube.ForgetVideo(songId);
    looked = false;
    await look();
  }

  // What the bar says: a short line, and under it, when there's more to say, a shorter one, so the controls stay one
  // row on a phone.
  function note(): { main: string; sub: string } {
    if (failure) {
      return { main: failure.message, sub: "" };
    }
    if (!looked) {
      return { main: "Looking for the video…", sub: "" };
    }
    if (!video?.id) {
      return { main: searchable ? "No video found" : "No video yet", sub: "Add a YouTube link" };
    }
    if (playerError) {
      return { main: playerError, sub: "" };
    }
    if (following) {
      return { main: playing ? "Playing on YouTube" : "Paused", sub: synced ? "" : "Lyrics aren't synced" };
    }
    return { main: "Play the video", sub: "" };
  }
  let said = $derived(note());
  let speaks = $derived(!quiet || !video?.id || !!playerError || failure !== null || (following && !synced));
</script>

<div class="youtube">
  {#if video?.id}
    {#key video.id}
      <!-- The page sends no referrer, but YouTube's player won't play without knowing the page it's on. -->
      <iframe
        bind:this={frame}
        class="video"
        title={video.title || "The song's video on YouTube"}
        src={embedURL(video.id, window.location.origin)}
        allow="autoplay; encrypted-media; picture-in-picture"
        referrerpolicy="strict-origin-when-cross-origin"
        allowfullscreen
      ></iframe>
    {/key}
  {/if}
  {#if speaks}<div class="controls">
      {#if transport}
        <button
          type="button"
          class="play"
          disabled={!video?.id || !!playerError}
          aria-label={playing ? "Pause the video" : "Play the video"}
          onclick={tap}
        >
          {#if playing}
            <PauseIcon fill="currentColor" />
          {:else}
            <PlayIcon fill="currentColor" />
          {/if}
        </button>
      {/if}
      <p class="note" class:alert={failure !== null} role="status">
        <span class="main">{said.main}</span>
        {#if said.sub}<span class="sub">{said.sub}</span>{/if}
      </p>
      {#if following && synced}
        <button type="button" class="icon-button" aria-label="Lyrics timing" onclick={() => (timing = true)}>
          <TimerIcon size={22} />
        </button>
      {/if}
      <button type="button" class="icon-button" aria-label="Choose the video" onclick={() => (choosing = true)}>
        <LinkIcon size={22} />
      </button>
    </div>{/if}
</div>

{#if timing && video}
  <TimingSheet
    offsetMs={video.offsetMs}
    offsetSet={video.offsetMs !== 0}
    {lines}
    now={() => (clock ? clockAt(clock, performance.now()) : 0)}
    onpreview={previewOffset}
    onchange={setOffset}
    onreset={() => setOffset(0)}
    onclose={() => (timing = false)}
  />
{/if}

{#if choosing}
  <YouTubeVideoSheet
    {video}
    {searchable}
    {query}
    onsave={saveLink}
    onsearch={searchAgain}
    {switchTo}
    {onswitch}
    onclose={() => (choosing = false)}
  />
{/if}

<style>
  .youtube {
    position: sticky;
    bottom: 0;
    margin-top: auto;
    padding: 12px 0 max(16px, env(safe-area-inset-bottom));
    background: linear-gradient(to bottom, transparent, var(--bg) 24px);
  }

  /* YouTube asks for an embedded player of at least 200 pixels each way. */
  .video {
    display: block;
    width: 100%;
    min-width: 200px;
    height: 200px;
    border: 0;
    border-radius: 14px;
    background: var(--surface);
  }

  .controls {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-top: 10px;
  }

  .play {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 52px;
    height: 52px;
    border: 0;
    border-radius: 50%;
    background: var(--accent);
    color: var(--on-accent);
  }

  .play:disabled {
    opacity: 0.6;
  }

  .note {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 1px;
    margin: 0;
    font-size: 0.875rem;
    color: var(--fg);
  }

  .note .main {
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    overflow: hidden;
  }

  .note .sub {
    overflow: hidden;
    color: var(--muted);
    font-size: 0.8125rem;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .note.alert {
    padding: 0;
    background: transparent;
  }
</style>
