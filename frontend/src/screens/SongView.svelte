<script lang="ts">
  import ChevronLeftIcon from "@lucide/svelte/icons/chevron-left";
  import EllipsisIcon from "@lucide/svelte/icons/ellipsis";
  import { untrack } from "svelte";
  import FootprintsIcon from "@lucide/svelte/icons/footprints";
  import GalleryVerticalEndIcon from "@lucide/svelte/icons/gallery-vertical-end";
  import ListPlusIcon from "@lucide/svelte/icons/list-plus";
  import { deleteSongs } from "../lib/deleting.svelte";
  import {
    Service as Songs,
    type RubyPart,
    type Song,
    type Word,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import AddToPlaylist from "../components/AddToPlaylist.svelte";
  import DisplaySheet from "../components/DisplaySheet.svelte";
  import ReadingSheet from "../components/phone/ReadingSheet.svelte";
  import SongMoreSheet from "../components/phone/SongMoreSheet.svelte";
  import SongPlayer from "../components/phone/SongPlayer.svelte";
  import { SongPins } from "../lib/songPins.svelte";
  import FavouriteButton from "../components/FavouriteButton.svelte";
  import { setFavourite } from "../lib/favourites.svelte";
  import { PlayedSaver } from "../lib/lastPlayed";
  import { formatKeys, register } from "../lib/shortcuts.svelte";
  import Interlinear from "../components/Interlinear.svelte";
  import SpotifyBar from "../components/SpotifyBar.svelte";
  import YouTubePanel from "../components/YouTubePanel.svelte";
  import { Service as Spotify } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/spotify";
  import { Service as YouTube } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/youtube";
  import {
    Service as Translations,
    type LineEnglish,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/translations";
  import { loadPlayer, playerFor, savePlayer, type Player } from "../lib/players";
  import Firework from "../components/Firework.svelte";
  import WordSheet from "../components/WordSheet.svelte";
  import { asKana, kanaPieces } from "../lib/kana";
  import { fromSongView, leftSongView } from "../lib/nowPlaying.svelte";
  import { songOpened } from "../lib/recents.svelte";
  import { layout } from "../lib/layout.svelte";
  import { toAppError, type AppError } from "../lib/errors";
  import { startsStanza } from "../lib/lyrics";
  import { meaningsCache } from "../lib/meaningsCache";
  import { placeholderLines, placeholderSections } from "../lib/placeholders";
  import { aidsOf, reading, readingSummary } from "../lib/reading.svelte";
  import { hasRomaji, inLatin } from "../lib/readingAids";
  import { aboutHref, homeHref, learnHref, settingsHref, songHref, studyHref } from "../lib/route";
  import { sourceLabel } from "../lib/sources";
  import { lineProgress, lineSweep, songPace, sweepPieces } from "../lib/sweep";
  import { tapAt, tappedAll, tapStops, type Tapping } from "../lib/taps";
  import { searchFor } from "../lib/versions";
  import WordTiming from "../components/WordTiming.svelte";

  // line is the position of the line to open the song at, such as a pinned line's.
  let { id, line: openAt }: { id: number; line?: number } = $props();

  let song = $state<Song | null>(null);
  let failure = $state<AppError | null>(null);
  let current = $state(0);
  let deleting = $state(false);
  // Your reading settings, as the switches the lyrics read; the Display sheet and Settings change them.
  let aids = $derived(aidsOf(reading.value));
  let displayOpen = $state(false);
  // The phone's own: the song view is rebuilt for the phone (a Reading button and sheet, a player with its transport,
  // and a More sheet), while the desktop keeps the view it has until its own rebuild.
  const phone = $derived(layout.interface === "phone");
  let readingOpen = $state(false);
  let moreOpen = $state(false);
  // Whether the player's panel shows above the transport on the phone: the song's video, or Spotify's bar.
  let panelShown = $state(true);
  // What the player says, for the phone's own play button.
  let barPlaying = $state(false);
  let barCanPlay = $state(false);

  function playState(playing: boolean, canPlay: boolean) {
    barPlaying = playing;
    barCanPlay = canPlay;
  }
  let addingToPlaylist = $state(false);
  let open = $state<{ word: Word; ruby: RubyPart[]; line: number } | null>(null);
  // While the lyrics follow the player, Spotify or YouTube, the sung line moves with the song, and a tapped line jumps
  // the song there.
  let following = $state(false);
  let bar: SpotifyBar | YouTubePanel | undefined = $state();
  // The top bar's height and the player's at the bottom. With YouTube's video there, the line being sung is centred
  // in the space between them, not in the whole screen, so the video never covers it.
  let topHeight = $state(0);
  let dockHeight = $state(0);

  // The players there are to follow: Spotify once you've connected it, and YouTube on a server. Your choice between
  // them is remembered on this device.
  let available = $state<Player[]>([]);
  let youtubeSearch = $state(false);
  let chosen = $state<Player>(loadPlayer());
  let player = $derived(playerFor(chosen, available));

  Promise.all([Spotify.Status().catch(() => null), YouTube.Status().catch(() => null)]).then(([spotify, youtube]) => {
    const there: Player[] = [];
    if (spotify?.enabled && spotify.connected) {
      there.push("spotify");
    }
    if (youtube?.enabled) {
      there.push("youtube");
      youtubeSearch = youtube.searchable;
    }
    available = there;
  });

  function choosePlayer(p: Player) {
    chosen = p;
    following = false;
    // When storage refuses, the choice still holds until the screen closes.
    savePlayer(p);
  }

  let lines = $derived(song?.lines ?? []);
  // While the song loads, stand-in lines and parts go through the same markup, as a skeleton in the song's shape.
  let loading = $derived(song === null && failure === null);
  let shown = $derived(loading ? placeholderLines() : lines);
  // The song's parts, by the line each starts at, for the heading over it.
  let partAt = $derived(
    new Map((loading ? placeholderSections() : (song?.sections ?? [])).map((s) => [s.firstLine, s])),
  );
  // The lyric time, read from the Spotify bar every frame while the lyrics follow it, and how far through each piece
  // of the current line the singing is, for the sweep across it.
  let clock = $state<number | null>(null);
  // How fast the song is sung, measured once from its lines, so each line's sweep ends when its words are sung, not
  // when the next line starts after a pause.
  // The lines as they sweep: one sung in English is cut into its words, so it sweeps word by word too.
  let swept = $derived(lines.map((l) => ({ ...l, pieces: sweepPieces(l) })));
  let pace = $derived(songPace(swept));
  let sung = $derived(lineSweep(swept, current, clock, pace));
  // How far through the sung line the singing is as a whole, for its English, which sweeps along with it.
  let sungEnglish = $derived(lineProgress(swept[current]?.pieces ?? [], sung));
  $effect(() => {
    if (!following) {
      clock = null;
      return;
    }
    let frame = 0;
    const tick = () => {
      clock = bar?.lyricsNow() ?? null;
      frame = requestAnimationFrame(tick);
    };
    frame = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(frame);
  });
  // JMdict's licence asks for a credit wherever its meanings show, so the footnote appears only when they do.
  let hasDefinitions = $derived(lines.some((l) => (l.words ?? []).some((w) => w.entryId > 0)));
  // Each line in English, as the translation model put it, once the English aid is on: kept from before, or
  // translated now, once, and kept for next time. None until then.
  let english = $state<Map<number, LineEnglish> | null>(null);
  let englishModel = $state("");
  // What's in the way of the English, shown over the lyrics: no model chosen yet, a translation under way, or a
  // translation that failed.
  let englishNote = $state<{ kind: "setup" | "busy" | "failed"; text: string } | null>(null);
  let englishBusy = $state(false);
  let englishAsked = false;
  // Whether a model can translate, and whether you can choose one, for the Display sheet's word under English: what
  // translates for everyone, or on a server a service of your own.
  let translation = $state<{ available: boolean; canManage: boolean } | null>(null);
  Translations.Status()
    .then((s) => (translation = { available: s.available, canManage: s.canManage || s.canChoose }))
    .catch(() => (translation = null));

  $effect(() => {
    if (aids.english && song !== null && !englishAsked) {
      englishAsked = true;
      void loadEnglish(false);
    }
  });

  async function loadEnglish(again: boolean) {
    englishBusy = true;
    englishNote = null;
    try {
      let found = again ? null : await Translations.SongEnglish(id);
      if (found === null || (found.lines ?? []).length === 0) {
        const status = await Translations.Status();
        translation = { available: status.available, canManage: status.canManage || status.canChoose };
        if (!status.available) {
          englishNote = {
            kind: "setup",
            text: translation.canManage
              ? "English needs a translation model. Choose one in Settings, under Translation."
              : "English needs a translation model, which an admin chooses in Settings.",
          };
          return;
        }
        englishNote = { kind: "busy", text: `Translating this song with ${status.model}…` };
        found = await Translations.Translate(id, again);
      }
      english = new Map((found.lines ?? []).map((l) => [l.position, l]));
      englishModel = found.model;
      englishNote = null;
    } catch (err) {
      englishNote = { kind: "failed", text: toAppError(err).message };
    } finally {
      englishBusy = false;
    }
  }
  let source = $derived.by(() => {
    if (!song || song.source === "user") {
      return "";
    }
    return sourceLabel(song.source) + (lines.some((l) => l.startMs !== null) ? ", synced" : "");
  });

  $effect(() => {
    Songs.Get(id)
      .then((found) => {
        song = found;
        songOpened(found.id);
        // Fetch every word's meanings now, in one call, so tapping a word opens its sheet at once.
        void meaningsCache.preload((found.lines ?? []).flatMap((line) => line.words ?? []));
      })
      .catch((err: unknown) => (failure = toAppError(err)));
  });

  // Opened at a line, such as a pinned line's: that line is the current one, in the middle of the screen. Once for
  // each line asked for, so the song being updated later, by a sung reading, doesn't move you back.
  let placedAt: number | undefined;
  $effect(() => {
    if (openAt === undefined || song === null || placedAt === openAt) {
      return;
    }
    placedAt = openAt;
    const at = (song.lines ?? []).findIndex((l) => l.position === openAt);
    if (at < 0) {
      return;
    }
    current = at;
    requestAnimationFrame(() => document.getElementById(`line-${at}`)?.scrollIntoView({ block: "center" }));
  });

  // While the lyrics follow a player, the other screens can take you back here, to the line you're on.
  $effect(() => {
    if (song && player) {
      fromSongView(
        { songId: id, title: song.title, artist: song.artist, player, line: lines[current]?.position },
        following,
      );
    }
  });
  $effect(() => () => leftSongView());

  // The heart: marks the song as one of your favourites, or unmarks it, at once, and back with a toast if the server
  // says no. On the desktop F does it too.
  function toggleFavourite() {
    if (!song) {
      return;
    }
    const was = song.favourite;
    void setFavourite(id, !was, (on) => {
      if (song) {
        song.favourite = on;
      }
    });
  }
  // Where you are in the song, for Recently played and the phone's Continue: the line you open it at at once, then the
  // line as it moves, now and then, and the last one as you leave (lib/lastPlayed.ts).
  // SongView is keyed by its song in App.svelte, so the saver it starts with is the one it keeps.
  const played = untrack(() => new PlayedSaver(id));
  $effect(() => {
    const at = lines[current]?.position;
    if (song !== null && at !== undefined) {
      played.at(at);
    }
  });
  $effect(() => () => played.flush());

  const songShown = $derived(song !== null);
  $effect(() => {
    if (songShown && layout.interface === "desktop") {
      return register("favourite", "F", "Add to or remove from favourites", "Song", toggleFavourite);
    }
  });

  // On a computer: Space plays or pauses, and the arrow keys move from line to line, as a tap on a line does. Not
  // while you're typing, on a control that Space presses, or behind a sheet that has the keys.
  $effect(() => {
    const onkey = (event: KeyboardEvent) => {
      if (event.defaultPrevented || event.altKey || event.ctrlKey || event.metaKey || lines.length === 0) {
        return;
      }
      const target = event.target instanceof Element ? event.target : null;
      if (target?.closest("input, textarea, select, [contenteditable]") || document.querySelector("dialog:modal")) {
        return;
      }
      const by = { ArrowDown: 1, ArrowRight: 1, ArrowUp: -1, ArrowLeft: -1 }[event.key];
      if (by !== undefined) {
        event.preventDefault();
        step(by);
      } else if (event.key === " " && !target?.closest("button, a, summary, label")) {
        event.preventDefault();
        bar?.togglePlay();
      }
    };
    window.addEventListener("keydown", onkey);
    return () => window.removeEventListener("keydown", onkey);
  });

  // The previous or next line, from the phone's player or the arrow keys, as a tap on it does.
  function step(by: number) {
    const to = Math.min(lines.length - 1, Math.max(0, current + by));
    if (to === current) {
      return;
    }
    select(to);
    const still = window.matchMedia?.("(prefers-reduced-motion: reduce)").matches ?? false;
    document.getElementById(`line-${to}`)?.scrollIntoView({ block: "center", behavior: still ? "auto" : "smooth" });
  }

  // Pin line, on the phone: the line you're on, kept to practise in Learn, as Learn line by line pins it.
  const pins = new SongPins(untrack(() => id));
  let pinsAsked = false;
  $effect(() => {
    if (phone && song !== null && !pinsAsked) {
      pinsAsked = true;
      void pins.load();
    }
  });
  const currentLine = $derived(loading ? undefined : lines[current]);
  const linePinned = $derived(currentLine ? pins.of([currentLine]) !== undefined : false);

  function pinLine() {
    if (currentLine) {
      void pins.toggle([currentLine]);
    }
  }

  // How far into the song: the player's time while the lyrics follow it, else where the line you're on starts.
  const elapsedMs = $derived(clock ?? currentLine?.startMs ?? null);
  const playerNames: Record<Player, string> = { spotify: "Spotify", youtube: "YouTube" };

  // Picks a line: a tap, or the song moving on while the lyrics follow Spotify.
  function select(i: number) {
    current = i;
    const startMs = lines[i]?.startMs;
    if (following && startMs !== null && startMs !== undefined) {
      bar?.seek(startMs);
    }
  }

  function follow(i: number) {
    if (i === current) {
      return;
    }
    current = i;
    const still = window.matchMedia?.("(prefers-reduced-motion: reduce)").matches ?? false;
    document.getElementById(`line-${i}`)?.scrollIntoView({ block: "center", behavior: still ? "auto" : "smooth" });
  }

  // Saves how a word is sung, then shows the song and the open word as they are now. A failure is the sheet's to show.
  async function setSung(line: number, firstToken: number, reading: string) {
    const updated = await Songs.SetSungReading({ songId: id, line, firstToken, reading });
    song = updated;
    const shown = updated.lines?.find((l) => l.position === line);
    const index = shown?.words?.findIndex((w) => w.firstToken === firstToken) ?? -1;
    const piece = shown?.pieces?.find((p) => p.word === index);
    const word = shown?.words?.[index];
    if (word && piece) {
      open = { word, ruby: piece.ruby ?? [], line };
    }
  }

  // The timing databases word times can be looked up in, when they're on.
  let timingSources = $state<string[]>([]);
  Songs.TimingSources()
    .then((names) => (timingSources = names ?? []))
    .catch(() => (timingSources = []));

  let synced = $derived(lines.filter((l) => l.startMs !== null).length);
  let timed = $derived(lines.filter((l) => (l.times ?? []).length > 0).length);
  let timedByYou = $derived(lines.filter((l) => (l.times ?? []).length > 0 && l.timesBy === "user").length);

  // Tapping along: while it's on, each tap times the next word of the line being sung. A line is saved once all its
  // words are tapped, or when the song moves on from it.
  let tappingOn = $state(false);
  let tapping = $state<Tapping | null>(null);
  let tapNote = $state("");

  function showTimes(index: number, times: { at: number; ms: number }[], by: string) {
    if (!song) {
      return;
    }
    song = {
      ...song,
      lines: lines.map((l, i) => (i === index ? { ...l, times, timesBy: times.length > 0 ? by : "" } : l)),
    };
  }

  async function saveTapped(t: Tapping) {
    const line = lines[t.line];
    if (!line || t.times.length === 0) {
      return;
    }
    try {
      const saved = await Songs.SetLineTimes({ songId: id, line: line.position, times: t.times });
      showTimes(t.line, saved ?? [], "user");
      tapNote = "";
    } catch (err) {
      tapNote = toAppError(err).message;
    }
  }

  function tap() {
    const ms = bar?.lyricsNow() ?? null;
    if (ms === null) {
      tapNote = "Play the song to tap along.";
      return;
    }
    const next = tapAt(lines, tapping, ms);
    if (!next) {
      return;
    }
    if (tapping && tapping.line !== next.line && !tappedAll(lines, tapping)) {
      void saveTapped(tapping);
    }
    tapping = next;
    showTimes(next.line, next.times, "user");
    if (tappedAll(lines, next)) {
      void saveTapped(next);
    }
  }

  function stopTapping() {
    if (tapping && !tappedAll(lines, tapping)) {
      void saveTapped(tapping);
    }
    tapping = null;
    tappingOn = false;
  }

  let tapLine = $derived(tapping ? lines[tapping.line] : undefined);
  let tapProgress = $derived(
    tapping && tapLine
      ? `Line ${tapping.line + 1}: ${tapping.times.length} of ${tapStops(tapLine).length} words`
      : "Tap as each word starts",
  );

  async function reload() {
    song = await Songs.Get(id);
  }

  async function findTimes() {
    const found = await Songs.FindWordTimes(id);
    await reload();
    return found;
  }

  async function clearTimes() {
    await Songs.ClearWordTimes(id);
    await reload();
  }

  // Deletes the song at once and goes back to the library, with Undo, which brings it back and opens it again.
  async function remove() {
    deleting = true;
    const at = songHref(id);
    const ok = await deleteSongs([{ id, title: song?.title ?? "the song" }], undefined, () => {
      window.location.hash = at;
    });
    if (ok) {
      window.location.replace(homeHref);
    } else {
      deleting = false;
    }
  }
</script>

<!-- prettier-ignore -->
{#snippet rubyText(parts: RubyPart[])}{#each aids.kana ? asKana(parts) : parts as part, k (k)}{#if aids.furigana && part.reading}<ruby>{part.text}<rt>{part.reading}</rt></ruby>{:else}{part.text}{/if}{/each}{/snippet}

<!-- A line in English, under its romaji, once the English aid is on. The current line also shows the literal
     translation, when the model gave one, so its words can be matched to the Japanese. -->
{#snippet englishLine(position: number, isCurrent: boolean)}
  {@const e = aids.english && !loading ? english?.get(position) : undefined}
  {#if e}
    <span class="english" lang="en"
      >{#if isCurrent && sungEnglish !== null}<span class="sweep english-sweep" style:--sung={`${sungEnglish * 100}%`}
          >{e.natural}</span
        >{:else}{e.natural}{/if}</span
    >
    {#if isCurrent && e.literal}
      <span class="english literal" lang="en">Literally: {e.literal}</span>
    {/if}
  {/if}
{/snippet}

{#snippet wordTiming(close: () => void)}
  <WordTiming
    {timed}
    {synced}
    byYou={timedByYou}
    sources={timingSources}
    canTap={following && synced > 0}
    ontap={() => {
      tappingOn = true;
      tapping = null;
      tapNote = "";
      close();
    }}
    onfind={findTimes}
    onclear={clearTimes}
  />
{/snippet}

{#snippet playerBar(transport: boolean)}
  {#if song && player === "spotify"}
    <SpotifyBar
      bind:this={bar}
      bind:following
      onplaystate={playState}
      {transport}
      songId={id}
      {lines}
      startMs={lines[current]?.startMs ?? 0}
      oncurrent={follow}
      switchTo={available.includes("youtube") ? "YouTube" : ""}
      lyricsMs={song.durationMs ?? 0}
      query={searchFor(song.title, song.artist)}
      onswitch={() => choosePlayer("youtube")}
      onsong={(other) => (window.location.hash = songHref(other))}
    />
  {:else if song && player === "youtube"}
    <YouTubePanel
      bind:this={bar}
      bind:following
      onplaystate={playState}
      {transport}
      songId={id}
      {lines}
      startMs={lines[current]?.startMs ?? 0}
      searchable={youtubeSearch}
      query={searchFor(song.title, song.artist)}
      oncurrent={follow}
      switchTo={available.includes("spotify") ? "Spotify" : ""}
      onswitch={() => choosePlayer("spotify")}
    />
  {/if}
{/snippet}

<div class="screen">
  <header class="topbar" bind:clientHeight={topHeight}>
    <a class="icon-button" href={homeHref} aria-label="Back to your songs">
      <ChevronLeftIcon size={22} />
    </a>
    <div class="topbar-title">
      {#if song}
        <h1>{song.title}</h1>
        <p>{song.artist || "Unknown artist"}</p>
      {:else if loading}
        <h1>
          <span class="skeleton-wait" aria-hidden="true"><span class="ph">A song title</span></span>
          <span class="visually-hidden">Loading the song</span>
        </h1>
        <p class="skeleton-wait" aria-hidden="true"><span class="ph">Artist name</span></p>
      {/if}
    </div>
    {#if song && phone}
      <FavouriteButton look="bar" on={song.favourite} onclick={toggleFavourite} size={22} />
      <a class="study" href={studyHref(id)}>Study</a>
      <button
        type="button"
        class="icon-button"
        aria-haspopup="dialog"
        aria-label="More: playlist, timing, theme, and delete"
        onclick={() => (moreOpen = true)}
      >
        <EllipsisIcon size={22} />
      </button>
    {:else if song}
      <FavouriteButton
        look="bar"
        on={song.favourite}
        onclick={toggleFavourite}
        desktop={layout.interface === "desktop"}
        shortcut={layout.interface === "desktop" ? formatKeys("F") : undefined}
        labelled={layout.expanded}
        size={22}
      />
      <a
        class="icon-button"
        class:labelled={layout.expanded}
        href={learnHref(id)}
        aria-label={layout.expanded ? undefined : "Learn it line by line"}
      >
        <FootprintsIcon size={22} />
        {#if layout.expanded}<span>Learn line by line</span>{/if}
      </a>
      <a
        class="icon-button"
        class:labelled={layout.expanded}
        href={studyHref(id)}
        aria-label={layout.expanded ? undefined : "Study this song's words"}
      >
        <GalleryVerticalEndIcon size={22} />
        {#if layout.expanded}<span>Study words</span>{/if}
      </a>
      <button
        type="button"
        class="icon-button"
        class:labelled={layout.expanded}
        aria-haspopup="dialog"
        aria-label={layout.expanded ? undefined : "Add to playlist"}
        onclick={() => (addingToPlaylist = true)}
      >
        <ListPlusIcon size={22} />
        {#if layout.expanded}<span>Add to playlist</span>{/if}
      </button>
      <button
        type="button"
        class="icon-button display"
        class:labelled={layout.expanded}
        aria-label={layout.expanded ? undefined : "Display options"}
        onclick={() => (displayOpen = true)}
      >
        <span aria-hidden="true">Aa</span>
        {#if layout.expanded}<span>Display</span>{/if}
      </button>
    {/if}
  </header>

  {#if failure?.code === "not_found"}
    <main class="center">
      <p class="empty-title">This song isn't in your library</p>
      <a class="button primary" href={homeHref}>Back to your songs</a>
    </main>
  {:else if failure}
    <main class="center">
      <p class="alert" role="alert">{failure.message}</p>
    </main>
  {:else}
    <main>
      {#if loading}
        <p class="visually-hidden" role="status">Opening the song</p>
        <!-- An older song is built the first time it's opened. When the open runs that long, the firework takes over
             from the skeleton. -->
        <div class="opening" aria-hidden="true">
          <Firework size={160} />
          <p class="muted">Building this song…</p>
        </div>
      {/if}
      {#if !loading && song && !song.japanese}
        <p class="not-japanese" role="status">
          These lyrics don't look like Japanese, so they're shown as written: no furigana, romaji, or word meanings.
        </p>
      {/if}
      {#if !loading && song?.fromRomaji}
        <p class="not-japanese" role="status">
          These lyrics came only in romaji, so Utanabi wrote them in Japanese itself. Some kanji may be wrong, mostly
          words that sound alike.
        </p>
      {/if}
      {#if aids.english && !loading && englishNote}
        <div class="english-banner" class:failed={englishNote.kind === "failed"} role="status" lang="en">
          <p>{englishNote.text}</p>
          {#if englishNote.kind === "setup" && translation?.canManage}
            <a class="button primary" href={settingsHref}>Set up translation</a>
          {:else if englishNote.kind === "failed"}
            <button type="button" class="button" disabled={englishBusy} onclick={() => loadEnglish(false)}>
              Try again
            </button>
          {/if}
        </div>
      {/if}
      <ol
        class="lyrics"
        style:--top-space="{phone || player === 'youtube' ? topHeight : 0}px"
        style:--player-space="{phone || player === 'youtube' ? dockHeight : 0}px"
        class:furigana={aids.furigana && !aids.kana}
        class:words={aids.words}
        class:skeleton-wait={loading}
        class:placeholder={loading}
        inert={loading}
        aria-hidden={loading ? "true" : undefined}
        lang="ja"
      >
        {#each shown as line, i (line.position)}
          <!-- With Kana only, where the gaps between words go. -->
          {@const gaps = aids.kana ? kanaPieces(line).map((k) => k.gap) : []}
          <li id={loading ? undefined : `line-${i}`} class:stanza-start={startsStanza(shown, i)}>
            {#if partAt.has(line.position)}
              {@const part = partAt.get(line.position)}
              <p class="part" lang="en">
                <span class:ph={loading}>{part?.label}</span>{#if part?.again}<span>&nbsp;· again</span>{/if}
              </p>
            {/if}
            {#if aids.words && (line.words ?? []).length > 0}
              {#if i === current}
                <div class="line current card" role="group" aria-label={line.text} aria-current="true">
                  <Interlinear
                    {line}
                    furigana={aids.furigana && !aids.kana}
                    kana={aids.kana}
                    romaji={aids.romaji}
                    macrons={aids.macrons}
                    placeholder={loading}
                    sweep={loading ? null : sung}
                    onword={(word, ruby) => (open = { word, ruby, line: line.position })}
                  />
                  {@render englishLine(line.position, i === current)}
                </div>
              {:else}
                <button
                  type="button"
                  class="line card selectable"
                  aria-current={false}
                  aria-label={line.text}
                  onclick={() => select(i)}
                >
                  <Interlinear
                    {line}
                    furigana={aids.furigana && !aids.kana}
                    kana={aids.kana}
                    romaji={aids.romaji}
                    macrons={aids.macrons}
                    placeholder={loading}
                  />
                  {@render englishLine(line.position, i === current)}
                </button>
              {/if}
            {:else if i === current && ((line.words ?? []).length > 0 || (!loading && sung !== null))}
              <div class="line current" role="group" aria-label={line.text} aria-current="true">
                <!-- prettier-ignore -->
                <span class="sung"><span class:ph={loading}>{#each (loading ? line.pieces : swept[i]?.pieces) ?? [] as piece, j (j)}{@const word = piece.word >= 0 ? line.words?.[piece.word] : undefined}{@const p = loading ? undefined : sung?.[j]}{#if word}<button type="button" class="word selectable" class:gap={gaps[j]} aria-label={word.text} onclick={() => (open = { word, ruby: piece.ruby ?? [], line: line.position })}><span class:sweep={p !== undefined} style:--sung={p === undefined ? undefined : `${p * 100}%`}>{@render rubyText(piece.ruby ?? [])}</span></button>{:else}<span class:gap={gaps[j]} class:sweep={p !== undefined} style:--sung={p === undefined ? undefined : `${p * 100}%`}>{@render rubyText(piece.ruby ?? [])}</span>{/if}{/each}</span></span>
                {#if aids.romaji && hasRomaji(line)}
                  <span class="romaji" lang="ja-Latn"
                    ><span class:ph={loading}>{inLatin(line.romaji, line.romajiMacrons, aids.macrons)}</span></span
                  >
                {/if}
                {@render englishLine(line.position, i === current)}
              </div>
            {:else}
              <button
                type="button"
                class="line selectable"
                class:current={i === current}
                aria-current={i === current}
                aria-label={line.text}
                onclick={() => select(i)}
              >
                <!-- prettier-ignore -->
                <span class="sung"><span class:ph={loading}>{#if aids.kana}{#each kanaPieces(line) as piece, j (j)}<span class:gap={piece.gap}>{@render rubyText(piece.ruby)}</span>{/each}{:else}{@render rubyText(line.ruby ?? [{ text: line.text, reading: "" }])}{/if}</span></span>
                {#if aids.romaji && hasRomaji(line)}
                  <span class="romaji" lang="ja-Latn"
                    ><span class:ph={loading}>{inLatin(line.romaji, line.romajiMacrons, aids.macrons)}</span></span
                  >
                {/if}
                {@render englishLine(line.position, i === current)}
              </button>
            {/if}
          </li>
        {/each}
      </ol>
      {#if aids.english && !loading && !englishNote && englishModel}
        <p class="footnote english-note" lang="en">
          English by {englishModel}, a machine translation, so it can be wrong ·
          <button type="button" class="link" disabled={englishBusy} onclick={() => loadEnglish(true)}>
            Translate again
          </button>
        </p>
      {/if}
      {#if aids.words && hasDefinitions}
        <p class="footnote">Definitions from JMdict · <a href={aboutHref}>Sources</a></p>
      {/if}
    </main>

    <div class="dock" bind:clientHeight={dockHeight}>
      {#if tappingOn}
        <section class="tapper" aria-label="Tap along">
          <div class="tapper-head">
            <p class="tapper-note" role="status">{tapNote || tapProgress}</p>
            <button type="button" class="button" onclick={stopTapping}>Done</button>
          </div>
          <!-- A tap lands on press, not on release, so it's as close to the word as a finger can be. -->
          <button
            type="button"
            class="button primary tap"
            onpointerdown={(event) => {
              event.preventDefault();
              tap();
            }}
            onclick={(event) => {
              if (event.detail === 0) {
                tap();
              }
            }}>Tap</button
          >
        </section>
      {/if}
      {#if phone}
        {#if song && player}
          <div id="song-player-panel" class="player-panel" class:collapsed={!panelShown}>
            {@render playerBar(false)}
          </div>
        {/if}
        <SongPlayer
          line={current}
          lines={lines.length}
          {elapsedMs}
          durationMs={song?.durationMs ?? 0}
          playerName={player ? playerNames[player] : ""}
          summary={readingSummary(reading.value)}
          onreading={() => (readingOpen = true)}
          pinned={linePinned}
          pinBusy={pins.busy}
          canPin={!!currentLine?.text}
          onpin={pinLine}
          canPlay={!!player && barCanPlay}
          playing={!!player && barPlaying}
          onplay={() => bar?.togglePlay()}
          onprev={() => step(-1)}
          onnext={() => step(1)}
          panel={!!song && !!player}
          {panelShown}
          onpanel={() => (panelShown = !panelShown)}
        />
      {:else}
        {@render playerBar(true)}
      {/if}
    </div>

    {#if open}
      <WordSheet
        word={open.word}
        ruby={open.ruby}
        onclose={() => (open = null)}
        onsung={(reading) => setSung(open?.line ?? 0, open?.word.firstToken ?? 0, reading)}
      />
    {/if}

    {#if addingToPlaylist && song}
      <AddToPlaylist
        songs={[{ id: song.id, title: song.title }]}
        desktop={layout.interface === "desktop"}
        onclose={() => (addingToPlaylist = false)}
      />
    {/if}

    {#if readingOpen}
      <ReadingSheet
        englishSetup={translation && !translation.available ? (translation.canManage ? "manage" : "ask") : null}
        onclose={() => (readingOpen = false)}
      />
    {/if}

    {#if moreOpen}
      <SongMoreSheet
        {source}
        {deleting}
        players={available}
        {player}
        onplayer={choosePlayer}
        onplaylist={() => (addingToPlaylist = true)}
        ondelete={remove}
        onclose={() => (moreOpen = false)}
        timing={wordTiming}
      />
    {/if}

    {#if displayOpen}
      <DisplaySheet
        englishSetup={translation && !translation.available ? (translation.canManage ? "manage" : "ask") : null}
        {source}
        {deleting}
        players={available}
        {player}
        onplayer={choosePlayer}
        ondelete={remove}
        onclose={() => (displayOpen = false)}
        timing={wordTiming}
      />
    {/if}
  {/if}
</div>

<style>
  /* In the expanded layout the song's actions say what they are, as labelled pills. */
  .labelled {
    width: auto;
    gap: 8px;
    padding: 0 16px;
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--fg);
    font-weight: 600;
    text-decoration: none;
  }

  /* The tap panel and the player, together at the bottom of the screen within thumb reach. */
  /* Lines scroll into view centred between the top bar and the player (scrollIntoView centres a line with its
     scroll margins). Both are 0 but with YouTube's video, which is tall enough to cover the line. */
  .lyrics > li {
    scroll-margin-top: var(--top-space, 0px);
    scroll-margin-bottom: var(--player-space, 0px);
  }

  .dock {
    position: sticky;
    bottom: 0;
    margin-top: auto;
  }

  /* The phone's top bar: Study, a pill with its word, between the heart and More. Its box is 36px, as the mockup
     draws it, and it answers a touch 4px further each way, so it's 44px to a thumb. */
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

  /* The phone's player panel, above its transport: the song's video, or Spotify's bar, without a play button of its
     own. Hidden, it's still there, so a video keeps playing and the lyrics keep following it. */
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
  /* Over the whole screen, as the song-building overlay is: the skeleton under it fades in, and that puts it in a layer
     of its own, which an overlay without a z-index sits beneath. */
  .opening {
    position: fixed;
    inset: 0;
    z-index: 20;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 16px;
    background: var(--bg);
    animation: appear 0.3s ease-out 1.25s both;
  }

  @keyframes appear {
    from {
      opacity: 0;
    }
  }

  .display {
    font-size: 1.0625rem;
    font-weight: 700;
    letter-spacing: -0.02em;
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

  .lyrics {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  /* On a wide window the lyrics keep a readable width, centred. */
  :global(:root[data-layout="expanded"]) .lyrics {
    max-width: 860px;
    margin-inline: auto;
  }

  .stanza-start {
    margin-top: 24px;
  }

  /* The song's part a line starts, such as Chorus, over it. */
  .part {
    margin: 0 4px 6px;
    font-size: 0.75rem;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--link);
  }

  .part span + span {
    color: var(--muted);
    letter-spacing: 0.04em;
  }

  /* border-box because the current line is a <div> and the others are <button>s, which are border-box already:
     without it the current line's padding came on top of its width and pushed it past the right edge. */
  .line {
    box-sizing: border-box;
    display: block;
    width: 100%;
    min-height: var(--tap);
    padding: 6px 8px;
    border: 0;
    border-radius: 16px;
    background: transparent;
    color: var(--dim);
    font-size: 1.125rem;
    font-weight: 500;
    line-height: 1.7;
    text-align: center;
    transition:
      color 0.15s,
      font-size 0.15s;
  }

  .line:hover {
    color: var(--muted);
  }

  .line.current {
    color: var(--fg);
    font-size: 1.5rem;
    font-weight: 700;
  }

  .sung {
    display: block;
  }

  /* With Kana only, a space before each word with a meaning of its own, so a line of kana can be read. */
  .gap,
  .word.gap {
    margin-left: 0.4em;
  }

  /* Furigana sits above the line inside its line height, so the rows need room for it. */
  .furigana .line {
    line-height: 2.2;
  }

  .line :global(rt) {
    font-size: max(0.5em, 10px);
    font-weight: 400;
    line-height: 1;
    color: inherit;
  }

  .line.current :global(rt) {
    color: var(--muted);
  }

  .romaji {
    display: block;
    margin-bottom: 4px;
    color: var(--dim);
    font-size: 0.9375rem;
    font-weight: 400;
    line-height: 1.4;
  }

  .line.current .romaji {
    color: var(--muted);
  }

  /* A line's English is a sentence of its own, so it reads like a subtitle: a little smaller than the lyrics. */
  .english {
    display: block;
    margin-bottom: 4px;
    color: var(--dim);
    font-size: 0.9375rem;
    font-weight: 400;
    line-height: 1.4;
  }

  .line.current .english {
    color: var(--muted);
  }

  /* The English sweeps like the lyrics, from the highlight colour, but what's still to be sung keeps the English's own
     quieter colour, so it never outshines the Japanese. */
  .english-sweep {
    --sweep-rest: var(--muted);
  }

  .english.literal {
    font-size: 0.8125rem;
  }

  /* Over the lyrics, so turning English on always shows what happens next. */
  .english-banner {
    display: flex;
    flex-direction: column;
    gap: 10px;
    margin: 8px 0 4px;
    padding: 14px 16px;
    border-radius: 16px;
    background: var(--surface);
    font-size: 0.9375rem;
  }

  .english-banner p {
    margin: 0;
  }

  .english-banner.failed p {
    color: var(--danger);
  }

  .english-banner .button {
    flex: none;
  }

  .english-note .link {
    min-height: var(--tap);
    padding: 0;
    border: 0;
    background: none;
    color: var(--link);
    font: inherit;
    text-decoration: underline;
  }

  /* With Words on, each line is a soft card, so it's clear where one line and its English end and the next begin.
     The current line's card is brighter. */
  .words .card {
    margin: 4px 0;
    padding: 10px 6px;
    background: color-mix(in srgb, var(--surface) 55%, transparent);
  }

  .words .card.current {
    background: var(--surface);
    box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--link) 45%, transparent);
  }

  /* The words of the current line. Each is a real button, at least 44px each way, marked with an amber underline so
     it reads as tappable without hover. */
  .word {
    display: inline-block;
    min-width: var(--tap);
    min-height: var(--tap);
    margin: 0 1px;
    padding: 0 2px;
    border: 0;
    border-radius: 8px;
    background: transparent;
    color: inherit;
    font: inherit;
    line-height: inherit;
    text-decoration: underline dotted var(--link);
    text-decoration-thickness: 2px;
    text-underline-offset: 6px;
  }

  .word:hover {
    background: var(--surface);
  }

  /* A skeleton has the current line's shape, but nothing in it to tap. */
  .placeholder .word,
  .placeholder :global(.word .ja) {
    text-decoration: none;
  }

  .placeholder :global(.current.card) {
    box-shadow: none;
    outline: none;
    border-color: transparent;
  }

  @media (prefers-reduced-motion: reduce) {
    .line {
      transition: none;
    }
  }

  @media (min-width: 640px) {
    .line {
      font-size: 1.25rem;
    }

    .line.current {
      font-size: 1.75rem;
    }
  }

  .not-japanese {
    margin: 0 0 12px;
    padding: 12px 14px;
    border-radius: 12px;
    background: var(--surface);
    color: var(--muted);
    font-size: 0.875rem;
  }
</style>
