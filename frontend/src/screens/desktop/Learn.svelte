<script lang="ts">
  import Button from "../../components/kit/Button.svelte";
  import {
    learn,
    reviewFrom,
    reviewTarget,
    songNext,
    songShare,
    songWords,
    todayDate,
    tools,
    weekDescription,
    weekHeights,
    weekSummary,
    wordShares,
  } from "../../lib/learn.svelte";
  import { studyHref, wordsHref } from "../../lib/route";
  import { formatKeys, register } from "../../lib/shortcuts.svelte";
  import { streakLine, studyDay } from "../../lib/studyDay.svelte";

  // Learn › Today on the desktop (docs/ui.md), after the mockup: a grid of cards under a toolbar with the date and
  // your streak. Today's review first, with Start review (Enter), then your words, the songs you're studying, the
  // words learned each week, and the resources and tools that exist. What it showed last shows at once when it opens
  // again, while it's read afresh.
  void learn.load();
  void studyDay.load();

  const o = $derived(learn.overview);
  const target = $derived(o ? reviewTarget(o) : null);
  const shares = $derived(o ? wordShares(o.words) : null);
  const total = $derived(o ? o.words.new + o.words.learning + o.words.learned : 0);
  const weeks = $derived(o?.weeks ?? []);
  const heights = $derived(weekHeights(weeks));
  const from = $derived(o ? reviewFrom(o) : "");
  const date = todayDate();

  // Enter starts the review, unless the focus is on something Enter already does something with.
  $effect(() =>
    register("start-review", "Enter", "Start today's review", "Learn", (event) => {
      const into = event.target instanceof Element ? event.target : null;
      if (!target || into?.closest("a, button, input, select, textarea, summary, [role], [tabindex]")) {
        return false;
      }
      window.location.hash = target;
    }),
  );
</script>

<div class="page">
  <header class="toolbar">
    <h1>Today</h1>
    <span class="muted date">{date}</span>
    <span class="muted streak" aria-live="polite">{studyDay.today ? streakLine(studyDay.today) : ""}</span>
  </header>

  <div class="scroll">
    {#if learn.failure && !o}
      <div class="grid">
        <div class="card failed" role="alert">
          <h2>Learn didn't load</h2>
          <p class="muted">{learn.failure.message}</p>
          <div><Button onclick={() => void learn.load()}>Try again</Button></div>
        </div>
      </div>
    {:else if !o}
      <p class="visually-hidden" role="status">Loading what you're learning</p>
      <div class="grid skeleton-wait" aria-hidden="true" inert>
        <section class="card wide">
          <h2><span class="ph">Today's review</span></h2>
          <p class="big"><span class="ph">00</span></p>
        </section>
        <section class="card">
          <h2><span class="ph">Your words</span></h2>
          <span class="bar"></span>
        </section>
        <section class="card wide">
          <h2><span class="ph">Songs you're studying</span></h2>
          <p><span class="ph">A song you're studying</span></p>
        </section>
        <section class="card">
          <h2><span class="ph">Learned per week</span></h2>
          <span class="chart"></span>
        </section>
      </div>
    {:else}
      <div class="grid">
        <section class="card wide review" aria-labelledby="review">
          <h2 id="review">Today's review</h2>
          <div class="review-row">
            <dl class="stats">
              <div>
                <dt>words due</dt>
                <dd>{o.words.due}</dd>
              </div>
              <div>
                <dt>pinned lines</dt>
                <dd>{o.pins.due}</dd>
              </div>
            </dl>
            {#if target}
              <Button variant="primary" href={target} title="Start review ({formatKeys('Enter')})">Start review</Button>
            {:else}
              <p class="muted">Nothing to review now</p>
            {/if}
          </div>
          {#if from}<p class="muted from">{from}</p>{/if}
        </section>

        <section class="card" aria-labelledby="words">
          <div class="card-head">
            <h2 id="words">Your words</h2>
            {#if total > 0}<a href={wordsHref} aria-label="See all your words">See all</a>{/if}
          </div>
          {#if total === 0 || !shares}
            <p class="muted">No words yet. Study a song, and its words show here.</p>
          {:else}
            <span class="bar" aria-hidden="true">
              {#if shares.learned > 0}<span class="learned" style:flex-grow={shares.learned}></span>{/if}
              {#if shares.learning > 0}<span class="learning" style:flex-grow={shares.learning}></span>{/if}
              {#if shares.fresh > 0}<span class="fresh" style:flex-grow={shares.fresh}></span>{/if}
            </span>
            <dl class="counts">
              <dt>Learned</dt>
              <dd>{o.words.learned}</dd>
              <dt>Learning</dt>
              <dd>{o.words.learning}</dd>
              <dt>New</dt>
              <dd>{o.words.new}</dd>
            </dl>
          {/if}
        </section>

        <section class="card wide" aria-labelledby="songs">
          <h2 id="songs">
            Songs you're studying{#if o.studying > (o.songs ?? []).length}<span class="muted of"
                >{` · ${o.studying}`}</span
              >{/if}
          </h2>
          {#if (o.songs ?? []).length === 0}
            <p class="muted">None yet. Open a song and choose Study this song to start one.</p>
          {:else}
            <table>
              <thead>
                <tr>
                  <th scope="col">Song</th>
                  <th scope="col">Words learned</th>
                  <th scope="col">Next</th>
                </tr>
              </thead>
              <tbody>
                {#each o.songs ?? [] as s (s.songId)}
                  <tr>
                    <td class="title"><a href={studyHref(s.songId)} lang="ja">{s.title}</a></td>
                    <td>
                      <span class="learned-cell">
                        <span class="track" aria-hidden="true"><span style:width="{songShare(s) * 100}%"></span></span>
                        {songWords(s)}
                      </span>
                    </td>
                    <td class:muted={s.wordsDue === 0}>{songNext(s)}</td>
                  </tr>
                {/each}
              </tbody>
            </table>
          {/if}
        </section>

        <section class="card" aria-labelledby="weeks">
          <h2 id="weeks">Learned per week</h2>
          <div class="chart" role="img" aria-label={weekDescription(weeks)}>
            {#each weeks as w, i (w.week)}
              <span
                class="column"
                class:now={i === weeks.length - 1}
                style:height="{Math.max(heights[i] ?? 0, 0.02) * 100}%"
              ></span>
            {/each}
          </div>
          <p class="muted small">{weekSummary(weeks)}</p>
        </section>

        <nav class="tools" aria-label="Resources and tools">
          {#each tools(o) as tool (tool.href)}
            <a class="card tool" href={tool.href}>
              <span class="tool-name">{tool.name}</span>
              <span class="muted small">{tool.about}</span>
            </a>
          {/each}
        </nav>
      </div>
    {/if}
  </div>
</div>

<style>
  .page {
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
  }

  .streak {
    margin-left: auto;
    font-variant-numeric: tabular-nums;
  }

  .scroll {
    flex: 1;
    min-height: 0;
    overflow: auto;
    container-type: inline-size;
  }

  .grid {
    box-sizing: border-box;
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    align-content: start;
    gap: var(--space-4);
    max-width: 1200px;
    padding: var(--space-5);
  }

  /* A narrow window: two columns, the wide cards across both, and your words beside the weeks. */
  @container (max-width: 860px) {
    .grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
      grid-auto-flow: row dense;
    }

    .wide {
      grid-column: 1 / -1;
    }
  }

  .card {
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    min-width: 0;
    padding: var(--space-5);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-card);
    background: var(--surface);
  }

  .wide {
    grid-column: span 2;
  }

  .card p {
    margin: 0;
  }

  h2 {
    margin: 0;
    font-size: var(--text-title);
    font-weight: 650;
    line-height: var(--leading-title);
  }

  .of {
    font-weight: 400;
  }

  .small {
    font-size: var(--text-small);
  }

  .review-row {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-end;
    justify-content: space-between;
    gap: var(--space-4) var(--space-6);
  }

  .stats {
    display: flex;
    gap: var(--space-6);
    margin: 0;
  }

  .stats div {
    display: flex;
    flex-direction: column-reverse;
    gap: var(--space-1);
  }

  .stats dt {
    color: var(--muted);
  }

  .stats dd,
  .big {
    margin: 0;
    /* A stat, half again the size of the screen's title. */
    font-size: calc(var(--text-display) * 1.5);
    font-weight: 750;
    letter-spacing: var(--tracking-display);
    line-height: 1;
    font-variant-numeric: tabular-nums;
  }

  .review-row :global(.k-button) {
    min-height: 36px;
    padding: 0 var(--space-5);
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
    grid-template-columns: 1fr auto;
    gap: var(--space-2);
    margin: 0;
  }

  .counts dt {
    color: var(--muted);
  }

  .counts dd {
    margin: 0;
    font-weight: 650;
    font-variant-numeric: tabular-nums;
    text-align: right;
  }

  table {
    width: 100%;
    border-collapse: collapse;
    font-variant-numeric: tabular-nums;
  }

  th {
    height: 32px;
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 600;
    text-align: left;
  }

  td {
    height: 44px;
    padding-right: var(--space-4);
    border-top: 1px solid var(--hairline);
  }

  .title {
    max-width: 0;
    width: 45%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .card-head {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: var(--space-3);
  }

  .card-head a {
    color: var(--link);
    font-weight: 600;
    text-decoration: none;
  }

  .card-head a:hover {
    color: var(--link-strong);
  }

  .title a {
    color: var(--fg);
    font-weight: 600;
    text-decoration: none;
  }

  .title a:hover {
    color: var(--link);
  }

  .learned-cell {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    white-space: nowrap;
  }

  .track {
    flex: none;
    width: 48px;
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

  .chart {
    display: flex;
    align-items: flex-end;
    gap: var(--space-2);
    height: 112px;
    border-bottom: 1px solid var(--hairline);
  }

  .column {
    flex: 1;
    border-radius: var(--space-1) var(--space-1) 0 0;
    background: var(--surface-strong);
  }

  .column.now {
    background: var(--success);
  }

  .tools {
    grid-column: 1 / -1;
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: var(--space-4);
  }

  .tool {
    gap: var(--space-1);
    padding: var(--space-4);
    color: var(--fg);
    text-decoration: none;
    transition: background var(--duration-quick) var(--ease-out);
  }

  .tool:hover {
    color: var(--fg);
    background: var(--surface-strong);
  }

  .tool-name {
    font-weight: 650;
  }

  .failed {
    grid-column: 1 / -1;
    gap: var(--space-2);
  }
</style>
