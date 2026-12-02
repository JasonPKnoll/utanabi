<script lang="ts">
  import type { Snippet } from "svelte";
  import type { HTMLButtonAttributes } from "svelte/elements";

  // The app's button: one look per kind, sized for the interface (a thumb on the phone, a pointer on the desktop).
  // primary is the accent, for the one main action in a view; secondary is the everyday button; quiet has no box;
  // danger is for actions that remove or end something. With href it's a link that looks like a button. Other
  // attributes pass through to the <button>, so Menu, Popover, and Tooltip can make one their trigger.
  type Props = Omit<HTMLButtonAttributes, "type" | "disabled" | "title" | "onclick" | "children" | "class"> & {
    variant?: "primary" | "secondary" | "quiet" | "danger";
    href?: string;
    type?: "button" | "submit";
    disabled?: boolean;
    wide?: boolean;
    title?: string;
    label?: string;
    onclick?: (event: MouseEvent) => void;
    children: Snippet;
  };
  let {
    variant = "secondary",
    href,
    type = "button",
    disabled = false,
    wide = false,
    title,
    label,
    onclick,
    children,
    ...rest
  }: Props = $props();
</script>

{#if href && !disabled}
  <a class="k-button {variant}" class:wide {href} {title} aria-label={label} {onclick}>{@render children()}</a>
{:else}
  <button {...rest} class="k-button {variant}" class:wide {type} {disabled} {title} aria-label={label} {onclick}
    >{@render children()}</button
  >
{/if}

<style>
  .k-button {
    box-sizing: border-box;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: var(--space-2);
    min-height: var(--tap);
    padding: 0 var(--space-4);
    border: 1px solid var(--hairline-strong);
    border-radius: var(--radius-control);
    background: var(--surface);
    color: var(--fg);
    font: inherit;
    font-size: var(--text-body);
    font-weight: 600;
    text-decoration: none;
    cursor: default;
    user-select: none;
    transition:
      background var(--duration-quick) var(--ease-out),
      border-color var(--duration-quick) var(--ease-out);
  }

  .wide {
    width: 100%;
  }

  a.k-button {
    cursor: pointer;
  }

  .k-button:hover {
    background: var(--surface-strong);
  }

  .primary {
    border-color: var(--accent);
    background: var(--accent);
    color: var(--on-accent);
    font-weight: 700;
  }

  .primary:hover {
    border-color: var(--accent-strong);
    background: var(--accent-strong);
  }

  .quiet {
    border-color: transparent;
    background: transparent;
  }

  .danger {
    border-color: var(--danger);
    background: transparent;
    color: var(--danger);
  }

  .danger:hover {
    background: color-mix(in srgb, var(--danger) 10%, transparent);
  }

  .k-button:disabled {
    opacity: 0.5;
  }

  :global(:root[data-interface="desktop"]) .k-button {
    min-height: 32px;
    padding: 0 var(--space-3);
  }
</style>
