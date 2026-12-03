<script lang="ts">
  import CheckIcon from "@lucide/svelte/icons/check";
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
  {:else if entry.checked !== undefined}
    <DropdownMenu.CheckboxItem
      class="k-menu-item checkable"
      disabled={entry.disabled}
      checked={entry.checked}
      onCheckedChange={() => entry.onselect()}
    >
      <span class="check" aria-hidden="true"
        >{#if entry.checked}<CheckIcon size={14} />{/if}</span
      >
      <span class="label">{entry.label}</span>
      {#if entry.shortcut}<kbd class="k-kbd">{entry.shortcut}</kbd>{/if}
    </DropdownMenu.CheckboxItem>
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
