<script lang="ts">
  import { toHiragana } from "wanakana";

  import type { Card } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
  import { meaningIsRight, readingIsRight, typedReading } from "../lib/answers";
  import { loadQuizFurigana, saveQuizFurigana } from "../lib/quizFurigana";
  import { lineParts, questionsOf, rubyAround, type Question, type RubyPart } from "../lib/studyList";

  // One word card, asked the way WaniKani asks: the word, then its reading typed in kana, then its meaning typed in
  // English. The card is right when every question on it is; onanswer saves that, and the next card comes in its
  // place. The one answer field stays focused from card to card, so a phone's keyboard stays up: iOS only raises it
  // again for a focus inside a tap. ruby is the furigana of the card's line, when the song's lines are at hand: with it,
  // a switch on the card shows furigana over the line, though not over the word until its reading has been asked.
  let {
    card,
    goal,
    onanswer,
    nextLabel = "Next card",
    ruby = null,
    turn = 0,
  }: {
    card: Card;
    goal: number;
    onanswer: (right: boolean) => Promise<void>;
    nextLabel?: string;
    ruby?: RubyPart[] | null;
    // Counts the cards asked, so the same card asked again, the last one left in play, starts afresh.
    turn?: number;
  } = $props();

  let question = $state<Question>("reading");
  let answer = $state("");
  // Each question's result on the card. checked: the current question has been answered. done: every question has,
  // and the back of the card shows.
  let marks = $state<Partial<Record<Question, boolean>>>({});
  let checked = $state(false);
  let done = $state(false);
  let saving = $state(false);
  let input: HTMLInputElement | undefined = $state();
  let shown = "";
  // A learned card asked again is a review: one right answer keeps it learned, a wrong one sends it back to learning.
  let reviewing = $state(false);

  let allRight = $derived(Object.values(marks).every(Boolean));
  let streakAfter = $derived(allRight ? card.progress.streak + 1 : 0);
  let current = $derived(question === "reading" ? marks.reading : marks.meaning);
  let parts = $derived(lineParts(card));
  let furigana = $state(loadQuizFurigana());
  let pieces = $derived(
    furigana && ruby && ruby.length > 0 ? rubyAround(ruby, card.wordStart, Array.from(card.wordText).length) : null,
  );
  // The word's own furigana would give its reading away, so it waits until the reading has been answered.
  let wordReadingShown = $derived(!questionsOf(card).includes("reading") || marks.reading !== undefined || done);

  // A new card starts from its first question.
  $effect(() => {
    if (`${card.id}:${turn}` !== shown) {
      shown = `${card.id}:${turn}`;
      reviewing = card.progress.learned;
      question = questionsOf(card)[0] ?? "meaning";
      marks = {};
      answer = "";
      checked = false;
      done = false;
    }
    input?.focus();
  });

  function type(event: Event & { currentTarget: HTMLInputElement }) {
    if (checked || done) {
      // An answer is showing: typing changes nothing, and Enter goes on.
      event.currentTarget.value = answer;
      return;
    }
    const value = event.currentTarget.value;
    // WanaKana's kana input: romaji turns into hiragana as it's typed, and a lone n waits for the next letter.
    answer = question === "reading" ? toHiragana(value, { IMEMode: true }) : value;
  }

  function submit(event: SubmitEvent) {
    event.preventDefault();
    if (saving) {
      return;
    }
    if (done) {
      void next();
      return;
    }
    if (checked) {
      nextQuestion();
      return;
    }
    if (answer.trim() === "") {
      return;
    }
    if (question === "reading") {
      answer = typedReading(answer);
      marks.reading = readingIsRight(answer, card.readings ?? []);
    } else {
      marks.meaning = meaningIsRight(answer, card.meanings ?? []);
    }
    checked = true;
    if (current) {
      nextQuestion();
    }
  }

  function nextQuestion() {
    const asked = questionsOf(card);
    const following = asked[asked.indexOf(question) + 1];
    if (following) {
      question = following;
      answer = "";
      checked = false;
    } else {
      done = true;
    }
  }

  function switchFurigana() {
    furigana = !furigana;
    saveQuizFurigana(furigana);
    // Inside the tap, so a phone's keyboard comes back up.
    input?.focus();
  }

  // For a typo or an answer the check didn't know: counts the current question as right.
  function countAsRight() {
    marks[question] = true;
  }

  async function next() {
    saving = true;
    try {
      await onanswer(allRight);
    } finally {
      saving = false;
    }
  }
</script>

{#snippet rubyText(list: RubyPart[], readings: boolean)}
  {#each list as piece, i (i)}{#if piece.reading && readings}<ruby>{piece.text}<rt>{piece.reading}</rt></ruby
      >{:else}{piece.text}{/if}{/each}
{/snippet}

<section class="card" aria-live="polite">
  {#if card.line && ruby && ruby.length > 0}
    <button
      type="button"
      class="furigana"
      aria-pressed={furigana}
      aria-label="Furigana over the line"
      lang="ja"
      onclick={switchFurigana}>ふりがな</button
    >
  {/if}
  <p class="word" lang="ja">{card.label}</p>
  {#if card.line}
    {#if pieces}
      <p class="line ruby" lang="ja">
        {@render rubyText(pieces[0], true)}<mark>{@render rubyText(pieces[1], wordReadingShown)}</mark
        >{@render rubyText(pieces[2], true)}
      </p>
    {:else}
      <p class="line" lang="ja">{parts[0]}<mark>{parts[1]}</mark>{parts[2]}</p>
    {/if}
  {/if}

  {#if done}
    <div class="back">
      <p class="reading" lang="ja">{card.reading}</p>
      <p class="meaning">{card.meaning}</p>
      <p class="verdict" class:right={allRight} class:wrong={!allRight}>
        {#if reviewing}
          {allRight ? "Right · reviewed, it comes back later" : "Wrong · back to learning"}
        {:else}
          {allRight ? "Right" : "Wrong"} · {Math.min(streakAfter, goal)} of {goal} in a row{streakAfter >= goal
            ? ", learned"
            : ""}
        {/if}
      </p>
      <div class="dots" aria-hidden="true">
        {#each Array.from({ length: goal }, (_, i) => i) as i (i)}
          <span class:on={i < streakAfter}></span>
        {/each}
      </div>
    </div>
  {/if}
</section>

<form class="answer" onsubmit={submit}>
  <label class="ask" class:meaning={question === "meaning" || done} for="answer">
    {#if done}
      {allRight ? "Right" : "Not this time"}
      <span>press Enter or tap {nextLabel}</span>
    {:else}
      {question === "reading" ? "Reading" : "Meaning"}
      <span>{question === "reading" ? "type it in kana or romaji" : "in English"}</span>
    {/if}
  </label>
  <div class="field" class:right={(checked && current) || (done && allRight)} class:wrong={checked && !current}>
    <input
      id="answer"
      bind:this={input}
      value={answer}
      oninput={type}
      lang={question === "reading" ? "ja" : "en"}
      autocomplete="off"
      autocapitalize="off"
      spellcheck="false"
      enterkeyhint={checked || done ? "next" : "go"}
      placeholder={question === "reading" ? "かな" : "meaning"}
    />
    <button type="submit" class="go" disabled={saving} aria-label={done ? nextLabel : checked ? "Go on" : "Check"}>
      <svg
        width="22"
        height="22"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="2.5"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"><line x1="5" y1="12" x2="19" y2="12" /><polyline points="12 5 19 12 12 19" /></svg
      >
    </button>
  </div>
  {#if checked && !current && !done}
    <div class="feedback" role="status">
      <p>
        The answer is
        <strong lang={question === "reading" ? "ja" : "en"}
          >{question === "reading"
            ? (card.readings ?? []).join("、")
            : (card.meanings ?? []).slice(0, 3).join(", ")}</strong
        >
      </p>
      <button type="button" class="link" onclick={countAsRight}>I was right</button>
    </div>
  {/if}
  {#if done}
    <button type="submit" class="button primary next" disabled={saving}>
      {saving ? "Saving…" : nextLabel}
    </button>
  {/if}
</form>

<style>
  .card {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    padding: 28px 16px 24px;
    border-radius: 20px;
    background: var(--surface);
    text-align: center;
  }

  .word {
    margin: 0;
    font-size: 2.75rem;
    font-weight: 750;
    line-height: 1.2;
    overflow-wrap: anywhere;
  }

  .line {
    margin: 0;
    color: var(--muted);
    font-size: 1rem;
  }

  .card:has(.furigana) {
    padding-top: 48px;
  }

  .line.ruby {
    line-height: 2.2;
  }

  .furigana {
    position: absolute;
    top: 4px;
    right: 4px;
    min-width: var(--tap);
    min-height: var(--tap);
    padding: 0 10px;
    border: 0;
    border-radius: 14px;
    background: transparent;
    color: var(--dim);
    font-size: 0.75rem;
    font-weight: 650;
    cursor: pointer;
  }

  .furigana[aria-pressed="true"] {
    color: var(--link);
  }

  mark {
    background: transparent;
    color: var(--fg);
    font-weight: 700;
    text-decoration: underline dotted var(--link);
    text-decoration-thickness: 2px;
    text-underline-offset: 5px;
  }

  .back {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 4px;
    margin-top: 12px;
    padding-top: 16px;
    border-top: 1px solid var(--surface-strong);
    width: 100%;
  }

  .back p {
    margin: 0;
  }

  .reading {
    font-size: 1.375rem;
    font-weight: 650;
  }

  .meaning {
    color: var(--muted);
  }

  .verdict {
    margin-top: 8px !important;
    font-weight: 650;
  }

  .verdict.right {
    color: var(--success);
  }

  .verdict.wrong {
    color: var(--danger);
  }

  .dots {
    display: flex;
    gap: 6px;
    margin-top: 4px;
  }

  .dots span {
    width: 10px;
    height: 10px;
    border-radius: 50%;
    background: var(--surface-strong);
  }

  .dots span.on {
    background: var(--success);
  }

  .answer {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .ask {
    display: flex;
    align-items: baseline;
    gap: 8px;
    font-weight: 700;
    color: var(--link);
  }

  .ask.meaning {
    color: var(--fg);
  }

  .ask span {
    font-size: 0.8125rem;
    font-weight: 500;
    color: var(--muted);
  }

  .field {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 4px 4px 4px 16px;
    border: 2px solid var(--surface-strong);
    border-radius: 16px;
    background: var(--surface);
  }

  .field:focus-within {
    border-color: var(--link);
  }

  .field.right {
    border-color: var(--success);
  }

  .field.wrong {
    border-color: var(--danger);
  }

  input {
    flex: 1;
    min-width: 0;
    min-height: 48px;
    border: 0;
    background: transparent;
    color: var(--fg);
    font-size: 1.25rem;
    outline: none;
  }

  input::placeholder {
    color: var(--dim);
  }

  .go {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 48px;
    height: 48px;
    border: 0;
    border-radius: 12px;
    background: var(--accent);
    color: var(--on-accent);
    cursor: pointer;
  }

  .feedback {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 4px 12px;
    color: var(--danger);
  }

  .feedback p {
    margin: 0;
  }

  .feedback strong {
    color: var(--fg);
  }

  .link {
    min-height: var(--tap);
    padding: 0 4px;
    border: 0;
    background: transparent;
    color: var(--link);
    font-weight: 600;
    text-decoration: underline;
    cursor: pointer;
  }

  .next {
    flex: none;
  }
</style>
