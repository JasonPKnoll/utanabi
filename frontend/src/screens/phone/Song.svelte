<script lang="ts">
  import ChevronLeftIcon from "@lucide/svelte/icons/chevron-left";
  import EllipsisIcon from "@lucide/svelte/icons/ellipsis";
  import { untrack } from "svelte";
  import type { RubyPart, Word } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import AddToPlaylist from "../../components/AddToPlaylist.svelte";
  import FavouriteButton from "../../components/FavouriteButton.svelte";
  import ReadingSheet from "../../components/phone/ReadingSheet.svelte";
  import SongMoreSheet from "../../components/phone/SongMoreSheet.svelte";
  import SongPlayer from "../../components/phone/SongPlayer.svelte";
  import SongLyrics from "../../components/SongLyrics.svelte";
  import SpotifyBar from "../../components/SpotifyBar.svelte";
  import WordSheet from "../../components/WordSheet.svelte";
  import WordTiming from "../../components/WordTiming.svelte";
  import YouTubePanel from "../../components/YouTubePanel.svelte";
  import { readingSummary, reading } from "../../lib/reading.svelte";
  import { homeHref, songHref, studyHref } from "../../lib/route";
  import { setAutoplay } from "../../lib/queue.svelte";
  import { SongScreen } from "../../lib/song.svelte";
  import { searchFor } from "../../lib/versions";

  // The song view on the phone: a top bar with back, the title and artist, the heart, Study, and More (a sheet), the
  // lyrics, and at the bottom, in thumb reach, the player: how far through, the Reading button and Pin line, and the
  // transport, with the video or Spotify's bar above it, shown or hidden. A tapped word opens the word sheet.
  // line is the position of the line to open the song at, such as a pinned line's.
  let { id, line: openAt }: { id: number; line?: number } = $props();

  const s = untrack(() => new SongScreen(id, () => openAt));

  let readingOpen = $state(false);
  let moreOpen = $state(false);
  let addingToPlaylist = $state(false);
  // Whether the player's panel shows above the transport: the song's video, or Spotify's bar.
  let panelShown = $state(true);
  let open = $state<{ word: Word; ruby: RubyPart[]; line: number } | null>(null);
  // The top bar's height and the player's at the bottom: the line being sung is centred in the space between them,
  // not in the whole screen, so the player never covers it.
  let topHeight = $state(0);
  let dockHeight = $state(0);

  // With a keyboard (a tablet's): Space plays or pauses, and the arrow keys move from line to line, as a tap on a line
  // does. Not while you're typing, on a control that Space presses, or behind a sheet that has the keys.
  $effect(() => {
    const onkey = (event: KeyboardEvent) => {
      if (event.defaultPrevented || event.altKey || event.ctrlKey || event.metaKey || s.lines.length === 0) {
        return;
      }
      const target = event.target instanceof Element ? event.target : null;
      if (target?.closest("input, textarea, select, [contenteditable]") || document.querySelector("dialog:modal")) {
        return;
      }
      const by = { ArrowDown: 1, ArrowRight: 1, ArrowUp: -1, ArrowLeft: -1 }[event.key];
      if (by !== undefined) {
        event.preventDefault();
        s.step(by);
      } else if (event.key === " " && !target?.closest("button, a, summary, label")) {
        event.preventDefault();
        s.bar?.togglePlay();
      }
    };
    window.addEventListener("keydown", onkey);
    return () => window.removeEventListener("keydown", onkey);
  });

  async function setSung(sungAs: string) {
    if (!open) {
      return;
    }
    const now = await s.setSung(open.line, open.word.firstToken, sungAs);
    if (now && open) {
      open = { ...now, line: open.line };
    }
  }
</script>

{#snippet wordTiming(close: () => void)}
  <WordTiming
    timed={s.timed}
    synced={s.synced}
    byYou={s.timedByYou}
    sources={s.timingSources}
    canTap={s.following && s.synced > 0}
    ontap={() => {
      s.startTapping();
      close();
    }}
    onfind={s.findTimes}
    onclear={s.clearTimes}
  />
{/snippet}

<div class="screen">
  <header class="topbar" bind:clientHeight={topHeight}>
    <a class="icon-button" href={homeHref} aria-label="Back to your songs">
      <ChevronLeftIcon size={22} />
    </a>
    <div class="topbar-title">
      {#if s.song}
        <h1>{s.song.title}</h1>
        <p>{s.song.artist || "Unknown artist"}</p>
      {:else if s.loading}
        <h1>
          <span class="skeleton-wait" aria-hidden="true"><span class="ph">A song title</span></span>
          <span class="visually-hidden">Loading the song</span>
        </h1>
        <p class="skeleton-wait" aria-hidden="true"><span class="ph">Artist name</span></p>
      {/if}
    </div>
    {#if s.song}
      <FavouriteButton look="bar" on={s.song.favourite} onclick={s.toggleFavourite} size={22} />
      <a class="study" href={studyHref(id)}>Study</a>
      <button
        type="button"
        class="icon-button"
        aria-haspopup="dialog"
        aria-label="More: playback, playlist, timing, theme, and delete"
        onclick={() => (moreOpen = true)}
      >
        <EllipsisIcon size={22} />
      </button>
    {/if}
  </header>

  {#if s.failure?.code === "not_found"}
    <main class="center">
      <p class="empty-title">This song isn't in your library</p>
      <a class="button primary" href={homeHref}>Back to your songs</a>
    </main>
  {:else if s.failure}
    <main class="center">
      <p class="alert" role="alert">{s.failure.message}</p>
    </main>
  {:else}
    <main style:--top-space="{topHeight}px" style:--player-space="{dockHeight}px">
      <SongLyrics {s} onword={(at) => (open = s.wordAt(at))} />
    </main>

    <div class="dock" bind:clientHeight={dockHeight}>
      {#if s.tappingOn}
        <section class="tapper" aria-label="Tap along">
          <div class="tapper-head">
            <p class="tapper-note" role="status">{s.tapNote || s.tapProgress}</p>
            <button type="button" class="button" onclick={s.stopTapping}>Done</button>
          </div>
          <!-- A tap lands on press, not on release, so it's as close to the word as a finger can be. -->
          <button
            type="button"
            class="button primary tap"
            onpointerdown={(event) => {
              event.preventDefault();
              s.tap();
            }}
            onclick={(event) => {
              if (event.detail === 0) {
                s.tap();
              }
            }}>Tap</button
          >
        </section>
      {/if}
      {#if s.song && s.player}
        <div id="song-player-panel" class="player-panel" class:collapsed={!panelShown}>
          {#if s.player === "spotify"}
            <SpotifyBar
              bind:this={s.bar}
              bind:following={s.following}
              onplaystate={s.playState}
              transport={false}
              songId={id}
              lines={s.lines}
              startMs={s.lines[s.current]?.startMs ?? 0}
              oncurrent={s.follow}
              switchTo={s.available.includes("youtube") ? "YouTube" : ""}
              lyricsMs={s.song.durationMs ?? 0}
              query={searchFor(s.song.title, s.song.artist)}
              onswitch={() => s.choosePlayer("youtube")}
              onsong={(other) => (window.location.hash = songHref(other))}
              autoplay={s.autoplay}
              onended={s.ended}
            />
          {:else}
            <YouTubePanel
              bind:this={s.bar}
              bind:following={s.following}
              onplaystate={s.playState}
              transport={false}
              quiet
              songId={id}
              lines={s.lines}
              startMs={s.lines[s.current]?.startMs ?? 0}
              searchable={s.youtubeSearch}
              query={searchFor(s.song.title, s.song.artist)}
              oncurrent={s.follow}
              switchTo={s.available.includes("spotify") ? "Spotify" : ""}
              onswitch={() => s.choosePlayer("spotify")}
              autoplay={s.autoplay}
              onended={s.ended}
            />
          {/if}
        </div>
      {/if}
      <SongPlayer
        line={s.current}
        lines={s.lines.length}
        elapsedMs={s.elapsedMs}
        durationMs={s.song?.durationMs ?? 0}
        summary={readingSummary(reading.value)}
        onreading={() => (readingOpen = true)}
        pinned={s.linePinned}
        pinBusy={s.pins.busy}
        canPin={!!s.currentLine?.text}
        onpin={s.pinLine}
        canPlay={!!s.player && s.canPlay}
        playing={!!s.player && s.playing}
        onplay={() => s.bar?.togglePlay()}
        onseek={(ms) => s.bar?.seek(ms)}
        onprev={() => s.step(-1)}
        onnext={() => s.step(1)}
        panel={!!s.song && !!s.player}
        {panelShown}
        onpanel={() => (panelShown = !panelShown)}
        upNext={s.upNext?.title ?? ""}
        onskip={() => s.skip(1)}
        needsTap={s.needsTap}
      />
    </div>

    {#if open}
      <WordSheet word={open.word} ruby={open.ruby} onclose={() => (open = null)} onsung={setSung} />
    {/if}

    {#if addingToPlaylist && s.song}
      <AddToPlaylist songs={[{ id: s.song.id, title: s.song.title }]} onclose={() => (addingToPlaylist = false)} />
    {/if}

    {#if readingOpen}
      <ReadingSheet englishSetup={s.englishSetup} onclose={() => (readingOpen = false)} />
    {/if}

    {#if moreOpen}
      <SongMoreSheet
        source={s.source}
        deleting={s.deleting}
        players={s.available}
        player={s.player}
        onplayer={s.choosePlayer}
        playerActions={s.player === "youtube" ? (s.bar?.actions?.() ?? []) : []}
        onplaylist={() => (addingToPlaylist = true)}
        ondelete={s.remove}
        onclose={() => (moreOpen = false)}
        timing={wordTiming}
        queueName={s.queueName}
        previousSong={s.previousSong?.title ?? ""}
        nextSong={s.upNext?.title ?? ""}
        onsong={s.skip}
        autoplay={s.autoplayOn}
        onautoplay={setAutoplay}
      />
    {/if}
  {/if}
</div>

<style>
  .dock {
    position: sticky;
    bottom: 0;
    margin-top: auto;
  }

  /* Study, a pill with its word, between the heart and More. Its box is 36px, as the mockup draws it, and it answers
     a touch 4px further each way, so it's 44px to a thumb. */
  .study {
    position: relative;
    flex: none;
    display: inline-flex;
    align-items: center;
    height: 36px;
    margin: 0 var(--space-1);
    padding: 0 var(--space-4);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-pill);
    background: var(--surface);
    color: var(--fg);
    font-size: var(--text-small);
    font-weight: 600;
    text-decoration: none;
  }

  .study::after {
    content: "";
    position: absolute;
    inset: -4px;
  }

  /* The player panel, above its transport: the song's video, or Spotify's bar, without a play button of its own.
     Hidden, it's still there, so a video keeps playing and the lyrics keep following it. */
  .player-panel {
    background: var(--bg);
  }

  .player-panel.collapsed {
    block-size: 0;
    overflow: hidden;
    visibility: hidden;
  }

  .player-panel :global(.actions),
  .player-panel :global(.youtube) {
    position: static;
    padding: var(--space-2) 0;
    background: none;
  }

  .tapper {
    padding: 12px 12px 4px;
    border-radius: 18px 18px 0 0;
    background: var(--surface);
  }

  .tapper-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 10px;
  }

  .tapper-head .button {
    flex: none;
    padding: 0 22px;
  }

  .tapper-note {
    margin: 0;
    font-size: 0.9375rem;
    color: var(--muted);
  }

  .tap {
    width: 100%;
    min-height: 72px;
    font-size: 1.25rem;
    touch-action: manipulation;
    user-select: none;
    -webkit-user-select: none;
  }

  main {
    flex: 1;
    display: flex;
    flex-direction: column;
    padding: 8px 0 max(32px, env(safe-area-inset-bottom));
  }

  .center {
    justify-content: center;
    align-items: center;
    gap: 16px;
    text-align: center;
  }

  .center .button {
    flex: none;
  }
</style>
