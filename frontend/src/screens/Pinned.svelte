<script lang="ts">
  import ChevronLeftIcon from "@lucide/svelte/icons/chevron-left";
  import XIcon from "@lucide/svelte/icons/x";
  import { toast, toastError } from "../lib/toasts.svelte";
  import {
    Service as Study,
    type Phrase,
    type Pins,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
  import Sheet from "../components/Sheet.svelte";
  import { toAppError, type AppError } from "../lib/errors";
  import { bySong } from "../lib/pins";
  import { aboutHref, homeHref, learnHubHref, songHref } from "../lib/route";
  import { afterAnswer, front, reviewIn, sessionCount, startSession, type Session } from "../lib/studyQueue";

  // The lines you've pinned from every song, in Learn line by line, to go over and to practise. Practice asks what each
  // line means: you think of it, show the answer, and say whether you knew it. As with words, a line is learned once you know it
  // goal times in a row, and comes back for review a day later, then longer each time.
  //
  // Pinned lines are in Learn: on the phone a back to Learn, on the desktop a breadcrumb, Learn / Pinned lines. With
  // practise (#/pinned/practice, the rest of today's review), practice starts as the lines come, when any is due.
  let { desktop = false, practise: practiseFirst = false }: { desktop?: boolean; practise?: boolean } = $props();

  let pins = $state<Pins | null>(null);
  let failure = $state<AppError | null>(null);
  let open = $state<Phrase | null>(null);
  let session = $state<Session | null>(null);
  let shown = $state(false);
  let saving = $state(false);
  let note = $state("");

  let phrases = $derived(pins?.phrases ?? []);
  let goal = $derived(pins?.goal ?? 3);
  let groups = $derived(bySong(phrases));
  let due = $derived(phrases.filter((p) => !p.progress.learned || p.progress.due).length);
  let asked = $derived(session ? phrases.find((p) => p.id === front(session as Session)) : undefined);

  $effect(() => {
    Study.Pinned()
      .then((p) => {
        pins = p;
        if (practiseFirst && due > 0) {
          practise();
        }
      })
      .catch((err: unknown) => (failure = toAppError(err)));
  });

  function practise() {
    session = startSession(
      phrases.map((p) => ({
        id: p.id,
        learned: p.progress.learned,
        due: p.progress.due,
        started: p.progress.right + p.progress.wrong > 0,
      })),
      { all: due === 0 },
    );
    shown = false;
  }

  async function answer(p: Phrase, right: boolean) {
    if (!session) {
      return;
    }
    saving = true;
    try {
      const progress = await Study.AnswerPhrase(p.id, right);
      p.progress = progress;
      session = afterAnswer(session, right, progress.learned);
      shown = false;
    } catch (err) {
      toastError(err);
    } finally {
      saving = false;
    }
  }

  function show(p: Phrase) {
    open = p;
    note = p.note;
  }

  async function saveNote(p: Phrase) {
    saving = true;
    try {
      await Study.SetPhraseNote(p.id, note);
      p.note = note.trim();
      note = p.note;
      toast.success(p.note ? "Note saved" : "Note cleared");
    } catch (err) {
      toastError(err);
    } finally {
      saving = false;
    }
  }

  async function unpin(p: Phrase, close: () => void) {
    saving = true;
    try {
      await Study.Unpin(p.id);
      const at = phrases.findIndex((x) => x.id === p.id);
      if (pins) {
        pins.phrases = phrases.filter((x) => x.id !== p.id);
      }
      close();
      // Undo brings it back where it was, with its note and progress.
      toast.undo("Unpinned", () => {
        Study.Repin(p.id)
          .then((back) => {
            if (pins) {
              const list = phrases.filter((x) => x.id !== back.id);
              list.splice(Math.max(0, Math.min(at, list.length)), 0, back);
              pins.phrases = list;
            }
          })
          .catch(toastError);
      });
    } catch (err) {
      toastError(err);
    } finally {
      saving = false;
    }
  }

  function progressText(p: Phrase): string {
    if (p.progress.learned) {
      return p.progress.due || p.progress.dueAt === 0
        ? "Learned · due for review"
        : `Learned · review ${reviewIn(p.progress.dueAt, Date.now())}`;
    }
    if (p.progress.right + p.progress.wrong === 0) {
      return "Not practised yet";
    }
    return `${p.progress.streak} of ${goal} in a row`;
  }

  // What a pinned line says in English: your note, or else the line's English.
  function gist(p: Phrase): string {
    if (p.note) {
      return p.note;
    }
    const lines = p.lines ?? [];
    return lines.every((l) => l.whole && l.english) ? lines.map((l) => l.english).join(" ") : "";
  }
</script>

<!-- prettier-ignore -->
{#snippet ruby(parts: { text: string; reading: string }[] | null)}{#each parts ?? [] as part, k (k)}{#if part.reading}<ruby>{part.text}<rt>{part.reading}</rt></ruby>{:else}{part.text}{/if}{/each}{/snippet}

{#snippet phraseText(p: Phrase)}
  {#each p.lines ?? [] as l (l.position)}
    <span class="ja-line" lang="ja">{@render ruby(l.ruby)}</span>
  {/each}
{/snippet}

{#snippet dots(p: Phrase)}
  <span class="dots" aria-hidden="true">
    {#each Array.from({ length: goal }, (_, i) => i) as i (i)}
      <span class:on={p.progress.learned || i < p.progress.streak}></span>
    {/each}
  </span>
{/snippet}

<!-- The answer side: your note, the lines' English, and the words in them. -->
{#snippet meaning(p: Phrase)}
  {#if p.note}
    <p class="note"><span class="muted">Your note:</span> {p.note}</p>
  {/if}
  {#each p.lines ?? [] as l (l.position)}
    {#if l.english}
      <p class="english" lang="en">
        {#if !l.whole}<span class="muted">The whole line:</span>&nbsp;{/if}{l.english}
      </p>
    {/if}
  {/each}
  {#if (p.words ?? []).length > 0}
    <ul class="words">
      {#each p.words ?? [] as w, k (k)}
        <li>
          <span class="label" lang="ja">{w.label}</span>
          {#if w.reading}<span class="kana" lang="ja">{w.reading}</span>{/if}
          <span class="gloss">{w.meaning || "—"}</span>
        </li>
      {/each}
    </ul>
  {/if}
  {#if (p.words ?? []).some((w) => w.meaning)}
    <p class="footnote">Definitions from JMdict · <a href={aboutHref}>Sources</a></p>
  {/if}
{/snippet}

{#snippet chevron()}
  <ChevronLeftIcon size={22} />
{/snippet}

{#snippet subtitle()}
  {#if session}
    <p>{session.done} of {sessionCount(session)} learned</p>
  {:else if pins}
    <p>{phrases.length === 1 ? "1 line" : `${phrases.length} lines`}</p>
  {:else if !failure}
    <p aria-hidden="true"><span class="ph">0 lines</span></p>
  {/if}
{/snippet}

<div class="screen">
  {#if desktop}
    <header class="toolbar">
      <nav class="crumbs" aria-label="Breadcrumb">
        <ol>
          <li><a href={learnHubHref}>Learn</a></li>
          {#if session}
            <li>
              <button type="button" class="crumb" onclick={() => (session = null)}>Pinned lines</button>
            </li>
            <li aria-current="page"><h1>Practice</h1></li>
          {:else}
            <li aria-current="page"><h1>Pinned lines</h1></li>
          {/if}
        </ol>
      </nav>
      <div class="toolbar-count">{@render subtitle()}</div>
    </header>
  {:else}
    <header class="topbar">
      {#if session}
        <button type="button" class="icon-button" aria-label="Stop practising" onclick={() => (session = null)}>
          {@render chevron()}
        </button>
      {:else}
        <a class="icon-button" href={learnHubHref} aria-label="Back to Learn">{@render chevron()}</a>
      {/if}
      <div class="topbar-title">
        <h1>{session ? "Practice" : "Pinned lines"}</h1>
        {@render subtitle()}
      </div>
    </header>
  {/if}

  {#if failure}
    <main class="center"><p class="alert" role="alert">{failure.message}</p></main>
  {:else if pins === null}
    <main>
      <p class="visually-hidden" role="status">Loading your pinned lines</p>
      <div class="skeleton-wait" aria-hidden="true" inert>
        <section class="song">
          <h2><span class="ph">A song title</span></h2>
          <ul class="list">
            {#each [0, 1, 2] as i (i)}
              <li>
                <div class="row">
                  <span class="text"
                    ><span class="ja-line" lang="ja"><span class="ph">ピンした歌詞の一節</span></span><span class="gist"
                      ><span class="ph">What it means</span></span
                    ></span
                  >
                </div>
              </li>
            {/each}
          </ul>
        </section>
      </div>
    </main>
  {:else if phrases.length === 0}
    <main class="center">
      <p class="empty-title">Nothing pinned yet</p>
      <p class="muted">In Learn line by line, tap Pin line on a line to keep it here to practise.</p>
      <a class="button" href={homeHref}>Go to your songs</a>
    </main>
  {:else if session && asked}
    <main class="lesson">
      <p class="stage">What does it mean?</p>
      <section class="card" aria-live="polite">
        <p class="from">{asked.title}</p>
        <p class="ja">{@render phraseText(asked)}</p>
        {#if shown}
          <div class="back">{@render meaning(asked)}</div>
        {/if}
      </section>
    </main>
    <div class="actions">
      {#if shown}
        <button type="button" class="button" disabled={saving} onclick={() => answer(asked, false)}>Not yet</button>
        <button type="button" class="button primary" disabled={saving} onclick={() => answer(asked, true)}>
          I knew it
        </button>
      {:else}
        <button type="button" class="button primary" onclick={() => (shown = true)}>Show the meaning</button>
      {/if}
    </div>
  {:else if session}
    <main class="center">
      <p class="empty-title">That's all for now</p>
      <p class="muted">
        {due === 0 ? "Every pinned line is learned. They'll come back for review." : `${due} still to practise.`}
      </p>
    </main>
    <div class="actions">
      <button type="button" class="button" onclick={() => (session = null)}>Back to the list</button>
      <button type="button" class="button primary" onclick={practise}>Practise again</button>
    </div>
  {:else}
    <main>
      {#each groups as g (g.songId)}
        <section class="song">
          <h2><a href={songHref(g.songId)}>{g.title}</a></h2>
          <ul class="list">
            {#each g.phrases as p (p.id)}
              <li>
                <button type="button" class="row" onclick={() => show(p)}>
                  <span class="text">
                    {@render phraseText(p)}
                    {#if gist(p)}<span class="gist">{gist(p)}</span>{/if}
                  </span>
                  {@render dots(p)}
                  <span class="visually-hidden">, {progressText(p)}</span>
                </button>
              </li>
            {/each}
          </ul>
        </section>
      {/each}
    </main>
    <div class="actions">
      <button type="button" class="button primary" onclick={practise}>
        {due > 0 ? `Practise ${Math.min(due, 10)} ${due === 1 ? "line" : "lines"}` : "Go over them again"}
      </button>
    </div>
  {/if}

  {#if open}
    {@const p = open}
    <Sheet labelledby="phrase-sheet-title" onclose={() => (open = null)}>
      {#snippet children(close)}
        <header class="sheet-head">
          <h2 id="phrase-sheet-title" class="ja">{@render phraseText(p)}</h2>
          <button type="button" class="icon-button" aria-label="Close" onclick={close}>
            <XIcon size={22} />
          </button>
        </header>
        <p class="muted">{progressText(p)}</p>
        <div class="back">{@render meaning({ ...p, note: "" })}</div>
        <label class="note-field">
          <span>What it means to you</span>
          <textarea bind:value={note} rows="2" maxlength="500" lang="en"></textarea>
        </label>
        {#if note.trim() !== p.note}
          <button type="button" class="button" disabled={saving} onclick={() => saveNote(p)}>Save the note</button>
        {/if}
        <div class="sheet-actions">
          <a class="button" href={songHref(p.songId, p.firstLine)}>Open it in {p.title}</a>
          <button type="button" class="button danger" disabled={saving} onclick={() => unpin(p, close)}>Unpin</button>
        </div>
      {/snippet}
    </Sheet>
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

  .crumbs a,
  .crumb {
    padding: 0;
    border: 0;
    background: none;
    color: var(--muted);
    font: inherit;
    text-decoration: none;
    transition: color var(--duration-quick) var(--ease-out);
  }

  .crumbs a:hover,
  .crumb:hover {
    color: var(--fg);
  }

  .crumbs h1 {
    display: inline;
    margin: 0;
    font: inherit;
  }

  .toolbar-count {
    color: var(--muted);
  }

  .toolbar-count p {
    margin: 0;
  }

  main {
    display: flex;
    flex-direction: column;
    gap: 20px;
    padding: 8px 0;
  }

  .center {
    flex: 1;
    align-items: center;
    justify-content: center;
    text-align: center;
  }

  .center .button {
    flex: none;
  }

  h2 {
    margin: 0 4px 8px;
    font-size: 0.8125rem;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  h2 a {
    display: inline-flex;
    align-items: center;
    min-height: var(--tap);
    color: var(--link);
    text-decoration: none;
  }

  .list {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .row {
    box-sizing: border-box;
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    min-height: var(--tap);
    padding: 12px 14px;
    border: 0;
    border-radius: 16px;
    background: var(--surface);
    color: var(--fg);
    font: inherit;
    text-align: left;
  }

  .text {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }

  .ja-line {
    display: block;
    font-size: 1.125rem;
    line-height: 2;
    overflow-wrap: anywhere;
  }

  .ja-line :global(rt) {
    font-size: max(0.5em, 10px);
    color: var(--muted);
  }

  .gist {
    color: var(--muted);
    font-size: 0.9375rem;
    overflow-wrap: anywhere;
  }

  .dots {
    display: flex;
    flex: none;
    gap: 4px;
  }

  .dots span {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--surface-strong);
  }

  .dots span.on {
    background: var(--accent);
  }

  .lesson {
    flex: 1;
    gap: 12px;
  }

  .stage {
    margin: 0;
    color: var(--muted);
    font-size: 0.875rem;
    font-weight: 600;
  }

  .card {
    padding: 20px 16px;
    border-radius: 20px;
    background: var(--surface);
  }

  .from {
    margin: 0 0 4px;
    color: var(--dim);
    font-size: 0.8125rem;
  }

  .card .ja {
    margin: 0;
  }

  .card .ja-line {
    font-size: 1.5rem;
    font-weight: 700;
    line-height: 2.2;
  }

  .back {
    margin-top: 12px;
  }

  .english,
  .note {
    margin: 0 0 8px;
  }

  .words {
    display: flex;
    flex-direction: column;
    gap: 6px;
    margin: 8px 0;
    padding: 0;
    list-style: none;
  }

  .words li {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 4px 8px;
  }

  .words .label {
    font-weight: 700;
  }

  .words .kana {
    color: var(--muted);
  }

  .words .gloss {
    flex-basis: 100%;
    color: var(--muted);
    font-size: 0.9375rem;
  }

  .sheet-head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 8px;
  }

  .sheet-head h2 {
    margin: 0;
    font-size: inherit;
    font-weight: 700;
    letter-spacing: normal;
    text-transform: none;
  }

  .sheet-head .ja-line {
    font-size: 1.375rem;
  }

  .note-field {
    display: flex;
    flex-direction: column;
    gap: 6px;
    margin: 16px 0 8px;
  }

  textarea {
    box-sizing: border-box;
    width: 100%;
    padding: 10px 12px;
    border: 1px solid var(--border);
    border-radius: 12px;
    background: var(--bg);
    color: var(--fg);
    font: inherit;
    font-size: 1rem;
    resize: vertical;
  }

  .sheet-actions {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin-top: 16px;
  }
</style>
