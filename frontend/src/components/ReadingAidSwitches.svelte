<script lang="ts">
  import {
    romajiChoices,
    romajiOf,
    scriptOf,
    scripts,
    withRomaji,
    withScript,
    type ReadingAids,
  } from "../lib/readingAids";

  // The reading aids: in the song's Display sheet, and in Settings, the same choice in both places, remembered on this
  // device. How the Japanese is written comes first, as one choice of three (a segmented control of radio buttons,
  // so exactly one is always chosen): kanji, furigana, or kana. Romaji comes last, also one of three: off, with long
  // vowels marked (tōkyō), or spelled kana by kana (toukyou). The rest are on/off switches. The group's background
  // is --group-bg, so it can sit on a sheet or a page. onchange gets the aids as they are after the change.
  let { aids, onchange }: { aids: ReadingAids; onchange: (aids: ReadingAids) => void } = $props();

  const name = $props.id();
  let script = $derived(scriptOf(aids));
  let scriptHint = $derived(scripts.find((s) => s.value === script)?.hint ?? "");

  let romaji = $derived(romajiOf(aids));
  let romajiHint = $derived(romajiChoices.find((c) => c.value === romaji)?.hint ?? "");

  const options: { aid: "words" | "english"; label: string; hint: string }[] = [
    { aid: "words", label: "Words", hint: "English under each word" },
    { aid: "english", label: "English", hint: "Each line as a sentence, machine translated" },
  ];
</script>

<ul class="group">
  <li>
    <fieldset class="script" aria-describedby={`${name}-hint`}>
      <!-- The legend names the group for screen readers. It's hidden, because browsers lay a legend out their own
           way (iOS Safari put it hard against the card's top edge); the label shown is plain text like the rows'. -->
      <legend class="visually-hidden">Reading</legend>
      <span class="label" aria-hidden="true">Reading</span>
      <span class="hint" id={`${name}-hint`}>{scriptHint}</span>
      <span class="segments">
        {#each scripts as option (option.value)}
          <label class="segment" class:chosen={script === option.value}>
            <input
              type="radio"
              {name}
              value={option.value}
              checked={script === option.value}
              onchange={() => onchange(withScript(aids, option.value))}
            />
            {option.label}
          </label>
        {/each}
      </span>
    </fieldset>
  </li>
  {#each options as option (option.aid)}
    <li>
      <button
        type="button"
        class="row"
        role="switch"
        aria-checked={aids[option.aid]}
        aria-labelledby={`aid-${option.aid}`}
        aria-describedby={`aid-${option.aid}-hint`}
        onclick={() => onchange({ ...aids, [option.aid]: !aids[option.aid] })}
      >
        <span class="text">
          <span class="label" id={`aid-${option.aid}`}>{option.label}</span>
          <span class="hint" id={`aid-${option.aid}-hint`}>{option.hint}</span>
        </span>
        <span class="switch" aria-hidden="true"><span class="knob"></span></span>
      </button>
    </li>
  {/each}
  <!-- Romaji comes last: it's the furthest from the Japanese, the one to turn off first. -->
  <li>
    <fieldset class="script" aria-describedby={`${name}-romaji-hint`}>
      <legend class="visually-hidden">Romaji</legend>
      <span class="label" aria-hidden="true">Romaji</span>
      <span class="hint" id={`${name}-romaji-hint`}>{romajiHint}</span>
      <span class="segments">
        {#each romajiChoices as choice (choice.value)}
          <label class="segment" class:chosen={romaji === choice.value}>
            <input
              type="radio"
              name={`${name}-romaji`}
              value={choice.value}
              checked={romaji === choice.value}
              onchange={() => onchange(withRomaji(aids, choice.value))}
            />
            <span lang={choice.value === "off" ? undefined : "ja-Latn"}>{choice.label}</span>
          </label>
        {/each}
      </span>
    </fieldset>
  </li>
</ul>

<style>
  .group {
    margin: 0;
    padding: 0;
    list-style: none;
    border-radius: 16px;
    background: var(--group-bg, var(--bg));
    overflow: hidden;
  }

  .group li + li {
    border-top: 1px solid var(--surface-strong);
  }

  .row {
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    min-height: 60px;
    padding: 8px 16px;
    border: 0;
    background: transparent;
    color: var(--fg);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }

  /* How the Japanese is written: its label and hint, then three segments under them, each at least 44px. */
  /* The same padding as a switch row, so its label and hint line up with theirs. */
  .script {
    display: flex;
    flex-direction: column;
    margin: 0;
    padding: 9px 16px 14px;
    border: 0;
    min-width: 0;
  }

  .segments {
    display: flex;
    gap: 4px;
    margin-top: 10px;
    padding: 4px;
    border-radius: 14px;
    background: var(--surface-strong);
  }

  .segment {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    min-height: var(--tap);
    border-radius: 10px;
    color: var(--muted);
    font-weight: 600;
    cursor: pointer;
  }

  .segment.chosen {
    background: var(--accent);
    color: var(--on-accent);
  }

  /* The radios are hidden but still focusable; their labels show the focus ring. */
  .segment input {
    position: absolute;
    opacity: 0;
    width: 1px;
    height: 1px;
  }

  .segment:has(input:focus-visible) {
    outline: 3px solid var(--link);
    outline-offset: 2px;
  }

  .text {
    flex: 1;
    display: flex;
    flex-direction: column;
  }

  .label {
    font-weight: 600;
  }

  .hint {
    font-size: 0.8125rem;
    color: var(--muted);
  }

  /* An on/off switch drawn from the button's aria-checked, so its look always matches what screen readers hear. */
  .switch {
    flex: none;
    position: relative;
    width: 46px;
    height: 28px;
    border-radius: 14px;
    background: var(--surface-strong);
    transition: background 0.15s;
  }

  .knob {
    position: absolute;
    top: 3px;
    left: 3px;
    width: 22px;
    height: 22px;
    border-radius: 50%;
    background: var(--fg);
    transition: transform 0.15s;
  }

  .row[aria-checked="true"] .switch {
    background: var(--accent);
  }

  .row[aria-checked="true"] .knob {
    transform: translateX(18px);
    background: var(--on-accent);
  }

  @media (prefers-reduced-motion: reduce) {
    .switch,
    .knob {
      transition: none;
    }
  }
</style>
