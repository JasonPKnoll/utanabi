<script lang="ts">
  import type { Snippet } from "svelte";

  // A card: a surface with a hairline, one idea per card. flush drops the padding, for a card of list rows.
  type Props = { flush?: boolean; label?: string; labelledby?: string; children: Snippet };
  let { flush = false, label, labelledby, children }: Props = $props();
</script>

{#if label || labelledby}
  <section class="k-card" class:flush aria-label={label} aria-labelledby={labelledby}>{@render children()}</section>
{:else}
  <div class="k-card" class:flush>{@render children()}</div>
{/if}

<style>
  .k-card {
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    padding: var(--space-4);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-card);
    background: var(--surface);
  }

  .flush {
    gap: 0;
    padding: 0;
    overflow: hidden;
  }
</style>
