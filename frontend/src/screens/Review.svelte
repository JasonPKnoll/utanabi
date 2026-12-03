<script lang="ts">
  import ChevronLeftIcon from "@lucide/svelte/icons/chevron-left";
  import {
    Service as Study,
    type Review,
    type ReviewCard,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
  import WordCard from "../components/WordCard.svelte";
  import { toAppError, type AppError } from "../lib/errors";
  import { cards as cardCount } from "../lib/learn.svelte";
  import { learnHubHref, pinnedPracticeHref } from "../lib/route";
  import { questionsOf } from "../lib/studyList";
  import { afterAnswer, front, sessionCount, startSession, type Session } from "../lib/studyQueue";
  import { toastError } from "../lib/toasts.svelte";

  // Today's review (#/review): the word cards due across your songs, asked as each song's quiz asks them, on the
  // same card, in sessions of ten with three in play. A card leaves once it's learned again, or reviewed right; the
  // pinned lines due come after, on the Pinned lines screen's practice. On the desktop a breadcrumb, Today / Review,
  // leads back to Learn › Today; on the phone, the top bar's back to Learn.
  let { desktop = false }: { desktop?: boolean } = $props();

  let review = $state<Review | null>(null);
  let failure = $state<AppError | null>(null);
  let session = $state<Session>({ playing: [], waiting: [], done: 0 });
  // The cards that have left this visit: learned again, or reviewed right.
  let left = $state<number[]>([]);
  let turn = $state(0);

  let asked = $derived((review?.cards ?? []).filter((c) => questionsOf(c.card).length > 0));
  let card = $derived(asked.find((c) => c.card.id === front(session)));
  let remaining = $derived(asked.filter((c) => !left.includes(c.card.id)));
  let goal = $derived(review?.goal ?? 3);
  let pinsDue = $derived(review?.pinsDue ?? 0);
  // Due beyond the cards read at once, which a fresh read brings in.
  let more = $derived(review ? Math.max(0, review.wordsDue - (review.cards ?? []).length) : 0);

  function load() {
    failure = null;
    Study.Review()
      .then((r) => {
        review = { ...r, cards: r.cards ?? [] };
        left = [];
        begin();
      })
      .catch((err: unknown) => (failure = toAppError(err)));
  }
  load();

  function begin() {
    session = startSession(
      remaining.map((c) => ({
        id: c.card.id,
        learned: c.card.progress.learned,
        due: c.card.progress.due,
        started: true,
      })),
    );
  }

  async function next(c: ReviewCard, right: boolean) {
    try {
      const progress = await Study.Answer(c.card.id, right);
      c.card.progress = progress;
      session = afterAnswer(session, right, progress.learned);
      if (progress.learned) {
        left = [...left, c.card.id];
      }
      turn++;
    } catch (err) {
      toastError(err);
    }
  }
</script>

{#snippet chevron()}
  <ChevronLeftIcon size={22} />
{/snippet}

{#snippet progress()}
  {#if asked.length > 0}
    <p>{left.length} of {asked.length} {asked.length === 1 ? "word" : "words"} done</p>
  {/if}
{/snippet}

{#snippet pinsNext(lead: string)}
  <main class="center">
    <div class="empty">
      <p class="empty-title">{lead}</p>
      <p class="muted">
        {pinsDue === 1 ? "1 pinned line is" : `${pinsDue} pinned lines are`} due to practise to finish today's review.
      </p>
    </div>
  </main>
  <div class="actions">
    <a class="button" href={learnHubHref}>Back to Learn</a>
    <a class="button primary" href={pinnedPracticeHref}>Practise {pinsDue === 1 ? "1 line" : `${pinsDue} lines`}</a>
  </div>
{/snippet}

<div class="screen">
  {#if desktop}
    <header class="toolbar">
      <nav class="crumbs" aria-label="Breadcrumb">
        <ol>
          <li><a href={learnHubHref}>Today</a></li>
          <li aria-current="page"><h1>Review</h1></li>
        </ol>
      </nav>
      <div class="toolbar-count">{@render progress()}</div>
    </header>
  {:else}
    <header class="topbar">
      <a class="icon-button" href={learnHubHref} aria-label="Back to Learn">{@render chevron()}</a>
      <div class="topbar-title">
        <h1>Today's review</h1>
        {@render progress()}
      </div>
    </header>
  {/if}

  {#if asked.length > 0}
    <div class="bar" aria-hidden="true"><span style:width="{(left.length / asked.length) * 100}%"></span></div>
  {/if}

  {#if failure}
    <main class="center">
      <p class="alert" role="alert">{failure.message}</p>
      <button type="button" class="button" onclick={load}>Try again</button>
    </main>
  {:else if review === null}
    <main class="center"><p class="muted" role="status">Loading today's review…</p></main>
  {:else if card}
    <main>
      <p class="session">
        <span>This session: {session.done} of {sessionCount(session)} done</span>
        {#if session.waiting.length > 0}<span class="waiting">{session.waiting.length} to come</span>{/if}
      </p>
      {#if card.title}<p class="from">From <span lang="ja">{card.title}</span></p>{/if}
      <WordCard card={card.card} {goal} {turn} ruby={card.ruby} onanswer={(right) => next(card, right)} />
    </main>
  {:else if remaining.length > 0}
    <main class="center">
      <div class="empty">
        <p class="empty-title">Session done</p>
        <p class="muted">
          {session.done}
          {session.done === 1 ? "word" : "words"} done this time, {remaining.length} still due. Take a break, or go on.
        </p>
      </div>
    </main>
    <div class="actions">
      <a class="button" href={learnHubHref}>Back to Learn</a>
      <button type="button" class="button primary" onclick={begin}>Another session</button>
    </div>
  {:else if review.wordsDue > 0 && asked.length === 0 && !review.installed}
    <main class="center">
      <div class="empty">
        <p class="empty-title">No words to ask</p>
        <p class="muted">Word cards need the dictionary of word meanings, which isn't installed.</p>
      </div>
    </main>
    <div class="actions"><a class="button" href={learnHubHref}>Back to Learn</a></div>
  {:else if more > 0}
    <main class="center">
      <div class="empty">
        <p class="empty-title">{asked.length > 0 ? "Words done" : "More words due"}</p>
        <p class="muted">{cardCount(more)} more due.</p>
      </div>
    </main>
    <div class="actions">
      <a class="button" href={learnHubHref}>Back to Learn</a>
      <button type="button" class="button primary" onclick={load}>Keep going</button>
    </div>
  {:else if pinsDue > 0}
    {@render pinsNext(asked.length > 0 ? "Words done" : "No words due")}
  {:else}
    <main class="center">
      <div class="empty">
        <p class="empty-title">{asked.length > 0 ? "Today's review is done" : "Nothing to review now"}</p>
        <p class="muted">
          {asked.length > 0
            ? `${cardCount(asked.length)} reviewed. Each comes back later, less and less often.`
            : "Every word you've learned is still fresh. Study a song to learn new ones."}
        </p>
      </div>
    </main>
    <div class="actions"><a class="button primary" href={learnHubHref}>Back to Learn</a></div>
  {/if}
</div>

<style>
  .toolbar {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: 64px;
    margin-bottom: var(--space-2);
    border-bottom: 1px solid var(--hairline);
  }

  .crumbs ol {
    display: flex;
    align-items: baseline;
    gap: var(--space-2);
    margin: 0;
    padding: 0;
    list-style: none;
    font-size: var(--text-display);
    font-weight: 700;
    letter-spacing: var(--tracking-display);
    line-height: var(--leading-display);
  }

  .crumbs li + li::before {
    content: "/";
    content: "/" / "";
    margin-right: var(--space-2);
    color: var(--dim);
    font-weight: 400;
  }

  .crumbs a {
    color: var(--muted);
    text-decoration: none;
    transition: color var(--duration-quick) var(--ease-out);
  }

  .crumbs a:hover {
    color: var(--fg);
  }

  .crumbs h1 {
    display: inline;
    margin: 0;
    font: inherit;
  }

  .toolbar-count {
    margin-left: auto;
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  .toolbar-count p {
    margin: 0;
  }

  .bar {
    height: 4px;
    margin: 0 0 var(--space-3);
    border-radius: 2px;
    background: var(--surface-strong);
    overflow: hidden;
  }

  .bar span {
    display: block;
    height: 100%;
    background: var(--success);
    transition: width var(--duration-panel) var(--ease-out);
  }

  main {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    padding-bottom: max(var(--space-5), env(safe-area-inset-bottom));
  }

  .session {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: var(--space-1) var(--space-3);
    margin: 0;
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 700;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
    font-variant-numeric: tabular-nums;
  }

  .session .waiting {
    font-weight: 500;
    letter-spacing: 0;
    text-transform: none;
  }

  .from {
    margin: 0 0 calc(-1 * var(--space-2));
    color: var(--muted);
    font-size: var(--text-small);
  }

  .center {
    justify-content: center;
    align-items: stretch;
    gap: var(--space-3);
    text-align: center;
  }

  .center .button {
    flex: none;
  }
</style>
