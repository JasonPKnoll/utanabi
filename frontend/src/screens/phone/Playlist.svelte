<script lang="ts">
  import ArrowDownIcon from "@lucide/svelte/icons/arrow-down";
  import ArrowUpIcon from "@lucide/svelte/icons/arrow-up";
  import CheckIcon from "@lucide/svelte/icons/check";
  import ChevronDownIcon from "@lucide/svelte/icons/chevron-down";
  import ChevronLeftIcon from "@lucide/svelte/icons/chevron-left";
  import EllipsisIcon from "@lucide/svelte/icons/ellipsis";
  import ListMinusIcon from "@lucide/svelte/icons/list-minus";
  import ListPlusIcon from "@lucide/svelte/icons/list-plus";
  import PencilIcon from "@lucide/svelte/icons/pencil";
  import Trash2Icon from "@lucide/svelte/icons/trash-2";
  import { untrack } from "svelte";
  import type { Summary } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import AddToPlaylist from "../../components/AddToPlaylist.svelte";
  import FavouriteButton from "../../components/FavouriteButton.svelte";
  import PlaylistName from "../../components/PlaylistName.svelte";
  import Button from "../../components/kit/Button.svelte";
  import EmptyState from "../../components/kit/EmptyState.svelte";
  import NoResults from "../../components/kit/NoResults.svelte";
  import Sheet from "../../components/kit/Sheet.svelte";
  import { counted, LibraryScreen, playlistOrder, songMeta, sortLabel, sorts } from "../../lib/library.svelte";
  import { initial } from "../../lib/lyrics";
  import { placeholderSongs } from "../../lib/placeholders";
  import { deletePlaylist, playlists, renamePlaylist, stepTarget } from "../../lib/playlists.svelte";
  import { homeHref, playlistHref, playlistsHref, songHref } from "../../lib/route";

  // One of your playlists on the phone: back to Playlists, its name and how many songs, and its songs in its order,
  // read a page at a time. Play, the one main action, sits in thumb reach at the bottom and opens the first song. ⋯ at
  // the top renames or deletes the playlist (with Undo); each song's ⋯ moves it up or down, takes it out (with Undo),
  // or adds it to another playlist. There's no dragging on the phone: Move up and Move down do it.
  let { id }: { id: number } = $props();

  const screen = untrack(() => new LibraryScreen(undefined, "phone", {}, id));
  const list = screen.list;
  void screen.load();
  void screen.loadPlaylist();
  $effect(() => () => screen.stop());

  $effect(() => {
    void playlists.changed;
    untrack(() => screen.refresh());
  });

  let menuOpen = $state(false);
  let renaming = $state(false);
  let sorting = $state(false);
  let actionsFor = $state<Summary | null>(null);
  let adding = $state<Summary[] | null>(null);

  const name = $derived(screen.playlist?.name ?? "");
  const first = $derived(list.items[0]);

  async function rename(next: string): Promise<boolean> {
    const pl = screen.playlist;
    if (!pl) {
      return false;
    }
    const renamed = await renamePlaylist(pl, next);
    if (renamed) {
      screen.playlist = renamed;
    }
    return renamed !== null;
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

<div class="screen">
  <header class="topbar">
    <a class="icon-button" href={playlistsHref} aria-label="Back to playlists"><ChevronLeftIcon size={22} /></a>
    <span class="grow"></span>
    {#if screen.playlist}
      <button
        type="button"
        class="icon-button"
        aria-haspopup="dialog"
        aria-label="Playlist actions"
        onclick={() => (menuOpen = true)}
      >
        <EllipsisIcon size={22} />
      </button>
    {/if}
  </header>

  <main>
    {#if screen.playlistMissing}
      <EmptyState title="This playlist isn't here" text="It may have been deleted.">
        {#snippet action()}<Button href={playlistsHref}>Show your playlists</Button>{/snippet}
      </EmptyState>
    {:else}
      <div class="head">
        <h1>
          {#if screen.playlist}{name}{:else}<span class="skeleton-wait" aria-hidden="true"
              ><span class="ph">A playlist</span></span
            ><span class="visually-hidden">Loading the playlist</span>{/if}
        </h1>
        {#if screen.playlist}<p class="summary">{counted(screen.playlist.songs, "song")}</p>{/if}
      </div>

      <section class="songs-part" aria-labelledby="list-label">
        <div class="list-head">
          <h2 class="label" id="list-label">Songs</h2>
          {#if list.loaded && list.total > 1}
            <button type="button" class="sort" aria-haspopup="dialog" onclick={() => (sorting = true)}>
              <span class="visually-hidden">Sort by</span>
              {sortLabel(list.sort)}
              <ChevronDownIcon size={16} aria-hidden="true" />
            </button>
          {/if}
        </div>

        {#if list.failure && !list.loaded}
          <div class="failed" role="alert">
            <p class="failed-title">The playlist's songs didn't load</p>
            <p class="muted">{list.failure.message}</p>
            <Button onclick={() => void list.reload()}>Try again</Button>
          </div>
        {:else if !list.loaded}
          <p class="visually-hidden" role="status">Loading the songs</p>
          <ul class="songs skeleton-wait" aria-hidden="true" inert>
            {#each placeholderSongs as stand, i (i)}
              <li class="song">
                <span class="row">
                  <span class="tile"></span>
                  <span class="text">
                    <span class="title"><span class="ph">{stand.title}</span></span>
                    <span class="meta"><span class="ph">{stand.artist}</span></span>
                  </span>
                </span>
              </li>
            {/each}
          </ul>
        {:else if list.empty}
          <EmptyState
            title="No songs in it yet"
            text="Open a song's ⋯ in your Library, or the song itself, and choose Add to playlist."
          >
            {#snippet action()}<Button href={homeHref}>Show all songs</Button>{/snippet}
          </EmptyState>
        {:else if list.noResults}
          <NoResults query={list.query} filtered={list.filtered} onclear={() => void list.clear()} />
        {:else}
          <ul class="songs">
            {#each list.items as song (song.id)}
              <li class="song">
                <a class="row" href={songHref(song.id)} onclick={() => screen.playFrom(song.id)}>
                  <span class="tile" aria-hidden="true">{initial(song.title)}</span>
                  <span class="text">
                    <span class="title">{song.title}</span>
                    <span class="meta">{songMeta(song)}</span>
                  </span>
                </a>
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

  {#if first}
    <div class="dock">
      <Button variant="primary" wide href={songHref(first.id)} onclick={() => screen.playFrom(first.id)}
        >Play {first.title}</Button
      >
    </div>
  {/if}
</div>

{#if menuOpen && screen.playlist}
  {@const pl = screen.playlist}
  <Sheet title={pl.name} onclose={() => (menuOpen = false)}>
    {#snippet children(close)}
      <div class="actions-list">
        <button
          type="button"
          onclick={() => {
            close();
            renaming = true;
          }}
        >
          <PencilIcon size={20} aria-hidden="true" /><span>Rename…</span>
        </button>
        <button
          type="button"
          class="danger"
          onclick={() => {
            close();
            void deletePlaylist(pl, undefined, { from: playlistHref(pl.id) });
          }}
        >
          <Trash2Icon size={20} aria-hidden="true" /><span>Delete playlist</span>
        </button>
      </div>
    {/snippet}
  </Sheet>
{/if}

{#if renaming && screen.playlist}
  <PlaylistName
    title="Rename playlist"
    action="Rename"
    name={screen.playlist.name}
    onsave={rename}
    onclose={() => (renaming = false)}
  />
{/if}

{#if actionsFor}
  {@const song = actionsFor}
  {@const up = screen.canReorder ? stepTarget(list.items, [song.id], -1, list.hasMore) : null}
  {@const down = screen.canReorder ? stepTarget(list.items, [song.id], 1, list.hasMore) : null}
  <Sheet title={song.title} onclose={() => (actionsFor = null)}>
    {#snippet children(close)}
      <div class="actions-list">
        {#if screen.canReorder}
          <button type="button" disabled={up === null} onclick={() => void screen.step(-1, [song.id])}>
            <ArrowUpIcon size={20} aria-hidden="true" /><span>Move up</span>
          </button>
          <button type="button" disabled={down === null} onclick={() => void screen.step(1, [song.id])}>
            <ArrowDownIcon size={20} aria-hidden="true" /><span>Move down</span>
          </button>
        {/if}
        <button
          type="button"
          onclick={() => {
            close();
            void screen.takeOut([song]);
          }}
        >
          <ListMinusIcon size={20} aria-hidden="true" /><span>Remove from playlist</span>
        </button>
        <button
          type="button"
          onclick={() => {
            close();
            adding = [song];
          }}
        >
          <ListPlusIcon size={20} aria-hidden="true" /><span>Add to another playlist…</span>
        </button>
        <button
          type="button"
          class="danger"
          onclick={() => {
            close();
            void screen.deleteSongs([song]);
          }}
        >
          <Trash2Icon size={20} aria-hidden="true" /><span>Delete song</span>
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
        {#each [playlistOrder, ...sorts] as s (s.value)}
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
  .grow {
    flex: 1;
  }

  main {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
    padding-bottom: var(--space-4);
  }

  .head {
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
    overflow-wrap: anywhere;
  }

  .summary {
    margin: 0;
    color: var(--muted);
    font-size: var(--text-small);
    font-variant-numeric: tabular-nums;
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

  .songs {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .song {
    display: flex;
    align-items: center;
    gap: var(--space-1);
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

  .dock {
    position: sticky;
    bottom: var(--bottom-bar);
    display: flex;
    padding: var(--space-3) 0 var(--space-2);
    border-top: 1px solid var(--hairline);
    background: var(--bg);
  }

  .actions-list,
  .sorts {
    display: flex;
    flex-direction: column;
    margin-top: var(--space-3);
  }

  .actions-list button,
  .sorts button {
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

  .sorts button {
    justify-content: space-between;
  }

  .actions-list button:last-child,
  .sorts button:last-child {
    border-bottom: 0;
  }

  .actions-list button:disabled {
    color: var(--muted);
  }

  .actions-list .danger {
    color: var(--danger);
  }

  .actions-list :global(svg) {
    color: var(--muted);
  }

  .actions-list .danger :global(svg) {
    color: var(--danger);
  }

  .sorts button[aria-checked="true"] {
    font-weight: 650;
  }

  .sorts :global(svg) {
    color: var(--link);
  }
</style>
