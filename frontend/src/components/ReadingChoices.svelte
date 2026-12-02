<script lang="ts">
  import Segmented from "./kit/Segmented.svelte";
  import Switch from "./kit/Switch.svelte";
  import {
    englishChoices,
    japaneseChoices,
    reading,
    romajiHint,
    romajiStyles,
    type English,
    type Japanese,
    type RomajiStyle,
  } from "../lib/reading.svelte";

  // Your reading settings, the one set the song's Reading sheet and You › Reading (Settings › Reading on the desktop)
  // both show: two choices of three, how the Japanese is written and how much English shows, then Romaji last, a
  // switch, off by default, with its style once it's on. A sample line shows what the choices give. A change is saved
  // at once, and every screen showing them follows.
  let { preview = true }: { preview?: boolean } = $props();

  const r = $derived(reading.value);
  const japaneseHint = $derived(japaneseChoices.find((c) => c.value === r.japanese)?.hint ?? "");
  const englishHint = $derived(englishChoices.find((c) => c.value === r.english)?.hint ?? "");

  // The sample line, 夜の空に星が光る, word by word: its kana, its romaji, and each word's English.
  const sample: { text: string; reading?: string; okurigana?: string; kana: string; english: string; role?: true }[] = [
    { text: "夜", reading: "よる", kana: "よる", english: "night" },
    { text: "の", kana: "の", english: "'s", role: true },
    { text: "空", reading: "そら", kana: "そら", english: "sky" },
    { text: "に", kana: "に", english: "in", role: true },
    { text: "星", reading: "ほし", kana: "ほし", english: "stars" },
    { text: "が", kana: "が", english: "(subject)", role: true },
    { text: "光", reading: "ひか", okurigana: "る", kana: "ひかる", english: "shine" },
  ];
  const sampleRomaji = "yoru no sora ni hoshi ga hikaru";
  const sampleEnglish = "Stars shine in the night sky";
</script>

{#snippet written(
  word: (typeof sample)[number],
)}{#if r.japanese === "kana"}{word.kana}{:else if r.japanese === "furigana" && word.reading}<ruby
      >{word.text}<rt>{word.reading}</rt></ruby
    >{word.okurigana ?? ""}{:else}{word.text}{word.okurigana ?? ""}{/if}{/snippet}

<div class="reading-choices">
  {#if preview}
    <figure class="preview" aria-label="Sample line">
      {#if r.english === "words"}
        <span class="units" lang="ja">
          {#each sample as word, i (i)}
            <span class="unit" class:spaced={r.japanese === "kana" && !word.role && i > 0}>
              <span class="jp">{@render written(word)}</span>
              <span class="gloss" class:role={word.role} lang="en">{word.english}</span>
            </span>
          {/each}
        </span>
      {:else}
        <span class="line" lang="ja"
          >{#each sample as word, i (i)}<span class:spaced={r.japanese === "kana" && !word.role && i > 0}
              >{@render written(word)}</span
            >{/each}</span
        >
      {/if}
      {#if r.romaji}<span class="romaji" lang="ja-Latn">{sampleRomaji}</span>{/if}
      {#if r.english === "lines"}<figcaption lang="en">{sampleEnglish}</figcaption>{/if}
    </figure>
  {/if}

  <div class="choice">
    <span class="label" aria-hidden="true">Japanese</span>
    <Segmented
      label="Japanese"
      options={japaneseChoices}
      value={r.japanese}
      onchange={(v: Japanese) => reading.setJapanese(v)}
    />
    <span class="hint">{japaneseHint}</span>
  </div>

  <div class="choice">
    <span class="label" aria-hidden="true">English</span>
    <Segmented
      label="English"
      options={englishChoices}
      value={r.english}
      onchange={(v: English) => reading.setEnglish(v)}
    />
    <span class="hint">{englishHint}</span>
  </div>

  <!-- Romaji comes last: it's the furthest from the Japanese, and the one to turn off first. -->
  <div class="romaji-card">
    <div class="romaji-row">
      <span class="text">
        <span class="label">Romaji</span>
        <span class="hint">{romajiHint}</span>
      </span>
      <Switch label="Romaji" checked={r.romaji} onchange={(on) => reading.setRomaji(on)} />
    </div>
    {#if r.romaji}
      <div class="style">
        <span class="hint" aria-hidden="true">Long vowels</span>
        <Segmented
          label="Romaji style"
          options={romajiStyles}
          value={r.romajiStyle}
          onchange={(v: RomajiStyle) => reading.setRomajiStyle(v)}
        />
      </div>
    {/if}
  </div>
</div>

<style>
  .reading-choices {
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
  }

  .preview {
    margin: 0;
    padding: var(--space-3);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-card);
    background: var(--preview-bg, var(--surface));
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-1);
    text-align: center;
  }

  .line {
    font-size: 22px;
    font-weight: 700;
    line-height: 2;
  }

  .units {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    align-items: baseline;
    column-gap: var(--space-1);
    row-gap: var(--space-2);
    padding-top: var(--space-2);
  }

  .unit {
    display: inline-flex;
    flex-direction: column;
    align-items: center;
  }

  .spaced {
    margin-left: var(--space-2);
  }

  .unit .jp {
    font-size: 20px;
    font-weight: 700;
    line-height: 1.6;
  }

  .gloss {
    font-size: var(--text-label);
    font-weight: 500;
    color: var(--muted);
  }

  .gloss.role {
    color: var(--link);
    font-style: italic;
  }

  .romaji {
    font-size: var(--text-small);
    color: var(--dim);
  }

  figcaption {
    font-size: var(--text-small);
    color: var(--muted);
  }

  .choice {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }

  .choice > .label {
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
    color: var(--muted);
  }

  .hint {
    font-size: var(--text-small);
    color: var(--muted);
  }

  .romaji-card {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    padding: var(--space-2) var(--space-4);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-card);
  }

  .romaji-row {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: 48px;
  }

  .romaji-row .text {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }

  .romaji-row .label {
    font-weight: 600;
  }

  .style {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding-bottom: var(--space-2);
  }
</style>
