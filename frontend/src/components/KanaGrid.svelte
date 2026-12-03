<script lang="ts">
  import { written, type Chart, type Kana, type Script } from "../lib/kanaChart.svelte";

  // One part of the kana chart, a grid of its kana in the script chosen, each over its reading, a row per consonant
  // and a column per vowel. Each is a button that shows it larger (onpick); picked is marked. The phone's and the
  // desktop's kana chart both draw it.
  let {
    chart,
    script,
    picked = null,
    onpick,
  }: { chart: Chart; script: Script; picked?: Kana | null; onpick: (k: Kana) => void } = $props();
</script>

<section class="chart" aria-labelledby="chart-{chart.id}">
  <h2 class="label" id="chart-{chart.id}">{chart.title}</h2>
  <p class="about">{chart.about}</p>
  <div class="grid" style:--columns={chart.columns.length}>
    {#each chart.rows as row, r (r)}
      {#each row.cells as cell, c (c)}
        {#if cell}
          <button
            type="button"
            class="cell"
            aria-label="{written(cell, script)}, {cell.romaji}"
            aria-pressed={picked?.kana === cell.kana}
            onclick={() => onpick(cell)}
          >
            <span class="kana" lang="ja">{written(cell, script)}</span>
            <span class="romaji">{cell.romaji}</span>
          </button>
        {:else}
          <span class="gap" aria-hidden="true"></span>
        {/if}
      {/each}
    {/each}
  </div>
</section>

<style>
  .label {
    margin: 0;
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }

  .about {
    margin: var(--space-1) 0 var(--space-3);
    color: var(--muted);
    font-size: var(--text-small);
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(var(--columns), minmax(0, 1fr));
    gap: var(--space-2);
  }

  .cell {
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 2px;
    min-width: 0;
    min-height: 60px;
    padding: var(--space-2) var(--space-1);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-control);
    background: var(--surface);
    color: var(--fg);
    font: inherit;
    transition: background var(--duration-quick) var(--ease-out);
  }

  .cell:hover {
    background: var(--surface-strong);
  }

  .cell[aria-pressed="true"] {
    border-color: var(--link);
    background: var(--surface-strong);
  }

  .kana {
    font-size: 1.5rem;
    font-weight: 600;
    line-height: 1.2;
    white-space: nowrap;
  }

  .romaji {
    color: var(--muted);
    font-size: var(--text-small);
    line-height: 1.2;
  }
</style>
