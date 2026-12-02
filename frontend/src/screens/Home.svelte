<script lang="ts">
  import PlayIcon from "@lucide/svelte/icons/play";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import { untrack } from "svelte";
  import SearchIcon from "@lucide/svelte/icons/search";
  import SettingsIcon from "@lucide/svelte/icons/settings";
  import FavouriteButton from "../components/FavouriteButton.svelte";
  import Wordmark from "../components/Wordmark.svelte";
  import NoResults from "../components/kit/NoResults.svelte";
  import Segmented from "../components/kit/Segmented.svelte";
  import {
    Service as Songs,
    type Continue,
    type Summary,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import { favourites, setFavourite } from "../lib/favourites.svelte";
  import { playedLabel } from "../lib/lastPlayed";
  import { holdKeyboard } from "../lib/keyboard";
  import { initial } from "../lib/lyrics";
  import { placeholderSongs } from "../lib/placeholders";
  import {
    addHref,
    favouritesHref,
    homeHref,
    searchHref,
    settingsHref,
    songHref,
    type LibraryView,
  } from "../lib/route";
  import {
    Service as Study,
    type SongProgress,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
  import { layout } from "../lib/layout.svelte";
  import { songFilters, songList, type SongSort } from "../lib/songList";
  import { tabBar } from "../lib/tabs.svelte";

  // The library, read a page at a time from the server, which searches, filters, sorts, and counts it (lib/songList).
  // In the expanded layout it's a table, with how far you've got with each song's words, searched by title, artist,
  // or link from the field over it. On a phone the search field at the bottom opens the search screen, which finds
  // your own songs and new ones, with your recent searches and songs. view is what it shows: every song, only your
  // favourites (the phone's segment, the desktop sidebar's Favourites), or the songs you've played, the latest first
  // (the desktop sidebar's Recently played; on the phone, the list's sort and the Continue card).
  let { view }: { view?: LibraryView } = $props();

  const onlyFavourites = $derived(view === "favourites");
  const recent = $derived(view === "recent");
  const desktop = $derived(layout.interface === "desktop");
  const heading = $derived(recent ? "Recently played" : desktop && onlyFavourites ? "Favourites" : "Library");

  // Home is keyed by its view in App.svelte, so the list it starts with is the one it keeps. The phone's list starts
  // with the songs you played last, as its Main mockup has it; the desktop's table, newest first.
  const list = untrack(() =>
    view === "recent"
      ? songList("played", { played: true })
      : songList(layout.interface === "phone" ? "played" : "added", { favourites: view === "favourites" }),
  );
  void list.reload();
  $effect(() => () => list.stop());

  // The phone list's sorts, in its sort menu.
  const sorts: { value: SongSort; label: string }[] = [
    { value: "played", label: "Recently played" },
    { value: "added", label: "Recently added" },
    { value: "title", label: "Title" },
    { value: "artist", label: "Artist" },
  ];

  // The song you played last, for the phone's Continue card: on with the line you were on.
  let resume = $state<Continue | null>(null);
  $effect(() => {
    if (!desktop && view === undefined) {
      Songs.Continue()
        .then((c) => (resume = c))
        .catch(() => (resume = null));
    }
  });

  // How many favourites you have, for the phone Library's header, counted again whenever a heart changes.
  let favouriteCount = $state(0);
  $effect(() => {
    void favourites.changed;
    Songs.ListPage({ query: "", sort: "", limit: 1, cursor: "" }, songFilters({ favourites: true }))
      .then((page) => (favouriteCount = page.matched))
      .catch(() => (favouriteCount = 0));
  });

  // A row's heart: the row shows the change at once, and goes back if the server says no.
  function toggleFavourite(song: Summary) {
    void setFavourite(song.id, !song.favourite, (on) => {
      list.items = list.items.map((s) => (s.id === song.id ? { ...s, favourite: on } : s));
    });
  }

  function showView(next: "songs" | "favourites") {
    window.location.hash = next === "favourites" ? favouritesHref : homeHref;
  }

  // Reads the next page as the end of the list comes into view.
  function more(node: HTMLElement) {
    const seen = new IntersectionObserver((entries) => {
      if (entries.some((e) => e.isIntersecting)) {
        void list.loadMore();
      }
    });
    seen.observe(node);
    return { destroy: () => seen.disconnect() };
  }

  let progress = $state(new Map<number, SongProgress>());
  $effect(() => {
    if (layout.expanded) {
      Study.LibraryProgress()
        .then((list) => (progress = new Map((list ?? []).map((p) => [p.songId, p]))))
        .catch(() => (progress = new Map()));
    }
  });
  // Online search can be switched off in settings. Until the answer arrives, assume it's on, the usual case.
  let searchOn = $state(true);
  const hasSongs = $derived(list.loaded && list.total > 0);

  // This only decides whether the search bar shows, so a failure keeps it: the search screen reports its own errors.
  Songs.SearchSources()
    .then((names) => (searchOn = (names ?? []).length > 0))
    .catch(() => (searchOn = true));
</script>

<!-- A song's row. Without an id it's a stand-in for the skeleton, its text drawn as bars. -->
{#snippet row(title: string, sub: string, id?: number, synced = false)}
  <svelte:element this={id === undefined ? "div" : "a"} class="row" href={id === undefined ? undefined : songHref(id)}>
    <span class="tile" aria-hidden="true">{id === undefined ? "" : initial(title)}</span>
    <span class="text">
      <span class="title"><span class:ph={id === undefined}>{title}</span></span>
      <span class="sub"
        ><span class:ph={id === undefined}>{sub}</span>{#if synced}&nbsp;·&nbsp;<span class="synced">Synced</span
          >{/if}</span
      >
    </span>
  </svelte:element>
{/snippet}

<!-- The end of the list: more read as it comes into view, or what went wrong reading them, with Try again. -->
{#snippet tail()}
  {#if list.failure}
    <p class="alert" role="alert">
      {list.failure.message}
      <button type="button" class="button" onclick={() => void list.loadMore()}>Try again</button>
    </p>
  {:else if list.hasMore}
    <p class="muted more" use:more>{list.loadingMore ? "Loading more songs…" : ""}</p>
  {/if}
{/snippet}

<div class="screen" class:tabbed={tabBar.shown}>
  <!-- In the expanded layout the sidebar has the wordmark and Settings, and on a phone the tab bar has You, so the top
       bar goes. Pinned lines and the rest of studying are in Learn, never here (docs/ui.md). -->
  <header class="topbar" class:hidden={layout.expanded || tabBar.shown}>
    <p class="mark"><Wordmark size="1.5rem" /></p>
    <a class="icon-button" href={settingsHref} aria-label="Settings">
      <SettingsIcon size={22} />
    </a>
  </header>

  <main>
    <div class="head">
      <div class="heading">
        <h1 class="page-title">
          {heading}
          {#if list.loaded && (recent || (desktop && onlyFavourites))}<span class="count">{list.matched}</span>
          {:else if hasSongs}<span class="count">{list.total}</span>{/if}
        </h1>
        {#if !desktop && hasSongs && !recent}
          <p class="muted summary">
            {list.total === 1 ? "1 song" : `${list.total} songs`} · {favouriteCount === 1
              ? "1 favourite"
              : `${favouriteCount} favourites`}
          </p>
        {/if}
      </div>
      {#if layout.expanded}
        <span class="tools">
          {#if hasSongs}
            <label for="library-filter" class="visually-hidden">Filter your songs</label>
            <input
              id="library-filter"
              class="filter"
              type="search"
              placeholder="Filter by title, artist, or link"
              value={list.query}
              oninput={(e) => list.search(e.currentTarget.value)}
            />
          {/if}
          {#if searchOn}<a class="button" href={searchHref}>Search online</a>{/if}
          <a class="button primary" href={addHref}>Add your own lyrics</a>
        </span>
      {/if}
    </div>

    <!-- The phone's way between all songs and your favourites; the desktop has them in the sidebar. -->
    {#if !desktop && hasSongs && !recent}
      <div class="segments">
        <Segmented
          label="Show"
          options={[
            { value: "songs", label: "Songs" },
            { value: "favourites", label: "Favourites" },
          ]}
          value={onlyFavourites ? "favourites" : "songs"}
          onchange={showView}
        />
      </div>
    {/if}

    <!-- The phone's Continue: the song you played last, back at the line you were on. -->
    {#if !desktop && view === undefined && resume && list.query.trim() === ""}
      <section class="continue" aria-labelledby="continue-label">
        <span class="tile big" aria-hidden="true">{initial(resume.title)}</span>
        <span class="text">
          <span class="label" id="continue-label">Continue</span>
          <span class="title">{resume.title}</span>
          <span class="sub"
            >{resume.artist || "Unknown artist"}{#if resume.lines > 0}&nbsp;· line {Math.min(
                resume.line + 1,
                resume.lines,
              )} of {resume.lines}{/if}</span
          >
        </span>
        <a class="play" href={songHref(resume.id, resume.line)} aria-label="Continue where you left off">
          <PlayIcon size={20} fill="currentColor" />
        </a>
      </section>
    {/if}

    <!-- The phone list's name and its sort; the desktop's table is sorted from the sidebar's places. -->
    {#if !desktop && !layout.expanded && hasSongs && !recent}
      <div class="list-head">
        <span class="label">{onlyFavourites ? "Favourites" : "All songs"}</span>
        <label class="sort">
          <span class="visually-hidden">Sort songs by</span>
          <select value={list.sort} onchange={(e) => void list.setSort(e.currentTarget.value)}>
            {#each sorts as s (s.value)}<option value={s.value}>{s.label}</option>{/each}
          </select>
        </label>
      </div>
    {/if}

    {#if list.failure && !list.loaded}
      <p class="alert" role="alert">{list.failure.message}</p>
    {:else if !list.loaded}
      <p class="visually-hidden" role="status">Loading your songs</p>
      <!-- Stand-in songs, drawn as rows like the real ones, as a skeleton in the library's shape. -->
      <ul class="songs skeleton-wait" aria-hidden="true" inert>
        {#each placeholderSongs as stand, i (i)}
          <li>{@render row(stand.title, stand.artist)}</li>
        {/each}
      </ul>
    {:else if list.empty}
      <div class="empty">
        <p class="empty-title">No songs yet</p>
        <p class="muted">
          {searchOn
            ? "Find a song to start learning from it, by title, artist, or a YouTube or Spotify link, or add one with your own lyrics."
            : "Add a song with your own lyrics to start learning from it."}
        </p>
        {#if searchOn && !layout.expanded}<a class="button" href={addHref}>Add your own lyrics</a>{/if}
      </div>
    {:else if recent && list.noResults && list.query.trim() === ""}
      <div class="empty">
        <p class="empty-title">Nothing played yet</p>
        <p class="muted">The songs you open show here, the one you played last first.</p>
        <a class="button" href={homeHref}>Show all songs</a>
      </div>
    {:else if onlyFavourites && list.noResults && list.query.trim() === ""}
      <div class="empty">
        <p class="empty-title">No favourites yet</p>
        <p class="muted">Press the heart on a song to keep it here, a tap away.</p>
        <a class="button" href={homeHref}>Show all songs</a>
      </div>
    {:else if list.noResults}
      <NoResults query={list.query} filtered={list.filtered} onclear={() => void list.clear()} />
    {:else if layout.expanded}
      <div class="table-box">
        <table class="library">
          <thead>
            <tr>
              <th scope="col" class="heart-col"><span class="visually-hidden">Favourite</span></th>
              <th scope="col">Song</th>
              <th scope="col" class="progress-col">Words learned</th>
              <th scope="col" class="timing-col">Timing</th>
              <th scope="col" class="played-col">Last played</th>
            </tr>
          </thead>
          <tbody>
            {#each list.items as song (song.id)}
              {@const p = progress.get(song.id)}
              <tr>
                <td class="heart-cell">
                  <FavouriteButton
                    on={song.favourite}
                    title={song.title}
                    {desktop}
                    onclick={() => toggleFavourite(song)}
                    size={16}
                  />
                </td>
                <td>
                  <a class="row" href={songHref(song.id)}>
                    <span class="tile" aria-hidden="true">{initial(song.title)}</span>
                    <span class="text">
                      <span class="title">{song.title}</span>
                      <span class="sub">{song.artist || "Unknown artist"}</span>
                    </span>
                  </a>
                </td>
                <td>
                  {#if p && p.words > 0}
                    <span class="progress">
                      <span class="track" aria-hidden="true"
                        ><span
                          class="fill"
                          class:done={p.wordsLearned === p.words}
                          style:width={`${(100 * p.wordsLearned) / p.words}%`}
                        ></span></span
                      >
                      <span class="of"
                        >{p.wordsLearned === p.words ? `All ${p.words}` : `${p.wordsLearned} of ${p.words}`}</span
                      >
                    </span>
                  {:else}
                    <span class="muted of">No words yet</span>
                  {/if}
                </td>
                <td>
                  {#if song.synced}<span class="chip accent">Synced</span>{:else}<span class="muted of">Not timed</span
                    >{/if}
                </td>
                <td><span class="muted of">{playedLabel(song.playedAt) || "Never"}</span></td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      {@render tail()}
    {:else}
      <ul class="songs">
        {#each list.items as song (song.id)}
          <li class="song">
            {@render row(song.title, song.artist || "Unknown artist", song.id, song.synced)}
            <FavouriteButton on={song.favourite} title={song.title} onclick={() => toggleFavourite(song)} />
          </li>
        {/each}
      </ul>
      {@render tail()}
    {/if}
  </main>

  <!-- Search and add, in thumb reach just above the tab bar and its mini player. The search field opens the search
       screen, with your recent searches and songs, which finds your own songs and new ones online, by title, artist,
       or a YouTube or Spotify link; the + adds a song with your own lyrics. The search screen's field focuses itself;
       holding the keyboard during the tap lets iOS raise it. -->
  <div class="dock" class:hidden={layout.expanded}>
    {#if hasSongs}
      <a class="search" href={searchHref} onclick={() => holdKeyboard()}>
        <SearchIcon size={18} />
        <span class="placeholder">{searchOn ? "Search songs, or paste a link" : "Search your songs"}</span>
      </a>
      <a class="add" href={addHref} aria-label="Add your own lyrics">
        <PlusIcon size={22} />
      </a>
    {:else if searchOn}
      <a class="button primary wide" href={searchHref} onclick={() => holdKeyboard()}>Find a song to add</a>
    {:else}
      <a class="button primary wide" href={addHref}>Add your own lyrics</a>
    {/if}
  </div>
</div>

<style>
  .topbar.hidden,
  .dock.hidden {
    display: none;
  }

  .head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px 16px;
  }

  .heading {
    flex: 1 0 auto;
  }

  .summary {
    margin: var(--space-1) 0 0;
    font-size: var(--text-small);
  }

  .segments {
    margin: var(--space-4) 0 var(--space-2);
  }

  .song {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .song .row {
    flex: 1;
    min-width: 0;
  }

  .heart-col {
    width: var(--space-6);
  }

  .played-col {
    width: 140px;
  }

  .continue {
    display: flex;
    align-items: center;
    gap: var(--space-4);
    margin-bottom: var(--space-4);
    padding: var(--space-4);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-sheet);
    background: var(--surface);
  }

  .tile.big {
    width: 56px;
    height: 56px;
    font-size: 1.5rem;
  }

  .label {
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }

  .play {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: var(--space-7);
    height: var(--space-7);
    border-radius: var(--radius-pill);
    background: var(--accent);
    color: var(--on-accent);
  }

  .play:hover {
    background: var(--accent-strong);
    color: var(--on-accent);
  }

  .list-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-4);
  }

  .sort select {
    min-height: var(--tap);
    padding: 0 var(--space-1);
    border: 0;
    background: transparent;
    color: var(--link);
    font: inherit;
    font-size: var(--text-body);
    font-weight: 600;
    text-align: right;
  }

  .library .heart-cell {
    padding-right: 0;
  }

  :global(:root[data-layout="expanded"]) .head {
    padding-top: 28px;
  }

  .tabbed .head {
    padding-top: calc(env(safe-area-inset-top) + var(--space-6));
  }

  .tools {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px;
  }

  .tools .button {
    flex: none;
    min-height: var(--tap);
  }

  .filter {
    box-sizing: border-box;
    width: 260px;
    height: var(--tap);
    padding: 0 16px;
    border: 1px solid var(--border);
    border-radius: 22px;
    background: var(--surface);
    color: var(--fg);
    font: inherit;
    font-size: 1rem;
  }

  .table-box {
    margin-top: 16px;
    overflow-x: auto;
    border: 1px solid var(--border);
    border-radius: 18px;
    background: var(--surface);
  }

  .library {
    width: 100%;
    min-width: 640px;
    border-collapse: collapse;
  }

  .library th {
    padding: 14px 20px;
    color: var(--muted);
    font-size: 0.75rem;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-align: left;
    text-transform: uppercase;
  }

  .library td {
    padding: 4px 20px;
    border-top: 1px solid var(--border);
  }

  .library .row {
    margin: 0;
  }

  .library tr:hover td {
    background: color-mix(in srgb, var(--surface-strong) 40%, transparent);
  }

  .progress-col {
    width: 260px;
  }

  .timing-col {
    width: 140px;
  }

  .progress {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .track {
    flex: 1;
    height: 6px;
    border-radius: 3px;
    background: var(--surface-strong);
    overflow: hidden;
  }

  .fill {
    display: block;
    height: 100%;
    background: var(--accent);
  }

  .fill.done {
    background: var(--success);
  }

  .of {
    color: var(--muted);
    font-size: 0.875rem;
    white-space: nowrap;
  }

  .more {
    min-height: var(--space-6);
    margin: var(--space-4) var(--space-1) 0;
  }

  .mark {
    flex: 1;
    margin: 0;
    padding: 0 8px;
    line-height: 1;
  }

  main {
    flex: 1;
    display: flex;
    flex-direction: column;
    padding-bottom: 16px;
  }

  .count {
    margin-left: 6px;
    font-size: 1rem;
    font-weight: 600;
    color: var(--muted);
    vertical-align: middle;
  }

  .songs {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .row {
    display: flex;
    align-items: center;
    gap: 14px;
    min-height: 64px;
    margin: 0 -8px;
    padding: 6px 8px;
    border-radius: 14px;
    color: var(--fg);
    text-decoration: none;
  }

  .row:hover {
    color: var(--fg);
    background: var(--surface);
  }

  .tile {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 48px;
    height: 48px;
    border-radius: 12px;
    background: var(--surface-strong);
    color: var(--link);
    font-size: 1.25rem;
    font-weight: 700;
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
    font-weight: 600;
  }

  .sub {
    font-size: 0.8125rem;
    color: var(--muted);
  }

  .synced {
    color: var(--link);
    font-weight: 600;
  }

  /* Search and add, together in a slim bar within thumb reach. */
  .dock {
    position: sticky;
    bottom: var(--bottom-bar);
    display: flex;
    gap: var(--space-2);
    padding: var(--space-3) 0 max(var(--space-4), env(safe-area-inset-bottom));
    background: linear-gradient(to bottom, transparent, var(--bg) var(--space-5));
  }

  /* Just above the tab bar and its mini player, which keep clear of the home bar themselves. */
  .tabbed .dock {
    padding-bottom: var(--space-2);
  }

  .search {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: 48px;
    padding: 0 var(--space-4);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-control);
    background: var(--surface);
    color: var(--muted);
    font-size: var(--text-body);
    text-decoration: none;
    white-space: nowrap;
  }

  .search .placeholder {
    overflow: hidden;
    text-overflow: ellipsis;
    color: var(--muted);
  }

  .search:hover {
    color: var(--muted);
  }

  .wide {
    flex: 1;
  }

  .add {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 48px;
    height: 48px;
    border-radius: var(--radius-control);
    background: var(--accent);
    color: var(--on-accent);
  }

  .add:hover {
    color: var(--on-accent);
    background: var(--accent-strong);
  }
</style>
