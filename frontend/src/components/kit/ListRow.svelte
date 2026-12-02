<script lang="ts">
  import ChevronRightIcon from "@lucide/svelte/icons/chevron-right";
  import type { Snippet } from "svelte";

  // One row of a list or a settings group: a label, an optional hint under it, and on the right a value, a control
  // (trailing), or a chevron when the row opens something. With href it's a link; with onclick, a button; with
  // neither, a plain row for a control. Rows after the first in a card get a hairline above them.
  type Props = {
    label: string;
    hint?: string;
    value?: string;
    href?: string;
    onclick?: () => void;
    trailing?: Snippet;
  };
  let { label, hint, value, href, onclick, trailing }: Props = $props();
</script>

{#snippet inside(opens: boolean)}
  <span class="text">
    <span class="label">{label}</span>
    {#if hint}<span class="hint">{hint}</span>{/if}
  </span>
  {#if value}<span class="value">{value}</span>{/if}
  {#if trailing}{@render trailing()}{/if}
  {#if opens}
    <ChevronRightIcon size={16} class="chevron" />
  {/if}
{/snippet}

{#if href}
  <a class="k-row" {href}>{@render inside(true)}</a>
{:else if onclick}
  <button type="button" class="k-row" {onclick}>{@render inside(true)}</button>
{:else}
  <div class="k-row">{@render inside(false)}</div>
{/if}

<style>
  .k-row {
    box-sizing: border-box;
    width: 100%;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: 52px;
    padding: var(--space-2) var(--space-4);
    border: 0;
    background: transparent;
    color: var(--fg);
    font: inherit;
    text-align: left;
    text-decoration: none;
  }

  .k-row + :global(.k-row) {
    border-top: 1px solid var(--hairline);
  }

  a.k-row,
  button.k-row {
    cursor: pointer;
  }

  a.k-row:hover,
  button.k-row:hover {
    background: color-mix(in srgb, var(--fg) 4%, transparent);
  }

  .text {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .label {
    font-size: var(--text-body);
  }

  .hint,
  .value {
    font-size: var(--text-small);
    color: var(--muted);
  }

  .k-row :global(.chevron) {
    flex: none;
    color: var(--muted);
  }

  :global(:root[data-interface="desktop"]) .k-row {
    min-height: 40px;
  }
</style>
