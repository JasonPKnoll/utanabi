<script lang="ts">
  import { Service as Songs } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import { Service as Study } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
  import { account, Feature, hasFeature } from "../lib/account.svelte";
  import { holdKeyboard } from "../lib/keyboard";
  import { homeHref, pinnedHref, searchHref, settingsHref } from "../lib/route";
  import Wordmark from "./Wordmark.svelte";

  // The expanded layout's navigation, beside every screen: Library, Search, and Pinned (on the beta), with Settings
  // and who's signed in at the foot, a click away instead of behind Back. As a rail, on the song and lessons, it's
  // the same links as icons alone, so the lyrics get the room. active is the route the screen is on.
  let { rail = false, active }: { rail?: boolean; active: string } = $props();

  const pins = hasFeature(Feature.Pins);
  let pinsDue = $state(0);
  let searchOn = $state(true);

  $effect(() => {
    if (pins) {
      Study.PinCount()
        .then((c) => (pinsDue = c.due))
        .catch(() => (pinsDue = 0));
    }
    // Only whether the link shows: the search screen says the rest.
    Songs.SearchSources()
      .then((names) => (searchOn = (names ?? []).length > 0))
      .catch(() => (searchOn = true));
  });

  // The screens each link stands for: a song, its study, and its lessons belong to the library.
  const inLibrary = ["home", "song", "study", "learn", "quiz", "add"];
  const inSettings = ["settings", "about", "admin", "invites", "tools"];
</script>

{#snippet icon(name: "library" | "search" | "pin" | "settings")}
  <svg
    width="20"
    height="20"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    {#if name === "library"}
      <path d="M9 18V5l12-2v13" /><circle cx="6" cy="18" r="3" /><circle cx="18" cy="16" r="3" />
    {:else if name === "search"}
      <circle cx="11" cy="11" r="7" /><line x1="21" y1="21" x2="16.65" y2="16.65" />
    {:else if name === "pin"}
      <path d="M9 3h6l-1 6 4 4H6l4-4z" /><line x1="12" y1="13" x2="12" y2="21" />
    {:else}
      <circle cx="12" cy="12" r="3" /><path
        d="M12 2v3M12 19v3M4.2 4.2l2.1 2.1M17.7 17.7l2.1 2.1M2 12h3M19 12h3M4.2 19.8l2.1-2.1M17.7 6.3l2.1-2.1"
      />
    {/if}
  </svg>
{/snippet}

<nav class="sidebar" class:rail aria-label="Main">
  <a class="mark" href={homeHref} aria-label="Utanabi, your library">
    {#if rail}<span class="glyph" aria-hidden="true">歌</span>{:else}<Wordmark size="1.6rem" />{/if}
  </a>
  <a
    class="item"
    href={homeHref}
    aria-current={inLibrary.includes(active) ? "page" : undefined}
    aria-label={rail ? "Library" : undefined}
  >
    {@render icon("library")}{#if !rail}<span>Library</span>{/if}
  </a>
  {#if searchOn}
    <a
      class="item"
      href={searchHref}
      onclick={() => holdKeyboard()}
      aria-current={active === "search" ? "page" : undefined}
      aria-label={rail ? "Search songs" : undefined}
    >
      {@render icon("search")}{#if !rail}<span>Search songs</span>{/if}
    </a>
  {/if}
  {#if pins}
    <a
      class="item"
      href={pinnedHref}
      aria-current={active === "pinned" ? "page" : undefined}
      aria-label={rail ? (pinsDue > 0 ? `Pinned lines, ${pinsDue} to practise` : "Pinned lines") : undefined}
    >
      {@render icon("pin")}
      {#if !rail}<span class="grow">Pinned lines</span>{/if}
      {#if pinsDue > 0}<span class="badge" aria-hidden={rail}>{pinsDue > 99 ? "99+" : pinsDue}</span>{/if}
    </a>
  {/if}
  <span class="space"></span>
  <a
    class="item"
    href={settingsHref}
    aria-current={inSettings.includes(active) ? "page" : undefined}
    aria-label={rail ? "Settings" : undefined}
  >
    {@render icon("settings")}{#if !rail}<span>Settings</span>{/if}
  </a>
  {#if !rail && account.me?.mode === "server" && account.me.user}
    <p class="who">
      <span class="avatar" aria-hidden="true">{account.me.user.slice(0, 1).toUpperCase()}</span>
      <span class="name">
        <span>{account.me.user}</span>
        <span class="role">
          {[account.me.admin ? "Admin" : "", account.features.length > 0 ? "Beta" : ""].filter(Boolean).join(" · ")}
        </span>
      </span>
    </p>
  {/if}
</nav>

<style>
  .sidebar {
    position: sticky;
    top: 0;
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    gap: 4px;
    width: var(--sidebar-width);
    height: 100dvh;
    padding: max(20px, env(safe-area-inset-top)) 14px 16px;
    border-right: 1px solid var(--border);
    background: color-mix(in srgb, var(--surface) 55%, var(--bg));
    overflow-y: auto;
  }

  .rail {
    align-items: center;
    padding-inline: 0;
  }

  .mark {
    display: flex;
    align-items: center;
    min-height: 56px;
    margin: 0 10px 14px;
    color: var(--fg);
    text-decoration: none;
  }

  .rail .mark {
    justify-content: center;
    width: var(--tap);
    margin-inline: 0;
  }

  .glyph {
    color: var(--accent);
    font-size: 1.5rem;
    font-weight: 700;
  }

  .item {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: var(--tap);
    padding: 0 12px;
    border-radius: 12px;
    color: var(--muted);
    font-weight: 600;
    text-decoration: none;
  }

  .rail .item {
    position: relative;
    justify-content: center;
    width: var(--tap);
    padding: 0;
  }

  .item:hover {
    background: var(--surface);
    color: var(--fg);
  }

  .item[aria-current="page"] {
    background: var(--surface-strong);
    color: var(--fg);
  }

  .grow {
    flex: 1;
  }

  .badge {
    min-width: 22px;
    padding: 2px 7px;
    box-sizing: border-box;
    border-radius: 11px;
    background: var(--accent);
    color: var(--on-accent);
    font-size: 0.75rem;
    font-weight: 700;
    text-align: center;
  }

  .rail .badge {
    position: absolute;
    top: 2px;
    right: -4px;
    min-width: 18px;
    padding: 0 5px;
    font-size: 0.6875rem;
    line-height: 18px;
  }

  .space {
    flex: 1;
  }

  .who {
    display: flex;
    align-items: center;
    gap: 10px;
    margin: 6px 0 0;
    padding: 12px 12px 0;
    border-top: 1px solid var(--border);
  }

  .avatar {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    border-radius: 16px;
    background: var(--surface-strong);
    font-size: 0.8125rem;
    font-weight: 700;
  }

  .name {
    display: flex;
    flex-direction: column;
    min-width: 0;
    font-size: 0.875rem;
    font-weight: 600;
    line-height: 1.3;
  }

  .name > span:first-child {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .role {
    color: var(--muted);
    font-size: 0.75rem;
    font-weight: 500;
  }
</style>
