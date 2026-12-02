<script lang="ts">
  import { DropdownMenu } from "bits-ui";
  import type { Snippet } from "svelte";

  import Button from "./Button.svelte";
  import "./floating.css";
  import type { MenuEntry } from "./menu";
  import MenuItems from "./MenuItems.svelte";

  // The desktop's dropdown menu: a button that opens a list of actions under it. The button says what's in the menu
  // (label); with an icon it shows only the icon, and label becomes its name. trigger replaces the button with an
  // element of your own: spread its props onto it. Desktop only: the phone opens a Sheet instead.
  type Props = {
    label: string;
    items: MenuEntry[];
    icon?: Snippet;
    variant?: "secondary" | "quiet";
    align?: "start" | "center" | "end";
    open?: boolean;
    trigger?: Snippet<[{ props: Record<string, unknown> }]>;
  };
  let {
    label,
    items,
    icon,
    variant = "secondary",
    align = "start",
    open = $bindable(false),
    trigger,
  }: Props = $props();
</script>

<DropdownMenu.Root bind:open>
  <DropdownMenu.Trigger>
    {#snippet child({ props })}
      {#if trigger}
        {@render trigger({ props })}
      {:else}
        <Button {...props} {variant} label={icon ? label : undefined}>
          {#if icon}{@render icon()}{:else}{label}{/if}
        </Button>
      {/if}
    {/snippet}
  </DropdownMenu.Trigger>
  <DropdownMenu.Portal>
    <DropdownMenu.Content class="k-float k-menu" {align} sideOffset={4} collisionPadding={8}>
      <MenuItems {items} />
    </DropdownMenu.Content>
  </DropdownMenu.Portal>
</DropdownMenu.Root>
