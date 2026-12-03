<script lang="ts">
  import { untrack } from "svelte";
  import EmptyState from "../../components/kit/EmptyState.svelte";
  import Segmented from "../../components/kit/Segmented.svelte";
  import KanaDetails from "../../components/KanaDetails.svelte";
  import KanaGrid from "../../components/KanaGrid.svelte";
  import { charts, KanaChart, scripts } from "../../lib/kanaChart.svelte";
  import { register } from "../../lib/shortcuts.svelte";

  // Learn › Kana chart on the desktop (docs/ui.md), the sidebar's Kana chart (Ctrl or Cmd+6): a toolbar with Hiragana
  // and Katakana (remembered on the device; H and K switch), the basic sounds, those with dakuten and handakuten, and
  // the combinations side by side where there's room, and the kana clicked shown large in a pane on the right, in both
  // scripts.
  const chart = untrack(() => new KanaChart());

  $effect(() => {
    const stops = [
      register("kana-hiragana", "H", "Show hiragana", "Kana chart", () => chart.choose("hiragana")),
      register("kana-katakana", "K", "Show katakana", "Kana chart", () => chart.choose("katakana")),
    ];
    return () => stops.forEach((stop) => stop());
  });
</script>

<div class="kana">
  <main>
    <header class="toolbar">
      <h1>Kana chart</h1>
      <span class="spacer"></span>
      <Segmented label="Script" options={scripts} value={chart.script} onchange={(s) => chart.choose(s)} />
    </header>
    <div class="scroll">
      <div class="charts">
        {#each charts as c (c.id)}
          <KanaGrid chart={c} script={chart.script} picked={chart.open} onpick={(k) => (chart.open = k)} />
        {/each}
      </div>
    </div>
  </main>
  <aside class="details" aria-label="Kana">
    {#if chart.open}
      <KanaDetails kana={chart.open} script={chart.script} />
    {:else}
      <EmptyState title="No kana selected" text="Click a kana to see it large, in both scripts." />
    {/if}
  </aside>
</div>

<style>
  .kana {
    box-sizing: border-box;
    display: grid;
    grid-template-columns: minmax(0, 1fr) clamp(240px, 25%, 300px);
    height: calc(100dvh - var(--bottom-bar));
    background: var(--bg);
  }

  main {
    min-width: 0;
    min-height: 0;
    display: flex;
    flex-direction: column;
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

  .spacer {
    flex: 1;
  }

  .scroll {
    flex: 1;
    min-height: 0;
    overflow: auto;
    container-type: inline-size;
  }

  /* The basic sounds beside the others where there's room; one column in a narrow window. */
  .charts {
    box-sizing: border-box;
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    align-items: start;
    gap: var(--space-6);
    max-width: 1200px;
    padding: var(--space-5);
  }

  .charts > :global(:first-child) {
    grid-row: span 2;
  }

  @container (max-width: 720px) {
    .charts {
      grid-template-columns: minmax(0, 1fr);
    }
  }

  .details {
    min-height: 0;
    overflow: auto;
    padding: var(--space-6) var(--space-5);
    border-left: 1px solid var(--hairline);
  }

  .kana :global(.cell) {
    min-height: 52px;
  }
</style>
