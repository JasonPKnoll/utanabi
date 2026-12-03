<script lang="ts">
  import type { stepOf } from "../lib/wordList.svelte";

  // A word's step toward learned, as dots: one for each right answer in a row it takes, those it has filled, in the
  // accent while it's being learned and green once it's learned. Named in words for screen readers.
  let { step }: { step: ReturnType<typeof stepOf> } = $props();
</script>

<span class="dots" class:learned={step.learned} role="img" aria-label={step.label}>
  {#each { length: step.of }, i (i)}
    <span class="dot" class:on={i < step.filled}></span>
  {/each}
</span>

<style>
  .dots {
    display: inline-flex;
    flex: none;
    gap: var(--space-1);
  }

  .dot {
    width: 12px;
    height: 4px;
    border-radius: 2px;
    background: var(--surface-strong);
  }

  .dot.on {
    background: var(--accent);
  }

  .learned .dot.on {
    background: var(--success);
  }
</style>
