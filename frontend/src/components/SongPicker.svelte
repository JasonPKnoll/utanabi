<script lang="ts">
  import CheckIcon from "@lucide/svelte/icons/check";
  import SearchIcon from "@lucide/svelte/icons/search";
  import { untrack } from "svelte";
  import type { Summary } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import { songChoices } from "../lib/wordList.svelte";
  import Button from "./kit/Button.svelte";

  // Choosing one of your songs, or all of them, to narrow a list to: a search over your library by title or artist
  // (on the server, so it holds 10,000 songs), All songs, then the songs that match, a page at a time. The phone shows
  // it in a sheet, the desktop in a popover. chosen is the song chosen now, 0 for all.
  let {
    chosen,
    onchoose,
    desktop = false,
  }: { chosen: number; onchoose: (song: Pick<Summary, "id" | "title"> | null) => void; desktop?: boolean } = $props();

  const list = untrack(() => songChoices());
  void list.reload();
  $effect(() => () => list.stop());
</script>

<div class="picker" class:desktop>
  <label class="field">
    <SearchIcon size={desktop ? 16 : 18} aria-hidden="true" />
    <span class="visually-hidden">Search your songs</span>
    <input
      type="search"
      placeholder="Search your songs"
      value={list.query}
      oninput={(e) => list.search(e.currentTarget.value)}
    />
  </label>
  <div class="choices" role="radiogroup" aria-label="Song">
    {#if !list.query.trim()}
      <button type="button" role="radio" aria-checked={chosen === 0} onclick={() => onchoose(null)}>
        <span class="name">All songs</span>
        {#if chosen === 0}<CheckIcon size={desktop ? 16 : 20} aria-hidden="true" />{/if}
      </button>
    {/if}
    {#each list.items as song (song.id)}
      <button type="button" role="radio" aria-checked={chosen === song.id} onclick={() => onchoose(song)}>
        <span class="name">
          <span class="title" lang="ja">{song.title}</span>
          {#if song.artist}<span class="artist">{song.artist}</span>{/if}
        </span>
        {#if chosen === song.id}<CheckIcon size={desktop ? 16 : 20} aria-hidden="true" />{/if}
      </button>
    {/each}
  </div>
  {#if list.failure}
    <p class="note" role="alert">{list.failure.message}</p>
  {:else if list.loaded && list.query.trim() && list.matched === 0}
    <p class="note">No song matches “{list.query.trim()}”.</p>
  {/if}
  {#if list.hasMore}
    <Button variant="quiet" disabled={list.loadingMore} onclick={() => void list.loadMore()}>Show more songs</Button>
  {/if}
</div>

<style>
  .picker {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    margin-top: var(--space-3);
  }

  .picker.desktop {
    width: 280px;
    max-height: 360px;
    margin: 0;
    padding: var(--space-2);
    overflow-y: auto;
  }

  .field {
    box-sizing: border-box;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--tap);
    padding: 0 var(--space-3);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-control);
    background: var(--surface);
    color: var(--muted);
  }

  .desktop .field {
    min-height: 32px;
    padding: 0 var(--space-2);
    border-color: var(--hairline-strong);
    background: var(--bg);
  }

  .field:focus-within {
    outline: var(--focus-ring);
    outline-offset: var(--focus-offset);
  }

  .field input {
    flex: 1;
    min-width: 0;
    border: 0;
    background: transparent;
    color: var(--fg);
    font-size: var(--text-body);
    outline: none;
  }

  .choices {
    display: flex;
    flex-direction: column;
  }

  .choices button {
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

  .desktop .choices button {
    min-height: 32px;
    padding: var(--space-1) var(--space-2);
    border: 0;
    border-radius: calc(var(--radius-control) - 2px);
    font-size: var(--text-body);
  }

  .desktop .choices button:hover {
    background: color-mix(in srgb, var(--fg) 6%, transparent);
  }

  .choices button:last-child {
    border-bottom: 0;
  }

  .choices button[aria-checked="true"] {
    font-weight: 650;
  }

  .choices :global(svg) {
    flex: none;
    color: var(--link);
  }

  .name {
    min-width: 0;
    display: flex;
    flex-direction: column;
  }

  .title,
  .artist {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .artist {
    color: var(--muted);
    font-size: var(--text-small);
    font-weight: 400;
  }

  .note {
    margin: 0;
    padding: var(--space-2) var(--space-1);
    color: var(--muted);
    font-size: var(--text-small);
  }
</style>
