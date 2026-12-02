<script lang="ts">
  import { ContextMenu } from "bits-ui";
  import type { Snippet } from "svelte";

  import "./floating.css";
  import type { MenuEntry } from "./menu";
  import MenuItems from "./MenuItems.svelte";

  // The desktop's context menu: right-click anything inside children (or press the keyboard's menu key or Shift+F10
  // with focus inside it) for a menu of its actions, at the pointer. trigger replaces the wrapping <div> with an
  // element of your own, such as a table row: spread its props onto it.
  //
  // Desktop only. The phone never relies on right-click or a long press: every action in a context menu is also a
  // button, a menu, or a sheet in the phone layout, and on the desktop a button or a shortcut too (docs/ui.md).
  type Props = {
    items: MenuEntry[];
    disabled?: boolean;
    children?: Snippet;
    trigger?: Snippet<[{ props: Record<string, unknown> }]>;
  };
  let { items, disabled = false, children, trigger }: Props = $props();
</script>

<ContextMenu.Root>
  <ContextMenu.Trigger {disabled}>
    {#snippet child({ props })}
      {#if trigger}
        {@render trigger({ props })}
      {:else}
        <div {...props} class="k-context">{@render children?.()}</div>
      {/if}
    {/snippet}
  </ContextMenu.Trigger>
  <ContextMenu.Portal>
    <ContextMenu.Content class="k-float k-menu" collisionPadding={8}>
      <MenuItems {items} />
    </ContextMenu.Content>
  </ContextMenu.Portal>
</ContextMenu.Root>
