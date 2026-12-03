<script lang="ts">
  import type { Example } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/grammar";
  import { exampleText, lineCount, pieceAs } from "../lib/grammar.svelte";
  import type { PagedList } from "../lib/pagedList.svelte";
  import { reading } from "../lib/reading.svelte";
  import { songHref } from "../lib/route";
  import Button from "./kit/Button.svelte";

  // In your songs: the lines of your songs that use a grammar point or a word, each opening the song at that line, with
  // furigana as your Reading says and the words that carry it underlined, a page at a time with Show more lines. A
  // grammar point's page (GrammarPointDetails) and a word's page in the dictionary (DictionaryEntry) both show it. id is
  // its heading's.
  let { examples, id }: { examples: PagedList<Example>; id: string } = $props();

  const japanese = $derived(reading.value.japanese);
</script>

<section class="in-songs" aria-labelledby={id}>
  <div class="in-songs-head">
    <h3 {id}>In your songs</h3>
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
