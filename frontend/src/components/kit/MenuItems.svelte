<script lang="ts">
  import { DropdownMenu } from "bits-ui";

  import { isSeparator, type MenuEntry } from "./menu";

  // The entries of a Menu or a ContextMenu. Bits UI's dropdown and context menus share one item and one separator
  // component, so these serve both. Bits UI gives the keyboard: the arrow keys, Home and End, Enter, Escape, and
  // typeahead on each item's text.
  let { items }: { items: MenuEntry[] } = $props();
</script>

{#each items as entry, i (i)}
  {#if isSeparator(entry)}
    <DropdownMenu.Separator class="k-menu-separator" />
  {:else}
    <DropdownMenu.Item
      class={["k-menu-item", entry.danger && "danger"]}
      disabled={entry.disabled}
      onSelect={entry.onselect}
    >
      <span class="label">{entry.label}</span>
      {#if entry.shortcut}<kbd class="k-kbd">{entry.shortcut}</kbd>{/if}
    </DropdownMenu.Item>
  {/if}
{/each}
