<script lang="ts">
  import { inLatin, loadReadingAids } from "../lib/readingAids";
  import { dismissToast, toast, toastError } from "../lib/toasts.svelte";
  import { Feature, hasFeature } from "../lib/account.svelte";
  import { linesPin, pinOfLines } from "../lib/pins";
  import { SvelteMap } from "svelte/reactivity";

  import {
    Service as Songs,
    type Line,
    type RubyPart,
    type Song,
    type Word,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import {
    Service as Study,
    type Card,
    type Path,
    type Phrase,
    type Step,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
  import Interlinear from "../components/Interlinear.svelte";
  import WordCard from "../components/WordCard.svelte";
  import WordSheet from "../components/WordSheet.svelte";
  import { toAppError, type AppError } from "../lib/errors";
  import { aboutHref, pinnedHref, songHref } from "../lib/route";
  import { afterAnswer, front, sessionCount, sessionOf, type Session } from "../lib/studyQueue";

  // A song learned a line at a time, chorus first. Each step is one line (or a short one with the next): read it with
  // its furigana and meanings, quiz the words first met in it, then recall what the whole line means.
  let { songId }: { songId: number } = $props();

  type Stage = "read" | "words" | "line" | "done";

  let song = $state<Song | null>(null);
  let path = $state<Path | null>(null);
  const cards = new SvelteMap<number, Card>();
  let failure = $state<AppError | null>(null);

  // The step open, by index into path.steps, and where in it; null shows the song's parts.
  let at = $state<number | null>(null);
  let stage = $state<Stage>("read");
  // The step's words in the quiz: three in play at a time, each until it's right, the next coming in as one is.
  let quiz = $state<Session>(sessionOf([]));
  let turn = $state(0);
  let shown = $state(false);
  let saving = $state(false);
  let lastRight = $state(false);
  let open = $state<{ word: Word; ruby: RubyPart[] } | null>(null);

  let goal = $derived(path?.goal ?? 3);
  let steps = $derived(path?.steps ?? []);
  let learnedSteps = $derived(steps.filter((s) => s.learned).length);
  let step = $derived(at === null ? undefined : steps[at]);
  let lines = $derived(step ? linesOf(step) : []);
  let part = $derived(at === null ? undefined : path?.parts?.find((p) => (p.steps ?? []).includes(at ?? -1)));
  let wordCard = $derived(front(quiz) === undefined ? undefined : cards.get(front(quiz) ?? 0));
  let newWords = $derived((step?.words ?? []).map((id) => cards.get(id)).filter((c): c is Card => c !== undefined));
  let resume = $derived(
    Math.max(
      0,
      steps.findIndex((s) => !s.learned),
    ),
  );

  $effect(() => {
    void load();
  });

  async function load() {
    try {
      // The song first: reading it works out its parts, which the path is made from.
      song = await Songs.Get(songId);
      path = await Study.Path(songId);
      const deck = await Study.Deck(songId);
      for (const c of deck.cards ?? []) {
        cards.set(c.id, c);
      }
    } catch (err: unknown) {
      failure = toAppError(err);
    }
  }

  // Lines you pin here are kept to practise on the Pinned screen. Pinned lines are still being made: only the beta
  // sees them.
  const canPin = hasFeature(Feature.Pins);
  let pins = $state<Phrase[]>([]);
  let pinning = $state(false);
  // The last pin toast, so pinning and unpinning replace each other's instead of stacking up.
  let pinToast = 0;
  let pinHere = $derived(step ? pinOfLines(pins, songId, lines) : undefined);
  $effect(() => {
    if (canPin) {
      Study.SongPinned(songId)
        .then((list) => (pins = list ?? []))
        .catch(() => (pins = []));
    }
  });

  async function togglePin() {
    const req = linesPin(songId, lines);
    if (!req || pinning) {
      return;
    }
    pinning = true;
    try {
      const was = pinHere;
      if (was) {
        await Study.Unpin(was.id);
        pins = pins.filter((p) => p.id !== was.id);
        dismissToast(pinToast);
        pinToast = toast.success("Unpinned");
      } else {
        const pinned = await Study.Pin(req);
        pins = [pinned, ...pins.filter((p) => p.id !== pinned.id)];
        dismissToast(pinToast);
        pinToast = toast.success("Line pinned", { label: "See all", href: pinnedHref });
      }
    } catch (err: unknown) {
      toastError(err);
    } finally {
      pinning = false;
    }
  }

  function linesOf(s: Step): Line[] {
    const all = song?.lines ?? [];
    return (s.lines ?? []).map((pos) => all.find((l) => l.position === pos)).filter((l): l is Line => !!l);
  }

  function begin(index: number) {
    at = index;
    stage = "read";
    shown = false;
    window.scrollTo({ top: 0 });
  }

  function toWords() {
    if (!step) {
      return;
    }
    quiz = sessionOf((step.words ?? []).filter((id) => cards.has(id) && !cards.get(id)?.progress.learned));
    stage = front(quiz) !== undefined ? "words" : "line";
  }

  async function answerWord(right: boolean) {
    const card = wordCard;
    if (!card) {
      return;
    }
    let progress;
    try {
      progress = await Study.Answer(card.id, right);
    } catch (err: unknown) {
      toastError(err);
      return;
    }
    cards.set(card.id, { ...card, progress });
    // A wrong word comes back; a right one is done for this step, and its streak grows on the next visit.
    quiz = afterAnswer(quiz, right, right);
    turn++;
    if (front(quiz) === undefined) {
      stage = "line";
      shown = false;
    }
  }

  async function answerLine(right: boolean) {
    if (at === null || !path || !step || saving) {
      return;
    }
    saving = true;
    try {
      const progress = await Study.Answer(step.cardId, right);
      const learned = progress.learned && (step.words ?? []).every((id) => cards.get(id)?.progress.learned ?? true);
      const updated = { ...step, progress, learned };
      path.steps = steps.map((s, i) => (i === at ? updated : s));
      path.parts = (path.parts ?? []).map((p) => ({
        ...p,
        learned: (p.steps ?? []).filter((i) => path?.steps?.[i]?.learned).length,
      }));
      lastRight = right;
      stage = "done";
    } catch (err: unknown) {
      toastError(err);
    } finally {
      saving = false;
    }
  }

  // The next step to learn after this one, or the first one not yet learned before it.
  function nextStep(): number | null {
    if (at === null) {
      return null;
    }
    const from = at;
    const after = steps.findIndex((s, i) => i > from && !s.learned);
    if (after >= 0) {
      return after;
    }
    const before = steps.findIndex((s) => !s.learned);
    return before >= 0 ? before : from + 1 < steps.length ? from + 1 : null;
  }

  function stepLabel(): string {
    if (!part || at === null) {
      return "Line";
    }
    const index = (part.steps ?? []).indexOf(at);
    return `${part.label} · line ${index + 1} of ${(part.steps ?? []).length}`;
  }
  // Romaji here is always shown, written with long vowels as chosen under Romaji in the Display sheet.
  const macrons = loadReadingAids().macrons;
</script>

{#snippet chevron()}
  <svg
    width="22"
    height="22"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"><polyline points="15 18 9 12 15 6" /></svg
  >
{/snippet}

<!-- Pin line: a toggle in the top bar while you're on a line, the same place through every stage of it. -->
{#snippet pinToggle()}
  {#if canPin}
    <button
      type="button"
      class="icon-button pin"
      aria-label="Pin this line"
      aria-pressed={pinHere !== undefined}
      disabled={pinning}
      onclick={togglePin}
    >
      <svg
        width="22"
        height="22"
        viewBox="0 0 24 24"
        fill={pinHere ? "currentColor" : "none"}
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"><path d="M9 3h6l-1 6 4 4H6l4-4z" /><line x1="12" y1="13" x2="12" y2="21" /></svg
      >
    </button>
  {/if}
{/snippet}

{#snippet ruby(l: Line)}
  <p class="ja" lang="ja">
    {#each l.ruby ?? [{ text: l.text, reading: "" }] as piece, i (i)}
      {#if piece.reading}<ruby>{piece.text}<rt>{piece.reading}</rt></ruby>{:else}{piece.text}{/if}
    {/each}
  </p>
{/snippet}

<div class="screen">
  <header class="topbar">
    {#if step}
      <button type="button" class="icon-button" aria-label="Back to the song's parts" onclick={() => (at = null)}>
        {@render chevron()}
      </button>
    {:else}
      <a class="icon-button" href={songHref(songId)} aria-label="Back to the song">{@render chevron()}</a>
    {/if}
    <div class="topbar-title">
      <h1>{step ? stepLabel() : "Learn line by line"}</h1>
      {#if path}<p>{path.title}</p>{:else if !failure}<p aria-hidden="true"><span class="ph">Song title</span></p>{/if}
    </div>
    {#if !step && steps.length > 0}
      <p class="count" aria-label="{learnedSteps} of {steps.length} lines learned">{learnedSteps}/{steps.length}</p>
    {:else if step}
      {@render pinToggle()}
    {/if}
  </header>

  {#if failure?.code === "not_found"}
    <main class="center"><p class="empty-title">This song isn't in your library</p></main>
  {:else if failure}
    <main class="center"><p class="alert" role="alert">{failure.message}</p></main>
  {:else if path === null}
    <main>
      <p class="visually-hidden" role="status">Loading the song's lines</p>
      <div class="skeleton-wait" aria-hidden="true" inert>
        {#each [5, 4] as n, p (p)}
          <section class="part">
            <h2><span class="ph">Chorus</span></h2>
            <ol class="steps">
              {#each Array.from({ length: n }, (_, i) => i) as i (i)}
                <li><span class="row"><span class="ph" lang="ja">歌詞の一行がここに入ります</span></span></li>
              {/each}
            </ol>
          </section>
        {/each}
      </div>
    </main>
  {:else if steps.length === 0}
    <main class="center">
      <p class="empty-title">No lines to learn</p>
      <a class="button" href={songHref(songId)}>Back to the song</a>
    </main>
  {:else if !step}
    <main>
      {#each path.parts ?? [] as p, pi (pi)}
        <section class="part">
          <h2>
            {p.label}
            <span class:done={p.learned === (p.steps ?? []).length}>{p.learned} of {(p.steps ?? []).length} lines</span>
          </h2>
          <ol class="steps">
            {#each p.steps ?? [] as si (si)}
              {@const s = steps[si]}
              {#if s}
                <li>
                  <button type="button" class="row" class:learned={s.learned} onclick={() => begin(si)}>
                    <span class="text" lang="ja">{s.text}</span>
                    {#if canPin && pinOfLines(pins, songId, linesOf(s))}
                      <svg
                        class="pinned"
                        width="16"
                        height="16"
                        viewBox="0 0 24 24"
                        fill="currentColor"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linejoin="round"
                        role="img"
                        aria-label="pinned"
                        ><path d="M9 3h6l-1 6 4 4H6l4-4z" /><line x1="12" y1="13" x2="12" y2="21" /></svg
                      >
                    {/if}
                    {#if s.learned}
                      <span class="check" aria-label="learned">✓</span>
                    {:else if s.progress.right + s.progress.wrong > 0}
                      <span class="streak">{s.progress.streak}/{goal}</span>
                    {/if}
                  </button>
                </li>
              {/if}
            {/each}
          </ol>
        </section>
      {/each}
    </main>
    <div class="actions">
      <button type="button" class="button primary" onclick={() => begin(resume)}>
        {learnedSteps === 0 ? "Start" : learnedSteps === steps.length ? "Go over it again" : "Continue"}
      </button>
    </div>
  {:else if stage === "read"}
    <main class="lesson">
      <p class="stage">Read the line</p>
      {#each lines as l (l.position)}
        <div class="line-box">
          <!-- Each word's romaji is under it, so the line's own romaji is only for a line without words. -->
          <Interlinear
            line={l}
            furigana={true}
            romaji={true}
            {macrons}
            onword={(word, r) => (open = { word, ruby: r })}
          />
          {#if l.romaji && !(l.words ?? []).some((w) => w.romaji)}<p class="romaji">
              {inLatin(l.romaji, l.romajiMacrons, macrons)}
            </p>{/if}
        </div>
      {/each}
      {#if newWords.length > 0}
        <section class="new">
          <h2>New words</h2>
          <ul>
            {#each newWords as c (c.id)}
              <li>
                <span class="label" lang="ja">{c.label}</span>
                {#if c.askReading}<span class="kana" lang="ja">{c.reading}</span>{/if}
                <span class="gloss">{c.meaning}</span>
              </li>
            {/each}
          </ul>
        </section>
      {/if}
      <p class="muted hint">Tap a word for its meanings and grammar.</p>
      <!-- JMdict's licence asks for a credit on each page that shows its meanings; the word sheet no longer has one. -->
      {#if newWords.length > 0}
        <p class="footnote">Definitions from JMdict · <a href={aboutHref}>Sources</a></p>
      {/if}
    </main>
    <div class="actions">
      <button type="button" class="button primary" onclick={toWords}>
        {newWords.some((c) => !c.progress.learned) ? "Quiz the words" : "Test the line"}
      </button>
    </div>
  {:else if stage === "words" && wordCard}
    <main class="lesson">
      <p class="stage">
        New words · {quiz.done} of {sessionCount(quiz)} right
      </p>
      <WordCard
        card={wordCard}
        ruby={song?.lines?.find((l) => l.position === wordCard.linePosition)?.ruby ?? null}
        {goal}
        {turn}
        onanswer={answerWord}
        nextLabel={quiz.playing.length > 1 || quiz.waiting.length > 0 ? "Next word" : "Go on"}
      />
    </main>
  {:else if stage === "line" || stage === "words"}
    <main class="lesson">
      <p class="stage">What does it mean?</p>
      <section class="card" aria-live="polite">
        {#each lines as l (l.position)}
          {@render ruby(l)}
        {/each}
        {#if shown}
          <div class="back">
            {#each lines as l (l.position)}
              {#if l.romaji}<p class="romaji">{inLatin(l.romaji, l.romajiMacrons, macrons)}</p>{/if}
              {#if l.gloss}<p class="meaning">{l.gloss}</p>{/if}
            {/each}
          </div>
        {/if}
      </section>
    </main>
    <div class="actions">
      {#if shown}
        <button type="button" class="button" disabled={saving} onclick={() => answerLine(false)}>Not yet</button>
        <button type="button" class="button primary" disabled={saving} onclick={() => answerLine(true)}>
          I knew it
        </button>
      {:else}
        <button type="button" class="button primary" onclick={() => (shown = true)}>Show the meaning</button>
      {/if}
    </div>
  {:else}
    {@const next = nextStep()}
    <main class="lesson">
      <section class="card" aria-live="polite">
        {#each lines as l (l.position)}
          {@render ruby(l)}
        {/each}
        <p class="verdict" class:right={lastRight} class:wrong={!lastRight}>
          {#if step.learned}
            Learned
          {:else if lastRight}
            {Math.min(step.progress.streak, goal)} of {goal} in a row
          {:else}
            Again next time
          {/if}
        </p>
        <div class="dots" aria-hidden="true">
          {#each Array.from({ length: goal }, (_, i) => i) as i (i)}
            <span class:on={i < step.progress.streak}></span>
          {/each}
        </div>
        {#if part}
          <p class="muted">{part.label}: {part.learned} of {(part.steps ?? []).length} lines learned</p>
        {/if}
      </section>
    </main>
    <div class="actions">
      <button type="button" class="button" onclick={() => (at = null)}>All parts</button>
      {#if next !== null}
        <button type="button" class="button primary" onclick={() => begin(next)}>Next line</button>
      {:else}
        <a class="button primary" href={songHref(songId)}>Back to the song</a>
      {/if}
    </div>
  {/if}

  {#if open}
    <WordSheet word={open.word} ruby={open.ruby} onclose={() => (open = null)} />
  {/if}
</div>

<style>
  main {
    display: flex;
    flex-direction: column;
    gap: 16px;
    padding: 8px 0;
  }

  .center {
    flex: 1;
    justify-content: center;
    align-items: center;
    text-align: center;
  }

  .count {
    margin: 0;
    padding: 0 8px;
    font-size: 0.875rem;
    font-weight: 650;
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  .hint {
    margin: 0;
    font-size: 0.9375rem;
  }

  .part h2 {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 12px;
    margin: 0 0 8px;
    font-size: 0.8125rem;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--link);
  }

  .part h2 span {
    font-size: 0.8125rem;
    font-weight: 600;
    letter-spacing: 0;
    text-transform: none;
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  .part h2 span.done {
    color: var(--success);
  }

  .steps {
    margin: 0;
    padding: 0;
    list-style: none;
    border-radius: 16px;
    background: var(--surface);
    overflow: hidden;
  }

  .steps li + li {
    border-top: 1px solid var(--surface-strong);
  }

  .row {
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    min-height: 52px;
    padding: 10px 16px;
    border: 0;
    background: transparent;
    color: var(--fg);
    font: inherit;
    font-size: 1.0625rem;
    text-align: left;
    cursor: pointer;
  }

  .row:hover {
    background: var(--surface-strong);
  }

  .row:focus-visible {
    outline-offset: -3px;
  }

  .row.learned .text {
    color: var(--muted);
  }

  .text {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }

  .check {
    color: var(--success);
    font-weight: 700;
  }

  .streak {
    font-size: 0.8125rem;
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  .lesson {
    flex: 1;
    padding-top: 8px;
  }

  /* Pinned, the pin is filled in the accent colour. */
  .pin[aria-pressed="true"] {
    color: var(--link);
  }

  .pin:disabled {
    opacity: 0.6;
  }

  .pinned {
    flex: none;
    color: var(--link);
  }

  .stage {
    margin: 0;
    font-size: 0.8125rem;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--muted);
  }

  .line-box {
    padding: 16px;
    border-radius: 20px;
    background: var(--surface);
  }

  .romaji {
    margin: 8px 0 0;
    color: var(--muted);
    font-size: 0.9375rem;
  }

  .new h2 {
    margin: 0 0 8px;
    font-size: 0.8125rem;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--muted);
  }

  .new ul {
    margin: 0;
    padding: 0;
    list-style: none;
    border-radius: 16px;
    background: var(--surface);
  }

  .new li {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 4px 10px;
    padding: 10px 16px;
  }

  .new li + li {
    border-top: 1px solid var(--surface-strong);
  }

  .label {
    font-size: 1.25rem;
    font-weight: 650;
  }

  .kana {
    color: var(--muted);
    font-size: 0.875rem;
  }

  .gloss {
    flex-basis: 100%;
    color: var(--muted);
    font-size: 0.9375rem;
  }

  .card {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    padding: 28px 16px 24px;
    border-radius: 20px;
    background: var(--surface);
    text-align: center;
  }

  .card p {
    margin: 0;
  }

  .ja {
    font-size: 1.375rem;
    font-weight: 650;
    line-height: 2.2;
    overflow-wrap: anywhere;
  }

  .back {
    display: flex;
    flex-direction: column;
    gap: 4px;
    width: 100%;
    margin-top: 8px;
    padding-top: 16px;
    border-top: 1px solid var(--surface-strong);
  }

  .meaning {
    font-size: 1.0625rem;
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
</style>
