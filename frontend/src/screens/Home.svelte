<script lang="ts">
  import { Feature, hasFeature } from "../lib/account.svelte";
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
  import { flushSync } from "svelte";

  let songs = $state<Summary[] | null>(null);
  // The library filters by title and artist: in the expanded layout from the field over its table, and on a phone from
  // the search field at the bottom. In the expanded layout it's a table, with how far you've got with each song's words.
  let progress = $state(new Map<number, SongProgress>());
  let filter = $state("");
  // On a phone, searching your songs lifts the search field to the top of the screen, with the songs that match under
  // it: at the bottom, the keyboard covers them, and iOS scrolls them away to keep the field in view. It comes back
  // down once the field is left empty.
  let finding = $state(false);
  let lifted = $derived(!layout.expanded && (finding || filter.trim() !== ""));
  let field = $state<HTMLInputElement | undefined>();

  // The field at the bottom is a button that looks like one. iOS works out where to scroll as a field takes focus, so
  // a real field there would have the page scrolled to keep it above the keyboard, the songs gone off the top, before
  // it could move. The tap lifts the real field to the top first, then focuses it in the same tap, which iOS needs to
  // raise the keyboard: with the field already at the top, there's nothing to scroll.
  function startFinding() {
    flushSync(() => (finding = true));
    window.scrollTo({ top: 0 });
    field?.focus({ preventScroll: true });
  }

  function stopFinding(field: HTMLInputElement) {
    filter = "";
    finding = false;
    field.blur();
  }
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
  // Pinned lines are still being made: only the beta sees them.
  const pins = hasFeature(Feature.Pins);
  if (pins) {
    Study.PinCount()
      .then((c) => (pinsDue = c.due))
      .catch(() => (pinsDue = 0));
  }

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

<div class="screen" class:lifted>
  <!-- In the expanded layout the sidebar has the wordmark, Pinned, and Settings, so the top bar goes. -->
  <header class="topbar" class:hidden={layout.expanded}>
    <p class="mark"><Wordmark size="1.5rem" /></p>
    {#if pins}<a
        class="icon-button pins"
        href={pinnedHref}
        aria-label={pinsDue > 0 ? `Pinned lines, ${pinsDue} to practise` : "Pinned lines"}
      >
        <svg
          width="22"
          height="22"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"><path d="M9 3h6l-1 6 4 4H6l4-4z" /><line x1="12" y1="13" x2="12" y2="21" /></svg
        >
        {#if pinsDue > 0}<span class="badge" aria-hidden="true">{pinsDue > 99 ? "99+" : pinsDue}</span>{/if}
      </a>{/if}
    <a class="icon-button" href={settingsHref} aria-label="Settings">
      <svg
        width="22"
        height="22"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"
        ><circle cx="12" cy="12" r="3" /><path
          d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"
        /></svg
      >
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
      {#if shownSongs.length === 0}
        <div class="empty">
          <p class="muted">None of your songs match “{filter.trim()}”.</p>
          {#if searchOn}<a class="button primary" href={searchHref} onclick={() => holdKeyboard()}>Find a song to add</a
            >{/if}
        </div>
      {/if}
    {/if}
  </main>

  <!-- The search field finds your own songs, as you type. The + finds a song to add: online, by title, artist, or a
       YouTube or Spotify link, or with your own lyrics. -->
  <div class="dock" class:hidden={layout.expanded}>
    {#if songs && songs.length > 0}
      {#snippet glass()}
        <svg
          width="18"
          height="18"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2.25"
          stroke-linecap="round"
          aria-hidden="true"><circle cx="11" cy="11" r="7" /><line x1="21" y1="21" x2="16.65" y2="16.65" /></svg
        >
      {/snippet}
      {#if !lifted}
        <button type="button" class="search" onclick={startFinding}>
          {@render glass()}
          <span class="placeholder">Search your songs</span>
        </button>
      {:else}
        <label class="search">
          {@render glass()}
          <span class="visually-hidden">Search your songs</span>
          <input
            type="search"
            placeholder="Search your songs"
            enterkeyhint="search"
            autocomplete="off"
            bind:this={field}
            bind:value={filter}
            onfocus={() => (finding = true)}
            onblur={() => (finding = false)}
            onkeydown={(e) => {
              // Search on the keyboard closes it, so the songs that match show in full.
              if (e.key === "Enter") {
                e.currentTarget.blur();
              }
              if (e.key === "Escape") {
                stopFinding(e.currentTarget);
              }
            }}
          />
        </label>
      {/if}
      {#if lifted}
        <button
          type="button"
          class="cancel"
          onpointerdown={(e) => e.preventDefault()}
          onclick={(e) => {
            const field = e.currentTarget.parentElement?.querySelector("input");
            if (field) {
              stopFinding(field);
            }
          }}
        >
          Cancel
        </button>
      {:else}
        <a
          class="add"
          href={searchOn ? searchHref : addHref}
          onclick={() => searchOn && holdKeyboard()}
          aria-label={searchOn ? "Add a song" : "Add your own lyrics"}
        >
          <svg
            width="22"
            height="22"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2.5"
            stroke-linecap="round"
            aria-hidden="true"><line x1="12" y1="5" x2="12" y2="19" /><line x1="5" y1="12" x2="19" y2="12" /></svg
          >
        </a>
      {/if}
    {:else if searchOn}
      <!-- The search screen's field focuses itself; holding the keyboard during the tap lets iOS raise it. -->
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

  /* Searching your songs on a phone: the field at the top, the songs that match under it, and no title in between. */
  .lifted .topbar,
  .lifted .head {
    display: none;
  }

  .lifted .dock {
    order: -1;
    top: 0;
    bottom: auto;
    z-index: 2;
    padding: max(12px, env(safe-area-inset-top)) 0 12px;
    background: linear-gradient(to top, transparent, var(--bg) 20px);
  }

  .lifted .search {
    box-shadow: none;
  }

  .cancel {
    flex: none;
    min-height: var(--tap);
    padding: 0 4px;
    border: 0;
    background: none;
    color: var(--link);
    font: inherit;
    font-weight: 600;
    cursor: pointer;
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
    bottom: var(--return-bar, 0px);
    display: flex;
    gap: 10px;
    padding: 12px 0 max(16px, env(safe-area-inset-bottom));
    background: linear-gradient(to bottom, transparent, var(--bg) 20px);
  }

  .search {
    flex: 1;
    display: flex;
    align-items: center;
    gap: 10px;
    min-height: 52px;
    padding: 0 18px;
    border-radius: 26px;
    background: var(--surface);
    box-shadow: 0 4px 20px rgb(0 0 0 / 18%);
    color: var(--muted);
    text-decoration: none;
    white-space: nowrap;
  }

  .search:focus-within {
    outline: 3px solid var(--link);
    outline-offset: 2px;
  }

  .search input {
    flex: 1;
    min-width: 0;
    min-height: 52px;
    padding: 0;
    border: 0;
    background: transparent;
    color: var(--fg);
    font: inherit;
    font-size: 1rem;
    outline: none;
  }

  .search input::placeholder,
  .search .placeholder {
    color: var(--muted);
  }

  button.search {
    border: 0;
    font: inherit;
    font-size: 1rem;
    text-align: left;
    cursor: text;
  }

  .wide {
    flex: 1;
  }

  .add {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 52px;
    height: 52px;
    border-radius: 26px;
    background: var(--accent);
    box-shadow: 0 4px 20px rgb(0 0 0 / 18%);
    color: var(--on-accent);
  }

  .add:hover {
    color: var(--on-accent);
    background: var(--accent-strong);
  }
</style>
