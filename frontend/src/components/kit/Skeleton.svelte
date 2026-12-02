<script lang="ts">
  // Stand-in rows while a list loads, in the shape of the real rows, shown only after a short wait so quick loads
  // don't flash. Hidden from screen readers; the list says it's loading in words.
  type Props = { rows?: number; delayMs?: number };
  let { rows = 3, delayMs = 300 }: Props = $props();
</script>

<div class="k-skeleton" aria-hidden="true" style:animation-delay="{delayMs}ms">
  {#each { length: rows }, i (i)}
    <div class="row"><span class="line"></span><span class="line short"></span></div>
  {/each}
</div>

<style>
  .k-skeleton {
    display: flex;
    flex-direction: column;
    opacity: 0;
    animation: appear var(--duration-panel) var(--ease-out) forwards;
  }

  .row {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding: var(--space-3) 0;
    border-bottom: 1px solid var(--hairline);
  }

  .line {
    height: 12px;
    width: 60%;
    border-radius: var(--radius-pill);
    background: var(--surface-strong);
  }

  .short {
    width: 35%;
  }

  @keyframes appear {
    to {
      opacity: 1;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .k-skeleton {
      animation-duration: 0ms;
    }
  }
</style>
