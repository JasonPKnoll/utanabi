<script lang="ts">
  import type { Snippet } from "svelte";

  import BaseSheet from "../Sheet.svelte";

  // The phone's bottom sheet: a grab handle, a title, and a Close button always in reach at the top, over whatever
  // the sheet holds. It's modal, so focus stays inside, Escape closes it, and focus goes back to what opened it.
  // Phone only: the desktop uses Dialog, a pane, or a popover instead (docs/ui.md).
  let {
    title,
    onclose,
    children: content,
  }: {
    title: string;
    onclose: () => void;
    children: Snippet<[() => void]>;
  } = $props();

  const id = $props.id();
</script>

<BaseSheet labelledby={id} {onclose}>
  {#snippet children(close)}
    <header class="k-sheet-head">
      <h2 {id}>{title}</h2>
      <button type="button" class="close" onclick={close}>Close</button>
    </header>
    {@render content(close)}
  {/snippet}
</BaseSheet>

<style>
  .k-sheet-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
    user-select: none;
  }

  h2 {
    margin: 0;
    font-size: var(--text-title);
    line-height: var(--leading-title);
    font-weight: 650;
  }

  .close {
    min-height: var(--tap);
    padding: 0 var(--space-3);
    border: 0;
    border-radius: var(--radius-control);
    background: transparent;
    color: var(--link);
    font: inherit;
    font-weight: 600;
    cursor: pointer;
  }
</style>
