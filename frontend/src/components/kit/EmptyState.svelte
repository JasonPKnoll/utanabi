<script lang="ts">
  import type { Snippet } from "svelte";

  // What a list or screen shows when it has nothing yet: what it's for, and the one action that fills it.
  type Props = { title: string; text?: string; action?: Snippet };
  let { title, text, action }: Props = $props();
</script>

<div class="k-empty" role="status">
  <p class="title">{title}</p>
  {#if text}<p class="text">{text}</p>{/if}
  {#if action}<div class="action">{@render action()}</div>{/if}
</div>

<style>
  .k-empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-6) var(--space-4);
    text-align: center;
  }

  p {
    margin: 0;
  }

  .title {
    font-size: var(--text-title);
    line-height: var(--leading-title);
    font-weight: 650;
  }

  .text {
    max-width: 40ch;
    color: var(--muted);
  }

  .action {
    margin-top: var(--space-3);
  }
</style>
