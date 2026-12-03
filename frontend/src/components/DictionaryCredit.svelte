<script lang="ts">
  import { aboutHref } from "../lib/route";

  // JMdict's credit, which its licence asks for on every page that shows its words (dictionary.Attribution, from the
  // server), at the foot of the dictionary's pages, with a link to About's Sources for the rest.
  let { attribution }: { attribution: string } = $props();
</script>

{#if attribution}
  <p class="credit">{attribution} <a href={aboutHref}>Sources</a></p>
{/if}

<style>
  .credit {
    margin: var(--space-6) 0 0;
    color: var(--muted);
    font-size: var(--text-label);
    line-height: 1.45;
    overflow-wrap: anywhere;
  }

  .credit a {
    color: inherit;
    text-decoration: underline;
    text-underline-offset: 2px;
  }
</style>
