<script lang="ts">
  import type { Line, RubyPart } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import { asKana, kanaPieces } from "../lib/kana";
  import { startsStanza } from "../lib/lyrics";
  import { hasRomaji, inLatin } from "../lib/readingAids";
  import { aboutHref, settingsHref } from "../lib/route";
  import type { SongScreen, WordPlace } from "../lib/song.svelte";
  import Firework from "./Firework.svelte";
  import ContextMenu from "./kit/ContextMenu.svelte";
  import type { MenuEntry } from "./kit/menu";
  import Interlinear from "./Interlinear.svelte";

  // A song's lyrics, Night stage, for both layouts of the song view: the line being sung big and bright and the rest
  // dim, with the reading aids that are on (furigana or kana, romaji, each line's English, or the word-by-word gloss),
  // the song's parts over the lines they start, the sweep across the sung line, and the notes and credits that go with
  // them. A click or tap on a line makes it the current one; the current line's words are buttons, and onword gets the
  // one picked (the phone opens its sheet, the desktop shows it in the word pane, marking it as selected). menu gives
  // a line's right-click menu, on the desktop only.
  let {
    s,
    onword,
    selected = null,
    menu,
  }: {
    s: SongScreen;
    onword: (at: WordPlace) => void;
    selected?: WordPlace | null;
    menu?: (line: number) => MenuEntry[];
  } = $props();

  const aids = $derived(s.aids);
  const loading = $derived(s.loading);
</script>

<!-- prettier-ignore -->
{#snippet rubyText(parts: RubyPart[])}{#each aids.kana ? asKana(parts) : parts as part, k (k)}{#if aids.furigana && part.reading}<ruby>{part.text}<rt>{part.reading}</rt></ruby>{:else}{part.text}{/if}{/each}{/snippet}

<!-- A line in English, under its romaji, once the English aid is on. The current line also shows the literal
     translation, when the model gave one, so its words can be matched to the Japanese. -->
{#snippet englishLine(position: number, isCurrent: boolean)}
  {@const e = aids.english && !loading ? s.english?.get(position) : undefined}
  {#if e}
    <span class="english" lang="en"
      >{#if isCurrent && s.sungEnglish !== null}<span
          class="sweep english-sweep"
          style:--sung={`${s.sungEnglish * 100}%`}>{e.natural}</span
        >{:else}{e.natural}{/if}</span
    >
    {#if isCurrent && e.literal}
      <span class="english literal" lang="en">Literally: {e.literal}</span>
    {/if}
  {/if}
{/snippet}

<!-- A line, as it's drawn: the current one with its words as buttons, the others as buttons that make them current. -->
{#snippet lineBody(line: Line, i: number, gaps: boolean[], picked: number)}
  {#if aids.words && (line.words ?? []).length > 0}
    {#if i === s.current}
      <div class="line current card" role="group" aria-label={line.text} aria-current="true">
        <Interlinear
          {line}
          furigana={aids.furigana && !aids.kana}
          kana={aids.kana}
          romaji={aids.romaji}
          macrons={aids.macrons}
          placeholder={loading}
          sweep={loading ? null : s.sung}
          selected={picked}
          onword={(_, __, piece) => onword({ line: i, piece })}
        />
        {@render englishLine(line.position, true)}
      </div>
    {:else}
      <button
        type="button"
        class="line card selectable"
        aria-current={false}
        aria-label={line.text}
        onclick={() => s.select(i)}
      >
        <Interlinear
          {line}
          furigana={aids.furigana && !aids.kana}
          kana={aids.kana}
          romaji={aids.romaji}
          macrons={aids.macrons}
          placeholder={loading}
        />
        {@render englishLine(line.position, false)}
      </button>
    {/if}
  {:else if i === s.current && ((line.words ?? []).length > 0 || (!loading && s.sung !== null))}
    <div class="line current" role="group" aria-label={line.text} aria-current="true">
      <!-- prettier-ignore -->
      <span class="sung"><span class:ph={loading}>{#each (loading ? line.pieces : s.swept[i]?.pieces) ?? [] as piece, j (j)}{@const word = piece.word >= 0 ? line.words?.[piece.word] : undefined}{@const p = loading ? undefined : s.sung?.[j]}{#if word}<button type="button" class="word selectable" class:gap={gaps[j]} aria-label={word.text} aria-current={j === picked ? "true" : undefined} onclick={() => onword({ line: i, piece: j })}><span class:sweep={p !== undefined} style:--sung={p === undefined ? undefined : `${p * 100}%`}>{@render rubyText(piece.ruby ?? [])}</span></button>{:else}<span class:gap={gaps[j]} class:sweep={p !== undefined} style:--sung={p === undefined ? undefined : `${p * 100}%`}>{@render rubyText(piece.ruby ?? [])}</span>{/if}{/each}</span></span>
      {#if aids.romaji && hasRomaji(line)}
        <span class="romaji" lang="ja-Latn"
          ><span class:ph={loading}>{inLatin(line.romaji, line.romajiMacrons, aids.macrons)}</span></span
        >
      {/if}
      {@render englishLine(line.position, true)}
    </div>
  {:else}
    <button
      type="button"
      class="line selectable"
      class:current={i === s.current}
      aria-current={i === s.current}
      aria-label={line.text}
      onclick={() => s.select(i)}
    >
      <!-- prettier-ignore -->
      <span class="sung"><span class:ph={loading}>{#if aids.kana}{#each kanaPieces(line) as piece, j (j)}<span class:gap={piece.gap}>{@render rubyText(piece.ruby)}</span>{/each}{:else}{@render rubyText(line.ruby ?? [{ text: line.text, reading: "" }])}{/if}</span></span>
      {#if aids.romaji && hasRomaji(line)}
        <span class="romaji" lang="ja-Latn"
          ><span class:ph={loading}>{inLatin(line.romaji, line.romajiMacrons, aids.macrons)}</span></span
        >
      {/if}
      {@render englishLine(line.position, i === s.current)}
    </button>
  {/if}
{/snippet}

{#if loading}
  <p class="visually-hidden" role="status">Opening the song</p>
  <!-- An older song is built the first time it's opened. When the open runs that long, the firework takes over from
       the skeleton. -->
  <div class="opening" aria-hidden="true">
    <Firework size={160} />
    <p class="muted">Building this song…</p>
  </div>
{/if}
{#if !loading && s.song && !s.song.japanese}
  <p class="not-japanese" role="status">
    These lyrics don't look like Japanese, so they're shown as written: no furigana, romaji, or word meanings.
  </p>
{/if}
{#if !loading && s.song?.fromRomaji}
  <p class="not-japanese" role="status">
    These lyrics came only in romaji, so Utanabi wrote them in Japanese itself. Some kanji may be wrong, mostly words
    that sound alike.
  </p>
{/if}
{#if aids.english && !loading && s.englishNote}
  <div class="english-banner" class:failed={s.englishNote.kind === "failed"} role="status" lang="en">
    <p>{s.englishNote.text}</p>
    {#if s.englishNote.kind === "setup" && s.translation?.canManage}
      <a class="button primary" href={settingsHref}>Set up translation</a>
    {:else if s.englishNote.kind === "failed"}
      <button type="button" class="button" disabled={s.englishBusy} onclick={() => s.loadEnglish(false)}>
        Try again
      </button>
    {/if}
  </div>
{/if}
<ol
  class="lyrics"
  class:furigana={aids.furigana && !aids.kana}
  class:words={aids.words}
  class:skeleton-wait={loading}
  class:placeholder={loading}
  inert={loading}
  aria-hidden={loading ? "true" : undefined}
  lang="ja"
>
  {#each s.shown as line, i (line.position)}
    <!-- With Kana only, where the gaps between words go. -->
    {@const gaps = aids.kana ? kanaPieces(line).map((k) => k.gap) : []}
    {@const picked = selected?.line === i ? selected.piece : -1}
    <li id={loading ? undefined : `line-${i}`} class:stanza-start={startsStanza(s.shown, i)}>
      {#if s.partAt.has(line.position)}
        {@const part = s.partAt.get(line.position)}
        <p class="part" lang="en">
          <span class:ph={loading}>{part?.label}</span>{#if part?.again}<span>&nbsp;· again</span>{/if}
        </p>
      {/if}
      {#if menu && !loading}
        <ContextMenu items={menu(i)}>{@render lineBody(line, i, gaps, picked)}</ContextMenu>
      {:else}
        {@render lineBody(line, i, gaps, picked)}
      {/if}
    </li>
  {/each}
</ol>
{#if aids.english && !loading && !s.englishNote && s.englishModel}
  <p class="footnote english-note" lang="en">
    English by {s.englishModel}, a machine translation, so it can be wrong ·
    <button type="button" class="link" disabled={s.englishBusy} onclick={() => s.loadEnglish(true)}>
      Translate again
    </button>
  </p>
{/if}
{#if aids.words && s.hasDefinitions}
  <p class="footnote">Definitions from JMdict · <a href={aboutHref}>Sources</a></p>
{/if}

<style>
  /* Over the whole screen, as the song-building overlay is: the skeleton under it fades in, and that puts it in a layer
     of its own, which an overlay without a z-index sits beneath. */
  .opening {
    position: fixed;
    inset: 0;
    z-index: 20;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 16px;
    background: var(--bg);
    animation: appear 0.3s ease-out 1.25s both;
  }

  @keyframes appear {
    from {
      opacity: 0;
    }
  }

  .lyrics {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  /* Lines scroll into view centred between the screen's bars (scrollIntoView centres a line with its scroll margins):
     the phone's top bar and its player, which the screen sets as --top-space and --player-space. */
  .lyrics > li {
    scroll-margin-top: var(--top-space, 0px);
    scroll-margin-bottom: var(--player-space, 0px);
  }

  /* On a wide window the lyrics keep a readable width, centred. */
  :global(:root[data-layout="expanded"]) .lyrics {
    max-width: var(--lyrics-width, 860px);
    margin-inline: auto;
  }

  .stanza-start {
    margin-top: 24px;
  }

  /* The song's part a line starts, such as Chorus, over it. */
  .part {
    margin: 0 4px 6px;
    font-size: 0.75rem;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--link);
  }

  .part span + span {
    color: var(--muted);
    letter-spacing: 0.04em;
  }

  /* border-box because the current line is a <div> and the others are <button>s, which are border-box already:
     without it the current line's padding came on top of its width and pushed it past the right edge. */
  .line {
    box-sizing: border-box;
    display: block;
    width: 100%;
    min-height: var(--tap);
    padding: 6px 8px;
    border: 0;
    border-radius: 16px;
    background: transparent;
    color: var(--dim);
    font-size: 1.125rem;
    font-weight: 500;
    line-height: 1.7;
    text-align: center;
    transition:
      color 0.15s,
      font-size 0.15s;
  }

  .line:hover {
    color: var(--muted);
  }

  .line.current {
    color: var(--fg);
    font-size: 1.5rem;
    font-weight: 700;
  }

  .sung {
    display: block;
  }

  /* With Kana only, a space before each word with a meaning of its own, so a line of kana can be read. */
  .gap,
  .word.gap {
    margin-left: 0.4em;
  }

  /* Furigana sits above the line inside its line height, so the rows need room for it. */
  .furigana .line {
    line-height: 2.2;
  }

  .line :global(rt) {
    font-size: max(0.5em, 10px);
    font-weight: 400;
    line-height: 1;
    color: inherit;
  }

  .line.current :global(rt) {
    color: var(--muted);
  }

  .romaji {
    display: block;
    margin-bottom: 4px;
    color: var(--dim);
    font-size: 0.9375rem;
    font-weight: 400;
    line-height: 1.4;
  }

  .line.current .romaji {
    color: var(--muted);
  }

  /* A line's English is a sentence of its own, so it reads like a subtitle: a little smaller than the lyrics. */
  .english {
    display: block;
    margin-bottom: 4px;
    color: var(--dim);
    font-size: 0.9375rem;
    font-weight: 400;
    line-height: 1.4;
  }

  .line.current .english {
    color: var(--muted);
  }

  /* The English sweeps like the lyrics, from the highlight colour, but what's still to be sung keeps the English's own
     quieter colour, so it never outshines the Japanese. */
  .english-sweep {
    --sweep-rest: var(--muted);
  }

  .english.literal {
    font-size: 0.8125rem;
  }

  /* Over the lyrics, so turning English on always shows what happens next. */
  .english-banner {
    display: flex;
    flex-direction: column;
    gap: 10px;
    margin: 8px 0 4px;
    padding: 14px 16px;
    border-radius: 16px;
    background: var(--surface);
    font-size: 0.9375rem;
  }

  .english-banner p {
    margin: 0;
  }

  .english-banner.failed p {
    color: var(--danger);
  }

  .english-banner .button {
    flex: none;
  }

  .english-note .link {
    min-height: var(--tap);
    padding: 0;
    border: 0;
    background: none;
    color: var(--link);
    font: inherit;
    text-decoration: underline;
  }

  /* With Words on, each line is a soft card, so it's clear where one line and its English end and the next begin.
     The current line's card is brighter. */
  .words .card {
    margin: 4px 0;
    padding: 10px 6px;
    background: color-mix(in srgb, var(--surface) 55%, transparent);
  }

  .words .card.current {
    background: var(--surface);
    box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--link) 45%, transparent);
  }

  /* The words of the current line. Each is a real button, at least 44px each way, marked with an amber underline so
     it reads as tappable without hover. */
  .word {
    display: inline-block;
    min-width: var(--tap);
    min-height: var(--tap);
    margin: 0 1px;
    padding: 0 2px;
    border: 0;
    border-radius: 8px;
    background: transparent;
    color: inherit;
    font: inherit;
    line-height: inherit;
    text-decoration: underline dotted var(--link);
    text-decoration-thickness: 2px;
    text-underline-offset: 6px;
  }

  .word:hover {
    background: var(--surface);
  }

  /* The word the desktop's word pane shows. */
  .word[aria-current="true"] {
    outline: 2px solid var(--accent);
    outline-offset: -2px;
  }

  /* A skeleton has the current line's shape, but nothing in it to tap. */
  .placeholder .word,
  .placeholder :global(.word .ja) {
    text-decoration: none;
  }

  .placeholder :global(.current.card) {
    box-shadow: none;
    outline: none;
    border-color: transparent;
  }

  @media (prefers-reduced-motion: reduce) {
    .line {
      transition: none;
    }
  }

  @media (min-width: 640px) {
    .line {
      font-size: 1.25rem;
    }

    .line.current {
      font-size: 1.75rem;
    }
  }

  .not-japanese {
    margin: 0 0 12px;
    padding: 12px 14px;
    border-radius: 12px;
    background: var(--surface);
    color: var(--muted);
    font-size: 0.875rem;
  }
</style>
