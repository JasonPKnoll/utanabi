<script lang="ts">
  import HeartIcon from "@lucide/svelte/icons/heart";

  import { favouriteLabel } from "../lib/favourites.svelte";
  import Tooltip from "./kit/Tooltip.svelte";

  // The heart that marks a song as a favourite: a toggle button (aria-pressed), filled in the favourite pink when
  // it's on. Its name is "Favourite", with the song's title in a list of songs; on the desktop a tooltip says what a
  // press does, with the shortcut when there is one. labelled shows the word beside the heart, as the song view's
  // other buttons do in a wide window. The caller changes on, through lib/favourites.svelte.ts's setFavourite.
  type Props = {
    on: boolean;
    onclick: () => void;
    // The song's title, in a list of songs, so each heart's name says which song it's for.
    title?: string;
    desktop?: boolean;
    shortcut?: string;
    labelled?: boolean;
    size?: number;
    // The look of the button: an icon button of the song view's top bar, or a small one in a row.
    look?: "bar" | "row";
    // -1 in a table that takes the focus itself, where the heart has a shortcut instead of a Tab stop on every row.
    tabindex?: number;
  };
  let {
    on,
    onclick,
    title,
    desktop = false,
    shortcut,
    labelled = false,
    size = 20,
    look = "row",
    tabindex,
  }: Props = $props();

  const name = $derived(title ? `Favourite: ${title}` : "Favourite");
</script>

{#snippet heart(props: Record<string, unknown>)}
  <button
    {...props}
    type="button"
    class={look === "bar" ? "icon-button heart" : "heart row"}
    class:labelled
    class:on
    aria-pressed={on}
    {tabindex}
    aria-label={labelled ? undefined : name}
    onclick={desktop ? (props.onclick as (e: MouseEvent) => void) : onclick}
  >
    <HeartIcon {size} fill={on ? "currentColor" : "none"} aria-hidden="true" />
    {#if labelled}<span>Favourite</span>{/if}
  </button>
{/snippet}

{#if desktop}
  <Tooltip text={favouriteLabel(on)} {shortcut} {onclick}>
    {#snippet trigger({ props })}{@render heart(props)}{/snippet}
  </Tooltip>
{:else}
  {@render heart({})}
{/if}

<style>
  .row {
    flex: none;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: var(--tap);
    height: var(--tap);
    padding: 0;
    border: 0;
    border-radius: var(--radius-pill);
    background: transparent;
    color: var(--muted);
    transition:
      background var(--duration-quick) var(--ease-out),
      color var(--duration-quick) var(--ease-out);
  }

  :global(:root[data-interface="desktop"]) .row {
    width: var(--space-6);
    height: var(--space-6);
  }

  /* As the song view's other actions in a wide window: a labelled pill. */
  .labelled {
    width: auto;
    gap: var(--space-2);
    padding: 0 var(--space-4);
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--fg);
    font: inherit;
    font-weight: 600;
  }

  .row:hover {
    background: var(--surface-strong);
    color: var(--fg);
  }

  .on,
  .on:hover,
  .labelled.on :global(svg) {
    color: var(--spark);
  }

  .labelled.on {
    color: var(--fg);
  }
</style>
