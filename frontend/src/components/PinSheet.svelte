<script lang="ts">
  import type { Line } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import type { Phrase, PinRequest } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
  import { toAppError } from "../lib/errors";
  import {
    afterAddingLine,
    afterDroppingLine,
    chosen,
    maxPhraseLines,
    phrasesIn,
    pinPieces,
    pinRequest,
    tapPiece,
    wholeLines,
    type PinChoice,
  } from "../lib/pins";
  import { pinnedHref } from "../lib/route";
  import Sheet from "./Sheet.svelte";

  // Pins a phrase from the line at index start of lines, and up to three lines after it: the lines' words shown as
  // pieces to tap, the first word and then the last, with a note of what it means to you. The phrases already pinned
  // from these lines are listed, each with Unpin.
  let {
    songId,
    lines,
    start,
    pinned,
    onpin,
    onunpin,
    onclose,
  }: {
    songId: number;
    lines: Line[];
    start: number;
    pinned: Phrase[];
    onpin: (req: PinRequest) => Promise<void>;
    onunpin: (id: number) => Promise<void>;
    onclose: () => void;
  } = $props();

  let count = $state(1);
  let shown = $derived(lines.slice(start, start + count));
  let pieces = $derived(pinPieces(shown));
  // The pieces of each line shown, with their index into pieces.
  let rows = $derived(shown.map((_, k) => pieces.flatMap((piece, i) => (piece.line === k ? [{ piece, i }] : []))));
  // Every word of the line at first; a tap, or a line added or taken away, changes it.
  let choice: PinChoice = $derived(wholeLines(pinPieces(lines.slice(start, start + 1))));
  let note = $state("");
  let busy = $state(false);
  let failure = $state("");
  let canAdd = $derived(count < maxPhraseLines && start + count < lines.length);
  let here = $derived(phrasesIn(pinned, shown[0]?.position ?? 0, shown[shown.length - 1]?.position ?? 0));

  function addLine() {
    count++;
    choice = afterAddingLine(choice, pinPieces(lines.slice(start, start + count)));
  }

  function dropLine() {
    count--;
    choice = afterDroppingLine(choice, pinPieces(lines.slice(start, start + count)));
  }

  async function pin(close: () => void) {
    const req = pinRequest(songId, pieces, choice, note);
    if (!req) {
      return;
    }
    busy = true;
    failure = "";
    try {
      await onpin(req);
      close();
    } catch (err) {
      failure = toAppError(err).message;
    } finally {
      busy = false;
    }
  }

  async function unpin(id: number) {
    busy = true;
    failure = "";
    try {
      await onunpin(id);
    } catch (err) {
      failure = toAppError(err).message;
    } finally {
      busy = false;
    }
  }
</script>

<!-- prettier-ignore -->
{#snippet rubyOf(parts: { text: string; reading: string }[])}{#each parts as part, k (k)}{#if part.reading}<ruby>{part.text}<rt>{part.reading}</rt></ruby>{:else}{part.text}{/if}{/each}{/snippet}

<Sheet labelledby="pin-sheet-title" {onclose}>
  {#snippet children(close)}
    <header>
      <h2 id="pin-sheet-title">Pin a phrase</h2>
      <button type="button" class="icon-button close" aria-label="Close" onclick={close}>
        <svg
          width="22"
          height="22"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          aria-hidden="true"><line x1="6" y1="6" x2="18" y2="18" /><line x1="18" y1="6" x2="6" y2="18" /></svg
        >
      </button>
    </header>
    <p class="hint" role="status">
      {choice.anchor === null ? "Tap the first word of the phrase, then the last." : "Now tap the last word."}
    </p>

    <div class="pick" lang="ja">
      {#each rows as row, k (k)}
        <p class="pick-line">
          {#each row as { piece, i } (i)}
            {#if piece.blank}
              <span class="gap"> </span>
            {:else}
              <button
                type="button"
                class="piece"
                class:on={chosen(choice, i)}
                class:anchor={choice.anchor === i}
                aria-pressed={chosen(choice, i)}
                onclick={() => (choice = tapPiece(choice, i))}>{@render rubyOf(piece.ruby)}</button
              >
            {/if}
          {/each}
        </p>
      {/each}
    </div>

    <div class="lines">
      {#if canAdd}
        <button type="button" class="button" onclick={addLine}>Add the next line</button>
      {/if}
      {#if count > 1}
        <button type="button" class="button" onclick={dropLine}>Take off the last line</button>
      {/if}
    </div>

    <label class="note">
      <span>What it means to you <span class="muted">(optional)</span></span>
      <textarea bind:value={note} rows="2" maxlength="500" lang="en"></textarea>
    </label>

    {#if failure}<p class="alert" role="alert">{failure}</p>{/if}

    <button type="button" class="button primary pin" disabled={busy} onclick={() => pin(close)}>Pin it</button>

    {#if here.length > 0}
      <section class="here">
        <h3>Pinned from these lines</h3>
        <ul>
          {#each here as p (p.id)}
            <li>
              <span class="text" lang="ja">{p.text}</span>
              <button type="button" class="button" disabled={busy} onclick={() => unpin(p.id)}>Unpin</button>
            </li>
          {/each}
        </ul>
        <a class="all" href={pinnedHref}>All your pinned phrases</a>
      </section>
    {/if}
  {/snippet}
</Sheet>

<style>
  header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }

  h2 {
    margin: 0;
    font-size: 1.25rem;
  }

  .close {
    margin-right: -10px;
  }

  .hint {
    margin: 0 0 12px;
    color: var(--muted);
  }

  /* The lines' words, each a button to tap; the ones in the phrase are filled with the accent. */
  .pick {
    display: flex;
    flex-direction: column;
    gap: 6px;
    margin-bottom: 12px;
    padding: 10px 8px;
    border-radius: 16px;
    background: var(--surface);
  }

  .pick-line {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-end;
    gap: 4px;
    margin: 0;
    font-size: 1.375rem;
    line-height: 2.1;
  }

  .piece {
    min-width: var(--tap);
    min-height: var(--tap);
    padding: 0 6px;
    border: 0;
    border-radius: 10px;
    background: transparent;
    color: var(--muted);
    font: inherit;
    line-height: inherit;
    cursor: pointer;
  }

  .piece.on {
    background: color-mix(in srgb, var(--accent) 28%, transparent);
    color: var(--fg);
  }

  .piece.anchor {
    box-shadow: inset 0 0 0 2px var(--accent);
  }

  .piece :global(rt) {
    font-size: max(0.45em, 10px);
    color: var(--muted);
  }

  .gap {
    width: 6px;
  }

  .lines {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 16px;
  }

  .lines .button {
    flex: 1 1 auto;
  }

  .note {
    display: flex;
    flex-direction: column;
    gap: 6px;
    margin-bottom: 16px;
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

  .pin {
    width: 100%;
  }

  .here {
    margin-top: 20px;
  }

  h3 {
    margin: 0 0 8px;
    font-size: 0.875rem;
    color: var(--muted);
  }

  ul {
    margin: 0 0 8px;
    padding: 0;
    list-style: none;
  }

  li {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 4px 0;
  }

  li .text {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }

  li .button {
    flex: none;
  }

  .all {
    display: inline-flex;
    align-items: center;
    min-height: var(--tap);
    color: var(--link);
  }
</style>
