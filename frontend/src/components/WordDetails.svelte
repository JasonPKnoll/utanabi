<script lang="ts">
  import ChevronLeftIcon from "@lucide/svelte/icons/chevron-left";
  import PenLineIcon from "@lucide/svelte/icons/pen-line";
  import type { Snippet } from "svelte";
  import type { GrammarLink, Spelling } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/lookup";
  import type { Meanings, RubyPart, Word } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import { toAppError, type AppError } from "../lib/errors";
  import { meaningsCache } from "../lib/meaningsCache";
  import { reading } from "../lib/reading.svelte";
  import { inLatin } from "../lib/readingAids";
  import { grammarPointHref } from "../lib/route";
  import { hasMeanings, lemmaLine, splitMeanings } from "../lib/words";
  import GrammarExplanation from "./GrammarExplanation.svelte";
  import SungReading from "./SungReading.svelte";

  // A word of a song, all there is to say about it: the word large with its furigana, its dictionary form, reading, and
  // romaji, how it's sung when the lyrics read it their own way, its grammar, its meanings (the one in this song first),
  // and how it's conjugated. Each grammar point's title opens its page in the grammar guide. The phone shows it in the word sheet (WordSheet), the desktop in the song's word pane.
  // onsung sets how the word is sung, when that isn't how it's written; without it, only the word shows. actions are
  // the header's own buttons after Edit, such as the sheet's Close. used names where the word's own meaning is from:
  // "In this song", or on Learn › Words, "In your songs". A word's page in the dictionary (DictionaryEntry) gives its
  // meanings, already read, and what else it has: its kanji spellings and kana readings, and the grammar points it
  // stands for (に the particle), each a link to the guide.
  let {
    word,
    ruby,
    headingId,
    onsung,
    actions,
    used = "In this song",
    given,
    spellings = [],
    readings = [],
    points = [],
  }: {
    word: Word;
    ruby: RubyPart[];
    headingId: string;
    onsung?: (reading: string) => Promise<void>;
    actions?: Snippet;
    used?: string;
    given?: Meanings;
    spellings?: readonly Spelling[];
    readings?: readonly Spelling[];
    points?: readonly GrammarLink[];
  } = $props();

  // Kana spellings that aren't already a kanji spelling's reading, so each shows once.
  const ownReadings = $derived(readings.filter((r) => !spellings.some((s) => (s.readings ?? []).includes(r.text))));
  // More ways to write it than the heading shows: another kanji spelling, or another reading.
  const otherForms = $derived(
    spellings.length > 1 ||
      ownReadings.length > (spellings.length > 0 ? 0 : 1) ||
      spellings.some((s) => (s.readings ?? []).length > 1),
  );

  let looked = $state<Meanings | null>(null);
  // The meanings given, or else the ones looked up.
  const meanings = $derived(given ?? looked);
  let failure = $state<AppError | null>(null);

  // The word, or how you've changed it: its sung reading, for a word the lyrics read their own way. Edit opens it.
  let editing = $state(false);
  let editable = $derived(onsung !== undefined && (word.kind === "content" || word.kind === "expression"));
  let split = $derived(meanings ? splitMeanings(meanings.senses ?? [], word, meanings.entryId) : null);
  let steps = $derived(word.steps ?? []);

  $effect(() => {
    if (given || !hasMeanings(word)) {
      return;
    }
    failure = null;
    // Usually the song's meanings are already here, so the sheet opens with them and nothing to wait for. A local, so
    // the effect doesn't read the state it sets.
    const hit = meaningsCache.cached(word);
    looked = hit ?? null;
    if (hit) {
      return;
    }
    meaningsCache
      .lookup(word)
      .then((found) => (looked = found))
      .catch((err: unknown) => (failure = toAppError(err)));
  });
  // How romaji writes a long vowel, as chosen in your reading settings.
  const macrons = $derived(reading.value.romajiStyle === "macrons");
</script>

{#snippet formNotes(s: Spelling)}
  {@const notes = [...(s.common ? ["Common"] : []), ...(s.notes ?? [])]}
  {#if notes.length > 0}<span class="form-notes">{notes.join(" · ")}</span>{/if}
{/snippet}

<header>
  {#if editing}
    <button type="button" class="icon-button back" aria-label="Back to the word" onclick={() => (editing = false)}>
      <ChevronLeftIcon size={22} />
    </button>
  {/if}
  <!-- prettier-ignore -->
  <h2 id={headingId} lang="ja">{#each ruby as part, i (i)}{#if part.reading}<ruby>{part.text}<rt>{part.reading}</rt></ruby>{:else}{part.text}{/if}{/each}</h2>
  {#if editable && !editing}
    <button type="button" class="icon-button" aria-label="Edit this word" onclick={() => (editing = true)}>
      <PenLineIcon size={20} />
    </button>
  {/if}
  {@render actions?.()}
</header>
{#if editing && onsung}
  <p class="lemma">Edit how this word is sung, when the lyrics read it their own way.</p>
  <SungReading {word} onsave={onsung} open oncancel={() => (editing = false)} />
{:else}
  <p class="lemma"><span lang="ja">{lemmaLine(word, macrons)}</span></p>
  {#if word.sung}
    <p class="sung-note">
      Sung as <span lang="ja">{word.sung}</span> · {inLatin(word.sungRomaji, word.sungRomajiMacrons, macrons)}
    </p>
  {/if}

  {#if word.form}
    <p class="form" lang="ja">{word.form}</p>
  {/if}

  {#if word.grammar}
    <section>
      <h3>
        <a class="guide" href={grammarPointHref(word.grammar.id)} title="Open it in the grammar guide"
          >{word.grammar.title}</a
        >
        <span class="pattern" lang="ja">{word.grammar.pattern}</span>
      </h3>
      <p>{word.grammar.meaning}</p>
      <GrammarExplanation explanation={word.grammar.explanation} />
    </section>
  {/if}

  {#if points.length > 0}
    <section>
      <h3>Grammar</h3>
      <ul class="steps">
        {#each points as point (point.id)}
          <li>
            <a class="step-title guide" href={grammarPointHref(point.id)} title="Open it in the grammar guide"
              >{point.title} <span class="pattern" lang="ja">{point.pattern}</span></a
            >
            <span class="muted">{point.meaning}</span>
          </li>
        {/each}
      </ul>
    </section>
  {/if}

  {#if hasMeanings(word)}
    <section aria-live="polite">
      {#if failure}
        <p class="alert" role="alert">{failure.message}</p>
      {:else if meanings === null}
        <p class="muted">Looking it up…</p>
      {:else if !meanings.installed}
        <p class="note">Meanings aren't installed</p>
        <p class="muted">Install the dictionary to see what this word means.</p>
      {:else if split && (split.used || split.others.length > 0)}
        {#if split.used}
          <h3>{used}</h3>
          <div class="meaning used">
            <p class="glosses">{(split.used.glosses ?? []).join("; ")}</p>
            <p class="tags">{[...(split.used.partsOfSpeech ?? []), ...(split.used.notes ?? [])].join(" · ")}</p>
          </div>
        {/if}
        {#if split.others.length > 0}
          <h3>{split.used ? "Other meanings" : "Meanings"}</h3>
          <ol class="meanings">
            {#each split.others as sense (sense.index)}
              <li class="meaning">
                <p class="glosses">{(sense.glosses ?? []).join("; ")}</p>
                <p class="tags">{[...(sense.partsOfSpeech ?? []), ...(sense.notes ?? [])].join(" · ")}</p>
              </li>
            {/each}
          </ol>
        {/if}
      {:else}
        <p class="muted">This word isn't in the dictionary.</p>
      {/if}
    </section>
  {:else if !word.grammar}
    <p class="muted">A grammar word that joins the words around it.</p>
  {/if}

  {#if otherForms}
    <section>
      <h3>Spellings and readings</h3>
      <ul class="forms">
        {#each spellings as s (s.text)}
          <li>
            <span class="form-text" lang="ja">{s.text}</span>
            <span lang="ja">{(s.readings ?? []).join("、")}</span>
            {@render formNotes(s)}
          </li>
        {/each}
        {#each ownReadings as s (s.text)}
          <li>
            <span class="form-text" lang="ja">{s.text}</span>
            {@render formNotes(s)}
          </li>
        {/each}
      </ul>
    </section>
  {/if}

  {#if steps.length > 0}
    <section>
      <h3>How it's conjugated</h3>
      <ol class="steps">
        {#each steps as step, i (i)}
          <li>
            <a class="step-title guide" href={grammarPointHref(step.id)} title="Open it in the grammar guide"
              >{step.title} <span class="pattern" lang="ja">{step.pattern}</span></a
            >
            <span class="muted">{step.meaning}</span>
          </li>
        {/each}
      </ol>
    </section>
  {/if}
{/if}

<style>
  header {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    padding-top: 12px;
  }

  h2 {
    flex: 1;
    min-width: 0;
    margin: 0;
    font-size: 2rem;
    font-weight: 700;
    line-height: 2.1;
    overflow-wrap: anywhere;
  }

  h2 rt {
    font-size: max(0.45em, 12px);
    font-weight: 400;
    color: var(--muted);
  }

  .lemma {
    margin: 0 0 12px;
    color: var(--muted);
  }

  .back {
    margin-left: -10px;
    align-self: center;
  }

  .sung-note {
    margin: -6px 0 12px;
    color: var(--link);
    font-size: 0.9375rem;
  }

  .form {
    margin: 0 0 16px;
  }

  section {
    margin-top: 16px;
  }

  h3 {
    margin: 0 0 8px;
    font-size: 0.8rem;
    font-weight: 600;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--muted);
  }

  .pattern {
    text-transform: none;
    letter-spacing: 0;
    font-weight: 400;
  }

  section p {
    margin: 0 0 8px;
  }

  .note {
    font-weight: 700;
  }

  /* A grammar point's title, a link to its page in the grammar guide. */
  .guide {
    color: var(--link);
    text-decoration: none;
  }

  .guide:hover {
    color: var(--link-strong);
    text-decoration: underline;
  }

  .meanings,
  .steps {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .meaning {
    padding: 10px 0;
    border-top: 1px solid var(--border);
  }

  .meaning.used {
    padding: 12px 14px;
    margin-bottom: 16px;
    border: 1px solid var(--link);
    border-radius: 12px;
  }

  .glosses {
    margin: 0;
    font-weight: 600;
  }

  .tags {
    margin: 4px 0 0;
    font-size: 0.9rem;
    color: var(--muted);
  }

  .steps li {
    display: flex;
    flex-direction: column;
    padding: 8px 0;
    border-top: 1px solid var(--border);
  }

  .step-title {
    font-weight: 600;
  }

  .forms {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .forms li {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    column-gap: var(--space-3);
    padding: var(--space-2) 0;
    border-top: 1px solid var(--border);
  }

  .form-text {
    font-size: 1.125rem;
    font-weight: 600;
  }

  .form-notes {
    flex-basis: 100%;
    color: var(--muted);
    font-size: 0.9rem;
  }
</style>
