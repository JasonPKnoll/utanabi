<script lang="ts">
  import ListFilterIcon from "@lucide/svelte/icons/list-filter";
  import ListMusicIcon from "@lucide/svelte/icons/list-music";
  import ListPlusIcon from "@lucide/svelte/icons/list-plus";
  import { untrack } from "svelte";
  import type { Playlist } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import PlaylistName from "../../components/PlaylistName.svelte";
  import Button from "../../components/kit/Button.svelte";
  import ContextMenu from "../../components/kit/ContextMenu.svelte";
  import EmptyState from "../../components/kit/EmptyState.svelte";
  import Menu from "../../components/kit/Menu.svelte";
  import NoResults from "../../components/kit/NoResults.svelte";
  import VirtualList from "../../components/kit/VirtualList.svelte";
  import { playedLabel } from "../../lib/lastPlayed";
  import { counted } from "../../lib/library.svelte";
  import {
    createPlaylist,
    deletePlaylist,
    playlists,
    playlistSortLabel,
    playlistSorts,
    rememberedPlaylists,
    renamePlaylist,
  } from "../../lib/playlists.svelte";
  import { playlistHref } from "../../lib/route";
  import { formatKeys, register } from "../../lib/shortcuts.svelte";

  // Library › All playlists on the desktop: every playlist of yours, filtered by name, sorted, and counted on the
  // server and read a page at a time, with New playlist. A row opens its playlist; right-click renames or deletes it
  // (with Undo). The sidebar lists the first few; this is all of them, the phone's Playlists segment.
  // Shows what it showed last at once, while it reads them again.
  const remembered = untrack(() => rememberedPlaylists());
  const list = remembered.list;
  void list.reload().then(remembered.keep);
  $effect(() => () => {
    remembered.keep();
    list.stop();
  });

  // A change anywhere (the sidebar, an Undo) reads the list again.
  let seen = playlists.changed;
  $effect(() => {
    if (playlists.changed !== seen) {
      seen = playlists.changed;
      void untrack(() => list.reload());
    }
  });

  let filterField: HTMLInputElement | undefined = $state();
  let naming = $state<{ rename?: Playlist } | null>(null);

  $effect(() => {
    const stops = [
      register("playlists-filter", "Mod+F", "Filter the playlists", "Library", () => filterField?.focus()),
      register("playlists-new", "Shift+Mod+N", "New playlist", "Library", () => {
        naming = {};
      }),
    ];
    return () => stops.forEach((stop) => stop());
  });

  async function save(name: string): Promise<boolean> {
    const renaming = naming?.rename;
    if (renaming) {
      return (await renamePlaylist(renaming, name)) !== null;
    }
    const made = await createPlaylist(name);
    if (made) {
      window.location.hash = playlistHref(made.id);
    }
    return made !== null;
  }
</script>

{#snippet row(pl: Playlist)}
  <ContextMenu
    items={[
      {
        label: "Open",
        onselect: () => {
          window.location.hash = playlistHref(pl.id);
        },
      },
      { label: "Rename…", onselect: () => (naming = { rename: pl }) },
      { separator: true },
      { label: "Delete playlist", danger: true, onselect: () => void deletePlaylist(pl) },
    ]}
  >
    {#snippet trigger({ props })}
      <a {...props} class="row" href={playlistHref(pl.id)}>
        <span class="tile" aria-hidden="true"><ListMusicIcon size={16} /></span>
        <span class="name selectable">{pl.name}</span>
        <span class="songs">{counted(pl.songs, "song")}</span>
        <span class="when">Changed {playedLabel(pl.updatedAt).toLowerCase()}</span>
      </a>
    {/snippet}
  </ContextMenu>
{/snippet}

<div class="page">
  <header class="toolbar">
    <h1>Playlists</h1>
    {#if list.loaded}<span class="count">{list.total.toLocaleString()}</span>{/if}
    <span class="spacer"></span>
    {#if list.loaded && list.total > 0}
      <label class="filter">
        <ListFilterIcon size={16} aria-hidden="true" />
        <span class="visually-hidden">Filter playlists by name</span>
        <input
          type="search"
          placeholder="Filter playlists"
          bind:this={filterField}
          value={list.query}
          oninput={(e) => list.search(e.currentTarget.value)}
        />
        <kbd>{formatKeys("Mod+F")}</kbd>
      </label>
      <Menu
        label={`Sort: ${playlistSortLabel(list.sort)}`}
        variant="quiet"
        align="end"
        items={playlistSorts.map((s) => ({ label: s.label, onselect: () => void list.setSort(s.value) }))}
      />
    {/if}
    <Button title="New playlist ({formatKeys('Shift+Mod+N')})" onclick={() => (naming = {})}
      ><ListPlusIcon size={16} aria-hidden="true" />New playlist</Button
    >
  </header>

  <div class="body">
    {#if list.failure && !list.loaded}
      <div class="state" role="alert">
        <p class="state-title">Your playlists didn't load</p>
        <p class="muted">{list.failure.message}</p>
        <Button onclick={() => void list.reload()}>Try again</Button>
      </div>
    {:else if !list.loaded}
      <p class="visually-hidden" role="status">Loading your playlists</p>
      <div class="rows skeleton-wait" aria-hidden="true" inert>
        {#each ["Morning commute", "Karaoke night", "Songs to learn"] as stand (stand)}
          <span class="row">
            <span class="tile"></span>
            <span class="name"><span class="ph">{stand}</span></span>
            <span class="songs"><span class="ph">12 songs</span></span>
          </span>
        {/each}
      </div>
    {:else if list.empty}
      <EmptyState
        title="No playlists yet"
        text="Make a playlist to keep songs together in the order you like: for a commute, a karaoke night, or a set to learn."
      >
        {#snippet action()}<Button variant="primary" onclick={() => (naming = {})}>New playlist</Button>{/snippet}
      </EmptyState>
    {:else if list.noResults}
      <NoResults query={list.query} filtered={false} onclear={() => void list.clear()} />
    {:else}
      {#if list.narrowed}<p class="match" role="status">{list.matched.toLocaleString()} match</p>{/if}
      <div class="rows">
        <VirtualList
          items={list.items}
          {row}
          label="Your playlists"
          rowHeight={44}
          fixed
          key={(pl) => pl.id}
          count={list.matched}
          hasMore={list.hasMore}
          loadingMore={list.loadingMore}
          loadMore={() => list.loadMore()}
        />
      </div>
      {#if list.failure}
        <p class="muted" role="alert">
          {list.failure.message}
          <Button variant="quiet" onclick={() => void list.loadMore()}>Try again</Button>
        </p>
      {/if}
    {/if}
  </div>
</div>

{#if naming}
  <PlaylistName
    title={naming.rename ? "Rename playlist" : "New playlist"}
    action={naming.rename ? "Rename" : "Make playlist"}
    name={naming.rename?.name ?? ""}
    desktop
    onsave={save}
    onclose={() => (naming = null)}
  />
{/if}

<style>
  .page {
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    height: calc(100dvh - var(--bottom-bar));
    background: var(--bg);
  }

  .toolbar {
    flex: none;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: var(--space-8);
    padding: 0 var(--space-5);
    border-bottom: 1px solid var(--hairline);
  }

  h1 {
    margin: 0;
    font-size: var(--text-display);
    line-height: var(--leading-display);
    font-weight: 700;
    letter-spacing: var(--tracking-display);
  }

  .count,
  .match {
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  .match {
    margin: var(--space-3) var(--space-5) 0;
    font-size: var(--text-small);
  }

  .spacer {
    flex: 1;
  }

  .filter {
    box-sizing: border-box;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    flex: 0 1 240px;
    min-width: 120px;
    height: 32px;
    padding: 0 var(--space-2);
    border: 1px solid var(--hairline-strong);
    border-radius: var(--radius-control);
    background: var(--bg);
    color: var(--muted);
  }

  .filter:focus-within {
    outline: var(--focus-ring);
    outline-offset: var(--focus-offset);
  }

  .filter input {
    flex: 1;
    min-width: 0;
    border: 0;
    background: transparent;
    color: var(--fg);
    font-size: var(--text-body);
    outline: none;
  }

  kbd {
    font: inherit;
    font-size: var(--text-label);
    white-space: nowrap;
  }

  .toolbar :global(.k-button) {
    flex: none;
    white-space: nowrap;
  }

  .body {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    max-width: 1200px;
    width: 100%;
  }

  .rows {
    flex: 1;
    min-height: 0;
    padding: var(--space-2) var(--space-4);
  }

  .row {
    box-sizing: border-box;
    display: grid;
    grid-template-columns: 28px minmax(0, 1fr) 96px 160px;
    align-items: center;
    gap: var(--space-3);
    height: 44px;
    padding: 0 var(--space-2);
    border-radius: var(--radius-control);
    color: var(--fg);
    text-decoration: none;
    transition: background var(--duration-quick) var(--ease-out);
  }

  .row:hover {
    background: color-mix(in srgb, var(--fg) 4%, transparent);
    color: var(--fg);
  }

  .row:focus-visible {
    outline: var(--focus-ring);
    outline-offset: -2px;
  }

  .tile {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    border-radius: var(--radius-control);
    background: var(--surface-strong);
    color: var(--muted);
  }

  .name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-weight: 600;
  }

  .songs,
  .when {
    color: var(--muted);
    font-size: var(--text-small);
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }

  .state {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-6) var(--space-4);
    text-align: center;
  }

  .state p {
    margin: 0;
  }

  .state-title {
    font-size: var(--text-title);
    font-weight: 650;
  }

  @media (max-width: 1100px) {
    .row {
      grid-template-columns: 28px minmax(0, 1fr) 96px;
    }

    .when {
      display: none;
    }
  }
</style>
