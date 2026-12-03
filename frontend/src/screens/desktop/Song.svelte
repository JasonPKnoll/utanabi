<script lang="ts">
  import EllipsisIcon from "@lucide/svelte/icons/ellipsis";
  import PinIcon from "@lucide/svelte/icons/pin";
  import { untrack } from "svelte";
  import AddToPlaylist from "../../components/AddToPlaylist.svelte";
  import SongTransport from "../../components/desktop/SongTransport.svelte";
  import FavouriteButton from "../../components/FavouriteButton.svelte";
  import Button from "../../components/kit/Button.svelte";
  import Dialog from "../../components/kit/Dialog.svelte";
  import Menu from "../../components/kit/Menu.svelte";
  import type { MenuEntry } from "../../components/kit/menu";
  import Segmented from "../../components/kit/Segmented.svelte";
  import Tooltip from "../../components/kit/Tooltip.svelte";
  import SongLyrics from "../../components/SongLyrics.svelte";
  import SpotifyBar from "../../components/SpotifyBar.svelte";
  import WordDetails from "../../components/WordDetails.svelte";
  import WordTiming from "../../components/WordTiming.svelte";
  import YouTubePanel from "../../components/YouTubePanel.svelte";
  import {
    loadVideoSize,
    nextVideoSize,
    saveVideoSize,
    videoSizes,
    type Player,
    type VideoSize,
  } from "../../lib/players";
  import {
    englishChoices,
    japaneseChoices,
    reading,
    romajiStyles,
    type English,
    type Japanese,
  } from "../../lib/reading.svelte";
  import { homeHref, learnHref, settingsHref, songHref, studyHref } from "../../lib/route";
  import { setAutoplay } from "../../lib/queue.svelte";
  import { formatKeys, register } from "../../lib/shortcuts.svelte";
  import { playerNames, scrollToLine, SongScreen, stepWord, type WordPlace } from "../../lib/song.svelte";
  import { searchFor } from "../../lib/versions";

  // The song view on the desktop, after the mockup: a toolbar with where you are (Songs / the song), the heart, how the
  // Japanese is written and how much English shows (your reading settings, the same as Settings › Reading), the video's
  // size, Study this song, a View menu (romaji, which is never on the song's own controls, and the video), and More.
  // With the song's YouTube video, the video is large on the left with the selected word's details under it and the
  // lyrics on the right; otherwise the lyrics fill the window, with the player and the word in a pane on the right.
  // The player bar runs across the bottom. Keys: Space plays, ↑ and ↓ move between lines, ← and → between words, V
  // changes the video's size, and F favourites the song.
  // line is the position of the line to open the song at, such as a pinned line's.
  let { id, line: openAt }: { id: number; line?: number } = $props();

  const s = untrack(() => new SongScreen(id, () => openAt));

  let video = $state<VideoSize>(loadVideoSize());
  // The word whose details show in the word pane: picked with a click, or ← and →.
  let selected = $state<WordPlace | null>(null);
  const picked = $derived(s.wordAt(selected));
  let addingToPlaylist = $state(false);
  let timingOpen = $state(false);

  // The video sits large beside the lyrics only once there's one to play; until then the panel, which finds or takes
  // a link to one, sits in the pane on the right.
  const youtube = $derived(s.player === "youtube");
  const large = $derived(youtube && s.canPlay && video === "large");

  function setVideo(size: VideoSize) {
    video = size;
    // When storage refuses, the choice still holds until the screen closes.
    saveVideoSize(size);
  }

  function pickWord(at: WordPlace) {
    selected = at;
    if (at.line !== s.current) {
      s.select(at.line);
      scrollToLine(at.line);
    }
  }

  // Whether a bare key is the song's: not while a dialog has the keys, and not on a control the key works itself.
  function songKeys(event: KeyboardEvent, controls = "button, a, summary, label, [role='radio'], [role='menuitem']") {
    if (s.lines.length === 0 || document.querySelector("dialog:modal")) {
      return false;
    }
    const target = event.target instanceof Element ? event.target : null;
    return !target?.closest(controls);
  }

  $effect(() => {
    if (s.song === null) {
      return;
    }
    const stops = [
      register("favourite", "F", "Add to or remove from favourites", "Song", s.toggleFavourite),
      register("pin", "P", "Pin or unpin the line you're on", "Song", (event) => {
        if (!songKeys(event, "[role='radiogroup'], [role='menu']")) {
          return false;
        }
        s.pinLine();
      }),
      register("play", "Space", "Play or pause", "Song", (event) => {
        if (!songKeys(event)) {
          return false;
        }
        s.bar?.togglePlay();
      }),
      register("previous-line", "ArrowUp", "Previous line", "Song", (event) => {
        if (!songKeys(event, "[role='radiogroup'], [role='menu']")) {
          return false;
        }
        s.step(-1);
      }),
      register("next-line", "ArrowDown", "Next line", "Song", (event) => {
        if (!songKeys(event, "[role='radiogroup'], [role='menu']")) {
          return false;
        }
        s.step(1);
      }),
      register("previous-word", "ArrowLeft", "Previous word", "Song", (event) => {
        if (!songKeys(event, "[role='radiogroup'], [role='menu']")) {
          return false;
        }
        stepTo(-1);
      }),
      register("next-word", "ArrowRight", "Next word", "Song", (event) => {
        if (!songKeys(event, "[role='radiogroup'], [role='menu']")) {
          return false;
        }
        stepTo(1);
      }),
    ];
    return () => stops.forEach((stop) => stop());
  });

  $effect(() => {
    if (youtube) {
      return register("video", "V", "Video: large, small, or off", "Song", () => setVideo(nextVideoSize(video)));
    }
  });

  // The songs either side of this one in the list it was opened from.
  $effect(() => {
    if (s.queueName === "") {
      return;
    }
    const stops = [
      register("next-song", "Shift+N", "Next song", "Song", () => s.skip(1)),
      register("previous-song", "Shift+P", "Previous song", "Song", () => s.skip(-1)),
    ];
    return () => stops.forEach((stop) => stop());
  });

  function stepTo(by: 1 | -1) {
    const next = stepWord(s.lines, s.current, selected, by);
    if (next) {
      pickWord(next);
    }
  }

  const r = $derived(reading.value);
  const viewItems = $derived<MenuEntry[]>([
    { label: "Romaji", checked: r.romaji, onselect: () => reading.setRomaji(!r.romaji) },
    ...romajiStyles.map((style) => ({
      label: `Romaji as ${style.label}`,
      checked: r.romajiStyle === style.value,
      disabled: !r.romaji,
      onselect: () => reading.setRomajiStyle(style.value),
    })),
    ...(youtube
      ? [
          { separator: true } as const,
          ...videoSizes.map((v) => ({
            label: `Video ${v.label.toLowerCase()}`,
            checked: video === v.value,
            onselect: () => setVideo(v.value),
          })),
        ]
      : []),
    { separator: true },
    { label: "Autoplay the next song", checked: s.autoplayOn, onselect: () => setAutoplay(!s.autoplayOn) },
    { separator: true },
    { label: "Reading settings…", onselect: () => (window.location.hash = settingsHref) },
  ]);

  const moreItems = $derived<MenuEntry[]>([
    { label: "Add to playlist…", onselect: () => (addingToPlaylist = true) },
    { label: "Learn line by line", onselect: () => (window.location.hash = learnHref(id)) },
    { separator: true },
    ...(s.available.length > 1
      ? s.available.map((p: Player) => ({
          label: `Play along with ${playerNames[p]}`,
          checked: s.player === p,
          onselect: () => s.choosePlayer(p),
        }))
      : []),
    { label: "Word timing…", onselect: () => (timingOpen = true) },
    ...(s.source ? [{ label: `Lyrics from ${s.source}`, disabled: true, onselect: () => {} }] : []),
    { separator: true },
    { label: s.deleting ? "Deleting…" : "Delete song", danger: true, disabled: s.deleting, onselect: s.remove },
  ]);

  // Whether the line you're on is pinned, for the player bar's Pin line.
  const pinned = $derived(s.linePinned);

  // A line's right-click menu: pin or unpin it, and copy it.
  function lineMenu(i: number): MenuEntry[] {
    const line = s.lines[i];
    if (!line?.text) {
      return [];
    }
    return [
      {
        label: s.pinnedAt(i) ? "Unpin line" : "Pin line",
        shortcut: i === s.current ? "P" : undefined,
        disabled: s.pins.busy,
        onselect: () => s.togglePin(i),
      },
      { label: "Copy line", onselect: () => void navigator.clipboard?.writeText(line.text).catch(() => {}) },
    ];
  }

  // The toolbar's choices in a word each, beside the name of what they choose, so all three fit on one row.
  const shortLabels: Record<string, string> = { kanji: "Kanji", kana: "Kana", words: "Words" };
  const japaneseOptions = japaneseChoices.map((c) => ({ value: c.value, label: shortLabels[c.value] ?? c.label }));
  const englishOptions = englishChoices.map((c) => ({ value: c.value, label: shortLabels[c.value] ?? c.label }));
</script>

<div class="song">
  <header class="toolbar">
    <div class="bar">
      <nav class="crumbs" aria-label="Breadcrumb">
        <a href={homeHref}>Songs</a>
        <span aria-hidden="true">/</span>
        {#if s.song}
          <h1 class="selectable">{s.song.title}</h1>
          <span class="artist selectable">{s.song.artist || "Unknown artist"}</span>
        {:else if s.loading}
          <h1>
            <span class="skeleton-wait" aria-hidden="true"><span class="ph">A song title</span></span>
            <span class="visually-hidden">Loading the song</span>
          </h1>
        {/if}
        {#if s.song}
          <FavouriteButton
            on={s.song.favourite}
            onclick={s.toggleFavourite}
            desktop
            shortcut={formatKeys("F")}
            size={18}
          />
        {/if}
      </nav>

      {#if s.song}
        <div class="choices">
          <div class="choice">
            <span class="label" aria-hidden="true">Japanese</span>
            <Segmented
              label="Japanese"
              options={japaneseOptions}
              value={r.japanese}
              onchange={(v: Japanese) => reading.setJapanese(v)}
            />
          </div>
          <div class="choice">
            <span class="label" aria-hidden="true">English</span>
            <Segmented
              label="English"
              options={englishOptions}
              value={r.english}
              onchange={(v: English) => reading.setEnglish(v)}
            />
          </div>
          {#if youtube}
            <div class="choice">
              <span class="label" aria-hidden="true">Video</span>
              <Segmented label="Video" options={videoSizes} value={video} onchange={setVideo} />
            </div>
          {/if}
        </div>

        <div class="actions">
          <Button href={studyHref(id)}>Study this song</Button>
          <Menu label="View" items={viewItems} align="end" />
          <Menu label="More" items={moreItems} align="end">
            {#snippet icon()}<EllipsisIcon size={18} />{/snippet}
          </Menu>
        </div>
      {/if}
    </div>
  </header>

  {#if s.failure?.code === "not_found"}
    <main class="center">
      <p class="empty-title">This song isn't in your library</p>
      <Button variant="primary" href={homeHref}>Back to your songs</Button>
    </main>
  {:else if s.failure}
    <main class="center">
      <p class="alert" role="alert">{s.failure.message}</p>
    </main>
  {:else}
    <div class="body" class:large class:side={!large}>
      {#if s.song && s.player}
        <section class="media" class:video-off={youtube && video === "off"} aria-label={youtube ? "Video" : "Spotify"}>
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
        </section>
      {/if}

      <section class="word" aria-labelledby={picked ? "word-pane-title" : "word-pane-label"}>
        <div class="word-card">
          {#if picked && selected}
            {#key `${selected.line}:${selected.piece}`}
              <WordDetails
                word={picked.word}
                ruby={picked.ruby}
                headingId="word-pane-title"
                onsung={async (sungAs) => {
                  await s.setSung(picked.line, picked.word.firstToken, sungAs);
                }}
              />
            {/key}
          {:else}
            <h2 id="word-pane-label" class="visually-hidden">Word</h2>
            <p class="hint">
              {#if s.loading}&nbsp;{:else}Click a word in the line being sung to see what it means, or press
                <kbd class="k-kbd">←</kbd> and <kbd class="k-kbd">→</kbd> to move between words.{/if}
            </p>
          {/if}
        </div>
      </section>

      <main class="lyrics-pane">
        <div class="lyrics-column">
          <SongLyrics {s} {selected} onword={pickWord} menu={lineMenu} />
        </div>
        {#if s.tappingOn}
          <section class="tapper" aria-label="Tap along">
            <p class="tapper-note" role="status">{s.tapNote || s.tapProgress}</p>
            <!-- A tap lands on press, not on release, so it's as close to the word as it can be. -->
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
            <Button onclick={s.stopTapping}>Done</Button>
          </section>
        {/if}
      </main>
    </div>

    <SongTransport
      title={s.song?.title ?? ""}
      line={s.current}
      lines={s.lines.length}
      elapsedMs={s.elapsedMs}
      durationMs={s.song?.durationMs ?? 0}
      playerName={s.player ? playerNames[s.player] : ""}
      canPlay={!!s.player && s.canPlay}
      playing={!!s.player && s.playing}
      onplay={() => s.bar?.togglePlay()}
      onprev={() => s.step(-1)}
      onnext={() => s.step(1)}
      upNext={s.upNext?.title ?? ""}
      previousSong={s.previousSong?.title ?? ""}
      onsong={s.skip}
      needsTap={s.needsTap}
    >
      {#snippet actions()}
        <Tooltip
          text={pinned ? "Unpin the line you're on" : "Pin the line you're on, to practise in Learn"}
          shortcut="P"
          side="top"
        >
          {#snippet trigger({ props })}
            <button
              {...props}
              type="button"
              class="pin"
              aria-pressed={pinned}
              disabled={s.pins.busy || !s.currentLine?.text}
              onclick={s.pinLine}
            >
              <PinIcon size={16} fill={pinned ? "currentColor" : "none"} aria-hidden="true" />
              {pinned ? "Pinned" : "Pin line"}
            </button>
          {/snippet}
        </Tooltip>
        {#if s.queueName === ""}
          <span class="keys">Space play · ↑↓ lines · ←→ words{youtube ? " · V video" : ""}</span>
        {/if}
      {/snippet}
    </SongTransport>

    {#if addingToPlaylist && s.song}
      <AddToPlaylist
        songs={[{ id: s.song.id, title: s.song.title }]}
        desktop
        onclose={() => (addingToPlaylist = false)}
      />
    {/if}

    {#if timingOpen}
      <Dialog title="Word timing" cancel="Done" onclose={() => (timingOpen = false)}>
        <WordTiming
          timed={s.timed}
          synced={s.synced}
          byYou={s.timedByYou}
          sources={s.timingSources}
          canTap={s.following && s.synced > 0}
          ontap={() => {
            s.startTapping();
            timingOpen = false;
          }}
          onfind={s.findTimes}
          onclear={s.clearTimes}
        />
      </Dialog>
    {/if}
  {/if}
</div>

<style>
  .song {
    display: flex;
    flex-direction: column;
    height: 100dvh;
  }

  /* One row in a wide window: where you are, the choices, and the actions; in a narrow one the choices take a row
     of their own under the others. */
  .toolbar {
    container: song-toolbar / inline-size;
    flex: none;
    border-bottom: 1px solid var(--hairline);
  }

  .bar {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    grid-template-areas:
      "crumbs actions"
      "choices choices";
    align-items: center;
    column-gap: var(--space-4);
    row-gap: var(--space-2);
    min-height: var(--space-8);
    padding: var(--space-3) var(--space-5);
    box-sizing: border-box;
  }

  @container song-toolbar (min-width: 1400px) {
    .bar {
      grid-template-columns: minmax(0, 1fr) auto auto;
      grid-template-areas: "crumbs choices actions";
    }
  }

  .crumbs {
    grid-area: crumbs;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-width: 0;
    color: var(--muted);
  }

  .crumbs a {
    flex: none;
    color: var(--muted);
    text-decoration: none;
  }

  .crumbs a:hover {
    color: var(--fg);
  }

  h1 {
    min-width: 0;
    margin: 0;
    overflow: hidden;
    font-size: var(--text-title);
    line-height: var(--leading-title);
    font-weight: 650;
    color: var(--fg);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .artist {
    flex: 0 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .choices {
    grid-area: choices;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }

  .choice {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    padding-left: var(--space-3);
    border-radius: var(--radius-control);
    background: var(--surface-strong);
  }

  .choice .label {
    color: var(--muted);
    font-size: var(--text-small);
  }

  /* Each segment as wide as its word, so the three choices fit on one row. */
  .choice :global(.k-segmented) {
    grid-auto-columns: auto;
    padding: var(--space-1);
  }

  .choice :global(.k-segmented button) {
    white-space: nowrap;
  }

  .actions {
    grid-area: actions;
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .actions :global(.k-button) {
    flex: none;
    white-space: nowrap;
  }

  .center {
    flex: 1;
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    gap: var(--space-4);
    text-align: center;
  }

  /* The video and word on the left, large, beside the lyrics; or the lyrics, with the player and the word in a pane
     on the right. One grid either way, so the player is never rebuilt and a video keeps playing as its size changes. */
  .body {
    flex: 1;
    min-height: 0;
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
  }

  .body.large {
    grid-template-columns: minmax(0, 57fr) minmax(360px, 43fr);
    grid-template-areas:
      "media lyrics"
      "word lyrics";
  }

  .body.side {
    grid-template-columns: minmax(0, 1fr) 360px;
    grid-template-areas:
      "lyrics media"
      "lyrics word";
  }

  .media {
    grid-area: media;
    padding: var(--space-5) var(--space-5) 0;
  }

  .word {
    grid-area: word;
    min-height: 0;
    overflow-y: auto;
    padding: var(--space-4) var(--space-5) var(--space-5);
  }

  .large .media,
  .large .word {
    border-right: 1px solid var(--hairline);
  }

  .side .media,
  .side .word {
    border-left: 1px solid var(--hairline);
  }

  /* The panels sit in their pane, not stuck to the bottom of the window as on the phone. */
  .media :global(.youtube),
  .media :global(.actions) {
    position: static;
    margin: 0;
    padding: 0;
    background: none;
  }

  .media :global(.video) {
    height: auto;
    aspect-ratio: 16 / 9;
    border-radius: var(--radius-card);
  }

  /* Off, the video is hidden but still there, so it keeps playing and the lyrics keep following it. */
  .video-off :global(.video) {
    block-size: 0;
    min-height: 0;
    visibility: hidden;
  }

  /* The word, as a card under the video, or at the top of the pane on the right. */
  .word-card {
    padding: var(--space-4);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-card);
    background: var(--surface);
  }

  .word-card :global(header) {
    padding-top: 0;
  }

  .word-card :global(h2) {
    line-height: 1.8;
  }

  .hint {
    margin: 0;
    color: var(--muted);
    font-size: var(--text-small);
  }

  .lyrics-pane {
    grid-area: lyrics;
    min-height: 0;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
  }

  /* Room above the first line and below the last, so either can scroll to the middle. */
  .lyrics-column {
    --lyrics-width: 720px;
    flex: 1;
    padding: var(--space-6) var(--space-6) 40vh;
  }

  .tapper {
    position: sticky;
    bottom: 0;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-5);
    border-top: 1px solid var(--hairline);
    background: var(--surface);
  }

  .tapper-note {
    flex: 1;
    margin: 0;
    color: var(--muted);
    font-size: var(--text-small);
  }

  .tap {
    min-width: 160px;
    min-height: 48px;
    touch-action: manipulation;
    user-select: none;
  }

  /* Pin line: a quiet button with its word, as on the phone's player, amber once the line is pinned. */
  .pin {
    display: inline-flex;
    flex: none;
    align-items: center;
    gap: var(--space-2);
    height: 32px;
    padding: 0 var(--space-3);
    border: 1px solid var(--hairline-strong);
    border-radius: var(--radius-control);
    background: var(--surface);
    color: var(--fg);
    font: inherit;
    font-size: var(--text-body);
    font-weight: 600;
    white-space: nowrap;
    transition: background var(--duration-quick) var(--ease-out);
  }

  .pin:hover:not(:disabled) {
    background: var(--surface-strong);
  }

  .pin[aria-pressed="true"] {
    color: var(--link);
  }

  .pin:disabled {
    opacity: 0.5;
  }

  /* The keys only where the bar has room to say them whole: not beside Up next, and not in a narrow window. The
     shortcut sheet (?) has them all. */
  @media (max-width: 1279px) {
    .keys {
      display: none;
    }
  }

  .keys {
    overflow: hidden;
    color: var(--muted);
    font-size: var(--text-label);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
</style>
