<script lang="ts">
  import ListFilterIcon from "@lucide/svelte/icons/list-filter";
  import { untrack } from "svelte";
  import GrammarPointDetails from "../../components/GrammarPointDetails.svelte";
  import Button from "../../components/kit/Button.svelte";
  import EmptyState from "../../components/kit/EmptyState.svelte";
  import NoResults from "../../components/kit/NoResults.svelte";
  import { grammar, grouped, pointCount, shownPoints } from "../../lib/grammar.svelte";
  import { grammarPointHref } from "../../lib/route";
  import { formatKeys, register } from "../../lib/shortcuts.svelte";

  // Learn › Grammar guide on the desktop (docs/ui.md), the sidebar's Grammar guide (Ctrl or Cmd+5): every grammar point
  // in a list on the left, in its groups, filtered by its pattern (in kana or romaji) or what it means (Ctrl or Cmd+F),
  // and the point selected beside it, with the lines of your songs that use it. ↑ and ↓ move through the list.
  let { id }: { id?: string } = $props();

  void grammar.load();

  let filterField = $state<HTMLInputElement | null>(null);
  let listPane = $state<HTMLElement | null>(null);
  let detailPane = $state<HTMLElement | null>(null);

  const points = $derived(grammar.points);
  const groups = $derived(points ? grouped(points, grammar.query) : []);
  const shown = $derived(points ? shownPoints(points, grammar.query) : []);
  const point = $derived(id && points ? grammar.point(id) : null);
  const examples = $derived(id ? untrack(() => grammar.examples(id)) : null);
  $effect(() => {
    const list = examples;
    if (list) {
      void list.reload();
      return () => list.stop();
    }
  });

  // A new point starts at its top, and its row is brought into view in the list.
  $effect(() => {
    const at = id;
    untrack(() => {
      detailPane?.scrollTo({ top: 0 });
      if (at) {
        listPane?.querySelector(`[data-point="${at}"]`)?.scrollIntoView({ block: "nearest" });
      }
    });
  });

  // ↑ and ↓ select the point before or after in the list as it's shown. The address changes in place, so Back leaves
  // the guide rather than stepping back through every point seen.
  // The arrows stay the point's own while the focus is in it, where they scroll.
  function step(event: KeyboardEvent, by: number): boolean | void {
    if (event.target instanceof Node && detailPane?.contains(event.target)) {
      return false;
    }
    if (shown.length === 0) {
      return;
    }
    const at = shown.findIndex((p) => p.id === id);
    const next = at < 0 ? (by > 0 ? 0 : shown.length - 1) : Math.min(Math.max(at + by, 0), shown.length - 1);
    const target = shown[next];
    if (target && target.id !== id) {
      window.location.replace(grammarPointHref(target.id));
    }
  }

  $effect(() => {
    const stops = [
      register("grammar-filter", "Mod+F", "Filter the grammar points", "Grammar guide", () => filterField?.focus()),
      register("grammar-next", "ArrowDown", "Next grammar point", "Grammar guide", (event) => step(event, 1)),
      register("grammar-previous", "ArrowUp", "Previous grammar point", "Grammar guide", (event) => step(event, -1)),
    ];
    return () => stops.forEach((stop) => stop());
  });
</script>

<div class="grammar">
  <header class="toolbar">
    <h1>Grammar guide</h1>
    {#if points}<span class="count">{pointCount(points.length)}</span>{/if}
    <span class="spacer"></span>
    <label class="filter">
      <ListFilterIcon size={16} aria-hidden="true" />
      <span class="visually-hidden">Filter grammar points by pattern or meaning</span>
      <input
        type="search"
        placeholder="Filter: が, teiru, because"
        bind:this={filterField}
        value={grammar.query}
        oninput={(e) => (grammar.query = e.currentTarget.value)}
      />
      <kbd>{formatKeys("Mod+F")}</kbd>
    </label>
  </header>

  {#if grammar.failure && !points}
    <div class="failed" role="alert">
      <h2>The grammar guide didn't load</h2>
      <p class="muted">{grammar.failure.message}</p>
      <div><Button onclick={() => void grammar.load()}>Try again</Button></div>
    </div>
  {:else}
    <div class="panes">
      <nav class="list" aria-label="Grammar points" bind:this={listPane}>
        {#if !points}
          <p class="visually-hidden" role="status">Loading the grammar guide</p>
          <ul class="skeleton-wait" aria-hidden="true" inert>
            {#each [0, 1, 2, 3, 4, 5, 6, 7] as i (i)}
              <li class="row"><span class="ph">〜ている</span> <span class="ph">A grammar point</span></li>
            {/each}
          </ul>
        {:else if groups.length === 0}
          <NoResults query={grammar.query} onclear={() => (grammar.query = "")} />
        {:else}
          {#each groups as g (g.kind)}
            <h2 class="label" id="group-{g.kind}">{g.label} <span class="of">· {g.points.length}</span></h2>
            <ul aria-labelledby="group-{g.kind}">
              {#each g.points as p (p.id)}
                <li>
                  <a
                    class="row"
                    href={grammarPointHref(p.id)}
                    data-point={p.id}
                    aria-current={p.id === id ? "page" : undefined}
                  >
                    <span class="row-pattern" lang="ja">{p.pattern}</span>
                    <span class="row-title">{p.title}</span>
                  </a>
                </li>
              {/each}
            </ul>
          {/each}
        {/if}
      </nav>

      <section class="detail" aria-label="Grammar point" bind:this={detailPane}>
        {#if !points}
          <span></span>
        {:else if point && examples}
          <article class="point">
            <h2 class="point-title">{point.title}</h2>
            <GrammarPointDetails {point} {points} {examples} />
          </article>
        {:else if id}
          <EmptyState title="No such grammar point" text="It may have a new name in this version of the app." />
        {:else}
          <EmptyState
            title="Choose a grammar point"
            text="Each has what it means, how it's used, and the lines of your songs that use it. Press ↓ to start."
          />
        {/if}
      </section>
    </div>
  {/if}
</div>

<style>
  .grammar {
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
    white-space: nowrap;
  }

  .count {
    color: var(--muted);
    font-variant-numeric: tabular-nums;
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

  .panes {
    flex: 1;
    min-height: 0;
    display: grid;
    grid-template-columns: clamp(240px, 30%, 320px) minmax(0, 1fr);
  }

  .list {
    min-height: 0;
    overflow: auto;
    padding: var(--space-2) var(--space-3) var(--space-5);
    border-right: 1px solid var(--hairline);
  }

  .list ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .label {
    margin: var(--space-4) var(--space-2) var(--space-1);
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }

  .of {
    letter-spacing: 0;
  }

  .row {
    box-sizing: border-box;
    display: flex;
    align-items: baseline;
    gap: var(--space-2);
    min-height: 36px;
    padding: var(--space-2);
    border-radius: var(--radius-control);
    color: var(--fg);
    text-decoration: none;
    transition: background var(--duration-quick) var(--ease-out);
  }

  .row:hover {
    color: var(--fg);
    background: var(--surface);
  }

  .row[aria-current="page"] {
    background: var(--surface-strong);
  }

  .row[aria-current="page"] .row-pattern {
    color: var(--link);
  }

  .row:focus-visible {
    outline-offset: calc(-1 * var(--focus-offset));
  }

  .row-pattern {
    flex: none;
    max-width: 55%;
    overflow: hidden;
    font-weight: 700;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .row-title {
    min-width: 0;
    overflow: hidden;
    color: var(--muted);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .detail {
    min-height: 0;
    overflow: auto;
    --example-bg: var(--surface);
  }

  .point {
    max-width: 720px;
    padding: var(--space-5) var(--space-6) var(--space-7);
  }

  .point-title {
    margin: 0 0 var(--space-3);
    font-size: var(--text-title);
    font-weight: 650;
    line-height: var(--leading-title);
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
</style>
