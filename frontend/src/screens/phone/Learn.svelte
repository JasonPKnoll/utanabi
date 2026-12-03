<script lang="ts">
  import type { StudiedSong } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
  import Button from "../../components/kit/Button.svelte";
  import {
    cards,
    dueCount,
    learn,
    reviewTarget,
    songShare,
    songWords,
    tools,
    wordShares,
  } from "../../lib/learn.svelte";
  import { studyHref, wordsHref } from "../../lib/route";
  import { streakLine, studyDay } from "../../lib/studyDay.svelte";

  // Learn on the phone, the Learn tab's page (docs/ui.md): your streak, your words by status, the songs you're
  // studying, a tile for each resource and tool, and Start today's review in thumb reach, the one accent button. What
  // it showed last shows at once when it opens again, while it's read afresh.
  void learn.load();
  void studyDay.load();

  // The phone shows the three studied most lately; the count says how many there are.
  const shownSongs = 3;

  const o = $derived(learn.overview);
  const due = $derived(o ? dueCount(o) : 0);
  const target = $derived(o ? reviewTarget(o) : null);
  const shares = $derived(o ? wordShares(o.words) : null);
  const total = $derived(o ? o.words.new + o.words.learning + o.words.learned : 0);
  const songs = $derived((o?.songs ?? []).slice(0, shownSongs));

  // Stand-ins for the skeleton, drawn by the same markup as the real thing.
  const placeholderSongs: StudiedSong[] = [0, 1].map((i) => ({
    songId: -1 - i,
    title: "A song you're studying",
    artist: "",
    words: 10,
    wordsLearned: 0,
    wordsDue: 0,
    nextDueAt: 0,
  }));
</script>

{#snippet counts(learned: string, learning: string, fresh: string, ph: boolean)}
  <dl class="counts">
    <div>
      <dt>Learned</dt>
      <dd><span class:ph>{learned}</span></dd>
    </div>
    <div>
      <dt>Learning</dt>
      <dd><span class:ph>{learning}</span></dd>
    </div>
    <div>
      <dt>New</dt>
      <dd><span class:ph>{fresh}</span></dd>
    </div>
  </dl>
{/snippet}

{#snippet songRow(s: StudiedSong, ph: boolean)}
  <svelte:element this={ph ? "div" : "a"} class="song" href={ph ? undefined : studyHref(s.songId)}>
    <span class="song-head">
      <span class="song-title" lang="ja"><span class:ph>{s.title}</span></span>
      <span class="song-count"><span class:ph>{songWords(s)}</span></span>
    </span>
    <span class="track" aria-hidden="true"><span style:width="{songShare(s) * 100}%"></span></span>
  </svelte:element>
{/snippet}

<div class="screen">
  <main>
    <div class="head">
      <h1>Learn</h1>
      <!-- Kept a line high while it's read, so nothing below moves when it comes. -->
      <p class="today" aria-live="polite">{studyDay.today ? streakLine(studyDay.today) : " "}</p>
    </div>

    {#if learn.failure && !o}
      <div class="card failed" role="alert">
        <p class="failed-title">Learn didn't load</p>
        <p class="muted">{learn.failure.message}</p>
        <Button onclick={() => void learn.load()}>Try again</Button>
      </div>
    {:else if !o}
      <p class="visually-hidden" role="status">Loading what you're learning</p>
      <div class="cards skeleton-wait" aria-hidden="true" inert>
        <section class="card">
          <h2 class="card-title"><span class="ph">Your words</span></h2>
          <span class="bar"></span>
          {@render counts("000", "00", "000", true)}
        </section>
        <section class="card list">
          <h2 class="label"><span class="ph">Songs you're studying</span></h2>
          {#each placeholderSongs as s (s.songId)}{@render songRow(s, true)}{/each}
        </section>
      </div>
    {:else}
      <div class="cards">
        <section class="card" aria-labelledby="words">
          <div class="card-head">
            <h2 class="card-title" id="words">Your words</h2>
            {#if total > 0}<a class="see-all" href={wordsHref} aria-label="See all your words">See all</a>{/if}
          </div>
          {#if total === 0}
            <p class="muted">No words yet. Study a song, and its words show here.</p>
          {:else}
            {#if shares}
              <span class="bar" aria-hidden="true">
                {#if shares.learned > 0}<span class="learned" style:flex-grow={shares.learned}></span>{/if}
                {#if shares.learning > 0}<span class="learning" style:flex-grow={shares.learning}></span>{/if}
                {#if shares.fresh > 0}<span class="fresh" style:flex-grow={shares.fresh}></span>{/if}
              </span>
            {/if}
            {@render counts(String(o.words.learned), String(o.words.learning), String(o.words.new), false)}
          {/if}
        </section>

        <section class="card list" aria-labelledby="studying">
          <h2 class="label" id="studying">
            Songs you're studying{#if o.studying > songs.length}<span class="of">{` · ${o.studying}`}</span>{/if}
          </h2>
          {#each songs as s (s.songId)}
            {@render songRow(s, false)}
          {:else}
            <p class="muted none">None yet. Open a song and tap Study to start one.</p>
          {/each}
        </section>

        <nav class="tiles" aria-label="Resources and tools">
          {#each tools(o) as tool (tool.href)}
            <a class="tile" href={tool.href}>
              <span class="tile-name">{tool.name}</span>
              <span class="tile-about">{tool.about}</span>
            </a>
          {/each}
        </nav>
      </div>
    {/if}
  </main>

  {#if o && target}
    <div class="actions">
      <a class="button primary" href={target}>Start today's review · {cards(due)}</a>
    </div>
  {:else if o}
    <p class="caught-up muted" role="status">Nothing to review now</p>
  {/if}
</div>

<style>
  main {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    padding-bottom: var(--space-4);
  }

  .head {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-end;
    justify-content: space-between;
    gap: var(--space-1) var(--space-4);
    padding-top: calc(env(safe-area-inset-top) + var(--space-6));
    margin-bottom: var(--space-2);
  }

  h1 {
    margin: 0;
    font-size: var(--text-display);
    font-weight: 750;
    letter-spacing: var(--tracking-display);
    line-height: var(--leading-display);
  }

  .today {
    margin: 0;
    color: var(--muted);
    font-size: var(--text-small);
    font-variant-numeric: tabular-nums;
  }

  .cards {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }

  .card {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    margin: 0;
    padding: var(--space-4);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-card);
    background: var(--surface);
  }

  .card p {
    margin: 0;
  }

  .card-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
    margin: calc(-1 * var(--space-2)) 0;
  }

  /* A thumb's target, though it reads as a line of text. */
  .see-all {
    display: inline-flex;
    align-items: center;
    min-height: var(--tap);
    color: var(--link);
    font-weight: 600;
    text-decoration: none;
  }

  .card-title {
    margin: 0;
    font-size: var(--text-title);
    font-weight: 700;
    line-height: var(--leading-title);
  }

  .bar {
    display: flex;
    gap: 2px;
    height: 8px;
    border-radius: var(--space-1);
    background: var(--surface-strong);
    overflow: hidden;
  }

  .bar span {
    flex: 1 1 0;
  }

  .learned {
    background: var(--success);
  }

  .learning {
    background: var(--accent);
  }

  .fresh {
    background: var(--surface-strong);
  }

  .counts {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: var(--space-2);
    margin: 0;
  }

  .counts div {
    display: flex;
    flex-direction: column-reverse;
    gap: var(--space-1);
  }

  .counts dt {
    color: var(--muted);
    font-size: var(--text-small);
  }

  .counts dd {
    margin: 0;
    font-size: var(--text-title);
    font-weight: 750;
    line-height: 1;
    font-variant-numeric: tabular-nums;
  }

  .list {
    gap: 0;
    padding: var(--space-2) var(--space-4);
  }

  .label {
    margin: var(--space-2) 0 var(--space-1);
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }

  .of {
    letter-spacing: 0;
  }

  .song {
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: var(--space-2);
    min-height: 60px;
    color: var(--fg);
    text-decoration: none;
  }

  .song + .song {
    border-top: 1px solid var(--hairline);
  }

  .song:hover {
    color: var(--fg);
  }

  .song:focus-visible {
    outline-offset: calc(-1 * var(--focus-offset));
  }

  .song-head {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    gap: var(--space-3);
  }

  .song-title {
    min-width: 0;
    overflow: hidden;
    font-weight: 600;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .song-count {
    flex: none;
    color: var(--muted);
    font-size: var(--text-small);
    font-variant-numeric: tabular-nums;
  }

  .track {
    display: block;
    height: 4px;
    border-radius: 2px;
    background: var(--surface-strong);
    overflow: hidden;
  }

  .track span {
    display: block;
    height: 100%;
    background: var(--success);
  }

  .none {
    padding: var(--space-2) 0 var(--space-3);
    font-size: var(--text-small);
  }

  .tiles {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--space-3);
  }

  /* A tile left alone on its row takes the row. */
  .tile:last-child:nth-child(odd) {
    grid-column: 1 / -1;
  }

  .tile {
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    gap: var(--space-2);
    min-height: 76px;
    padding: var(--space-3) var(--space-4);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-card);
    background: var(--surface);
    color: var(--fg);
    text-decoration: none;
    transition: background var(--duration-quick) var(--ease-out);
  }

  .tile:hover {
    color: var(--fg);
    background: var(--surface-strong);
  }

  .tile-name {
    font-weight: 650;
  }

  .tile-about {
    color: var(--muted);
    font-size: var(--text-label);
  }

  .failed {
    align-items: flex-start;
    gap: var(--space-2);
  }

  .failed-title {
    font-weight: 700;
  }

  .caught-up {
    margin: 0;
    padding: var(--space-3) 0 var(--space-4);
    font-size: var(--text-small);
    text-align: center;
  }
</style>
