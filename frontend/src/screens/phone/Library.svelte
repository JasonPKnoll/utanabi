<script lang="ts">
  import CheckIcon from "@lucide/svelte/icons/check";
  import ChevronDownIcon from "@lucide/svelte/icons/chevron-down";
  import EllipsisIcon from "@lucide/svelte/icons/ellipsis";
  import ListPlusIcon from "@lucide/svelte/icons/list-plus";
  import Trash2Icon from "@lucide/svelte/icons/trash-2";
  import PlayIcon from "@lucide/svelte/icons/play";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import SearchIcon from "@lucide/svelte/icons/search";
  import SettingsIcon from "@lucide/svelte/icons/settings";
  import { untrack } from "svelte";
  import type { Summary } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import AddToPlaylist from "../../components/AddToPlaylist.svelte";
  import FavouriteButton from "../../components/FavouriteButton.svelte";
  import PlaylistList from "../../components/phone/PlaylistList.svelte";
  import Wordmark from "../../components/Wordmark.svelte";
  import Button from "../../components/kit/Button.svelte";
  import EmptyState from "../../components/kit/EmptyState.svelte";
  import NoResults from "../../components/kit/NoResults.svelte";
  import Segmented from "../../components/kit/Segmented.svelte";
  import Sheet from "../../components/kit/Sheet.svelte";
  import { favourites } from "../../lib/favourites.svelte";
  import { holdKeyboard } from "../../lib/keyboard";
  import {
    counted,
    LibraryScreen,
    segments,
    songMeta,
    sortLabel,
    sorts,
    type LibrarySegment,
  } from "../../lib/library.svelte";
  import { initial } from "../../lib/lyrics";
  import { placeholderSongs } from "../../lib/placeholders";
  import {
    addHref,
    favouritesHref,
    homeHref,
    playlistsHref,
    searchHref,
    settingsHref,
    songHref,
    type LibraryView,
  } from "../../lib/route";
  import { tabBar } from "../../lib/tabs.svelte";

  // The Library on the phone: the title with how many songs and favourites, segments for all songs and your
  // favourites, the Continue card (the song you played last, back at its line), the list with its sort, and the
  // search field at the bottom in thumb reach, just above the tab bar and its mini player, which opens the search
  // screen. The + by the title adds a song with your own lyrics. Study things are in Learn, never here (docs/ui.md).
  // The Playlists segment lists your playlists instead of songs. Each song's ⋯ opens a sheet of what else it can do:
  // Add to playlist, and Delete song, which happens at once with Undo in a toast.
  let { view }: { view?: LibraryView } = $props();

  const showPlaylists = untrack(() => view === "playlists");
  // The song whose ⋯ sheet is open, and the songs being added to a playlist.
  let actionsFor = $state<Summary | null>(null);
  let adding = $state<Summary[] | null>(null);

  // Keyed by its view in App.svelte, so the list it starts with is the one it keeps.
  const screen = untrack(() => new LibraryScreen(view, "phone"));
  const list = screen.list;
  void screen.load();
  void screen.loadSearchOn();
  $effect(() => () => screen.stop());

  $effect(() => {
    if (view === undefined) {
      void screen.loadResume();
    }
  });

  // Counted again whenever a heart changes.
  $effect(() => {
    void favourites.changed;
    void screen.countFavourites();
  });

  const heading = $derived(screen.recent ? "Recently played" : "Library");
  const summary = $derived.by(() => {
    if (!screen.hasSongs) {
      return "";
    }
    if (screen.recent) {
      return counted(list.matched, "song") + " played";
    }
    const songs = counted(list.total, "song");
    return screen.favouriteCount === null ? songs : `${songs} · ${counted(screen.favouriteCount, "favourite")}`;
  });
  // Once the list is in, so the card and the segments over it arrive together.
  const showContinue = $derived(
    view === undefined && screen.hasSongs && screen.resume !== null && list.query.trim() === "",
  );
  const segment = $derived<LibrarySegment>(
    showPlaylists ? "playlists" : screen.onlyFavourites ? "favourites" : "songs",
  );

  let sorting = $state(false);

  function showSegment(next: LibrarySegment) {
    window.location.hash = next === "favourites" ? favouritesHref : next === "playlists" ? playlistsHref : homeHref;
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
</script>

<!-- A song's row. Without an id it's a stand-in for the skeleton, its text drawn as bars. -->
{#snippet row(title: string, meta: string, id?: number)}
  <svelte:element this={id === undefined ? "div" : "a"} class="row" href={id === undefined ? undefined : songHref(id)}>
    <span class="tile" aria-hidden="true">{id === undefined ? "" : initial(title)}</span>
    <span class="text">
      <span class="title"><span class:ph={id === undefined}>{title}</span></span>
      <span class="meta"><span class:ph={id === undefined}>{meta}</span></span>
    </span>
  </svelte:element>
{/snippet}

<div class="screen" class:tabbed={tabBar.shown}>
  <!-- Without the tab bar (signing up from an invite), the wordmark and Settings sit at the top instead. -->
  {#if !tabBar.shown}
    <header class="topbar">
      <p class="mark"><Wordmark size="1.5rem" /></p>
      <a class="icon-button" href={settingsHref} aria-label="Settings"><SettingsIcon size={22} /></a>
    </header>
  {/if}

  <main>
    <div class="head">
      <div class="heading">
        <h1>{heading}</h1>
        {#if summary}<p class="summary">{summary}</p>{/if}
      </div>
      {#if screen.hasSongs}
        <a class="add" href={addHref} aria-label="Add your own lyrics"><PlusIcon size={20} aria-hidden="true" /></a>
      {/if}
    </div>

    {#if screen.hasSongs && !screen.recent}
      <Segmented label="Show" options={segments} value={segment} onchange={showSegment} />
    {/if}

    {#if showPlaylists}
      <PlaylistList />
    {:else}
      {#if showContinue && screen.resume}
        {@const resume = screen.resume}
        <section class="continue" aria-labelledby="continue-label">
          <span class="tile big" aria-hidden="true">{initial(resume.title)}</span>
          <span class="text">
            <span class="label" id="continue-label">Continue</span>
            <span class="continue-title">{resume.title}</span>
            <span class="meta"
              >{resume.artist || "Unknown artist"}{#if resume.lines > 0}&nbsp;· line {Math.min(
                  resume.line + 1,
                  resume.lines,
                )} of {resume.lines}{/if}</span
            >
          </span>
          <a class="play" href={songHref(resume.id, resume.line)} aria-label="Continue where you left off">
            <PlayIcon size={20} fill="currentColor" aria-hidden="true" />
          </a>
        </section>
      {/if}

      <section class="songs-part" aria-labelledby="list-label">
        {#if screen.hasSongs}
          <div class="list-head">
            <h2 class="label" id="list-label">
              {screen.recent ? "Played" : screen.onlyFavourites ? "Favourites" : "All songs"}
            </h2>
            {#if !screen.recent}
              <button type="button" class="sort" aria-haspopup="dialog" onclick={() => (sorting = true)}>
                <span class="visually-hidden">Sort by</span>
                {sortLabel(list.sort)}
                <ChevronDownIcon size={16} aria-hidden="true" />
              </button>
            {/if}
          </div>
        {:else}
          <h2 class="visually-hidden" id="list-label">Songs</h2>
        {/if}

        {#if list.failure && !list.loaded}
          <div class="failed" role="alert">
            <p class="failed-title">Your songs didn't load</p>
            <p class="muted">{list.failure.message}</p>
            <Button onclick={() => void list.reload()}>Try again</Button>
          </div>
        {:else if !list.loaded}
          <p class="visually-hidden" role="status">Loading your songs</p>
          <!-- Stand-in songs, drawn as rows like the real ones, as a skeleton in the library's shape. -->
          <ul class="songs skeleton-wait" aria-hidden="true" inert>
            {#each placeholderSongs as stand, i (i)}
              <li class="song">{@render row(stand.title, stand.artist)}</li>
            {/each}
          </ul>
        {:else if list.empty}
          <EmptyState
            title="No songs yet"
            text={screen.searchOn
              ? "Find a song to start learning from it, by title, artist, or a YouTube or Spotify link, or add one with your own lyrics."
              : "Add a song with your own lyrics to start learning from it."}
          >
            {#snippet action()}
              {#if screen.searchOn}<Button href={addHref}>Add your own lyrics</Button>{/if}
            {/snippet}
          </EmptyState>
        {:else if screen.recent && list.noResults && list.query.trim() === ""}
          <EmptyState title="Nothing played yet" text="The songs you open show here, the one you played last first.">
            {#snippet action()}<Button href={homeHref}>Show all songs</Button>{/snippet}
          </EmptyState>
        {:else if screen.onlyFavourites && list.noResults && list.query.trim() === ""}
          <EmptyState title="No favourites yet" text="Press the heart on a song to keep it here, a tap away.">
            {#snippet action()}<Button href={homeHref}>Show all songs</Button>{/snippet}
          </EmptyState>
        {:else if list.noResults}
          <NoResults query={list.query} filtered={list.filtered} onclear={() => void list.clear()} />
        {:else}
          <ul class="songs">
            {#each list.items as song (song.id)}
              <li class="song">
                {@render row(song.title, songMeta(song), song.id)}
                <FavouriteButton
                  on={song.favourite}
                  title={song.title}
                  onclick={() => void screen.toggleFavourite(song)}
                />
                <button
                  type="button"
                  class="more-button"
                  aria-haspopup="dialog"
                  aria-label="More for {song.title}"
                  onclick={() => (actionsFor = song)}
                >
                  <EllipsisIcon size={20} aria-hidden="true" />
                </button>
              </li>
            {/each}
          </ul>
          {#if list.failure}
            <div class="failed inline" role="alert">
              <p class="muted">{list.failure.message}</p>
              <Button onclick={() => void list.loadMore()}>Try again</Button>
            </div>
          {:else if list.hasMore}
            <p class="more muted" use:more>{list.loadingMore ? "Loading more songs…" : ""}</p>
          {/if}
        {/if}
      </section>
    {/if}
  </main>

  <!-- Search in thumb reach, just above the tab bar and its mini player. It opens the search screen, with your recent
       searches and songs, which finds your own songs and new ones online, by title, artist, or a YouTube or Spotify
       link. The search screen's field focuses itself; holding the keyboard during the tap lets iOS raise it. -->
  <div class="dock">
    {#if screen.hasSongs}
      <a class="search" href={searchHref} onclick={() => holdKeyboard()}>
        <SearchIcon size={20} aria-hidden="true" />
        <span class="placeholder">{screen.searchOn ? "Search songs, or paste a link" : "Search your songs"}</span>
      </a>
    {:else if list.loaded && screen.searchOn}
      <Button variant="primary" wide href={searchHref} onclick={() => holdKeyboard()}>Find a song to add</Button>
    {:else if list.loaded}
      <Button variant="primary" wide href={addHref}>Add your own lyrics</Button>
    {/if}
  </div>
</div>

{#if actionsFor}
  {@const song = actionsFor}
  <Sheet title={song.title} onclose={() => (actionsFor = null)}>
    {#snippet children(close)}
      <div class="actions-list">
        <button
          type="button"
          onclick={() => {
            close();
            adding = [song];
          }}
        >
          <ListPlusIcon size={20} aria-hidden="true" />
          <span>Add to playlist…</span>
        </button>
        <button
          type="button"
          class="danger"
          onclick={() => {
            close();
            void screen.deleteSongs([song]);
          }}
        >
          <Trash2Icon size={20} aria-hidden="true" />
          <span>Delete song</span>
        </button>
      </div>
    {/snippet}
  </Sheet>
{/if}

{#if adding}
  <AddToPlaylist songs={adding} onclose={() => (adding = null)} />
{/if}

{#if sorting}
  <Sheet title="Sort songs" onclose={() => (sorting = false)}>
    {#snippet children(close)}
      <div class="sorts" role="radiogroup" aria-label="Sort songs by">
        {#each sorts as s (s.value)}
          <button
            type="button"
            role="radio"
            aria-checked={list.sort === s.value}
            onclick={() => {
              void list.setSort(s.value);
              close();
            }}
          >
            <span>{s.label}</span>
            {#if list.sort === s.value}<CheckIcon size={20} aria-hidden="true" />{/if}
          </button>
        {/each}
      </div>
    {/snippet}
  </Sheet>
{/if}

<style>
  main {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
    padding-bottom: var(--space-4);
  }

  .mark {
    flex: 1;
    margin: 0;
    padding: 0 var(--space-2);
    line-height: 1;
  }

  .head {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: var(--space-4);
    padding-top: var(--space-4);
  }

  .tabbed .head {
    padding-top: calc(env(safe-area-inset-top) + var(--space-6));
  }

  .heading {
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }

  h1 {
    margin: 0;
    font-size: var(--text-display);
    line-height: var(--leading-display);
    font-weight: 750;
    letter-spacing: var(--tracking-display);
  }

  .summary {
    margin: 0;
    color: var(--muted);
    font-size: var(--text-small);
    font-variant-numeric: tabular-nums;
  }

  .add {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: var(--tap);
    height: var(--tap);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-pill);
    background: var(--surface);
    color: var(--fg);
  }

  .add:hover {
    color: var(--fg);
    background: var(--surface-strong);
  }

  .continue {
    display: flex;
    align-items: center;
    gap: var(--space-4);
    padding: var(--space-4);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-sheet);
    background: var(--surface);
  }

  .label {
    margin: 0;
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }

  .continue .text {
    gap: var(--space-1);
  }

  .continue-title {
    font-size: var(--text-body);
    font-weight: 650;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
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

  .songs-part {
    display: flex;
    flex-direction: column;
  }

  .list-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-4);
  }

  .sort {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    min-height: var(--tap);
    padding: 0;
    border: 0;
    background: transparent;
    color: var(--link);
    font-size: var(--text-body);
    font-weight: 600;
  }

  .songs {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .song {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    border-bottom: 1px solid var(--hairline);
  }

  .row {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: center;
    gap: var(--space-4);
    min-height: 64px;
    color: var(--fg);
    text-decoration: none;
  }

  .row:hover {
    color: var(--fg);
  }

  .row:focus-visible {
    outline-offset: -2px;
    border-radius: var(--radius-control);
  }

  .tile {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    box-sizing: border-box;
    border: 1px solid var(--hairline);
    border-radius: var(--radius-control);
    background: var(--surface);
    color: var(--muted);
    font-size: var(--text-body);
    font-weight: 700;
  }

  .tile.big {
    width: 56px;
    height: 56px;
    border: 0;
    background: var(--surface-strong);
    color: var(--fg);
    font-size: 24px;
  }

  .text {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }

  .title,
  .meta {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .title {
    font-size: var(--text-body);
    font-weight: 600;
    line-height: 1.3;
  }

  .meta {
    color: var(--muted);
    font-size: var(--text-small);
    line-height: 1.3;
    font-variant-numeric: tabular-nums;
  }

  .failed {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-6) var(--space-4);
    text-align: center;
  }

  .failed p {
    margin: 0;
  }

  .failed-title {
    font-size: var(--text-title);
    line-height: var(--leading-title);
    font-weight: 650;
  }

  .failed.inline {
    padding: var(--space-4) 0;
  }

  .more {
    min-height: var(--space-6);
    margin: var(--space-4) 0 0;
    font-size: var(--text-small);
  }

  /* Search in a slim bar within thumb reach, over a hairline. */
  .dock {
    position: sticky;
    bottom: var(--bottom-bar);
    display: flex;
    padding: var(--space-3) 0 max(var(--space-4), env(safe-area-inset-bottom));
    border-top: 1px solid var(--hairline);
    background: var(--bg);
  }

  .dock:empty {
    display: none;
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
    min-height: var(--space-7);
    padding: 0 var(--space-4);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-control);
    background: var(--surface);
    color: var(--muted);
    font-size: var(--text-body);
    text-decoration: none;
    white-space: nowrap;
  }

  .search:hover {
    color: var(--muted);
  }

  .search .placeholder {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .more-button {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: var(--tap);
    height: var(--tap);
    padding: 0;
    border: 0;
    border-radius: var(--radius-pill);
    background: transparent;
    color: var(--muted);
  }

  .actions-list {
    display: flex;
    flex-direction: column;
    margin-top: var(--space-3);
  }

  .actions-list button {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: 52px;
    padding: 0 var(--space-1);
    border: 0;
    border-bottom: 1px solid var(--hairline);
    background: transparent;
    color: var(--fg);
    font: inherit;
    font-size: var(--text-body);
    text-align: left;
  }

  .actions-list button:last-child {
    border-bottom: 0;
  }

  .actions-list :global(svg) {
    color: var(--muted);
  }

  .actions-list .danger,
  .actions-list .danger :global(svg) {
    color: var(--danger);
  }

  .sorts {
    display: flex;
    flex-direction: column;
    margin-top: var(--space-3);
  }

  .sorts button {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
    min-height: 52px;
    padding: 0 var(--space-1);
    border: 0;
    border-bottom: 1px solid var(--hairline);
    background: transparent;
    color: var(--fg);
    font-size: var(--text-body);
    text-align: left;
  }

  .sorts button:last-child {
    border-bottom: 0;
  }

  .sorts button[aria-checked="true"] {
    font-weight: 650;
  }

  .sorts :global(svg) {
    color: var(--link);
  }
</style>
