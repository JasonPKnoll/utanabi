<script lang="ts">
  import BookOpenIcon from "@lucide/svelte/icons/book-open";
  import CircleUserIcon from "@lucide/svelte/icons/circle-user";
  import EighthNotesIcon from "@lucide/svelte/icons/eighth-notes";
  import { Service as Study } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
  import { resumeLast, shown, togglePlay, watchSpotify } from "../../lib/nowPlaying.svelte";
  import type { Route } from "../../lib/route";
  import { tabOf, tabs } from "../../lib/tabs.svelte";
  import { toastError } from "../../lib/toasts.svelte";
  import { activateWebPlayer, webPlayer } from "../../lib/webPlayer.svelte";
  import MiniPlayer from "./MiniPlayer.svelte";

  // The phone's way between its three spaces, at the bottom in thumb reach, with the song playing in a mini player
  // above it. Learn carries how much is due today, word cards and pinned lines together (today's review), asked again
  // on every move, so studying brings it down. Its height, mini player and all, is --tab-bar on the page, so screens keep clear of it.
  let { route }: { route: Route } = $props();

  const icons = { library: EighthNotesIcon, learn: BookOpenIcon, you: CircleUserIcon };

  let active = $derived(tabOf(route.name));
  let song = $derived(shown());
  let due = $state(0);
  let height = $state(0);

  $effect(() => {
    const root = document.documentElement;
    root.style.setProperty("--tab-bar", `${height}px`);
    return () => root.style.setProperty("--tab-bar", "0px");
  });

  $effect(() => watchSpotify());

  // With nothing playing, the mini player offers the song you played last, at its line.
  $effect(() => {
    if (!song) {
      void resumeLast();
    }
  });

  $effect(() => {
    void route;
    let stale = false;
    // Only a hint, so a failure leaves the count off.
    Study.Due()
      .then((c) => {
        if (!stale) {
          due = c.words + c.pins;
        }
      })
      .catch(() => {
        if (!stale) {
          due = 0;
        }
      });
    return () => {
      stale = true;
    };
  });

  function toggle() {
    // The page's own Spotify player may make sound only from a tap, on a phone; this is the tap.
    if (webPlayer.status === "ready") {
      activateWebPlayer();
    }
    togglePlay().catch(toastError);
  }
</script>

<div class="tab-bar" bind:clientHeight={height}>
  {#if song}
    <div class="player"><MiniPlayer {song} ontoggle={toggle} /></div>
  {/if}
  <nav aria-label="Main">
    {#each tabs as tab (tab.id)}
      {@const Icon = icons[tab.id]}
      {@const count = tab.id === "learn" && active !== "learn" ? due : 0}
      <a class="tab" href={tab.href} aria-current={active === tab.id ? "page" : undefined}>
        <span class="icon">
          <Icon size={24} />
          {#if count > 0}<span class="badge" aria-hidden="true">{count > 99 ? "99+" : count}</span>{/if}
        </span>
        {tab.label}{#if count > 0}<span class="visually-hidden">, {count} due today</span>{/if}
      </a>
    {/each}
  </nav>
</div>

<style>
  .tab-bar {
    position: fixed;
    right: 0;
    bottom: 0;
    left: 0;
    z-index: 20;
    background: var(--bg);
  }

  .player {
    max-width: 640px;
    margin: 0 auto;
    padding: var(--space-2) max(var(--space-4), env(safe-area-inset-right)) var(--space-2)
      max(var(--space-4), env(safe-area-inset-left));
    border-top: 1px solid var(--hairline);
  }

  nav {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    padding: var(--space-1) max(var(--space-2), env(safe-area-inset-right))
      max(var(--space-2), env(safe-area-inset-bottom)) max(var(--space-2), env(safe-area-inset-left));
    border-top: 1px solid var(--hairline);
  }

  .tab {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: var(--space-1);
    min-height: 52px;
    border-radius: var(--radius-control);
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 600;
    line-height: 1;
    text-decoration: none;
    transition: color var(--duration-quick) var(--ease-out);
  }

  .tab:hover {
    color: var(--fg);
  }

  .tab[aria-current="page"] {
    color: var(--link);
    font-weight: 650;
  }

  .tab:focus-visible {
    outline-offset: calc(-1 * var(--focus-offset));
  }

  .icon {
    position: relative;
    display: flex;
  }

  .badge {
    position: absolute;
    top: calc(-1 * var(--space-1));
    left: calc(100% - var(--space-2));
    box-sizing: border-box;
    min-width: 20px;
    height: 18px;
    padding: 0 var(--space-1);
    border-radius: var(--radius-pill);
    background: var(--fg);
    color: var(--bg);
    font-size: var(--text-label);
    font-variant-numeric: tabular-nums;
    font-weight: 750;
    line-height: 18px;
    text-align: center;
  }
</style>
