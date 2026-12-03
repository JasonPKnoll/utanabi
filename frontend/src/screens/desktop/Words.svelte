<script lang="ts">
  import ArrowUpIcon from "@lucide/svelte/icons/arrow-up";
  import ChevronDownIcon from "@lucide/svelte/icons/chevron-down";
  import ListFilterIcon from "@lucide/svelte/icons/list-filter";
  import PanelRightIcon from "@lucide/svelte/icons/panel-right";
  import { untrack } from "svelte";
  import type { ListedWord } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
  import SongPicker from "../../components/SongPicker.svelte";
  import WordDetails from "../../components/WordDetails.svelte";
  import WordStep from "../../components/WordStep.svelte";
  import Button from "../../components/kit/Button.svelte";
  import EmptyState from "../../components/kit/EmptyState.svelte";
  import Menu from "../../components/kit/Menu.svelte";
  import NoResults from "../../components/kit/NoResults.svelte";
  import Popover from "../../components/kit/Popover.svelte";
  import Segmented from "../../components/kit/Segmented.svelte";
  import VirtualList from "../../components/kit/VirtualList.svelte";
  import { placeholderWords } from "../../lib/placeholders";
  import { reviewHref } from "../../lib/route";
  import { formatKeys, register } from "../../lib/shortcuts.svelte";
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
    WordList,
    type PartOfSpeech,
    type WordSort,
    type WordStatus,
  } from "../../lib/wordList.svelte";

  // Learn › Words on the desktop (docs/ui.md), the sidebar's Words (Ctrl or Cmd+3) and Today's Your words card: a
  // toolbar with the count, a filter field (Ctrl or Cmd+F) over words, readings, and meanings, Details, and Practise
  // the ones due now (the one accent button, Enter); the segments (All, Learning, Learned, New) with their counts,
  // chips for the song and the part of speech, how many match with Clear, and the sort; then a table of the words,
  // read a page at a time and drawn only where it's in view: the word and its reading, its meaning, part of speech,
  // its step toward learned, and its next review. A click or the arrow keys select a word, which the details pane
  // shows as the song's word pane does, with your progress on it.
  const words = untrack(() => new WordList());
  const list = words.list;
  void words.load();
  $effect(() => () => words.stop());

  let width = $state(0);
  let details = $state<boolean | null>(null);
  const showDetails = $derived(details ?? width >= 1100);
  let songOpen = $state(false);

  let table: HTMLElement | undefined = $state();
  let grid: VirtualList<ListedWord> | undefined = $state();
  let filterField: HTMLInputElement | undefined = $state();

  const rowId = (key: number) => `word-${key}`;
  const active = $derived(words.selected === null ? undefined : rowId(words.selected));
  const status = $derived(list.filters.status as Exclude<WordStatus, "due">);
  const emptySegment = $derived(list.noResults && !words.narrowed && status !== "");
  const sortName = $derived(sorts.find((s) => s.value === list.sort)?.label ?? "Due first");
  const partName = $derived(parts.find((p) => p.value === list.filters.partOfSpeech)?.label);
  const current = $derived(words.current);
  const practise = $derived(words.allDue !== null && words.allDue > 0 ? words.allDue : 0);

  // The columns the server sorts by: Word by its reading in kana order, Next review due first.
  const columnSorts: { label: string; sort: WordSort; className: string }[] = [
    { label: "Word", sort: "word", className: "c-word" },
    { label: "Next review", sort: "due", className: "c-next" },
  ];

  const segmentEmpty: Record<Exclude<WordStatus, "" | "due">, { title: string; text: string }> = {
    learning: { title: "Nothing being learned", text: "Words you've practised but not learned yet show here." },
    learned: {
      title: "No words learned yet",
      text: "A word is learned once you answer it right enough times in a row.",
    },
    new: { title: "No new words", text: "You've practised every word in your songs." },
  };

  function reveal() {
    const at = list.items.findIndex((w) => w.key === words.selected);
    if (at >= 0) {
      grid?.scrollToIndex(at);
    }
    grid?.focus();
  }

  // The table's keys, only while it has the focus (or nothing does), so a key in the filter field stays the field's.
  function inTable(event: KeyboardEvent): boolean {
    const target = event.target as HTMLElement | null;
    if (!target || target === document.body) {
      return list.items.length > 0;
    }
    const role = target.getAttribute("role");
    return !!table?.contains(target) && (role === "grid" || role === "row");
  }

  function keys(go: () => void) {
    return (event: KeyboardEvent) => {
      if (!inTable(event)) {
        return false;
      }
      go();
      reveal();
    };
  }

  $effect(() => {
    const stops = [
      register("words-filter", "Mod+F", "Filter the words", "Words", () => filterField?.focus()),
      register(
        "words-down",
        "ArrowDown",
        "Next word",
        "Words",
        keys(() => words.move(1)),
      ),
      register(
        "words-up",
        "ArrowUp",
        "Previous word",
        "Words",
        keys(() => words.move(-1)),
      ),
      register(
        "words-first",
        "Home",
        "First word",
        "Words",
        keys(() => words.jump(false)),
      ),
      register(
        "words-last",
        "End",
        "Last word read so far",
        "Words",
        keys(() => words.jump(true)),
      ),
      register("words-deselect", "Escape", "Select none", "Words", (event) => {
        if (!inTable(event) || words.selected === null) {
          return false;
        }
        words.select(null);
      }),
      // Enter practises, unless the focus is on something Enter already does something with.
      register("words-practise", "Enter", "Practise the words due now", "Words", (event) => {
        const into = event.target instanceof Element ? event.target : null;
        if (practise === 0 || into?.closest("a, button, input, select, textarea, summary, [role], [tabindex]")) {
          return false;
        }
        window.location.hash = reviewHref;
      }),
    ];
    return () => stops.forEach((stop) => stop());
  });

  function sortBy(sort: WordSort) {
    if (list.sort !== sort) {
      void list.setSort(sort);
    }
  }
</script>

{#snippet header()}
  <div class="tr th" role="row" aria-rowindex="1">
    {#each columnSorts.slice(0, 1) as c (c.sort)}
      <div class={c.className} role="columnheader" aria-sort={list.sort === c.sort ? "ascending" : undefined}>
        <button type="button" class="sort" tabindex="-1" onclick={() => sortBy(c.sort)}>
          {c.label}{#if list.sort === c.sort}<ArrowUpIcon size={12} aria-hidden="true" />{/if}
        </button>
      </div>
    {/each}
    <div class="c-meaning" role="columnheader">Meaning</div>
    <div class="c-part" role="columnheader">Part of speech</div>
    <div class="c-step" role="columnheader">Step</div>
    {#each columnSorts.slice(1) as c (c.sort)}
      <div class={c.className} role="columnheader" aria-sort={list.sort === c.sort ? "ascending" : undefined}>
        <button type="button" class="sort" tabindex="-1" onclick={() => sortBy(c.sort)}>
          {c.label}{#if list.sort === c.sort}<ArrowUpIcon size={12} aria-hidden="true" />{/if}
        </button>
      </div>
    {/each}
  </div>
{/snippet}

{#snippet cells(w: ListedWord, ph: boolean)}
  {@const step = stepOf(w, words.goal)}
  {@const due = dueLabel(w)}
  <div class="c-word" role="gridcell">
    <span class="label selectable" lang="ja"><span class:ph>{w.label}</span></span>
    {#if w.reading && w.reading !== w.label}<span class="reading selectable" lang="ja"
        ><span class:ph>{w.reading}</span></span
      >{/if}
  </div>
  <div class="c-meaning" role="gridcell">
    {#if w.meaning}<span class="selectable"><span class:ph>{w.meaning}</span></span>{:else}<span class="none"
        >No meaning</span
      >{/if}
  </div>
  <div class="c-part" role="gridcell"><span class:ph>{partLabel(w.partOfSpeech)}</span></div>
  <div class="c-step" role="gridcell">
    {#if ph}<span class="ph">0/3</span>{:else}<WordStep {step} /><span class="short" aria-hidden="true"
        >{step.short}</span
      >{/if}
  </div>
  <div class="c-next" class:now={due === "Due now"} role="gridcell"><span class:ph>{due}</span></div>
{/snippet}

{#snippet wordRow(w: ListedWord, index: number)}
  {@const selected = words.selected === w.key}
  <div
    class="tr"
    class:selected
    role="row"
    id={rowId(w.key)}
    aria-rowindex={index + 2}
    aria-selected={selected}
    tabindex="-1"
    onclick={() => {
      words.select(w.key);
      grid?.focus();
    }}
    onkeydown={(e) => {
      if (e.key === " ") {
        e.preventDefault();
        words.select(w.key);
      }
    }}
  >
    {@render cells(w, false)}
  </div>
{/snippet}

{#snippet fchip(props: Record<string, unknown>, label: string, pressed: boolean)}
  <button {...props} type="button" class="fchip" aria-pressed={pressed}
    ><span class="chip-label">{label}</span><ChevronDownIcon size={14} aria-hidden="true" /></button
  >
{/snippet}

<div class="words" bind:clientWidth={width} class:with-details={showDetails && !list.empty}>
  <main>
    <header class="toolbar">
      <h1>Words</h1>
      {#if list.loaded && !list.empty}<span class="count">{formatCount(list.total)}</span>{/if}
      <span class="spacer"></span>
      {#if !list.empty}
        <label class="filter">
          <ListFilterIcon size={16} aria-hidden="true" />
          <span class="visually-hidden">Filter words by word, reading, or meaning</span>
          <input
            type="search"
            placeholder="Filter words"
            bind:this={filterField}
            value={list.query}
            oninput={(e) => list.search(e.currentTarget.value)}
          />
          <kbd>{formatKeys("Mod+F")}</kbd>
        </label>
        <Button
          variant="quiet"
          aria-pressed={showDetails}
          title={showDetails ? "Hide the word's details" : "Show the word's details"}
          onclick={() => (details = !showDetails)}
        >
          <PanelRightIcon size={16} aria-hidden="true" /><span class="details-label">Details</span>
        </Button>
      {/if}
      {#if practise > 0}
        <Button variant="primary" href={reviewHref} title="Today's review, across your songs ({formatKeys('Enter')})"
          >{practiseLabel(practise, words.narrowed)}</Button
        >
      {:else if words.allDue === 0 && !list.empty}
        <span class="muted caught-up">Nothing due now</span>
      {/if}
    </header>

    {#if !list.empty}
      <div class="chips">
        <div class="segments">
          <Segmented
            label="Show"
            options={segments(words.counts)}
            value={status}
            onchange={(v) => void words.setStatus(v)}
          />
        </div>
        <Popover label="Song" bind:open={songOpen}>
          {#snippet trigger({ props })}
            {@render fchip(props, words.songLabel, list.filters.songId !== 0)}
          {/snippet}
          <SongPicker
            desktop
            chosen={list.filters.songId}
            onchoose={(song) => {
              void words.setSong(song);
              songOpen = false;
            }}
          />
        </Popover>
        <Menu
          label="Part of speech"
          items={[{ value: "", label: "Any part of speech" }, ...parts].map((p) => ({
            label: p.label,
            checked: list.filters.partOfSpeech === p.value,
            onselect: () => void words.setPart(p.value as PartOfSpeech),
          }))}
        >
          {#snippet trigger({ props })}
            {@render fchip(props, partName ?? "Part of speech", list.filters.partOfSpeech !== "")}
          {/snippet}
        </Menu>
        <!-- At the row's end, or the next line's when the window is narrow. -->
        <span class="end">
          {#if words.narrowed && list.loaded}
            <span class="match" role="status">{formatCount(list.matched)} match</span>
            <Button variant="quiet" onclick={() => void list.clear()}>Clear</Button>
          {/if}
          <Menu
            label="Sort"
            align="end"
            items={sorts.map((s) => ({
              label: s.label,
              checked: list.sort === s.value,
              onselect: () => sortBy(s.value),
            }))}
          >
            {#snippet trigger({ props })}
              <Button {...props} variant="quiet"><span class="sort-by">Sort:&nbsp;</span>{sortName}</Button>
            {/snippet}
          </Menu>
        </span>
      </div>
    {/if}

    <div class="table" bind:this={table}>
      {#if list.failure && !list.loaded}
        <div class="state" role="alert">
          <p class="state-title">Your words didn't load</p>
          <p class="muted">{list.failure.message}</p>
          <Button onclick={() => void list.reload()}>Try again</Button>
        </div>
      {:else if !list.loaded}
        <p class="visually-hidden" role="status">Loading your words</p>
        <div class="skeleton-wait" aria-hidden="true" inert>
          {#each placeholderWords as stand (stand.key)}
            <div class="tr">{@render cells(stand, true)}</div>
          {/each}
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
            bind:this={grid}
            items={list.items}
            row={wordRow}
            head={header}
            grid
            activedescendant={active}
            label="Your words"
            rowHeight={40}
            fixed
            key={(w) => w.key}
            count={list.matched}
            hasMore={list.hasMore}
            loadingMore={list.loadingMore}
            loadMore={() => list.loadMore()}
          />
        </div>
        {#if list.failure}
          <p class="more-failed" role="alert">
            {list.failure.message}
            <Button variant="quiet" onclick={() => void list.loadMore()}>Try again</Button>
          </p>
        {/if}
      {/if}
    </div>
  </main>

  {#if showDetails && !list.empty}
    <aside class="details" aria-label="Word details">
      {#if current}
        {@const w = current}
        {#key w.key}
          <WordDetails word={asWord(w)} ruby={rubyFor(w.label, w.reading)} used="In your songs" headingId="word-pane" />
        {/key}
        <dl>
          {#each standing(w, words.goal) as item (item.term)}
            <dt>{item.term}</dt>
            <dd>{item.value}</dd>
          {/each}
        </dl>
      {:else}
        <EmptyState title="No word selected" text="Select a word to see its meanings and your progress, or press ↓." />
      {/if}
    </aside>
  {/if}
</div>

<style>
  .words {
    box-sizing: border-box;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    height: calc(100dvh - var(--bottom-bar));
    background: var(--bg);
  }

  .words.with-details {
    grid-template-columns: minmax(0, 1fr) clamp(280px, 25%, 320px);
  }

  main {
    min-width: 0;
    min-height: 0;
    display: flex;
    flex-direction: column;
  }

  .toolbar {
    container: toolbar / inline-size;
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
    white-space: nowrap;
  }

  .count,
  .match {
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  .match {
    font-size: var(--text-small);
  }

  .caught-up {
    font-size: var(--text-small);
    white-space: nowrap;
  }

  .spacer {
    flex: 1;
  }

  .filter {
    box-sizing: border-box;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    flex: 0 1 280px;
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

  .chips {
    flex: none;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-3) var(--space-5);
    border-bottom: 1px solid var(--hairline);
    container: chips / inline-size;
  }

  .segments {
    flex: none;
  }

  .end {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin-left: auto;
  }

  /* In a narrow window the sort says only which it is: Sort stays its name for screen readers. */
  @container chips (max-width: 760px) {
    .sort-by {
      position: absolute;
      width: 1px;
      height: 1px;
      overflow: hidden;
      clip-path: inset(50%);
      white-space: nowrap;
    }
  }

  .fchip {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    max-width: 240px;
    height: 28px;
    padding: 0 var(--space-3);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-pill);
    background: transparent;
    color: var(--muted);
    font-size: var(--text-small);
    font-weight: 600;
    white-space: nowrap;
    transition: background var(--duration-quick) var(--ease-out);
  }

  .fchip:hover {
    background: color-mix(in srgb, var(--fg) 6%, transparent);
  }

  .fchip[aria-pressed="true"] {
    border-color: var(--hairline-strong);
    background: color-mix(in srgb, var(--fg) 8%, transparent);
    color: var(--fg);
  }

  .chip-label {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .table {
    flex: 1;
    min-height: 0;
    padding: var(--space-2) var(--space-4) 0;
    container-type: inline-size;
  }

  .rows {
    height: 100%;
    transition: opacity var(--duration-quick) var(--ease-out);
  }

  .rows[aria-busy="true"] {
    opacity: 0.6;
  }

  /* The table's columns, on a grid so the header and each row line up. Narrower, Part of speech goes. */
  .tr {
    display: grid;
    grid-template-columns: minmax(0, 2fr) minmax(0, 3fr) 120px 112px 104px;
    align-items: center;
    height: 40px;
    border-radius: var(--radius-control);
  }

  .tr > * {
    min-width: 0;
    padding: 0 var(--space-2);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .th {
    height: 36px;
    border-bottom: 1px solid var(--hairline);
    border-radius: 0;
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 600;
  }

  .sort {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    max-width: 100%;
    height: 28px;
    margin: 0 calc(-1 * var(--space-2));
    padding: 0 var(--space-2);
    border: 0;
    border-radius: calc(var(--radius-control) - 2px);
    background: transparent;
    color: inherit;
    font: inherit;
    white-space: nowrap;
  }

  .sort:hover {
    background: color-mix(in srgb, var(--fg) 6%, transparent);
    color: var(--fg);
  }

  [aria-sort] .sort {
    color: var(--fg);
  }

  .c-word .label {
    font-size: 15px;
    font-weight: 650;
  }

  .c-word .reading {
    margin-left: var(--space-2);
    color: var(--muted);
    font-size: var(--text-small);
  }

  .c-part,
  .c-next {
    color: var(--muted);
  }

  .c-next {
    font-variant-numeric: tabular-nums;
  }

  .c-next.now {
    color: var(--fg);
    font-weight: 600;
  }

  .c-step {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .short {
    color: var(--muted);
    font-size: var(--text-label);
    font-variant-numeric: tabular-nums;
  }

  .none {
    color: var(--muted);
    font-size: var(--text-label);
  }

  .tr.selected {
    background: color-mix(in srgb, var(--fg) 8%, transparent);
  }

  .tr:not(.th, .selected):hover {
    background: color-mix(in srgb, var(--fg) 4%, transparent);
  }

  .table :global(.k-virtual:focus-visible .tr.selected) {
    outline: var(--focus-ring);
    outline-offset: -2px;
  }

  .table :global(.k-virtual.grid:focus-visible) {
    outline: none;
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

  .more-failed {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    margin: var(--space-2) 0;
    color: var(--danger);
  }

  .details {
    box-sizing: border-box;
    min-height: 0;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding: var(--space-2) var(--space-5) var(--space-5);
    border-left: 1px solid var(--hairline);
  }

  dl {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: var(--space-2) var(--space-4);
    margin: var(--space-2) 0 0;
    padding-top: var(--space-4);
    border-top: 1px solid var(--hairline);
  }

  dt {
    color: var(--muted);
  }

  dd {
    margin: 0;
    font-variant-numeric: tabular-nums;
  }

  @container (max-width: 640px) {
    .tr {
      grid-template-columns: minmax(0, 2fr) minmax(0, 3fr) 112px 104px;
    }

    .c-part {
      display: none;
    }
  }

  @container toolbar (max-width: 640px) {
    .filter kbd {
      display: none;
    }

    .details-label {
      position: absolute;
      width: 1px;
      height: 1px;
      overflow: hidden;
      clip-path: inset(50%);
      white-space: nowrap;
    }
  }
</style>
