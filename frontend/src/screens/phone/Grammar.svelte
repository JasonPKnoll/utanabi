<script lang="ts">
  import ChevronLeftIcon from "@lucide/svelte/icons/chevron-left";
  import ChevronRightIcon from "@lucide/svelte/icons/chevron-right";
  import SearchIcon from "@lucide/svelte/icons/search";
  import { untrack } from "svelte";
  import GrammarPointDetails from "../../components/GrammarPointDetails.svelte";
  import Button from "../../components/kit/Button.svelte";
  import NoResults from "../../components/kit/NoResults.svelte";
  import { grammar, grouped, pointCount } from "../../lib/grammar.svelte";
  import { grammarHref, grammarPointHref, learnHubHref } from "../../lib/route";

  // Learn › Grammar guide on the phone (docs/ui.md), a tile on the Learn tab: every grammar point, searched by its
  // pattern (in kana or romaji) or what it means, in its group (particles, conjugations, patterns), each opening its own
  // page under a back to the guide. A point's page has all there is to say about it, then the lines of your songs that
  // use it, each opening the song at that line.
  let { id }: { id?: string } = $props();

  void grammar.load();

  const points = $derived(grammar.points);
  const groups = $derived(points ? grouped(points, grammar.query) : []);
  const point = $derived(id && points ? grammar.point(id) : null);
  // Keyed by the point, so going from one to another reads the new one's lines.
  const examples = $derived(id ? untrack(() => grammar.examples(id)) : null);
  $effect(() => {
    const list = examples;
    if (list) {
      void list.reload();
      return () => list.stop();
    }
  });

  const placeholders = [0, 1, 2, 3, 4, 5];
</script>

{#snippet failed()}
  <div class="failed" role="alert">
    <p class="failed-title">The grammar guide didn't load</p>
    <p class="muted">{grammar.failure?.message}</p>
    <Button onclick={() => void grammar.load()}>Try again</Button>
  </div>
{/snippet}

<div class="screen">
  {#if id}
    <header class="topbar">
      <a class="icon-button" href={grammarHref} aria-label="Back to Grammar guide"><ChevronLeftIcon size={22} /></a>
      <div class="topbar-title">
        <h1>{point?.title ?? "Grammar guide"}</h1>
      </div>
    </header>
    <main class="point">
      {#if grammar.failure && !points}
        {@render failed()}
      {:else if !points}
        <p class="visually-hidden" role="status">Loading the grammar point</p>
      {:else if !point || !examples}
        <div class="missing">
          <p class="failed-title">No such grammar point</p>
          <p class="muted">It may have a new name in this version of the app.</p>
          <a class="see" href={grammarHref}>See every grammar point</a>
        </div>
      {:else}
        <GrammarPointDetails {point} {points} {examples} />
      {/if}
    </main>
  {:else}
    <header class="topbar">
      <a class="icon-button" href={learnHubHref} aria-label="Back to Learn"><ChevronLeftIcon size={22} /></a>
      <div class="topbar-title">
        <h1>Grammar guide</h1>
        {#if points}<p>{pointCount(points.length)}</p>{/if}
      </div>
    </header>
    <main>
      {#if grammar.failure && !points}
        {@render failed()}
      {:else}
        <label class="search">
          <SearchIcon size={18} aria-hidden="true" />
          <span class="visually-hidden">Search grammar by pattern or meaning</span>
          <input
            type="search"
            placeholder="Search: が, teiru, or “because”"
            value={grammar.query}
            oninput={(e) => (grammar.query = e.currentTarget.value)}
          />
        </label>
        {#if !points}
          <p class="visually-hidden" role="status">Loading the grammar guide</p>
          <ul class="group skeleton-wait" aria-hidden="true" inert>
            {#each placeholders as i (i)}
              <li class="row">
                <span class="row-text">
                  <span class="row-head"><span class="ph">〜ている</span> <span class="ph">A grammar point</span></span>
                  <span class="row-meaning"><span class="ph">What it means, in a line</span></span>
                </span>
              </li>
            {/each}
          </ul>
        {:else if groups.length === 0}
          <NoResults query={grammar.query} onclear={() => (grammar.query = "")} />
        {:else}
          {#each groups as g (g.kind)}
            <section aria-labelledby="group-{g.kind}">
              <h2 class="label" id="group-{g.kind}">{g.label} <span class="of">· {g.points.length}</span></h2>
              <ul class="group">
                {#each g.points as p (p.id)}
                  <li>
                    <a class="row" href={grammarPointHref(p.id)}>
                      <span class="row-text">
                        <span class="row-head"
                          ><span class="row-pattern" lang="ja">{p.pattern}</span>
                          <span class="row-title">{p.title}</span></span
                        >
                        <span class="row-meaning">{p.meaning}</span>
                      </span>
                      <ChevronRightIcon size={18} aria-hidden="true" />
                    </a>
                  </li>
                {/each}
              </ul>
            </section>
          {/each}
        {/if}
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

  .point {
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
    margin: var(--space-3) 0 var(--space-1);
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }

  .of {
    letter-spacing: 0;
  }

  .group {
    margin: 0;
    padding: 0 var(--space-4);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-card);
    background: var(--surface);
    list-style: none;
  }

  .group li + li {
    border-top: 1px solid var(--hairline);
  }

  .row {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: 60px;
    padding: var(--space-2) 0;
    color: var(--fg);
    text-decoration: none;
  }

  .row:hover {
    color: var(--fg);
  }

  .row:focus-visible {
    outline-offset: calc(-1 * var(--focus-offset));
  }

  .row :global(svg) {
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

  .row-pattern {
    flex: none;
    max-width: 50%;
    overflow: hidden;
    font-size: 1.125rem;
    font-weight: 700;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .row-title {
    min-width: 0;
    overflow: hidden;
    font-weight: 600;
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

  .failed,
  .missing {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-2);
    padding: var(--space-4) 0;
  }

  .failed p,
  .missing p {
    margin: 0;
  }

  .failed-title {
    font-weight: 700;
  }

  .see {
    display: inline-flex;
    align-items: center;
    min-height: var(--tap);
    color: var(--link);
    font-weight: 600;
    text-decoration: none;
  }
</style>
