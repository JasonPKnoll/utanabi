<script lang="ts">
  import { Tooltip } from "bits-ui";
  import type { Snippet } from "svelte";

  import Button from "./Button.svelte";
  import "./floating.css";
  import { tooltipDelay } from "./menu";

  // The desktop's tooltip: what a control does, and its shortcut when it has one ("Play  Space"), shown after the
  // pointer rests on it a moment or when the keyboard brings focus to it, and hidden on a click or Escape. By default
  // it's on a Button of its own (children are its contents, often an icon, and text is its name); trigger puts it
  // on an element of your own instead: spread its props onto it. Desktop only: the phone has no hover, so a phone
  // control says what it does with a visible label.
  type Props = {
    text: string;
    shortcut?: string;
    side?: "top" | "right" | "bottom" | "left";
    variant?: "secondary" | "quiet";
    disabled?: boolean;
    onclick?: (event: MouseEvent) => void;
    children?: Snippet;
    trigger?: Snippet<[{ props: Record<string, unknown> }]>;
  };
  let {
    text,
    shortcut,
    side = "bottom",
    variant = "quiet",
    disabled = false,
    onclick,
    children,
    trigger,
  }: Props = $props();
</script>

<Tooltip.Provider delayDuration={tooltipDelay} disableHoverableContent ignoreNonKeyboardFocus>
  <Tooltip.Root>
    <Tooltip.Trigger {onclick}>
      {#snippet child({ props })}
        {#if trigger}
          {@render trigger({ props })}
        {:else}
          <Button {...props} {variant} {disabled} label={text}>{@render children?.()}</Button>
        {/if}
      {/snippet}
    </Tooltip.Trigger>
    <Tooltip.Portal>
      <Tooltip.Content class="k-float k-tooltip" {side} sideOffset={4} collisionPadding={8}>
        <span>{text}</span>
        {#if shortcut}<kbd class="k-kbd">{shortcut}</kbd>{/if}
      </Tooltip.Content>
    </Tooltip.Portal>
  </Tooltip.Root>
</Tooltip.Provider>
