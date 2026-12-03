<script lang="ts">
  import { noteOn, toKatakana, type Kana, type Script } from "../lib/kanaChart.svelte";

  // A kana shown large: in the script chosen, then the other, its reading, and a note where its reading needs one.
  // The phone's sheet and the desktop's pane both show it.
  let { kana, script }: { kana: Kana; script: Script } = $props();

  const both = $derived(
    script === "katakana"
      ? [
          { label: "Katakana", text: toKatakana(kana.kana) },
          { label: "Hiragana", text: kana.kana },
        ]
      : [
          { label: "Hiragana", text: kana.kana },
          { label: "Katakana", text: toKatakana(kana.kana) },
        ],
  );
  const note = $derived(noteOn(kana));
</script>

<div class="large">
  {#each both as s, i (s.label)}
    <figure class:first={i === 0}>
      <span class="glyph selectable" lang="ja">{s.text}</span>
      <figcaption>{s.label}</figcaption>
    </figure>
  {/each}
</div>
<p class="reading">Said <strong class="selectable">{kana.romaji}</strong></p>
{#if note}<p class="note">{note}</p>{/if}

<style>
  .large {
    display: flex;
    justify-content: center;
    align-items: flex-end;
    gap: var(--space-6);
  }

  figure {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-1);
    margin: 0;
  }

  .glyph {
    font-size: 3rem;
    font-weight: 600;
    line-height: 1.2;
    color: var(--muted);
  }

  .first .glyph {
    font-size: 5rem;
    color: var(--fg);
  }

  figcaption {
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }

  .reading {
    margin: var(--space-4) 0 0;
    font-size: var(--text-title);
    text-align: center;
  }

  .note {
    margin: var(--space-3) 0 0;
    color: var(--muted);
    font-size: var(--text-small);
    text-align: center;
  }
</style>
