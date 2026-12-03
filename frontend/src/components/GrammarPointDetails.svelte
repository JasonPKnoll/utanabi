<script lang="ts">
  import type { Example, Point } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/grammar";
  import { exampleText, kindLabel, lineCount, pieceAs, related } from "../lib/grammar.svelte";
  import type { PagedList } from "../lib/pagedList.svelte";
  import { reading } from "../lib/reading.svelte";
  import { songHref, grammarPointHref } from "../lib/route";
  import GrammarExplanation from "./GrammarExplanation.svelte";
  import Button from "./kit/Button.svelte";

  // A grammar point of the guide, all there is to say about it under its title: its pattern, what it means, the
  // explanation with its examples, how a conjugation is formed, its other forms (teru for teiru), and the lines of your
  // songs that use it, each opening the song at that line. The phone's point page and the desktop's pane both show it,
  // under a title of their own.
  let { point, points, examples }: { point: Point; points: readonly Point[]; examples: PagedList<Example> } = $props();

  const forms = $derived(related(points, point));
  const japanese = $derived(reading.value.japanese);
</script>

<p class="pattern selectable" lang="ja">{point.pattern}</p>
<p class="kind">{kindLabel(point.kind)}</p>
<p class="meaning selectable">{point.meaning}</p>

<section aria-labelledby="explanation-{point.id}">
  <h3 id="explanation-{point.id}">How it's used</h3>
  <GrammarExplanation explanation={point.explanation} />
</section>

{#if point.formation}
  <section aria-labelledby="formation-{point.id}">
    <h3 id="formation-{point.id}">How it's formed</h3>
    <p class="formation selectable">{point.formation}</p>
  </section>
{/if}

{#if forms.standard}
  <section aria-labelledby="standard-{point.id}">
    <h3 id="standard-{point.id}">Standard form</h3>
    <ul class="forms">
      <li>
        <a href={grammarPointHref(forms.standard.id)}
          ><span lang="ja">{forms.standard.pattern}</span> {forms.standard.title}</a
        >
      </li>
    </ul>
  </section>
{/if}

{#if forms.others.length > 0}
  <section aria-labelledby="forms-{point.id}">
    <h3 id="forms-{point.id}">Other forms</h3>
    <ul class="forms">
      {#each forms.others as other (other.id)}
        <li>
          <a href={grammarPointHref(other.id)}><span lang="ja">{other.pattern}</span> {other.title}</a>
        </li>
      {/each}
    </ul>
  </section>
{/if}

<section class="in-songs" aria-labelledby="examples-{point.id}">
  <div class="in-songs-head">
    <h3 id="examples-{point.id}">In your songs</h3>
    {#if examples.loaded && examples.total > 0}<span class="count">{lineCount(examples.total)}</span>{/if}
  </div>
  {#if examples.failure && !examples.loaded}
    <div class="failed" role="alert">
      <p>Your songs' lines didn't load. {examples.failure.message}</p>
      <Button onclick={() => void examples.reload()}>Try again</Button>
    </div>
  {:else if !examples.loaded}
    <p class="visually-hidden" role="status">Finding it in your songs</p>
    <ul class="lines skeleton-wait" aria-hidden="true" inert>
      {#each [0, 1, 2] as i (i)}
        <li class="line">
          <span class="line-ja"><span class="ph">夜の空に星が光る</span></span>
          <span class="line-song"><span class="ph">A song you know</span></span>
        </li>
      {/each}
    </ul>
  {:else if examples.items.length === 0}
    <p class="muted none">None of your songs uses it yet. As you add songs, the lines that do show here.</p>
  {:else}
    <ul class="lines">
      {#each examples.items as e (`${e.songId}:${e.position}`)}
        <li>
          <a class="line" href={songHref(e.songId, e.position)} aria-label="{exampleText(e)}, in {e.title}">
            <span class="line-ja" lang="ja"
              >{#each e.pieces ?? [] as piece, k (k)}{@const shown = pieceAs(piece, japanese)}<span
                  class:mark={piece.mark}
                  >{#if shown.ruby}<ruby>{shown.text}<rt>{shown.ruby}</rt></ruby>{:else}{shown.text}{/if}</span
                >{/each}</span
            >
            <span class="line-song"
              ><span lang="ja">{e.title}</span>{#if e.artist}<span class="artist">{` · ${e.artist}`}</span>{/if}</span
            >
          </a>
        </li>
      {/each}
    </ul>
    {#if examples.failure}
      <p class="alert" role="alert">{examples.failure.message}</p>
    {/if}
    {#if examples.hasMore}
      <div class="more">
        <Button onclick={() => void examples.loadMore()} disabled={examples.loadingMore}>
          {examples.loadingMore ? "Loading…" : "Show more lines"}
        </Button>
      </div>
    {/if}
  {/if}
</section>

<style>
  .pattern {
    margin: 0;
    font-size: calc(var(--text-display) * 1.25);
    font-weight: 700;
    line-height: var(--leading-display);
    overflow-wrap: anywhere;
  }

  .kind {
    margin: var(--space-1) 0 0;
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }

  .meaning {
    margin: var(--space-3) 0 0;
    font-size: var(--text-body);
    font-weight: 600;
    line-height: var(--leading-body);
  }

  section {
    margin-top: var(--space-5);
  }

  h3 {
    margin: 0 0 var(--space-2);
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }

  .formation {
    margin: 0;
    line-height: var(--leading-body);
  }

  .forms {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .forms a {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--tap);
    color: var(--link);
    font-weight: 600;
    text-decoration: none;
  }

  .forms a:hover {
    color: var(--link-strong);
  }

  .in-songs-head {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: var(--space-3);
  }

  .count {
    color: var(--muted);
    font-size: var(--text-small);
    font-variant-numeric: tabular-nums;
  }

  .lines {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .lines li + li {
    border-top: 1px solid var(--hairline);
  }

  .line {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    min-height: var(--tap);
    padding: var(--space-3) 0;
    color: var(--fg);
    text-decoration: none;
  }

  .line:hover {
    color: var(--fg);
  }

  .line:hover .line-ja {
    color: var(--link-strong);
  }

  .line:focus-visible {
    outline-offset: calc(-1 * var(--focus-offset));
  }

  .line-ja {
    font-size: 1.125rem;
    line-height: 1.9;
    overflow-wrap: anywhere;
    transition: color var(--duration-quick) var(--ease-out);
  }

  .line-ja rt {
    color: var(--muted);
    font-size: 0.55em;
  }

  /* The words that carry the point, underlined in the accent, as a tappable word is in the song. */
  .mark {
    text-decoration: underline 2px var(--link);
    text-underline-offset: 0.3em;
    text-decoration-skip-ink: none;
  }

  .line-song {
    overflow: hidden;
    color: var(--muted);
    font-size: var(--text-small);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .none {
    margin: 0;
    font-size: var(--text-small);
  }

  .failed {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-2);
  }

  .failed p {
    margin: 0;
    color: var(--muted);
  }

  .more {
    display: flex;
    justify-content: center;
    padding-top: var(--space-3);
  }
</style>
