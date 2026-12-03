<script lang="ts">
  import ChevronLeftIcon from "@lucide/svelte/icons/chevron-left";
  import { untrack } from "svelte";
  import KanaDetails from "../../components/KanaDetails.svelte";
  import KanaGrid from "../../components/KanaGrid.svelte";
  import Segmented from "../../components/kit/Segmented.svelte";
  import Sheet from "../../components/kit/Sheet.svelte";
  import { charts, KanaChart, scripts, written } from "../../lib/kanaChart.svelte";
  import { learnHubHref } from "../../lib/route";

  // Learn › Kana chart on the phone (docs/ui.md), a tile on the Learn tab: hiragana or katakana (a segmented switch,
  // remembered on the device), the basic sounds, those with dakuten and handakuten, and the combinations, each kana
  // over its reading. A tap shows it large in a sheet, in both scripts.
  const chart = untrack(() => new KanaChart());
</script>

<div class="screen">
  <header class="topbar">
    <a class="icon-button" href={learnHubHref} aria-label="Back to Learn"><ChevronLeftIcon size={22} /></a>
    <div class="topbar-title">
      <h1>Kana chart</h1>
    </div>
  </header>

  <main>
    <div class="switch">
      <Segmented label="Script" options={scripts} value={chart.script} onchange={(s) => chart.choose(s)} />
    </div>
    {#each charts as c (c.id)}
      <KanaGrid chart={c} script={chart.script} onpick={(k) => (chart.open = k)} />
    {/each}
  </main>
</div>

{#if chart.open}
  {@const k = chart.open}
  <Sheet title="{written(k, chart.script)} · {k.romaji}" onclose={() => (chart.open = null)}>
    <div class="details"><KanaDetails kana={k} script={chart.script} /></div>
  </Sheet>
{/if}

<style>
  main {
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
    padding: var(--space-1) 0 var(--space-6);
  }

  .switch {
    position: sticky;
    top: calc(56px + env(safe-area-inset-top));
    z-index: 4;
    padding: var(--space-1) 0 var(--space-2);
    background: var(--bg);
  }

  .details {
    padding: var(--space-4) 0 var(--space-5);
  }
</style>
