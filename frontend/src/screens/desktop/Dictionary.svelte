<script lang="ts">
  import SearchIcon from "@lucide/svelte/icons/search";
  import { untrack } from "svelte";
  import type { Result } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/lookup";
  import DictionaryCredit from "../../components/DictionaryCredit.svelte";
  import DictionaryEntry from "../../components/DictionaryEntry.svelte";
  import Button from "../../components/kit/Button.svelte";
  import EmptyState from "../../components/kit/EmptyState.svelte";
  import NoResults from "../../components/kit/NoResults.svelte";
  import VirtualList from "../../components/kit/VirtualList.svelte";
  import { dictionary, lookupKeys, wordsLabel } from "../../lib/dictionary.svelte";
  import { dictionaryEntryHref, learnHubHref } from "../../lib/route";
  import { formatKeys, register } from "../../lib/shortcuts.svelte";

  // Learn › Dictionary on the desktop (docs/ui.md), reached from Today's tools, Ctrl or Cmd+D from anywhere, and the
  // search palette: a search field in the toolbar (Ctrl or Cmd+D puts the cursor in it), the words found in a list on
  // the left, best match first, read a page at a time as you scroll, and the word selected beside it, with everything
  // JMdict says about it and the lines of your songs that use it. ↑ and ↓ move through the list.
  let { id, query }: { id?: number; query?: string } = $props();

  void dictionary.loadStatus();

  let field = $state<HTMLInputElement | null>(null);
  let detailPane = $state<HTMLElement | null>(null);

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

  // The cursor goes to the search field as the dictionary opens, unless it opens on a word, and whenever Ctrl or
  // Cmd+D asks.
  let answered = dictionary.focusAsked;
  let opened = false;
  $effect(() => {
    const asked = dictionary.focusAsked;
    const input = field;
    if (!input) {
      return;
    }
    untrack(() => {
      if (asked !== answered || (!opened && (id === undefined || asked > 0))) {
        input.focus();
        input.select();
      }
      answered = asked;
      opened = true;
    });
  });

  $effect(() => {
    const at = id;
    if (at !== undefined) {
      untrack(() => {
        void dictionary.open(at);
        detailPane?.scrollTo({ top: 0 });
      });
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

  // ↑ and ↓ select the word before or after in the list. The address changes in place, so Back leaves the dictionary
  // rather than stepping back through every word seen. The arrows stay the word's own while the focus is in it.
  function step(event: KeyboardEvent, by: number): boolean | void {
    if (event.target instanceof Node && detailPane?.contains(event.target)) {
      return false;
    }
    const items = results.items;
    if (items.length === 0) {
      return;
    }
    const at = items.findIndex((r) => r.entryId === id);
    const next = at < 0 ? (by > 0 ? 0 : items.length - 1) : Math.min(Math.max(at + by, 0), items.length - 1);
    const target = items[next];
    if (target && target.entryId !== id) {
      window.location.replace(dictionaryEntryHref(target.entryId));
    }
  }

  $effect(() => {
    const stops = [
      register("dictionary-next", "ArrowDown", "Next word", "Dictionary", (event) => step(event, 1)),
      register("dictionary-previous", "ArrowUp", "Previous word", "Dictionary", (event) => step(event, -1)),
    ];
    return () => stops.forEach((stop) => stop());
  });

  // Down from the search field goes to the first word found.
  function onfieldkey(event: KeyboardEvent) {
    if (event.key === "ArrowDown" && !event.isComposing && results.items.length > 0) {
      event.preventDefault();
      step(event, 1);
    }
  }
</script>

{#snippet resultRow(r: Result)}
  <a class="result" href={dictionaryEntryHref(r.entryId)} aria-current={r.entryId === id ? "page" : undefined}>
    <span class="result-head"
      ><span class="result-word" lang="ja">{r.word}</span>{#if r.reading}<span class="result-reading" lang="ja"
          >{r.reading}</span
        >{/if}</span
    >
    <span class="result-meaning">{r.meaning}</span>
  </a>
{/snippet}

<div class="dictionary">
  <header class="toolbar">
    <nav class="crumbs" aria-label="Breadcrumb">
      <ol>
        <li><a href={learnHubHref}>Learn</a></li>
        <li aria-current="page"><h1>Dictionary</h1></li>
      </ol>
    </nav>
    {#if status?.installed}<span class="count">{wordsLabel(status.words)}</span>{/if}
    <span class="spacer"></span>
    {#if status?.installed}
      <label class="search">
        <SearchIcon size={16} aria-hidden="true" />
        <span class="visually-hidden">Look up a word by how it's written, read, or what it means</span>
        <input
          type="search"
          placeholder="Look up: 空, sora, or “sky”"
          bind:this={field}
          value={results.query}
          oninput={(e) => dictionary.search(e.currentTarget.value)}
          onkeydown={onfieldkey}
          autocomplete="off"
          spellcheck="false"
        />
        <kbd>{formatKeys(lookupKeys)}</kbd>
      </label>
    {/if}
  </header>

  {#if dictionary.statusFailure && !status}
    <div class="failed" role="alert">
      <h2>The dictionary didn't load</h2>
      <p class="muted">{dictionary.statusFailure.message}</p>
      <div><Button onclick={() => void dictionary.loadStatus()}>Try again</Button></div>
    </div>
  {:else if status && !status.installed}
    <div class="missing">
      <EmptyState
        title="The dictionary isn't installed"
        text="Looking up words needs the dictionary file, which this copy of Utanabi doesn't have. Everything else works without it."
      />
    </div>
  {:else}
    <div class="panes">
      <nav class="list" aria-label="Words found">
        {#if !status || !searching}
          <EmptyState
            title="Look up any word"
            text="Search by how it's written (空), how it's read (そら, or sora), or what it means in English (sky)."
          />
        {:else if results.failure && !results.loaded}
          <div class="failed" role="alert">
            <p class="muted">The search didn't run. {results.failure.message}</p>
            <div><Button onclick={() => void results.reload()}>Try again</Button></div>
          </div>
        {:else if !results.loaded}
          <p class="visually-hidden" role="status">Looking it up</p>
          <ul class="skeleton-wait" aria-hidden="true" inert>
            {#each [0, 1, 2, 3, 4, 5, 6, 7] as i (i)}
              <li class="result">
                <span class="result-head"><span class="ph">夜空</span> <span class="ph">よぞら</span></span>
                <span class="result-meaning"><span class="ph">the night sky</span></span>
              </li>
            {/each}
          </ul>
        {:else if results.matched === 0 && !results.loading}
          <NoResults query={results.query} onclear={() => void dictionary.lookUp("")} />
        {:else}
          <p class="label" aria-live="polite">{wordsLabel(results.matched)}</p>
          <div class="rows" aria-busy={results.loading}>
            <VirtualList
              items={results.items}
              row={resultRow}
              label="Words found"
              rowHeight={52}
              fixed
              key={(r) => r.entryId}
              count={results.matched}
              hasMore={results.hasMore}
              loadingMore={results.loadingMore}
              loadMore={() => results.loadMore()}
            />
          </div>
          {#if results.failure}
            <p class="alert" role="alert">{results.failure.message}</p>
          {/if}
        {/if}
      </nav>

      <section class="detail" aria-label="Word" bind:this={detailPane}>
        {#if id === undefined}
          <div class="intro">
            <EmptyState
              title={searching && results.items.length > 0 ? "Choose a word" : "Every word, not just your songs'"}
              text={searching && results.items.length > 0
                ? "Each has every meaning, spelling, and reading, and the lines of your songs that use it. Press ↓ to start."
                : "JMdict's words, with every meaning, spelling, and reading, and the lines of your songs that use each."}
            />
            <DictionaryCredit attribution={status?.attribution ?? ""} />
          </div>
        {:else if dictionary.entryFailure && !entry}
          <div class="failed" role="alert">
            <h2>{dictionary.entryFailure.code === "not_found" ? "No such word" : "This word didn't load"}</h2>
            <p class="muted">{dictionary.entryFailure.message}</p>
            {#if dictionary.entryFailure.code !== "not_found"}
              <div><Button onclick={() => void dictionary.open(id)}>Try again</Button></div>
            {/if}
          </div>
        {:else if entry && examples && entry.installed}
          <article class="word">
            <DictionaryEntry {entry} {examples} headingId="dictionary-word" />
          </article>
        {:else}
          <p class="visually-hidden" role="status">Looking it up</p>
        {/if}
      </section>
    </div>
  {/if}
</div>

<style>
  .dictionary {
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

  .crumbs ol {
    display: flex;
    align-items: baseline;
    gap: var(--space-2);
    margin: 0;
    padding: 0;
    list-style: none;
    font-size: var(--text-display);
    font-weight: 700;
    letter-spacing: var(--tracking-display);
    line-height: var(--leading-display);
    white-space: nowrap;
  }

  .crumbs li + li::before {
    content: "/";
    content: "/" / "";
    margin-right: var(--space-2);
    color: var(--dim);
    font-weight: 400;
  }

  .crumbs a {
    color: var(--muted);
    text-decoration: none;
  }

  .crumbs a:hover {
    color: var(--fg);
  }

  .crumbs h1 {
    display: inline;
    margin: 0;
    font: inherit;
  }

  .count {
    color: var(--muted);
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }

  .spacer {
    flex: 1;
  }

  .search {
    box-sizing: border-box;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    flex: 0 1 320px;
    min-width: 160px;
    height: 32px;
    padding: 0 var(--space-2);
    border: 1px solid var(--hairline-strong);
    border-radius: var(--radius-control);
    background: var(--bg);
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

  kbd {
    font: inherit;
    font-size: var(--text-label);
    white-space: nowrap;
  }

  .panes {
    flex: 1;
    min-height: 0;
    display: grid;
    grid-template-columns: clamp(260px, 32%, 360px) minmax(0, 1fr);
  }

  .list {
    min-height: 0;
    display: flex;
    flex-direction: column;
    padding: var(--space-2) var(--space-3) 0;
    border-right: 1px solid var(--hairline);
  }

  .list ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .label {
    margin: var(--space-2) var(--space-2) var(--space-1);
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }

  .rows {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
  }

  .rows[aria-busy="true"] {
    opacity: 0.6;
    transition: opacity var(--duration-quick) var(--ease-out);
  }

  .result {
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 2px;
    height: 52px;
    padding: 0 var(--space-2);
    border-radius: var(--radius-control);
    color: var(--fg);
    text-decoration: none;
    transition: background var(--duration-quick) var(--ease-out);
  }

  a.result:hover {
    color: var(--fg);
    background: var(--surface);
  }

  .result[aria-current="page"] {
    background: var(--surface-strong);
  }

  .result[aria-current="page"] .result-word {
    color: var(--link);
  }

  .result:focus-visible {
    outline-offset: calc(-1 * var(--focus-offset));
  }

  .result-head {
    display: flex;
    align-items: baseline;
    gap: var(--space-2);
    min-width: 0;
  }

  .result-word {
    flex: none;
    max-width: 60%;
    overflow: hidden;
    font-weight: 700;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .result-reading,
  .result-meaning {
    min-width: 0;
    overflow: hidden;
    color: var(--muted);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .result-meaning {
    font-size: var(--text-small);
  }

  .detail {
    min-height: 0;
    overflow: auto;
    --example-bg: var(--surface);
  }

  .word,
  .intro {
    max-width: 720px;
    padding: var(--space-5) var(--space-6) var(--space-7);
  }

  .missing {
    padding: var(--space-7) var(--space-5);
  }

  .failed {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding: var(--space-5);
  }

  .failed h2,
  .failed p {
    margin: 0;
  }

  .failed h2 {
    font-size: var(--text-title);
  }

  .alert {
    margin: var(--space-2);
  }
</style>
