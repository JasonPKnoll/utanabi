<script lang="ts">
  import { Popover } from "bits-ui";
  import type { Snippet } from "svelte";

  import Button from "./Button.svelte";
  import "./floating.css";

  // The desktop's popover: a button that opens a small panel beside it, for a few controls or a word of detail that
  // don't need a dialog. Escape or a click outside closes it, and focus goes back to the button. With an icon the
  // button shows only the icon, and label becomes its name; trigger replaces the button with an element of your own.
  // Desktop only: the phone opens a Sheet instead.
  type Props = {
    label: string;
    icon?: Snippet;
    variant?: "secondary" | "quiet";
    side?: "top" | "right" | "bottom" | "left";
    align?: "start" | "center" | "end";
    open?: boolean;
    trigger?: Snippet<[{ props: Record<string, unknown> }]>;
    children: Snippet;
  };
  let {
    label,
    icon,
    variant = "secondary",
    side = "bottom",
    align = "start",
    open = $bindable(false),
    trigger,
    children,
  }: Props = $props();
</script>

<Popover.Root bind:open>
  <Popover.Trigger>
    {#snippet child({ props })}
      {#if trigger}
        {@render trigger({ props })}
      {:else}
        <Button {...props} {variant} label={icon ? label : undefined}>
          {#if icon}{@render icon()}{:else}{label}{/if}
        </Button>
      {/if}
    {/snippet}
  </Popover.Trigger>
  <Popover.Portal>
    <Popover.Content class="k-float k-popover" {side} {align} sideOffset={4} collisionPadding={8} aria-label={label}>
      {@render children()}
    </Popover.Content>
  </Popover.Portal>
</Popover.Root>
