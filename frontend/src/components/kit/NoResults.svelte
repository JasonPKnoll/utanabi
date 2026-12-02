<script lang="ts">
  import Button from "./Button.svelte";
  import EmptyState from "./EmptyState.svelte";

  // What a searched or filtered list shows when nothing matches: what matched nothing, and Clear, which resets the
  // search and the filters (PagedList.clear). A list with nothing in it at all shows its own EmptyState instead.
  type Props = { query?: string; filtered?: boolean; onclear: () => void };
  let { query = "", filtered = false, onclear }: Props = $props();

  const text = $derived.by(() => {
    const q = query.trim();
    if (q && filtered) {
      return `Nothing matches “${q}” with these filters.`;
    }
    return q ? `Nothing matches “${q}”.` : "Nothing matches these filters.";
  });
</script>

<EmptyState title="No results" {text}>
  {#snippet action()}
    <Button onclick={onclear}>Clear</Button>
  {/snippet}
</EmptyState>
