<script lang="ts">
  import CheckIcon from "@lucide/svelte/icons/check";
  import ChevronDownIcon from "@lucide/svelte/icons/chevron-down";
  import ChevronLeftIcon from "@lucide/svelte/icons/chevron-left";
  import SearchIcon from "@lucide/svelte/icons/search";
  import { untrack } from "svelte";
  import type { ListedWord } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
  import SongPicker from "../../components/SongPicker.svelte";
  import WordSheet from "../../components/WordSheet.svelte";
  import WordStep from "../../components/WordStep.svelte";
  import Button from "../../components/kit/Button.svelte";
  import EmptyState from "../../components/kit/EmptyState.svelte";
  import NoResults from "../../components/kit/NoResults.svelte";
  import Segmented from "../../components/kit/Segmented.svelte";
  import Sheet from "../../components/kit/Sheet.svelte";
  import VirtualList from "../../components/kit/VirtualList.svelte";
  import { learnHubHref, reviewHref } from "../../lib/route";
  import {
    asWord,
    dueLabel,
    formatCount,
    partLabel,
    parts,
    practiseLabel,
    rubyFor,
    segments,
    sorts,
    standing,
    stepOf,
    wordCount,
    WordList,
    type PartOfSpeech,
    type WordStatus,
  } from "../../lib/wordList.svelte";
  import { placeholderWords } from "../../lib/placeholders";

  // Learn › Words on the phone (docs/ui.md), from the Learn tab's Your words card: the segments (All, Learning,
  // Learned, New) with their counts, the search over words, readings, and meanings, and chips for the song, the part
  // of speech, and the sort, each opening a sheet. Each row is the word under its reading, its meaning, its step
  // toward learned as dots, and when it comes up next; a tap opens the word sheet, with your progress under the word.
  // The list scrolls with the page, so the filters scroll away and the rows get the room, and draws only the rows in
  // view. Practise the ones due now is the one accent button, in thumb reach: today's review, across your songs.
  const words = untrack(() => new WordList());
  const list = words.list;
  void words.load();
  $effect(() => () => words.stop());

  let picking = $state<"song" | "part" | "sort" | null>(null);
  let open = $state<ListedWord | null>(null);

  const summary = $derived.by(() => {
    if (!list.loaded || list.empty) {
      return "";
    }
    return list.narrowed || list.filters.status
      ? `${formatCount(list.matched)} of ${wordCount(list.total)}`
      : wordCount(list.total);
  });
  const status = $derived(list.filters.status as Exclude<WordStatus, "due">);
  // Nothing matches only because the segment chosen has no words yet: that segment's own empty state, not Clear.
  const emptySegment = $derived(list.noResults && !words.narrowed && status !== "");
  const sortName = $derived(sorts.find((s) => s.value === list.sort)?.label ?? "Due first");
  const partName = $derived(parts.find((p) => p.value === list.filters.partOfSpeech)?.label ?? "Part of speech");

  const segmentEmpty: Record<Exclude<WordStatus, "" | "due">, { title: string; text: string }> = {
    learning: { title: "Nothing being learned", text: "Words you've practised but not learned yet show here." },
    learned: {
      title: "No words learned yet",
      text: "A word is learned once you answer it right enough times in a row.",
    },
    new: { title: "No new words", text: "You've practised every word in your songs." },
  };
</script>

{#snippet row(w: ListedWord, ph = false)}
  {#if ph}
    <div class="word">{@render inside(w, true)}</div>
  {:else}
    <button type="button" class="word" aria-haspopup="dialog" onclick={() => (open = w)}
      >{@render inside(w, false)}</button
    >
  {/if}
{/snippet}

{#snippet inside(w: ListedWord, ph: boolean)}
  {@const reading = w.reading && w.reading !== w.label ? w.reading : ""}
  {@const meaning = w.meaning || partLabel(w.partOfSpeech)}
  {@const due = dueLabel(w)}
  <span class="ja" lang="ja">
    <span class="reading"><span class:ph>{reading || " "}</span></span>
    <span class="label"><span class:ph>{w.label}</span></span>
  </span>
  <span class="about">
    <span class="meaning" class:muted={!w.meaning}><span class:ph>{meaning}</span></span>
    <span class="when">
      {#if ph}<span class="ph">Due now</span>{:else}
        <WordStep step={stepOf(w, words.goal)} />
        <span class="due" class:now={due === "Due now"}>{due}</span>
      {/if}
    </span>
  </span>
{/snippet}

{#snippet wordRow(w: ListedWord)}{@render row(w)}{/snippet}

{#snippet chip(label: string, pressed: boolean, onclick: () => void)}
  <button type="button" class="fchip" aria-pressed={pressed} aria-haspopup="dialog" {onclick}>
    <span class="chip-label">{label}</span>
    <ChevronDownIcon size={16} aria-hidden="true" />
  </button>
{/snippet}

<div class="screen">
  <header class="topbar">
    <a class="icon-button" href={learnHubHref} aria-label="Back to Learn"><ChevronLeftIcon size={22} /></a>
    <div class="topbar-title">
      <h1>Words</h1>
      {#if summary}<p aria-live="polite">{summary}</p>{/if}
    </div>
  </header>

  <main>
    {#if !list.empty}
      <div class="filters">
        <Segmented
          label="Show"
          options={segments(words.counts)}
          value={status}
          onchange={(v) => void words.setStatus(v)}
        />
        <label class="search">
          <SearchIcon size={18} aria-hidden="true" />
          <span class="visually-hidden">Search words, readings, or meanings</span>
          <input
            type="search"
            placeholder="Search words, readings, or meanings"
            value={list.query}
            oninput={(e) => list.search(e.currentTarget.value)}
          />
        </label>
        <div class="chips" role="group" aria-label="Filter and sort words">
          {@render chip(words.songLabel, list.filters.songId !== 0, () => (picking = "song"))}
          {@render chip(partName, list.filters.partOfSpeech !== "", () => (picking = "part"))}
          {@render chip(sortName, false, () => (picking = "sort"))}
        </div>
      </div>
    {/if}

    {#if list.failure && !list.loaded}
      <div class="failed" role="alert">
        <p class="failed-title">Your words didn't load</p>
        <p class="muted">{list.failure.message}</p>
        <Button onclick={() => void list.reload()}>Try again</Button>
      </div>
    {:else if !list.loaded}
      <p class="visually-hidden" role="status">Loading your words</p>
      <div class="skeleton-wait" aria-hidden="true" inert>
        {#each placeholderWords as stand (stand.key)}{@render row(stand, true)}{/each}
      </div>
    {:else if list.empty}
      <EmptyState
        title="No words yet"
        text="The words sung in the songs in your library show here, with how far you've got with each."
      />
    {:else if emptySegment}
      <EmptyState
        title={segmentEmpty[status as Exclude<WordStatus, "" | "due">].title}
        text={segmentEmpty[status as Exclude<WordStatus, "" | "due">].text}
      />
    {:else if list.noResults}
      <NoResults query={list.query} filtered={list.filtered} onclear={() => void list.clear()} />
    {:else}
      <div class="rows" aria-busy={list.loading}>
        <VirtualList
          page
          items={list.items}
          row={wordRow}
          label="Your words"
          rowHeight={72}
          fixed
          key={(w) => w.key}
          count={list.matched}
          hasMore={list.hasMore}
          loadingMore={list.loadingMore}
          loadMore={() => list.loadMore()}
        />
      </div>
      {#if list.failure}
        <div class="failed inline" role="alert">
          <p class="muted">{list.failure.message}</p>
          <Button onclick={() => void list.loadMore()}>Try again</Button>
        </div>
      {/if}
    {/if}
  </main>

  {#if list.loaded && !list.empty && words.allDue !== null}
    <div class="dock">
      {#if words.allDue > 0}
        <a class="button primary" href={reviewHref}>{practiseLabel(words.allDue, words.narrowed)}</a>
      {:else}
        <p class="caught-up muted" role="status">Nothing due now</p>
      {/if}
    </div>
  {/if}
</div>

{#if picking === "song"}
  <Sheet title="Song" onclose={() => (picking = null)}>
    {#snippet children(close)}
      <SongPicker
        chosen={list.filters.songId}
        onchoose={(song) => {
          void words.setSong(song);
          close();
        }}
      />
    {/snippet}
  </Sheet>
{:else if picking === "part"}
  <Sheet title="Part of speech" onclose={() => (picking = null)}>
    {#snippet children(close)}
      <div class="options" role="radiogroup" aria-label="Part of speech">
        {#each [{ value: "", label: "Any part of speech" }, ...parts] as p (p.value)}
          <button
            type="button"
            role="radio"
            aria-checked={list.filters.partOfSpeech === p.value}
            onclick={() => {
              void words.setPart(p.value as PartOfSpeech);
              close();
            }}
          >
            <span>{p.label}</span>
            {#if list.filters.partOfSpeech === p.value}<CheckIcon size={20} aria-hidden="true" />{/if}
          </button>
        {/each}
      </div>
    {/snippet}
  </Sheet>
{:else if picking === "sort"}
  <Sheet title="Sort words" onclose={() => (picking = null)}>
    {#snippet children(close)}
      <div class="options" role="radiogroup" aria-label="Sort words by">
        {#each sorts as s (s.value)}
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

{#if open}
  {@const w = open}
  <WordSheet word={asWord(w)} ruby={rubyFor(w.label, w.reading)} used="In your songs" onclose={() => (open = null)}>
    {#snippet after()}
      <section class="standing" aria-label="Your progress">
        <h3>Your progress</h3>
        <dl>
          {#each standing(w, words.goal) as item (item.term)}
            <dt>{item.term}</dt>
            <dd>{item.value}</dd>
          {/each}
        </dl>
      </section>
    {/snippet}
  </WordSheet>
{/if}

<style>
  main {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding-bottom: var(--space-4);
  }

  .filters {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    padding-top: var(--space-1);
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

  /* The chips keep their own widths, a long song title cut short. On a narrow phone they run on past the screen's edge,
     and the row scrolls sideways in its own box. */
  .chips {
    display: flex;
    gap: var(--space-2);
    margin: 0 calc(-1 * var(--space-4));
    padding: 0 var(--space-4);
    overflow-x: auto;
    scrollbar-width: none;
  }

  .chips::-webkit-scrollbar {
    display: none;
  }

  .fchip {
    flex: none;
    min-width: 0;
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    height: 36px;
    padding: 0 var(--space-2) 0 var(--space-3);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-pill);
    background: transparent;
    color: var(--fg);
    font-size: var(--text-small);
    font-weight: 600;
    white-space: nowrap;
  }

  .fchip:first-child {
    max-width: 60%;
  }

  .fchip[aria-pressed="true"] {
    border-color: var(--hairline-strong);
    background: var(--surface-strong);
  }

  .fchip :global(svg) {
    flex: none;
    color: var(--muted);
  }

  .chip-label {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .rows[aria-busy="true"] {
    opacity: 0.6;
    transition: opacity var(--duration-quick) var(--ease-out);
  }

  .word {
    box-sizing: border-box;
    width: 100%;
    height: 72px;
    display: flex;
    align-items: center;
    gap: var(--space-4);
    padding: 0;
    border: 0;
    border-bottom: 1px solid var(--hairline);
    background: transparent;
    color: var(--fg);
    font: inherit;
    text-align: left;
  }

  .word:focus-visible {
    outline-offset: -2px;
    border-radius: var(--radius-control);
  }

  .ja {
    flex: 0 1 auto;
    min-width: 72px;
    max-width: 40%;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .reading,
  .label,
  .meaning {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .reading {
    color: var(--muted);
    font-size: var(--text-label);
    line-height: 1.3;
  }

  .label {
    font-size: 22px;
    font-weight: 700;
    line-height: 1.15;
  }

  .about {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .meaning {
    font-size: var(--text-body);
    line-height: 1.3;
  }

  .when {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .due {
    color: var(--muted);
    font-size: var(--text-label);
    font-variant-numeric: tabular-nums;
  }

  .due.now {
    color: var(--fg);
    font-weight: 650;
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
    line-height: var(--leading-title);
    font-weight: 650;
  }

  .failed.inline {
    padding: var(--space-4) 0;
  }

  /* The one action in thumb reach, over a hairline, just above the tab bar. */
  .dock {
    position: sticky;
    bottom: var(--bottom-bar);
    display: flex;
    padding: var(--space-3) 0 var(--space-2);
    border-top: 1px solid var(--hairline);
    background: var(--bg);
  }

  .caught-up {
    flex: 1;
    margin: 0;
    padding: var(--space-2) 0;
    font-size: var(--text-small);
    text-align: center;
  }

  .options {
    display: flex;
    flex-direction: column;
    margin-top: var(--space-3);
  }

  .options button {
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

  .options button:last-child {
    border-bottom: 0;
  }

  .options button[aria-checked="true"] {
    font-weight: 650;
  }

  .options :global(svg) {
    color: var(--link);
  }

  .standing {
    margin-top: var(--space-4);
    padding-top: var(--space-4);
    border-top: 1px solid var(--hairline);
  }

  .standing h3 {
    margin: 0 0 var(--space-2);
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }

  .standing dl {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: var(--space-2) var(--space-4);
    margin: 0;
  }

  .standing dt {
    color: var(--muted);
  }

  .standing dd {
    margin: 0;
    font-variant-numeric: tabular-nums;
  }
</style>
