<script lang="ts">
  import CheckIcon from "@lucide/svelte/icons/check";
  import ChevronDownIcon from "@lucide/svelte/icons/chevron-down";
  import ListMusicIcon from "@lucide/svelte/icons/list-music";
  import ListPlusIcon from "@lucide/svelte/icons/list-plus";
  import { untrack } from "svelte";
  import Button from "../kit/Button.svelte";
  import EmptyState from "../kit/EmptyState.svelte";
  import NoResults from "../kit/NoResults.svelte";
  import Sheet from "../kit/Sheet.svelte";
  import PlaylistName from "../PlaylistName.svelte";
  import { counted } from "../../lib/library.svelte";
  import {
    createPlaylist,
    playlists,
    playlistSortLabel,
    playlistSorts,
    rememberedPlaylists,
  } from "../../lib/playlists.svelte";
  import { playlistHref } from "../../lib/route";

  // The phone Library's Playlists segment: New playlist, then your playlists, A to Z (or as sorted), read a page at
  // a time as you scroll, each with how many songs it holds. With many, a field filters them by name. A playlist
  // opens its own screen, where its songs are moved, taken out, renamed, or deleted.
  // Shows what it showed last at once, while it reads them again.
  const remembered = untrack(() => rememberedPlaylists());
  const list = remembered.list;
  void list.reload().then(remembered.keep);
  $effect(() => () => {
    remembered.keep();
    list.stop();
  });

  let seen = playlists.changed;
  $effect(() => {
    if (playlists.changed !== seen) {
      seen = playlists.changed;
      void untrack(() => list.reload());
    }
  });

  let naming = $state(false);
  let sorting = $state(false);

  async function make(name: string): Promise<boolean> {
    const made = await createPlaylist(name);
    if (made) {
      window.location.hash = playlistHref(made.id);
    }
    return made !== null;
  }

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

<section class="playlists-part" aria-labelledby="playlists-label">
  <div class="list-head">
    <h2 class="label" id="playlists-label">
      Playlists{#if list.loaded && list.total > 0}<span class="visually-hidden">, {list.total}</span>{/if}
    </h2>
    {#if list.loaded && list.total > 1}
      <button type="button" class="sort" aria-haspopup="dialog" onclick={() => (sorting = true)}>
        <span class="visually-hidden">Sort by</span>
        {playlistSortLabel(list.sort)}
        <ChevronDownIcon size={16} aria-hidden="true" />
      </button>
    {/if}
  </div>

  {#if list.loaded && list.total > 8}
    <input
      class="filter"
      type="search"
      placeholder="Filter playlists"
      aria-label="Filter playlists by name"
      value={list.query}
      oninput={(e) => list.search(e.currentTarget.value)}
    />
  {/if}

  {#if list.failure && !list.loaded}
    <div class="failed" role="alert">
      <p class="failed-title">Your playlists didn't load</p>
      <p class="muted">{list.failure.message}</p>
      <Button onclick={() => void list.reload()}>Try again</Button>
    </div>
  {:else if !list.loaded}
    <p class="visually-hidden" role="status">Loading your playlists</p>
    <ul class="rows skeleton-wait" aria-hidden="true" inert>
      {#each ["Morning commute", "Karaoke night", "Songs to learn"] as stand (stand)}
        <li>
          <span class="row">
            <span class="tile"></span>
            <span class="text"><span class="name"><span class="ph">{stand}</span></span></span>
          </span>
        </li>
      {/each}
    </ul>
  {:else if list.empty}
    <EmptyState
      title="No playlists yet"
      text="Make a playlist to keep songs together in the order you like: for a commute, a karaoke night, or a set to learn."
    >
      {#snippet action()}<Button onclick={() => (naming = true)}>New playlist</Button>{/snippet}
    </EmptyState>
  {:else}
    <ul class="rows">
      <li>
        <button type="button" class="row new" onclick={() => (naming = true)}>
          <span class="tile" aria-hidden="true"><ListPlusIcon size={20} /></span>
          <span class="name">New playlist</span>
        </button>
      </li>
      {#if list.noResults}
        <li><NoResults query={list.query} filtered={false} onclear={() => void list.clear()} /></li>
      {/if}
      {#each list.items as pl (pl.id)}
        <li>
          <a class="row" href={playlistHref(pl.id)}>
            <span class="tile" aria-hidden="true"><ListMusicIcon size={20} /></span>
            <span class="text">
              <span class="name">{pl.name}</span>
              <span class="meta">{counted(pl.songs, "song")}</span>
            </span>
          </a>
        </li>
      {/each}
    </ul>
    {#if list.failure}
      <div class="failed inline" role="alert">
        <p class="muted">{list.failure.message}</p>
        <Button onclick={() => void list.loadMore()}>Try again</Button>
      </div>
    {:else if list.hasMore}
      <p class="more muted" use:more>{list.loadingMore ? "Loading more playlists…" : ""}</p>
    {/if}
  {/if}
</section>

{#if naming}
  <PlaylistName title="New playlist" action="Make playlist" onsave={make} onclose={() => (naming = false)} />
{/if}

{#if sorting}
  <Sheet title="Sort playlists" onclose={() => (sorting = false)}>
    {#snippet children(close)}
      <div class="sorts" role="radiogroup" aria-label="Sort playlists by">
        {#each playlistSorts as s (s.value)}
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
  .playlists-part {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .list-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-4);
    min-height: var(--tap);
  }

  .label {
    margin: 0;
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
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

  .filter {
    box-sizing: border-box;
    width: 100%;
    min-height: var(--tap);
    padding: 0 var(--space-3);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-control);
    background: var(--surface);
    color: var(--fg);
    font: inherit;
    font-size: var(--text-body);
  }

  .rows {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .rows li {
    border-bottom: 1px solid var(--hairline);
  }

  .row {
    box-sizing: border-box;
    display: flex;
    align-items: center;
    gap: var(--space-4);
    width: 100%;
    min-height: 64px;
    padding: 0;
    border: 0;
    background: transparent;
    color: var(--fg);
    font: inherit;
    text-align: left;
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
  }

  .new .name {
    color: var(--link);
  }

  .text {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }

  .name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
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
