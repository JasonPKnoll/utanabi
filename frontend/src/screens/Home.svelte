<script lang="ts">
  import PinIcon from "@lucide/svelte/icons/pin";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import SearchIcon from "@lucide/svelte/icons/search";
  import SettingsIcon from "@lucide/svelte/icons/settings";
  import Wordmark from "../components/Wordmark.svelte";
  import {
    Service as Songs,
    type Summary,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import { toAppError, type AppError } from "../lib/errors";
  import { holdKeyboard } from "../lib/keyboard";
  import { initial } from "../lib/lyrics";
  import { placeholderSongs } from "../lib/placeholders";
  import { addHref, pinnedHref, searchHref, settingsHref, songHref } from "../lib/route";
  import {
    Service as Study,
    type SongProgress,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
  import { layout } from "../lib/layout.svelte";
  import { tabBar } from "../lib/tabs.svelte";

  let songs = $state<Summary[] | null>(null);
  // In the expanded layout the library is a table, with how far you've got with each song's words, filtered by title
  // and artist from the field over it. On a phone the search field at the bottom opens the search screen, which finds
  // your own songs and new ones, with your recent searches and songs.
  let progress = $state(new Map<number, SongProgress>());
  let filter = $state("");
  let shownSongs = $derived(
    (songs ?? []).filter((s) => {
      const f = filter.trim().toLowerCase();
      return f === "" || s.title.toLowerCase().includes(f) || s.artist.toLowerCase().includes(f);
    }),
  );
  $effect(() => {
    if (layout.expanded) {
      Study.LibraryProgress()
        .then((list) => (progress = new Map((list ?? []).map((p) => [p.songId, p]))))
        .catch(() => (progress = new Map()));
    }
  });
  let failure = $state<AppError | null>(null);
  // Online search can be switched off in settings. Until the answer arrives, assume it's on, the usual case.
  let searchOn = $state(true);

  Songs.List()
    .then((list) => (songs = list ?? []))
    .catch((err: unknown) => (failure = toAppError(err)));

  // How many pinned lines are due to practise, for the count on the Pinned button. It's only a hint, so a failure
  // leaves the count off.
  let pinsDue = $state(0);
  Study.PinCount()
    .then((c) => (pinsDue = c.due))
    .catch(() => (pinsDue = 0));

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

<div class="screen" class:tabbed={tabBar.shown}>
  <!-- In the expanded layout the sidebar has the wordmark, Pinned, and Settings, and on a phone the tab bar has Learn
       and You, so the top bar goes. -->
  <header class="topbar" class:hidden={layout.expanded || tabBar.shown}>
    <p class="mark"><Wordmark size="1.5rem" /></p>
    <a
      class="icon-button pins"
      href={pinnedHref}
      aria-label={pinsDue > 0 ? `Pinned lines, ${pinsDue} to practise` : "Pinned lines"}
    >
      <PinIcon size={22} />
      {#if pinsDue > 0}<span class="badge" aria-hidden="true">{pinsDue > 99 ? "99+" : pinsDue}</span>{/if}
    </a>
    <a class="icon-button" href={settingsHref} aria-label="Settings">
      <SettingsIcon size={22} />
    </a>
  </header>

  <main>
    <div class="head">
      <h1 class="page-title">
        Library
        {#if songs && songs.length > 0}<span class="count">{songs.length}</span>{/if}
      </h1>
      {#if layout.expanded}
        <span class="tools">
          {#if songs && songs.length > 0}
            <label for="library-filter" class="visually-hidden">Filter your songs</label>
            <input
              id="library-filter"
              class="filter"
              type="search"
              placeholder="Filter your songs"
              bind:value={filter}
            />
          {/if}
          {#if searchOn}<a class="button" href={searchHref}>Search online</a>{/if}
          <a class="button primary" href={addHref}>Add your own lyrics</a>
        </span>
      {/if}
    </div>

    {#if failure}
      <p class="alert" role="alert">{failure.message}</p>
    {:else if songs === null}
      <p class="visually-hidden" role="status">Loading your songs</p>
      <!-- Stand-in songs, drawn as rows like the real ones, as a skeleton in the library's shape. -->
      <ul class="songs skeleton-wait" aria-hidden="true" inert>
        {#each placeholderSongs as stand, i (i)}
          <li>{@render row(stand.title, stand.artist)}</li>
        {/each}
      </ul>
    {:else if songs.length === 0}
      <div class="empty">
        <p class="empty-title">No songs yet</p>
        <p class="muted">
          {searchOn
            ? "Find a song to start learning from it, by title, artist, or a YouTube or Spotify link, or add one with your own lyrics."
            : "Add a song with your own lyrics to start learning from it."}
        </p>
        {#if searchOn && !layout.expanded}<a class="button" href={addHref}>Add your own lyrics</a>{/if}
      </div>
    {:else if layout.expanded}
      <div class="table-box">
        <table class="library">
          <thead>
            <tr>
              <th scope="col">Song</th>
              <th scope="col" class="progress-col">Words learned</th>
              <th scope="col" class="timing-col">Timing</th>
            </tr>
          </thead>
          <tbody>
            {#each shownSongs as song (song.id)}
              {@const p = progress.get(song.id)}
              <tr>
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
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      {#if shownSongs.length === 0}
        <p class="muted none">No songs match “{filter.trim()}”.</p>
      {/if}
    {:else}
      <ul class="songs">
        {#each shownSongs as song (song.id)}
          <li>
            {@render row(song.title, song.artist || "Unknown artist", song.id, song.synced)}
          </li>
        {/each}
      </ul>
    {/if}
  </main>

  <!-- Search and add, in thumb reach just above the tab bar and its mini player. The search field opens the search
       screen, with your recent searches and songs, which finds your own songs and new ones online, by title, artist,
       or a YouTube or Spotify link; the + adds a song with your own lyrics. The search screen's field focuses itself;
       holding the keyboard during the tap lets iOS raise it. -->
  <div class="dock" class:hidden={layout.expanded}>
    {#if songs && songs.length > 0}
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

  .head .page-title {
    flex: 1;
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

  .none {
    margin: 16px 4px 0;
  }

  .pins {
    position: relative;
  }

  .badge {
    position: absolute;
    top: 4px;
    right: 2px;
    min-width: 18px;
    height: 18px;
    padding: 0 5px;
    box-sizing: border-box;
    border-radius: 9px;
    background: var(--accent);
    color: var(--on-accent);
    font-size: 0.6875rem;
    font-weight: 700;
    line-height: 18px;
    text-align: center;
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
