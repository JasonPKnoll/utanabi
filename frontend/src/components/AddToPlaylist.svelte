<script lang="ts">
  import CheckIcon from "@lucide/svelte/icons/check";
  import ListMusicIcon from "@lucide/svelte/icons/list-music";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import { untrack } from "svelte";
  import type { Playlist } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import Button from "./kit/Button.svelte";
  import Dialog from "./kit/Dialog.svelte";
  import NoResults from "./kit/NoResults.svelte";
  import Sheet from "./kit/Sheet.svelte";
  import { counted } from "../lib/library.svelte";
  import {
    addToPlaylist,
    createPlaylist,
    maxNameLength,
    playlistList,
    songsNamed,
    type SongRef,
  } from "../lib/playlists.svelte";

  // Add to playlist: your playlists, the latest changed first, to put songs in with one tap or click, and a new one
  // made with them. For one song, the playlists it's already in are ticked. A sheet on the phone, a dialog on the
  // desktop. Picking one adds the songs, says so with Undo, and closes.
  let { songs, desktop = false, onclose }: { songs: SongRef[]; desktop?: boolean; onclose: () => void } = $props();

  const list = untrack(() => playlistList("updated", songs.length === 1 ? (songs[0]?.id ?? 0) : 0));
  void list.reload();
  $effect(() => () => list.stop());

  const title = $derived(`Add ${songsNamed(songs)} to a playlist`);
  const id = $props.id();
  let making = $state(false);
  let name = $state("");
  let busy = $state(false);

  async function pick(pl: Playlist, close: () => void) {
    if (busy) {
      return;
    }
    busy = true;
    await addToPlaylist(pl, songs);
    busy = false;
    close();
  }

  async function make(close: () => void) {
    if (busy || name.trim() === "") {
      return;
    }
    busy = true;
    const made = await createPlaylist(name, songs);
    busy = false;
    if (made) {
      close();
    }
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

{#snippet picker(close: () => void)}
  <div class="picker" class:desktop>
    {#if making}
      <form
        class="new"
        onsubmit={(e) => {
          e.preventDefault();
          void make(close);
        }}
      >
        <label for="{id}-name">New playlist's name</label>
        <div class="new-row">
          <!-- svelte-ignore a11y_autofocus -->
          <input
            id="{id}-name"
            type="text"
            maxlength={maxNameLength}
            autocomplete="off"
            placeholder="Morning commute"
            autofocus
            bind:value={name}
          />
          <Button variant="primary" type="submit" disabled={busy || name.trim() === ""}>Make</Button>
        </div>
      </form>
    {:else}
      <button type="button" class="row new-button" onclick={() => (making = true)}>
        <span class="tile" aria-hidden="true"><PlusIcon size={18} /></span>
        <span class="name">New playlist</span>
      </button>
    {/if}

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
      <p class="muted" role="alert">{list.failure.message}</p>
      <Button onclick={() => void list.reload()}>Try again</Button>
    {:else if !list.loaded}
      <p class="muted skeleton-wait" role="status">Loading your playlists…</p>
    {:else if list.empty}
      <p class="muted">No playlists yet. Make one, and {songsNamed(songs)} goes in it.</p>
    {:else if list.noResults}
      <NoResults query={list.query} filtered={false} onclear={() => void list.clear()} />
    {:else}
      <ul class="playlists" aria-label="Your playlists">
        {#each list.items as pl (pl.id)}
          <li>
            <button
              type="button"
              class="row"
              disabled={pl.hasSong || busy}
              onclick={() => void pick(pl, close)}
              aria-describedby="{id}-{pl.id}"
            >
              <span class="tile" aria-hidden="true"><ListMusicIcon size={18} /></span>
              <span class="name">{pl.name}</span>
              <span class="meta" id="{id}-{pl.id}"
                >{#if pl.hasSong}Already in it{:else}{counted(pl.songs, "song")}{/if}</span
              >
              {#if pl.hasSong}<CheckIcon size={18} aria-hidden="true" class="tick" />{/if}
            </button>
          </li>
        {/each}
      </ul>
      {#if list.hasMore}<p class="more muted" use:more>{list.loadingMore ? "Loading more…" : ""}</p>{/if}
    {/if}
  </div>
{/snippet}

{#if desktop}
  <Dialog {title} cancel="Done" {onclose}>
    {@render picker(onclose)}
  </Dialog>
{:else}
  <Sheet {title} {onclose}>
    {#snippet children(close)}{@render picker(close)}{/snippet}
  </Sheet>
{/if}

<style>
  .picker {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    margin-top: var(--space-3);
    color: var(--fg);
  }

  .picker.desktop {
    max-height: min(420px, 60vh);
    overflow-y: auto;
    margin-top: var(--space-2);
  }

  .playlists {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .row {
    box-sizing: border-box;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    width: 100%;
    min-height: 56px;
    padding: 0 var(--space-1);
    border: 0;
    border-bottom: 1px solid var(--hairline);
    background: transparent;
    color: var(--fg);
    font: inherit;
    font-size: var(--text-body);
    text-align: left;
  }

  .desktop .row {
    min-height: 40px;
    border-radius: var(--radius-control);
    border-bottom: 0;
    transition: background var(--duration-quick) var(--ease-out);
  }

  .desktop .row:hover:not(:disabled) {
    background: color-mix(in srgb, var(--fg) 6%, transparent);
  }

  .row:disabled {
    color: var(--muted);
  }

  .tile {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    border-radius: var(--radius-control);
    background: var(--surface-strong);
    color: var(--muted);
  }

  .desktop .tile {
    width: 28px;
    height: 28px;
  }

  .new-button .name {
    color: var(--link);
    font-weight: 600;
  }

  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-weight: 600;
  }

  .meta {
    flex: none;
    color: var(--muted);
    font-size: var(--text-small);
    font-variant-numeric: tabular-nums;
  }

  .row :global(.tick) {
    flex: none;
    color: var(--link);
  }

  .new label {
    display: block;
    margin-bottom: var(--space-1);
    font-size: var(--text-small);
    font-weight: 600;
  }

  .new-row {
    display: flex;
    gap: var(--space-2);
  }

  input {
    box-sizing: border-box;
    flex: 1;
    min-width: 0;
    min-height: var(--tap);
    padding: 0 var(--space-3);
    border: 1px solid var(--hairline-strong);
    border-radius: var(--radius-control);
    background: var(--bg);
    color: var(--fg);
    font: inherit;
    font-size: var(--text-body);
  }

  .filter {
    width: 100%;
  }

  p {
    margin: 0;
  }

  .more {
    min-height: var(--space-5);
    font-size: var(--text-small);
  }
</style>
