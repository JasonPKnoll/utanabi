<script lang="ts">
  import ChevronLeftIcon from "@lucide/svelte/icons/chevron-left";
  import ChevronRightIcon from "@lucide/svelte/icons/chevron-right";
  import SearchIcon from "@lucide/svelte/icons/search";
  import { untrack } from "svelte";
  import type { Result } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/lookup";
  import DictionaryCredit from "../../components/DictionaryCredit.svelte";
  import DictionaryEntry from "../../components/DictionaryEntry.svelte";
  import Button from "../../components/kit/Button.svelte";
  import EmptyState from "../../components/kit/EmptyState.svelte";
  import NoResults from "../../components/kit/NoResults.svelte";
  import VirtualList from "../../components/kit/VirtualList.svelte";
  import { dictionary, wordsLabel } from "../../lib/dictionary.svelte";
  import { dictionaryEntryHref, dictionaryHref, learnHubHref } from "../../lib/route";

  // Learn › Dictionary on the phone (docs/ui.md), a tile on the Learn tab: look up any word, by how it's written, how
  // it's read (in kana or romaji), or what it means, best match first, a page at a time as you scroll. Each word opens
  // its own page under a back to the results: everything JMdict says about it, as the word sheet shows a word, and
  // the lines of your songs that use it. A search from elsewhere (#/dictionary?q=) runs on arrival.
  let { id, query }: { id?: number; query?: string } = $props();

  void dictionary.loadStatus();

  const status = $derived(dictionary.status);
  const results = $derived(dictionary.results);
  const searching = $derived(results.query.trim() !== "");

  // The search the address asks for runs at once; otherwise the one kept is read afresh while it shows.
  $effect(() => {
    const asked = query;
    untrack(() => {
      if (asked !== undefined) {
        void dictionary.lookUp(asked);
      } else if (dictionary.results.query.trim() !== "") {
        void dictionary.results.reload();
      }
    });
    return () => dictionary.results.stop();
  });

  // A word opened: at once if seen before, while it's read afresh.
  $effect(() => {
    const at = id;
    if (at !== undefined) {
      untrack(() => void dictionary.open(at));
    }
  });
  const entry = $derived(id !== undefined && dictionary.entry?.entryId === id ? dictionary.entry : null);
  const examples = $derived(id !== undefined ? untrack(() => dictionary.examples(id)) : null);
  $effect(() => {
    const list = examples;
    if (list) {
      void list.reload();
      return () => list.stop();
    }
  });

  const placeholders = [0, 1, 2, 3, 4, 5];
</script>

{#snippet resultRow(r: Result)}
  <a class="result" href={dictionaryEntryHref(r.entryId)}>
    <span class="row-text">
      <span class="row-head"
        ><span class="row-word" lang="ja">{r.word}</span>{#if r.reading}<span class="row-reading" lang="ja"
            >{r.reading}</span
          >{/if}</span
      >
      <span class="row-meaning">{r.meaning}</span>
    </span>
    <ChevronRightIcon size={18} aria-hidden="true" />
  </a>
{/snippet}

{#snippet notInstalled()}
  <EmptyState
    title="The dictionary isn't installed"
    text="Looking up words needs the dictionary file, which this copy of Utanabi doesn't have. Everything else works without it."
  />
{/snippet}

<div class="screen">
  {#if id !== undefined}
    <header class="topbar">
      <a class="icon-button" href={dictionaryHref} aria-label="Back to Dictionary"><ChevronLeftIcon size={22} /></a>
      <div class="topbar-title"><h1>Dictionary</h1></div>
    </header>
    <main class="word">
      {#if dictionary.entryFailure && !entry}
        <div class="failed" role="alert">
          <p class="failed-title">
            {dictionary.entryFailure.code === "not_found" ? "No such word" : "This word didn't load"}
          </p>
          <p class="muted">{dictionary.entryFailure.message}</p>
          {#if dictionary.entryFailure.code !== "not_found"}
            <Button onclick={() => void dictionary.open(id)}>Try again</Button>
          {/if}
        </div>
      {:else if !entry || !examples}
        <p class="visually-hidden" role="status">Looking it up</p>
      {:else if !entry.installed}
        {@render notInstalled()}
      {:else}
        <DictionaryEntry {entry} {examples} headingId="dictionary-word" />
      {/if}
    </main>
  {:else}
    <header class="topbar">
      <a class="icon-button" href={learnHubHref} aria-label="Back to Learn"><ChevronLeftIcon size={22} /></a>
      <div class="topbar-title">
        <h1>Dictionary</h1>
        {#if status?.installed}<p>{wordsLabel(status.words)}</p>{/if}
      </div>
    </header>
    <main>
      {#if dictionary.statusFailure && !status}
        <div class="failed" role="alert">
          <p class="failed-title">The dictionary didn't load</p>
          <p class="muted">{dictionary.statusFailure.message}</p>
          <Button onclick={() => void dictionary.loadStatus()}>Try again</Button>
        </div>
      {:else if status && !status.installed}
        {@render notInstalled()}
      {:else}
        <label class="search">
          <SearchIcon size={18} aria-hidden="true" />
          <span class="visually-hidden">Look up a word by how it's written, read, or what it means</span>
          <input
            type="search"
            placeholder="Look up: 空, sora, or “sky”"
            value={results.query}
            oninput={(e) => dictionary.search(e.currentTarget.value)}
            enterkeyhint="search"
            autocomplete="off"
            spellcheck="false"
          />
        </label>
        {#if !searching}
          <EmptyState
            title="Look up any word"
            text="Search by how it's written (空), how it's read (そら, or sora), or what it means in English (sky)."
          />
        {:else if results.failure && !results.loaded}
          <div class="failed" role="alert">
            <p class="failed-title">The search didn't run</p>
            <p class="muted">{results.failure.message}</p>
            <Button onclick={() => void results.reload()}>Try again</Button>
          </div>
        {:else if !results.loaded}
          <p class="visually-hidden" role="status">Looking it up</p>
          <ul class="group skeleton-wait" aria-hidden="true" inert>
            {#each placeholders as i (i)}
              <li class="result">
                <span class="row-text">
                  <span class="row-head"><span class="ph">夜空</span> <span class="ph">よぞら</span></span>
                  <span class="row-meaning"><span class="ph">the night sky, in a line</span></span>
                </span>
              </li>
            {/each}
          </ul>
        {:else if results.matched === 0 && !results.loading}
          <NoResults query={results.query} onclear={() => void dictionary.lookUp("")} />
        {:else}
          <h2 class="label" aria-live="polite">{wordsLabel(results.matched)}</h2>
          <div class="group" aria-busy={results.loading}>
            <VirtualList
              page
              items={results.items}
              row={resultRow}
              label="Words found"
              rowHeight={64}
              fixed
              key={(r) => r.entryId}
              count={results.matched}
              hasMore={results.hasMore}
              loadingMore={results.loadingMore}
              loadMore={() => results.loadMore()}
            />
          </div>
          {#if results.failure}
            <div class="failed" role="alert">
              <p class="muted">{results.failure.message}</p>
              <Button onclick={() => void results.loadMore()}>Try again</Button>
            </div>
          {/if}
        {/if}
        <DictionaryCredit attribution={status?.attribution ?? ""} />
      {/if}
    </main>
  {/if}
</div>

<style>
  main {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    padding: var(--space-1) 0 var(--space-6);
  }

  .word {
    gap: 0;
    padding-top: var(--space-3);
    --example-bg: var(--surface);
  }

  .search {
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

  .search:focus-within {
    outline: var(--focus-ring);
    outline-offset: var(--focus-offset);
  }

  .search input {
    flex: 1;
    min-width: 0;
    border: 0;
    background: transparent;
    color: var(--fg);
    font-size: var(--text-body);
    outline: none;
  }

  .label {
    margin: var(--space-2) 0 0;
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }

  .group {
    margin: 0;
    padding: 0 var(--space-4);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-card);
    background: var(--surface);
    list-style: none;
  }

  .group[aria-busy="true"] {
    opacity: 0.6;
    transition: opacity var(--duration-quick) var(--ease-out);
  }

  .result {
    box-sizing: border-box;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    height: 64px;
    color: var(--fg);
    text-decoration: none;
  }

  /* Rows part with a hairline: none over the first, on the skeleton and on the rows drawn. */
  .result {
    border-top: 1px solid var(--hairline);
  }

  .group li:first-child,
  .group :global(.window > :first-child > .result) {
    border-top: 0;
  }

  .result:hover {
    color: var(--fg);
  }

  .result:focus-visible {
    outline-offset: calc(-1 * var(--focus-offset));
  }

  .result :global(svg) {
    flex: none;
    color: var(--muted);
  }

  .row-text {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .row-head {
    display: flex;
    align-items: baseline;
    gap: var(--space-2);
    min-width: 0;
  }

  .row-word {
    flex: none;
    max-width: 60%;
    overflow: hidden;
    font-size: 1.125rem;
    font-weight: 700;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .row-reading {
    min-width: 0;
    overflow: hidden;
    color: var(--muted);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .row-meaning {
    overflow: hidden;
    color: var(--muted);
    font-size: var(--text-small);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .failed {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-2);
    padding: var(--space-4) 0;
  }

  .failed p {
    margin: 0;
  }

  .failed-title {
    font-weight: 700;
  }
</style>
