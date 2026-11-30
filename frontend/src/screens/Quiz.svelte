<script lang="ts">
  import { toastError } from "../lib/toasts.svelte";
  import { Service as Songs, type Line } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import {
    Service as Study,
    type Card,
    type Deck,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
  import WordCard from "../components/WordCard.svelte";
  import { toAppError, type AppError } from "../lib/errors";
  import { studyHref } from "../lib/route";
  import { questionsOf } from "../lib/studyList";
  import { afterAnswer, front, reviewIn, sessionCount, startSession, type Session } from "../lib/studyQueue";

  // Flashcards for one song, asked the way WaniKani asks, until each is right enough times in a row to be learned. A
  // session is ten cards, three in play at a time; a new one comes in as one is learned. A learned card comes back
  // for review when it's due, first in the next session.
  let { songId }: { songId: number } = $props();

  let deck = $state<Deck | null>(null);
  let failure = $state<AppError | null>(null);
  let session = $state<Session>({ playing: [], waiting: [], done: 0 });
  let lines = $state<Line[]>([]);
  let turn = $state(0);

  let cards = $derived((deck?.cards ?? []).filter((c) => questionsOf(c).length > 0));
  let card = $derived(cards.find((c) => c.id === front(session)));
  let learned = $derived(cards.filter((c) => c.progress.learned).length);
  let inSession = $derived(sessionCount(session));
  // The cards a session would take: those not learned, and those due for review.
  let toStudy = $derived(cards.filter((c) => !c.progress.learned || c.progress.due).length);
  let nextReview = $derived(
    Math.min(...cards.filter((c) => c.progress.learned && c.progress.dueAt > 0).map((c) => c.progress.dueAt)),
  );
  let goal = $derived(deck?.goal ?? 3);

  $effect(() => {
    Study.Deck(songId)
      .then((d) => {
        deck = d;
        begin(false);
        return Songs.Get(songId).then(
          (song) => (lines = song.lines ?? []),
          // The song's lines only add furigana to the cards; without them the quiz goes on as it is.
          (err: unknown) => console.warn("quiz: no furigana for the lines", toAppError(err).code),
        );
      })
      .catch((err: unknown) => (failure = toAppError(err)));
  });

  function begin(all: boolean) {
    session = startSession(
      cards.map((c) => ({
        id: c.id,
        learned: c.progress.learned,
        due: c.progress.due,
        started: c.progress.right + c.progress.wrong > 0,
      })),
      { all },
    );
  }

  async function next(c: Card, right: boolean) {
    try {
      const progress = await Study.Answer(c.id, right);
      c.progress = progress;
      session = afterAnswer(session, right, progress.learned);
      turn++;
    } catch (err) {
      toastError(err);
    }
  }
</script>

<div class="screen">
  <header class="topbar">
    <a class="icon-button" href={studyHref(songId)} aria-label="Back to the word list">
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
    </a>
    <div class="topbar-title">
      <h1>Quiz</h1>
      {#if deck}<p>{deck.title}</p>{/if}
    </div>
    {#if cards.length > 0}
      <p class="count" aria-label="{learned} of {cards.length} words learned">{learned}/{cards.length}</p>
    {/if}
  </header>

  {#if cards.length > 0}
    <div class="bar" aria-hidden="true"><span style:width="{(learned / cards.length) * 100}%"></span></div>
  {/if}

  {#if failure?.code === "not_found"}
    <main class="center">
      <p class="empty-title">This song isn't in your library</p>
    </main>
  {:else if failure}
    <main class="center"><p class="alert" role="alert">{failure.message}</p></main>
  {:else if deck === null}
    <main class="center"><p class="muted">Loading…</p></main>
  {:else if cards.length === 0}
    <main class="center">
      <div class="empty">
        <p class="empty-title">No words to study yet</p>
        <p class="muted">
          {deck.installed
            ? "None of this song's words are in the dictionary."
            : "Flashcards need the dictionary of word meanings, which isn't installed."}
        </p>
      </div>
      <a class="button" href={studyHref(songId)}>Back to the word list</a>
    </main>
  {:else if !card && toStudy > 0}
    <main class="center">
      <div class="empty">
        <p class="empty-title">Session done</p>
        <p class="muted">
          {session.done}
          {session.done === 1 ? "word" : "words"} learned this time, {toStudy} still to study. Take a break, or go on.
        </p>
      </div>
      <button type="button" class="button primary" onclick={() => begin(false)}>Another session</button>
      <a class="button" href={studyHref(songId)}>Back to the word list</a>
    </main>
  {:else if !card}
    <main class="center">
      <div class="empty">
        <p class="empty-title">All {cards.length} words learned</p>
        <p class="muted">
          Nothing is due for review{Number.isFinite(nextReview)
            ? `; the next comes up ${reviewIn(nextReview, Date.now())}`
            : ""}. Each one comes back a day after it's learned, then less and less often.
        </p>
      </div>
      <button type="button" class="button primary" onclick={() => begin(true)}>Review all again</button>
      <a class="button" href={studyHref(songId)}>Back to the word list</a>
    </main>
  {:else}
    <main>
      <p class="session">
        <span>This session: {session.done} of {inSession} learned</span>
        {#if session.waiting.length > 0}<span class="waiting">{session.waiting.length} to come</span>{/if}
      </p>
      <WordCard
        {card}
        {goal}
        {turn}
        ruby={lines.find((l) => l.position === card.linePosition)?.ruby ?? null}
        onanswer={(right) => next(card, right)}
      />
    </main>
  {/if}
</div>

<style>
  .count {
    margin: 0;
    padding: 0 8px;
    font-size: 0.875rem;
    font-weight: 650;
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  .bar {
    height: 4px;
    margin: 0 0 12px;
    border-radius: 2px;
    background: var(--surface-strong);
    overflow: hidden;
  }

  .bar span {
    display: block;
    height: 100%;
    background: var(--success);
    transition: width 0.3s;
  }

  main {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 16px;
    padding-bottom: max(24px, env(safe-area-inset-bottom));
  }

  .session {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 4px 12px;
    margin: 0;
    font-size: 0.8125rem;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  .session .waiting {
    font-weight: 500;
    letter-spacing: 0;
    text-transform: none;
  }

  .center {
    justify-content: center;
    align-items: stretch;
    gap: 12px;
    text-align: center;
  }

  .center .button {
    flex: none;
  }

  @media (prefers-reduced-motion: reduce) {
    .bar span {
      transition: none;
    }
  }
</style>
