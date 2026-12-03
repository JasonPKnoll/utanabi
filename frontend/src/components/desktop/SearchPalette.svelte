<script lang="ts">
  import BookOpenIcon from "@lucide/svelte/icons/book-open";
  import GlobeIcon from "@lucide/svelte/icons/globe";
  import HistoryIcon from "@lucide/svelte/icons/history";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import SearchIcon from "@lucide/svelte/icons/search";
  import XIcon from "@lucide/svelte/icons/x";
  import { untrack } from "svelte";
  import { Service as Songs } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import { liveSearch } from "../../lib/liveSearch";
  import { initial } from "../../lib/lyrics";
  import {
    matchesShown,
    moveActive,
    optionHref,
    palette,
    paletteGroups,
    type PaletteOption,
  } from "../../lib/palette.svelte";
  import { Recents } from "../../lib/recents.svelte";
  import { songHref } from "../../lib/route";
  import { noFilters } from "../../lib/songList";

  // The desktop's search palette, over everything, that Ctrl or Cmd+K and the sidebar's search open (lib/palette):
  // a field, then your recent searches and songs, and as you type the songs of your library that match, looking it up
  // in the dictionary, searching online for it, and adding a song. The arrow keys move, Enter opens, and Escape closes.
  // A native modal <dialog>, so focus stays inside it, and goes back to whatever had it before unless the palette took
  // you somewhere. The field is a combobox over one listbox of options, so a screen reader hears the option the arrows
  // are on.
  // Mounted once, in App.svelte, on the desktop only.
  const id = $props.id();
  let dialog: HTMLDialogElement | undefined = $state();
  let field: HTMLInputElement | undefined = $state();

  const recents = new Recents();
  let query = $state("");
  let matches = $state<{ id: number; title: string; artist: string }[] | null>(null);
  let matched = $state(0);
  let searchOn = $state(true);
  let active = $state(0);

  const groups = $derived(
    paletteGroups({ query, searches: recents.searches, recentSongs: recents.songs, matches, searchOn }),
  );
  const options = $derived(groups.flatMap((g) => g.options));
  const current = $derived(options[active]);
  const noMatches = $derived(query.trim() !== "" && matches !== null && matches.length === 0);

  const live = liveSearch({
    run: (q) => Songs.ListPage({ query: q, sort: "", limit: matchesShown, cursor: "" }, noFilters),
    onbusy: () => {},
    onresult: (_q, page) => {
      matches = page.items ?? [];
      matched = page.matched;
    },
    // Your songs are a help here: a failure leaves them out, and the rest still works.
    onerror: () => (matches = []),
    onclear: () => (matches = null),
    wait: 120,
  });

  // Whether it closed by taking you somewhere, where the focus belongs to the next screen.
  let went = false;

  // Closes it, then and there: it doesn't wait on the dialog's close event, which the browser doesn't always send.
  // Going somewhere closes it before the next screen takes the focus, which a modal dialog would refuse.
  function close(goingSomewhere = false) {
    went ||= goingSomewhere;
    dialog?.close();
    palette.open = false;
  }

  // Opening it, once each time: only the palette opening and its dialog being there run this again.
  $effect(() => {
    const open = dialog;
    if (!palette.open || !open) {
      return;
    }
    const opener = document.activeElement;
    went = false;
    const onHashChange = () => close(true);
    window.addEventListener("hashchange", onHashChange);
    untrack(() => {
      query = "";
      matches = null;
      active = 0;
      void recents.load();
      Songs.SearchSources()
        .then((names) => (searchOn = (names ?? []).length > 0))
        .catch(() => (searchOn = true));
    });
    open.showModal();
    open.querySelector("input")?.focus();
    return () => {
      window.removeEventListener("hashchange", onHashChange);
      live.type("");
      if (!went && opener instanceof HTMLElement && opener.isConnected) {
        opener.focus();
      }
    };
  });

  // Leaving the desktop interface, or signing out, takes the palette with it, closed.
  $effect(() => () => {
    live.stop();
    palette.open = false;
  });

  // A new set of options starts at the first. Compared as text, so the same options read again keep your place.
  const optionIds = $derived(options.map((o) => o.id).join(" "));
  $effect(() => {
    void optionIds;
    void query;
    active = 0;
  });

  // The option the arrows are on stays in view; on the first, so does its group's label above it.
  $effect(() => {
    if (active === 0) {
      document.getElementById(`${id}-list`)?.scrollTo({ top: 0 });
    } else if (current) {
      document.getElementById(`${id}-${current.id}`)?.scrollIntoView({ block: "nearest" });
    }
  });

  function choose(option: PaletteOption) {
    const q = query.trim();
    switch (option.kind) {
      case "recent":
        query = option.query;
        live.now(option.query);
        recents.add(option.query);
        field?.focus();
        return;
      case "clear":
        recents.clear();
        field?.focus();
        return;
      case "song":
        if (q !== "") {
          recents.add(q);
        }
        close(true);
        window.location.hash = songHref(option.songId);
        return;
      case "online":
        if (option.query !== "") {
          recents.add(option.query);
        }
        break;
    }
    const href = optionHref(option);
    if (href !== null) {
      close(true);
      window.location.hash = href;
    }
  }

  function onkeydown(event: KeyboardEvent) {
    if (event.isComposing) {
      return;
    }
    // Escape closes it at once, without waiting on the browser's own cancel, which can want a second press.
    if (event.key === "Escape") {
      event.preventDefault();
      close();
    } else if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      active = moveActive(active, options.length, event.key === "ArrowDown" ? 1 : -1);
    } else if (event.key === "Home" && event.target !== field) {
      active = 0;
    } else if (event.key === "Enter" && current) {
      event.preventDefault();
      choose(current);
    }
  }

  // A click on the dimmed window around it closes it, as a click outside a menu does.
  function onclick(event: MouseEvent) {
    if (event.target === dialog) {
      close();
    }
  }

  function label(option: PaletteOption): string {
    switch (option.kind) {
      case "recent":
        return option.query;
      case "song":
        return option.title;
      case "clear":
        return "Clear recent searches";
      case "online":
        return option.query === "" ? "Search online" : `Search online for “${option.query}”`;
      case "lookup":
        return `Look up “${option.query}” in the dictionary`;
      case "add":
        return "Add your own lyrics";
    }
  }
</script>

{#if palette.open}
  <dialog
    bind:this={dialog}
    class="palette"
    aria-label="Search or add songs"
    onclose={(event) => {
      // The browser may send a closed dialog's close event late, once the palette is open again in a new one.
      if (event.currentTarget === dialog) {
        palette.open = false;
      }
    }}
    {onclick}
    {onkeydown}
  >
    <div class="field">
      <SearchIcon size={18} class="glass" />
      <input
        bind:this={field}
        bind:value={query}
        oninput={() => live.type(query)}
        type="text"
        role="combobox"
        aria-expanded="true"
        aria-controls={`${id}-list`}
        aria-autocomplete="list"
        aria-activedescendant={current ? `${id}-${current.id}` : undefined}
        aria-label="Search your songs, or find one online"
        placeholder="Search your songs, or find one online"
        autocomplete="off"
        spellcheck="false"
        enterkeyhint="go"
      />
      <button type="button" class="close" aria-label="Close" onclick={() => close()}>
        <XIcon size={16} />
      </button>
    </div>

    {#if noMatches}
      <p class="none" role="status">None of your songs match “{query.trim()}”.</p>
    {/if}
    <div class="list" id={`${id}-list`} role="listbox" aria-label="Results">
      {#each groups as group (group.id)}
        <div class="group" role="group" aria-labelledby={`${id}-g-${group.id}`}>
          <span class="label" id={`${id}-g-${group.id}`} role="presentation"
            >{group.label}{#if group.id === "songs" && matched > group.options.length}<span class="count">
                {group.options.length} of {matched}</span
              >{/if}</span
          >
          {#each group.options as option (option.id)}
            {@const at = options.indexOf(option)}
            <div
              id={`${id}-${option.id}`}
              class="option"
              class:quiet={option.kind === "clear"}
              role="option"
              tabindex="-1"
              aria-selected={at === active}
              onpointermove={() => (active = at)}
              onpointerdown={(e) => e.preventDefault()}
              onclick={() => choose(option)}
              onkeydown={() => {}}
            >
              {#if option.kind === "song"}
                <span class="tile" aria-hidden="true">{initial(option.title)}</span>
              {:else}
                <span class="icon" aria-hidden="true">
                  {#if option.kind === "recent"}<HistoryIcon size={16} />{:else if option.kind === "clear"}<XIcon
                      size={16}
                    />{:else if option.kind === "online"}<GlobeIcon
                      size={16}
                    />{:else if option.kind === "lookup"}<BookOpenIcon size={16} />{:else}<PlusIcon size={16} />{/if}
                </span>
              {/if}
              <span class="text">
                <span class="title">{label(option)}</span>
                {#if option.kind === "song"}<span class="sub">{option.artist || "Unknown artist"}</span
                  >{:else if option.kind === "add"}<span class="sub">When a song can't be found</span>{/if}
              </span>
            </div>
          {/each}
        </div>
      {/each}
    </div>

    <p class="keys" aria-hidden="true">
      <span><kbd>↑</kbd><kbd>↓</kbd> to move</span>
      <span><kbd>Enter</kbd> to open</span>
      <span><kbd>Esc</kbd> to close</span>
    </p>
  </dialog>
{/if}

<style>
  .palette {
    width: min(600px, calc(100vw - 2 * var(--space-5)));
    max-height: min(640px, calc(100dvh - 2 * var(--space-7)));
    box-sizing: border-box;
    margin: 12dvh auto auto;
    padding: 0;
    border: 1px solid var(--hairline-strong);
    border-radius: var(--radius-card);
    background: var(--surface);
    color: var(--fg);
    overflow: hidden;
    animation: palette-in var(--duration-panel) var(--ease-out);
  }

  .palette[open] {
    display: flex;
    flex-direction: column;
  }

  .palette::backdrop {
    background: rgb(0 0 0 / 45%);
  }

  @keyframes palette-in {
    from {
      opacity: 0;
      transform: scale(0.98);
    }
  }

  .field {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-3) var(--space-3) var(--space-4);
    border-bottom: 1px solid var(--hairline);
    color: var(--muted);
  }

  .field :global(.glass) {
    flex: none;
  }

  input {
    flex: 1;
    min-width: 0;
    height: var(--space-6);
    padding: 0;
    border: 0;
    outline: none;
    background: transparent;
    color: var(--fg);
    font-size: var(--text-title);
  }

  input::placeholder {
    color: var(--muted);
  }

  .close {
    display: inline-flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: var(--space-6);
    height: var(--space-6);
    padding: 0;
    border: 0;
    border-radius: var(--radius-control);
    background: transparent;
    color: var(--muted);
    transition: background var(--duration-quick) var(--ease-out);
  }

  .close:hover {
    background: var(--surface-strong);
    color: var(--fg);
  }

  .list {
    flex: 1;
    min-height: 0;
    padding: var(--space-2);
    overflow-y: auto;
  }

  .none {
    margin: 0;
    padding: var(--space-3) var(--space-4) 0;
    color: var(--muted);
    font-size: var(--text-small);
  }

  .group + .group {
    margin-top: var(--space-2);
    padding-top: var(--space-2);
    border-top: 1px solid var(--hairline);
  }

  .label {
    display: block;
    padding: var(--space-2) var(--space-2) var(--space-1);
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
    user-select: none;
  }

  .count {
    font-weight: 500;
    letter-spacing: 0;
    text-transform: none;
    font-variant-numeric: tabular-nums;
  }

  .option {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: 40px;
    padding: var(--space-1) var(--space-2);
    border-radius: var(--radius-control);
    font-size: var(--text-body);
    outline: none;
    transition: background var(--duration-quick) var(--ease-out);
  }

  .option[aria-selected="true"] {
    background: var(--surface-strong);
  }

  /* The option the arrows are on, ringed as focus is: the field keeps the real focus. */
  .palette:focus-within .option[aria-selected="true"] {
    box-shadow: inset 0 0 0 2px var(--link);
  }

  .quiet {
    color: var(--muted);
  }

  .icon,
  .tile {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: var(--space-6);
    height: var(--space-6);
    border-radius: var(--radius-control);
    color: var(--muted);
  }

  .tile {
    background: var(--surface-strong);
    color: var(--link);
    font-weight: 700;
  }

  .text {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-width: 0;
    line-height: 1.3;
  }

  .title,
  .sub {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .option:not(.quiet) .title {
    font-weight: 600;
  }

  .sub {
    color: var(--muted);
    font-size: var(--text-small);
  }

  .keys {
    display: flex;
    gap: var(--space-4);
    margin: 0;
    padding: var(--space-2) var(--space-4);
    border-top: 1px solid var(--hairline);
    color: var(--muted);
    font-size: var(--text-label);
    user-select: none;
  }

  kbd {
    display: inline-block;
    min-width: 20px;
    box-sizing: border-box;
    margin-right: var(--space-1);
    padding: 0 var(--space-1);
    border: 1px solid var(--hairline-strong);
    border-radius: var(--space-1);
    background: var(--surface-strong);
    color: var(--fg);
    font: inherit;
    line-height: 18px;
    text-align: center;
  }
</style>
