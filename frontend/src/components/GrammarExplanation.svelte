<script lang="ts">
  import { structure } from "../lib/explanation";

  // A grammar point's explanation in steps: each rule on its own line, with its examples set apart under it
  // (lib/explanation.ts). The word sheet and pane (WordDetails) and the grammar guide's point both show it.
  let { explanation }: { explanation: string } = $props();
</script>

{#each structure(explanation) as part, i (i)}
  {#if part.text}<p class="rule">{part.text}</p>{/if}
  {#if part.examples.length > 0}
    <ul class="examples">
      {#each part.examples as example, j (j)}
        <li>
          <span class="ex-ja selectable" lang="ja">{example.ja}</span>
          <span class="ex-en selectable">{example.en}</span>
        </li>
      {/each}
    </ul>
  {/if}
{/each}

<style>
  .rule {
    margin: var(--space-3) 0 var(--space-2);
    color: var(--muted);
  }

  .rule:first-child {
    margin-top: 0;
  }

  .examples {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    margin: var(--space-2) 0 0;
    padding: 0;
    list-style: none;
  }

  /* On a sheet or pane, the page's own shade; on a page, a surface's. */
  .examples li {
    display: flex;
    flex-direction: column;
    padding: var(--space-2) var(--space-3);
    border-radius: var(--radius-control);
    background: var(--example-bg, var(--bg));
  }

  .ex-ja {
    font-size: 1.0625rem;
    font-weight: 600;
  }

  .ex-en {
    color: var(--muted);
    font-size: var(--text-small);
  }
</style>
