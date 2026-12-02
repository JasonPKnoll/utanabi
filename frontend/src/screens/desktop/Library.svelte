<script lang="ts">
  import { untrack } from "svelte";
  import FavouriteButton from "../../components/FavouriteButton.svelte";
  import NoResults from "../../components/kit/NoResults.svelte";
  import { LibraryScreen } from "../../lib/library.svelte";
  import { playedLabel } from "../../lib/lastPlayed";
  import { initial } from "../../lib/lyrics";
  import { placeholderSongs } from "../../lib/placeholders";
  import { addHref, homeHref, searchHref, songHref, type LibraryView } from "../../lib/route";

  // The Library on the desktop: a table of your songs, with how far you've got with each one's words, filtered by
  // title, artist, or link from the field over it. view is what it shows: every song, your favourites, or the songs
  // you've played, the latest first, each a place in the sidebar.
  let { view }: { view?: LibraryView } = $props();

  const screen = untrack(() => new LibraryScreen(view, "desktop"));
  const list = screen.list;
  void screen.load();
  void screen.loadSearchOn();
  void screen.loadProgress();
  $effect(() => () => screen.stop());

  const heading = $derived(screen.recent ? "Recently played" : screen.onlyFavourites ? "Favourites" : "Library");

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

<div class="screen">
  <main>
    <div class="head">
      <h1 class="page-title">
        {heading}
        {#if list.loaded && (screen.recent || screen.onlyFavourites)}<span class="count">{list.matched}</span>
        {:else if screen.hasSongs}<span class="count">{list.total}</span>{/if}
      </h1>
      <span class="tools">
        {#if screen.hasSongs}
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
        {#if screen.searchOn}<a class="button" href={searchHref}>Search online</a>{/if}
        <a class="button primary" href={addHref}>Add your own lyrics</a>
      </span>
    </div>

    {#if list.failure && !list.loaded}
      <p class="alert" role="alert">{list.failure.message}</p>
    {:else if !list.loaded}
      <p class="visually-hidden" role="status">Loading your songs</p>
      <ul class="songs skeleton-wait" aria-hidden="true" inert>
        {#each placeholderSongs as stand, i (i)}
          <li class="row">
            <span class="tile" aria-hidden="true"></span>
            <span class="text"
              ><span class="title"><span class="ph">{stand.title}</span></span><span class="sub"
                ><span class="ph">{stand.artist}</span></span
              ></span
            >
          </li>
        {/each}
      </ul>
    {:else if list.empty}
      <div class="empty">
        <p class="empty-title">No songs yet</p>
        <p class="muted">
          {screen.searchOn
            ? "Find a song to start learning from it, by title, artist, or a YouTube or Spotify link, or add one with your own lyrics."
            : "Add a song with your own lyrics to start learning from it."}
        </p>
      </div>
    {:else if screen.recent && list.noResults && list.query.trim() === ""}
      <div class="empty">
        <p class="empty-title">Nothing played yet</p>
        <p class="muted">The songs you open show here, the one you played last first.</p>
        <a class="button" href={homeHref}>Show all songs</a>
      </div>
    {:else if screen.onlyFavourites && list.noResults && list.query.trim() === ""}
      <div class="empty">
        <p class="empty-title">No favourites yet</p>
        <p class="muted">Press the heart on a song to keep it here, a tap away.</p>
        <a class="button" href={homeHref}>Show all songs</a>
      </div>
    {:else if list.noResults}
      <NoResults query={list.query} filtered={list.filtered} onclear={() => void list.clear()} />
    {:else}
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
              {@const p = screen.progress[song.id]}
              <tr>
                <td class="heart-cell">
                  <FavouriteButton
                    on={song.favourite}
                    title={song.title}
                    desktop
                    onclick={() => void screen.toggleFavourite(song)}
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
      {#if list.failure}
        <p class="alert" role="alert">
          {list.failure.message}
          <button type="button" class="button" onclick={() => void list.loadMore()}>Try again</button>
        </p>
      {:else if list.hasMore}
        <p class="muted more" use:more>{list.loadingMore ? "Loading more songs…" : ""}</p>
      {/if}
    {/if}
  </main>
</div>

<style>
  main {
    flex: 1;
    display: flex;
    flex-direction: column;
    padding-bottom: var(--space-4);
  }

  .head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3) var(--space-4);
    padding-top: 28px;
  }

  .page-title {
    flex: 1 0 auto;
  }

  .count {
    margin-left: 6px;
    font-size: 1rem;
    font-weight: 600;
    color: var(--muted);
    vertical-align: middle;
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
    font-size: 1rem;
  }

  .songs {
    margin: 0;
    padding: 0;
    list-style: none;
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

  .library tr:hover td {
    background: color-mix(in srgb, var(--surface-strong) 40%, transparent);
  }

  .heart-col {
    width: var(--space-6);
  }

  .library .heart-cell {
    padding-right: 0;
  }

  .progress-col {
    width: 260px;
  }

  .timing-col,
  .played-col {
    width: 140px;
  }

  .row {
    display: flex;
    align-items: center;
    gap: 14px;
    min-height: 64px;
    padding: 6px 0;
    color: var(--fg);
    text-decoration: none;
  }

  .row:hover {
    color: var(--fg);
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
</style>
