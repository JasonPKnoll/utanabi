<script lang="ts">
  import ArrowDownIcon from "@lucide/svelte/icons/arrow-down";
  import ArrowUpIcon from "@lucide/svelte/icons/arrow-up";
  import ChevronDownIcon from "@lucide/svelte/icons/chevron-down";
  import ListFilterIcon from "@lucide/svelte/icons/list-filter";
  import PanelRightIcon from "@lucide/svelte/icons/panel-right";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import { untrack } from "svelte";
  import AddToPlaylist from "../../components/AddToPlaylist.svelte";
  import PlaylistName from "../../components/PlaylistName.svelte";
  import type { Summary } from "../../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import FavouriteButton from "../../components/FavouriteButton.svelte";
  import Button from "../../components/kit/Button.svelte";
  import ContextMenu from "../../components/kit/ContextMenu.svelte";
  import EmptyState from "../../components/kit/EmptyState.svelte";
  import Menu from "../../components/kit/Menu.svelte";
  import type { MenuEntry } from "../../components/kit/menu";
  import NoResults from "../../components/kit/NoResults.svelte";
  import Popover from "../../components/kit/Popover.svelte";
  import VirtualList from "../../components/kit/VirtualList.svelte";
  import { playedLabel } from "../../lib/lastPlayed";
  import {
    addedRange,
    addedRanges,
    addedSince,
    counted,
    filterNames,
    formatLength,
    LibraryScreen,
    songMeta,
  } from "../../lib/library.svelte";
  import { initial } from "../../lib/lyrics";
  import { placeholderSongs } from "../../lib/placeholders";
  import {
    carriesSongs,
    deletePlaylist,
    dragged,
    endSongDrag,
    playlists,
    renamePlaylist,
    startSongDrag,
  } from "../../lib/playlists.svelte";
  import { openPalette } from "../../lib/palette.svelte";
  import { addHref, homeHref, learnHref, playlistHref, songHref, type LibraryView } from "../../lib/route";
  import { formatKeys, inField, register } from "../../lib/shortcuts.svelte";
  import type { SongSort } from "../../lib/songList";

  // The Library on the desktop: a toolbar with the place's name, its count, a filter field, and Add a song; filter
  // chips with how many songs match and Clear; a table of the songs, read a page at a time as it scrolls and drawn
  // only where it's in view, sorted by a column's header; and a details pane for the song selected, with Play and
  // Study this song. A click selects a row, Shift-click a run, Cmd or Ctrl-click one more; the arrow keys move, Enter
  // opens, F favourites what's selected, and right-click has the same actions. view is the sidebar's place: every
  // song, your favourites, or the songs you've played, the latest first.
  //
  // With a playlist it's that playlist's songs, in its order: rows drag to a new place (or Alt and an arrow key move
  // the selection), Remove from playlist takes them out with Undo, and the toolbar renames or deletes it. Anywhere,
  // rows drag onto a playlist in the sidebar, and Add to playlist (right-click, or the details pane) puts the
  // selection in one.
  let { view, playlist = 0 }: { view?: LibraryView; playlist?: number } = $props();

  const screen = untrack(() => new LibraryScreen(view, "desktop", {}, playlist));
  const list = screen.list;
  void screen.load();
  void screen.loadSearchOn();
  void screen.loadProgress();
  void screen.loadPlaylist();
  $effect(() => () => screen.stop());

  // Another screen's change to playlists (or an Undo) reads this one again.
  $effect(() => {
    void playlists.changed;
    untrack(() => screen.refresh());
  });

  let adding = $state<Summary[] | null>(null);
  let renaming = $state(false);
  // Where a drag within the playlist would put its songs: just before this song, 0 for the end, or null for nowhere.
  let dropBefore = $state<number | null>(null);

  // A new search, sort, or filter keeps only the selected songs still shown.
  $effect(() => {
    void list.items;
    untrack(() => screen.prune());
  });

  const heading = $derived(
    screen.playlistId > 0
      ? (screen.playlist?.name ?? "Playlist")
      : screen.recent
        ? "Recently played"
        : screen.onlyFavourites
          ? "Favourites"
          : "Songs",
  );
  // The place's own count: every song, or every one in the view, whatever's searched or filtered.
  let viewCount = $state<number | null>(null);
  $effect(() => {
    if (list.loaded && !list.narrowed) {
      viewCount = screen.view === undefined || screen.playlistId > 0 ? list.total : list.matched;
    } else if (list.loaded && (screen.view === undefined || screen.playlistId > 0)) {
      viewCount = list.total;
    }
  });
  const narrowedBy = $derived(filterNames(list.filters, screen.base));

  // The details pane shows by itself where there's room beside a table that keeps its columns; the toolbar's
  // Details shows or hides it.
  let width = $state(0);
  let details = $state<boolean | null>(null);
  const showDetails = $derived(details ?? width >= 1100);

  let table: HTMLElement | undefined = $state();
  let grid: VirtualList<Summary> | undefined = $state();
  let filterField: HTMLInputElement | undefined = $state();
  let artistOpen = $state(false);
  let artistDraft = $state("");

  const rowId = (id: number) => `library-song-${id}`;
  const active = $derived(screen.selection.focus === null ? undefined : rowId(screen.selection.focus));

  // The columns the server can sort by, each its own way: A to Z, shortest first, or the latest played first.
  const columnSorts: { label: string; sort: SongSort; descending?: boolean; className: string }[] = [
    { label: "Title", sort: "title", className: "c-title" },
    { label: "Artist", sort: "artist", className: "c-artist" },
    { label: "Length", sort: "length", className: "c-length" },
  ];
  const sortNames: Record<SongSort, string> = {
    playlist: "Playlist order",
    added: "Date added",
    title: "Title",
    artist: "Artist",
    length: "Length",
    played: "Last played",
  };
  // The sorts on offer: a playlist's own order only for a playlist.
  const sortChoices = $derived(
    (Object.keys(sortNames) as SongSort[]).filter((s) => s !== "playlist" || screen.playlistId > 0),
  );
  const firstSort: SongSort = untrack(() => (screen.playlistId > 0 ? "playlist" : "added"));

  // A column's header sorts by it; again, back to where it started: the newest added first, or the playlist's order.
  function sortBy(sort: SongSort) {
    void list.setSort(list.sort === sort ? firstSort : sort);
  }

  function open(song: Summary | undefined) {
    if (song) {
      screen.playFrom(song.id);
      window.location.hash = songHref(song.id);
    }
  }

  // Keeps the row the keyboard is on in view.
  function reveal() {
    const at = list.items.findIndex((s) => s.id === screen.selection.focus);
    if (at >= 0) {
      grid?.scrollToIndex(at);
    }
    grid?.focus();
  }

  function rowClick(event: MouseEvent, song: Summary) {
    screen.select(song.id, { shift: event.shiftKey, toggle: event.metaKey || event.ctrlKey });
    grid?.focus();
  }

  // Right-click acts on the selection, or on the row under the pointer when it isn't selected.
  function rowMenu(song: Summary) {
    if (!screen.selection.ids.includes(song.id)) {
      screen.select(song.id);
    }
  }

  function toggleFavourites() {
    const songs = screen.selected;
    if (songs.length > 0) {
      void screen.setFavourites(
        songs.map((s) => s.id),
        !songs.every((s) => s.favourite),
      );
    }
  }

  function showArtist(artist: string) {
    void list.setFilters({ artist: artist.trim() });
    artistOpen = false;
  }

  const favouriteAction = $derived.by(() => {
    const songs = screen.selected;
    const n = songs.length;
    const on = n > 0 && songs.every((s) => s.favourite);
    if (n > 1) {
      return on ? `Remove ${n} songs from favourites` : `Add ${n} songs to favourites`;
    }
    return on ? "Remove from favourites" : "Add to favourites";
  });

  function step(direction: -1 | 1) {
    void screen.step(direction).then((ok) => ok && reveal());
  }

  // The playlist's own actions, for a selection: move it, or take it out.
  const playlistEntries = $derived.by((): MenuEntry[] => {
    const songs = screen.selected;
    if (screen.playlistId <= 0 || songs.length === 0) {
      return [];
    }
    return [
      { separator: true },
      ...(screen.canReorder
        ? [
            { label: "Move up", shortcut: formatKeys("Alt+ArrowUp"), onselect: () => step(-1) },
            { label: "Move down", shortcut: formatKeys("Alt+ArrowDown"), onselect: () => step(1) },
          ]
        : []),
      {
        label: songs.length > 1 ? `Remove ${songs.length} songs from playlist` : "Remove from playlist",
        shortcut: formatKeys("Delete"),
        onselect: () => void screen.takeOut(songs),
      },
    ];
  });

  // The right-click menu: the same actions as the details pane and the keyboard.
  const menu = $derived.by((): MenuEntry[] => {
    const songs = screen.selected;
    const favourite: MenuEntry = { label: favouriteAction, shortcut: "F", onselect: toggleFavourites };
    const toPlaylist: MenuEntry = { label: "Add to playlist…", onselect: () => (adding = songs) };
    // In a playlist, Delete takes songs out of it; elsewhere it deletes them.
    const remove: MenuEntry = {
      label: songs.length > 1 ? `Delete ${songs.length} songs` : "Delete song",
      danger: true,
      shortcut: screen.playlistId > 0 ? undefined : formatKeys("Delete"),
      onselect: () => void screen.deleteSongs(songs),
    };
    const song = songs[0];
    if (songs.length !== 1 || !song) {
      return songs.length > 1 ? [favourite, toPlaylist, ...playlistEntries, { separator: true }, remove] : [];
    }
    return [
      { label: "Play", shortcut: formatKeys("Enter"), onselect: () => open(song) },
      {
        label: "Study this song",
        onselect: () => {
          window.location.hash = learnHref(song.id);
        },
      },
      { separator: true },
      favourite,
      toPlaylist,
      ...(song.artist ? [{ label: `Show songs by ${song.artist}`, onselect: () => showArtist(song.artist) }] : []),
      ...playlistEntries,
      { separator: true },
      remove,
    ];
  });

  // A drag of a row carries the selection, or the row alone when it isn't selected: onto a playlist in the sidebar,
  // or, in a playlist in its own order, to a new place in it.
  function dragStart(event: DragEvent, song: Summary) {
    if (!screen.selection.ids.includes(song.id)) {
      screen.select(song.id);
    }
    startSongDrag(event, screen.selected);
  }

  function dragEnd() {
    endSongDrag();
    dropBefore = null;
  }

  // Over a row's top half, the songs go before it; over its bottom half, before the next.
  function dragOverRow(event: DragEvent, index: number) {
    if (!screen.canReorder || !carriesSongs(event)) {
      return;
    }
    event.preventDefault();
    if (event.dataTransfer) {
      event.dataTransfer.dropEffect = "move";
    }
    const box = (event.currentTarget as HTMLElement).getBoundingClientRect();
    const after = event.clientY > box.top + box.height / 2;
    const target = after ? list.items[index + 1] : list.items[index];
    dropBefore = target ? target.id : list.hasMore ? null : 0;
  }

  function dropOnRow(event: DragEvent) {
    if (!screen.canReorder || !carriesSongs(event) || dropBefore === null) {
      return;
    }
    event.preventDefault();
    const ids = dragged.songs.map((s) => s.id);
    const before = dropBefore;
    dragEnd();
    void screen.moveTo(ids, before);
  }

  async function savePlaylistName(name: string): Promise<boolean> {
    const pl = screen.playlist;
    if (!pl) {
      return false;
    }
    const renamed = await renamePlaylist(pl, name);
    if (renamed) {
      screen.playlist = renamed;
    }
    return renamed !== null;
  }

  // The table's keys, only while it has the focus (or nothing does), so Enter on a button stays the button's.
  function inTable(event: KeyboardEvent): boolean {
    const target = event.target as HTMLElement | null;
    if (!target || target === document.body) {
      return list.items.length > 0;
    }
    const role = target.getAttribute("role");
    return !!table?.contains(target) && (role === "grid" || role === "row");
  }

  function keys(step: number, widen: boolean) {
    return (event: KeyboardEvent) => {
      if (!inTable(event)) {
        return false;
      }
      screen.move(step, widen);
      reveal();
    };
  }

  $effect(() => {
    const stops = [
      register("library-filter", "Mod+F", "Filter the songs", "Library", () => filterField?.focus()),
      register("library-down", "ArrowDown", "Next song", "Library", keys(1, false)),
      register("library-up", "ArrowUp", "Previous song", "Library", keys(-1, false)),
      register("library-down-too", "Shift+ArrowDown", "Select the next song too", "Library", keys(1, true)),
      register("library-up-too", "Shift+ArrowUp", "Select the previous song too", "Library", keys(-1, true)),
      register("library-first", "Home", "First song", "Library", (event) => {
        if (!inTable(event)) {
          return false;
        }
        screen.jump(false);
        reveal();
      }),
      register("library-last", "End", "Last song read so far", "Library", (event) => {
        if (!inTable(event)) {
          return false;
        }
        screen.jump(true);
        reveal();
      }),
      register("library-open", "Enter", "Play the song", "Library", (event) => {
        if (!inTable(event) || !screen.current) {
          return false;
        }
        open(screen.current);
      }),
      register("library-all", "Mod+A", "Select every song shown", "Library", (event) => {
        if (inField(event.target) || !inTable(event)) {
          return false;
        }
        screen.selectAll();
      }),
      register("library-favourite", "F", "Add to or remove from favourites", "Library", () => {
        if (screen.selected.length === 0) {
          return false;
        }
        toggleFavourites();
      }),
      register("library-deselect", "Escape", "Select none", "Library", (event) => {
        if (!inTable(event) || screen.selection.ids.length === 0) {
          return false;
        }
        screen.selectNone();
      }),
      // Delete, or Backspace as a Mac's keyboard has it: in a playlist it takes the selection out, elsewhere it
      // deletes the songs; either way at once, with Undo.
      ...(["Delete", "Backspace"] as const).map((key) =>
        register(
          `library-delete-${key}`,
          key,
          screen.playlistId > 0 ? "Remove the selection from the playlist" : "Delete the selected songs",
          "Library",
          (event) => {
            if (!inTable(event) || screen.selected.length === 0) {
              return false;
            }
            const songs = screen.selected;
            void (screen.playlistId > 0 ? screen.takeOut(songs) : screen.deleteSongs(songs));
          },
        ),
      ),
      ...(screen.playlistId > 0
        ? [
            register("playlist-up", "Alt+ArrowUp", "Move the selection up the playlist", "Library", (event) => {
              if (!inTable(event) || !screen.canReorder || screen.selection.ids.length === 0) {
                return false;
              }
              step(-1);
            }),
            register("playlist-down", "Alt+ArrowDown", "Move the selection down the playlist", "Library", (event) => {
              if (!inTable(event) || !screen.canReorder || screen.selection.ids.length === 0) {
                return false;
              }
              step(1);
            }),
          ]
        : []),
    ];
    return () => stops.forEach((stop) => stop());
  });
</script>

{#snippet chip(label: string, pressed: boolean, onclick: () => void)}
  <button type="button" class="fchip" aria-pressed={pressed} {onclick}>{label}</button>
{/snippet}

{#snippet header()}
  <div class="tr th" role="row" aria-rowindex="1">
    <div class="c-fav" role="columnheader"><span class="visually-hidden">Favourite</span></div>
    {#each columnSorts as c (c.sort)}
      <div class={c.className} role="columnheader" aria-sort={list.sort === c.sort ? "ascending" : undefined}>
        <button type="button" class="sort" tabindex="-1" onclick={() => sortBy(c.sort)}>
          {c.label}{#if list.sort === c.sort}<ArrowUpIcon size={12} aria-hidden="true" />{/if}
        </button>
      </div>
    {/each}
    <div class="c-studied" role="columnheader">Studied</div>
    <div class="c-played" role="columnheader" aria-sort={list.sort === "played" ? "descending" : undefined}>
      <button type="button" class="sort" tabindex="-1" onclick={() => sortBy("played")}>
        Last played{#if list.sort === "played"}<ArrowDownIcon size={12} aria-hidden="true" />{/if}
      </button>
    </div>
  </div>
{/snippet}

{#snippet songRow(song: Summary, index: number)}
  {@const p = screen.progress[song.id]}
  {@const selected = screen.selection.ids.includes(song.id)}
  {@const studied = p && p.words > 0 ? Math.round((100 * p.wordsLearned) / p.words) : null}
  <div
    class="tr"
    class:selected
    class:current={screen.selection.focus === song.id}
    class:drop-before={dropBefore !== null && dropBefore === song.id}
    class:drop-after={dropBefore === 0 && index === list.items.length - 1}
    role="row"
    id={rowId(song.id)}
    aria-rowindex={index + 2}
    aria-selected={selected}
    tabindex="-1"
    draggable="true"
    ondragstart={(e) => dragStart(e, song)}
    ondragend={dragEnd}
    ondragover={(e) => dragOverRow(e, index)}
    ondrop={dropOnRow}
    onclick={(e) => rowClick(e, song)}
    ondblclick={() => open(song)}
    oncontextmenu={() => rowMenu(song)}
    onkeydown={(e) => {
      if (e.key === " ") {
        e.preventDefault();
        screen.select(song.id, { toggle: e.metaKey || e.ctrlKey });
      }
    }}
  >
    <div class="c-fav" role="gridcell">
      <FavouriteButton
        on={song.favourite}
        title={song.title}
        desktop
        shortcut="F"
        size={16}
        tabindex={-1}
        onclick={() => void screen.toggleFavourite(song)}
      />
    </div>
    <div class="c-title" role="gridcell"><span class="title selectable">{song.title}</span></div>
    <div class="c-artist" role="gridcell">{song.artist || "Unknown artist"}</div>
    <div class="c-length" role="gridcell">
      {#if song.durationMs > 0}{formatLength(song.durationMs)}{:else}<span class="visually-hidden">Not known</span>{/if}
    </div>
    <div class="c-studied" role="gridcell">
      {#if studied === null}<span class="none">No words yet</span>{:else}
        <span class="bar" aria-hidden="true"><span class="fill" style:width="{studied}%"></span></span>
        <span class="pct">{studied}%</span>
      {/if}
    </div>
    <div class="c-played" role="gridcell">{playedLabel(song.playedAt) || "Never"}</div>
  </div>
{/snippet}

<div class="library" bind:clientWidth={width} class:with-details={showDetails && screen.hasSongs}>
  <main>
    <header class="toolbar">
      <h1>{heading}</h1>
      {#if viewCount !== null}<span class="count">{viewCount.toLocaleString()}</span>{/if}
      <span class="spacer"></span>
      {#if screen.playlistId > 0 && screen.playlist}
        {@const pl = screen.playlist}
        <Menu
          label="Playlist"
          items={[
            { label: "Rename…", onselect: () => (renaming = true) },
            {
              label: "Delete playlist",
              danger: true,
              onselect: () => void deletePlaylist(pl, undefined, { from: playlistHref(pl.id) }),
            },
          ]}
        />
      {/if}
      {#if screen.hasSongs}
        <label class="filter">
          <ListFilterIcon size={16} aria-hidden="true" />
          <span class="visually-hidden">Filter songs by title, artist, or link</span>
          <input
            type="search"
            placeholder="Filter songs"
            bind:this={filterField}
            value={list.query}
            oninput={(e) => list.search(e.currentTarget.value)}
          />
          <kbd>{formatKeys("Mod+F")}</kbd>
        </label>
        <Button
          variant="quiet"
          aria-pressed={showDetails}
          title={showDetails ? "Hide the song's details" : "Show the song's details"}
          onclick={() => (details = !showDetails)}
        >
          <PanelRightIcon size={16} aria-hidden="true" /><span class="details-label">Details</span>
        </Button>
      {/if}
      {#if screen.playlistId <= 0}
        {#if screen.searchOn}
          <Button onclick={openPalette} title="Find a song by title or artist, or paste a link"
            ><PlusIcon size={16} aria-hidden="true" />Add a song</Button
          >
        {:else}
          <Button href={addHref} title="Add a song with your own lyrics"
            ><PlusIcon size={16} aria-hidden="true" />Add a song</Button
          >
        {/if}
      {/if}
    </header>

    {#if screen.hasSongs}
      <div class="chips" role="group" aria-label="Filter songs">
        {#if !screen.onlyFavourites}
          {@render chip(
            "Favourites",
            list.filters.favourites,
            () => void list.setFilters({ favourites: !list.filters.favourites }),
          )}
        {/if}
        {@render chip(
          "Studying",
          list.filters.progress === "studying",
          () => void list.setFilters({ progress: list.filters.progress === "studying" ? "" : "studying" }),
        )}
        {@render chip(
          "Not started",
          list.filters.progress === "not-started",
          () => void list.setFilters({ progress: list.filters.progress === "not-started" ? "" : "not-started" }),
        )}
        {@render chip(
          "Synced lyrics",
          list.filters.synced,
          () => void list.setFilters({ synced: !list.filters.synced }),
        )}
        {#if !screen.recent}
          {@render chip("Played", list.filters.played, () => void list.setFilters({ played: !list.filters.played }))}
        {/if}
        <Popover label="Artist" bind:open={artistOpen}>
          {#snippet trigger({ props })}
            <button
              {...props}
              type="button"
              class="fchip"
              aria-pressed={list.filters.artist !== ""}
              onclick={(e) => {
                artistDraft = list.filters.artist;
                (props.onclick as ((e: MouseEvent) => void) | undefined)?.(e);
              }}
              >{list.filters.artist ? `Artist: ${list.filters.artist}` : "Artist"}<ChevronDownIcon
                size={14}
                aria-hidden="true"
              /></button
            >
          {/snippet}
          <form
            class="artist"
            onsubmit={(e) => {
              e.preventDefault();
              showArtist(artistDraft);
            }}
          >
            <label for="library-artist">Songs by</label>
            <input id="library-artist" type="text" placeholder="An artist's name" bind:value={artistDraft} />
            <span class="artist-actions">
              {#if list.filters.artist}<Button variant="quiet" onclick={() => showArtist("")}>Any artist</Button>{/if}
              <Button type="submit">Show</Button>
            </span>
          </form>
        </Popover>
        <Menu
          label="Added"
          items={addedRanges.map((r) => ({
            label: r.label,
            onselect: () => void list.setFilters(addedSince(r.days)),
          }))}
        >
          {#snippet trigger({ props })}
            {@const range = addedRange(list.filters.addedFrom)}
            <button {...props} type="button" class="fchip" aria-pressed={range !== undefined}
              >{range ? `Added: ${range.label}` : "Added"}<ChevronDownIcon size={14} aria-hidden="true" /></button
            >
          {/snippet}
        </Menu>
        <span class="spacer"></span>
        {#if list.narrowed && list.loaded}
          <span class="match" role="status"
            >{list.matched.toLocaleString()} match{#if narrowedBy.length > 0}&nbsp;· {narrowedBy.join(", ")}{/if}</span
          >
          <Button variant="quiet" onclick={() => void list.clear()}>Clear</Button>
        {/if}
        <Menu
          label={`Sort: ${sortNames[list.sort as SongSort] ?? "Date added"}`}
          variant="quiet"
          align="end"
          items={sortChoices.map((s) => ({
            label: sortNames[s],
            onselect: () => void list.setSort(s),
          }))}
        />
      </div>
    {/if}

    <div class="table" bind:this={table}>
      {#if screen.playlistMissing}
        <EmptyState title="This playlist isn't here" text="It may have been deleted.">
          {#snippet action()}<Button href={homeHref}>Show all songs</Button>{/snippet}
        </EmptyState>
      {:else if list.failure && !list.loaded}
        <div class="state" role="alert">
          <p class="state-title">Your songs didn't load</p>
          <p class="muted">{list.failure.message}</p>
          <Button onclick={() => void list.reload()}>Try again</Button>
        </div>
      {:else if !list.loaded}
        <p class="visually-hidden" role="status">Loading your songs</p>
        <div class="skeleton-wait" aria-hidden="true" inert>
          {#each placeholderSongs as stand, i (i)}
            <div class="tr">
              <span class="c-fav"></span>
              <span class="c-title"><span class="ph">{stand.title}</span></span>
              <span class="c-artist"><span class="ph">{stand.artist}</span></span>
              <span class="c-length"><span class="ph">0:00</span></span>
              <span class="c-studied"><span class="ph">No words yet</span></span>
              <span class="c-played"><span class="ph">Today</span></span>
            </div>
          {/each}
        </div>
      {:else if screen.playlistId > 0 && list.empty}
        <EmptyState
          title="No songs in this playlist yet"
          text="Drag songs here from Songs onto this playlist in the sidebar, or right-click a song and choose Add to playlist."
        >
          {#snippet action()}<Button href={homeHref}>Show all songs</Button>{/snippet}
        </EmptyState>
      {:else if list.empty}
        <EmptyState
          title="No songs yet"
          text={screen.searchOn
            ? "Find a song to start learning from it, by title, artist, or a YouTube or Spotify link."
            : "Add a song with your own lyrics to start learning from it."}
        >
          {#snippet action()}
            {#if screen.searchOn}
              <Button variant="primary" onclick={openPalette}>Find a song</Button>
            {:else}
              <Button variant="primary" href={addHref}>Add your own lyrics</Button>
            {/if}
          {/snippet}
        </EmptyState>
      {:else if screen.recent && list.noResults && !list.narrowed}
        <EmptyState title="Nothing played yet" text="The songs you open show here, the one you played last first." />
      {:else if screen.onlyFavourites && list.noResults && !list.narrowed}
        <EmptyState
          title="No favourites yet"
          text="Press the heart on a song, or F with it selected, to keep it here, a click away."
        />
      {:else if list.noResults}
        <NoResults query={list.query} filtered={list.filtered} onclear={() => void list.clear()} />
      {:else}
        <ContextMenu items={menu} disabled={menu.length === 0}>
          <VirtualList
            bind:this={grid}
            items={list.items}
            row={songRow}
            head={header}
            grid
            multiselectable
            activedescendant={active}
            label={heading}
            rowHeight={40}
            fixed
            key={(s) => s.id}
            count={list.matched}
            hasMore={list.hasMore}
            loadingMore={list.loadingMore}
            loadMore={() => list.loadMore()}
          />
        </ContextMenu>
        {#if list.failure}
          <p class="more-failed" role="alert">
            {list.failure.message}
            <Button variant="quiet" onclick={() => void list.loadMore()}>Try again</Button>
          </p>
        {/if}
      {/if}
    </div>
  </main>

  {#if showDetails && screen.hasSongs}
    <aside class="details" aria-label="Song details">
      {#if screen.selected.length > 1}
        <p class="picked">{counted(screen.selected.length, "song")} selected</p>
        <Button onclick={toggleFavourites} title="{favouriteAction} (F)">{favouriteAction}</Button>
        <Button onclick={() => (adding = screen.selected)}>Add to playlist…</Button>
        {#if screen.playlistId > 0}
          <Button onclick={() => void screen.takeOut(screen.selected)}>Remove from playlist</Button>
        {/if}
        <Button variant="danger" onclick={() => void screen.deleteSongs(screen.selected)}
          >Delete {screen.selected.length} songs</Button
        >
        <Button variant="quiet" onclick={() => screen.selectNone()}>Select none</Button>
      {:else if screen.selected[0]}
        {@const song = screen.selected[0]}
        {@const p = screen.progress[song.id]}
        <div class="art" aria-hidden="true">{initial(song.title)}</div>
        <div class="named">
          <h2 class="selectable">{song.title}</h2>
          <p class="muted">{songMeta(song)}</p>
        </div>
        <div class="pair">
          <Button
            variant="primary"
            href={songHref(song.id)}
            title="Play ({formatKeys('Enter')})"
            onclick={() => screen.playFrom(song.id)}>Play</Button
          >
          <Button href={learnHref(song.id)}>Study this song</Button>
        </div>
        <div class="fav-row">
          <FavouriteButton
            look="bar"
            on={song.favourite}
            desktop
            labelled
            shortcut="F"
            onclick={() => void screen.toggleFavourite(song)}
            size={16}
          />
          <Button variant="quiet" onclick={() => (adding = [song])}>Add to playlist…</Button>
          {#if screen.playlistId > 0}
            <Button variant="quiet" onclick={() => void screen.takeOut([song])}>Remove from playlist</Button>
          {/if}
          <Button variant="quiet" onclick={() => void screen.deleteSongs([song])}>Delete song</Button>
        </div>
        <dl>
          <dt>Lyrics</dt>
          <dd>{song.synced ? "Synced" : "Not timed"}</dd>
          <dt>Studied</dt>
          <dd>{p && p.words > 0 ? `${p.wordsLearned} of ${p.words} words` : "No words yet"}</dd>
          <dt>Last played</dt>
          <dd>{playedLabel(song.playedAt) || "Never"}</dd>
          <dt>Added</dt>
          <dd>{playedLabel(song.addedAt)}</dd>
        </dl>
      {:else}
        <EmptyState title="No song selected" text="Select a song to see its details, or press ↓." />
      {/if}
    </aside>
  {/if}
</div>

{#if adding}
  <AddToPlaylist songs={adding} desktop onclose={() => (adding = null)} />
{/if}

{#if renaming && screen.playlist}
  <PlaylistName
    title="Rename playlist"
    action="Rename"
    name={screen.playlist.name}
    desktop
    onsave={savePlaylistName}
    onclose={() => (renaming = false)}
  />
{/if}

<style>
  .library {
    box-sizing: border-box;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    height: calc(100dvh - var(--bottom-bar));
    background: var(--bg);
  }

  .library.with-details {
    grid-template-columns: minmax(0, 1fr) clamp(280px, 25%, 320px);
  }

  main {
    min-width: 0;
    min-height: 0;
    display: flex;
    flex-direction: column;
  }

  .toolbar {
    container: toolbar / inline-size;
    flex: none;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: var(--space-8);
    padding: 0 var(--space-5);
    border-bottom: 1px solid var(--hairline);
  }

  h1 {
    margin: 0;
    font-size: var(--text-display);
    line-height: var(--leading-display);
    font-weight: 700;
    letter-spacing: var(--tracking-display);
    white-space: nowrap;
  }

  .count {
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  .spacer {
    flex: 1;
  }

  .filter {
    box-sizing: border-box;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    flex: 0 1 240px;
    min-width: 120px;
    height: 32px;
    padding: 0 var(--space-2);
    border: 1px solid var(--hairline-strong);
    border-radius: var(--radius-control);
    background: var(--bg);
    color: var(--muted);
  }

  .filter:focus-within {
    outline: var(--focus-ring);
    outline-offset: var(--focus-offset);
  }

  .filter input {
    flex: 1;
    min-width: 0;
    border: 0;
    background: transparent;
    color: var(--fg);
    font-size: var(--text-body);
    outline: none;
  }

  kbd {
    font: inherit;
    font-size: var(--text-label);
    white-space: nowrap;
  }

  .chips {
    flex: none;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-3) var(--space-5);
    border-bottom: 1px solid var(--hairline);
  }

  .fchip {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    height: 28px;
    padding: 0 var(--space-3);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-pill);
    background: transparent;
    color: var(--muted);
    font-size: var(--text-small);
    font-weight: 600;
    white-space: nowrap;
    transition: background var(--duration-quick) var(--ease-out);
  }

  .fchip:hover {
    background: color-mix(in srgb, var(--fg) 6%, transparent);
  }

  .fchip[aria-pressed="true"] {
    border-color: var(--hairline-strong);
    background: color-mix(in srgb, var(--fg) 8%, transparent);
    color: var(--fg);
  }

  .match {
    color: var(--muted);
    font-size: var(--text-small);
    font-variant-numeric: tabular-nums;
  }

  .table {
    flex: 1;
    min-height: 0;
    padding: var(--space-2) var(--space-4) 0;
    container-type: inline-size;
  }

  .table :global(.k-context) {
    height: 100%;
  }

  /* The table's columns, on a grid so the header and each row line up. Narrower, Studied and then Length go. */
  .tr {
    display: grid;
    grid-template-columns: 32px minmax(0, 3fr) minmax(0, 2fr) 64px 168px 112px;
    align-items: center;
    height: 40px;
    border-radius: var(--radius-control);
  }

  .tr > * {
    min-width: 0;
    padding: 0 var(--space-2);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .tr > .c-fav {
    padding: 0;
    display: flex;
    justify-content: center;
  }

  .th {
    height: 36px;
    border-bottom: 1px solid var(--hairline);
    border-radius: 0;
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 600;
  }

  .sort {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    max-width: 100%;
    height: 28px;
    margin: 0 calc(-1 * var(--space-2));
    padding: 0 var(--space-2);
    border: 0;
    border-radius: calc(var(--radius-control) - 2px);
    background: transparent;
    color: inherit;
    font: inherit;
    white-space: nowrap;
  }

  .sort:hover {
    background: color-mix(in srgb, var(--fg) 6%, transparent);
    color: var(--fg);
  }

  [aria-sort] .sort {
    color: var(--fg);
  }

  .c-title .title {
    font-weight: 600;
  }

  .c-artist,
  .c-length,
  .c-played {
    color: var(--muted);
  }

  .c-length,
  .c-played,
  .pct {
    font-variant-numeric: tabular-nums;
  }

  .tr.selected {
    background: color-mix(in srgb, var(--fg) 8%, transparent);
  }

  .tr:not(.th, .selected):hover {
    background: color-mix(in srgb, var(--fg) 4%, transparent);
  }

  /* Where a drag within the playlist puts its songs: a line above the row they'd go before, or under the last. */
  .tr.drop-before {
    box-shadow: inset 0 2px 0 var(--link);
  }

  .tr.drop-after {
    box-shadow: inset 0 -2px 0 var(--link);
  }

  .table :global(.k-virtual:focus-visible .tr.current) {
    outline: var(--focus-ring);
    outline-offset: -2px;
  }

  .table :global(.k-virtual.grid:focus-visible) {
    outline: none;
  }

  .c-studied {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .bar {
    flex: 1;
    height: 4px;
    border-radius: var(--radius-pill);
    background: var(--surface-strong);
    overflow: hidden;
  }

  .fill {
    display: block;
    height: 100%;
    background: var(--success);
  }

  .pct {
    width: 32px;
    color: var(--muted);
    font-size: var(--text-label);
    text-align: right;
  }

  .none {
    color: var(--muted);
    font-size: var(--text-label);
  }

  .state {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-6) var(--space-4);
    text-align: center;
  }

  .state p {
    margin: 0;
  }

  .state-title {
    font-size: var(--text-title);
    font-weight: 650;
  }

  .state-actions {
    display: flex;
    gap: var(--space-2);
  }

  .more-failed {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    margin: var(--space-2) 0;
    color: var(--danger);
  }

  .artist {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding: var(--space-3);
    width: 240px;
  }

  .artist label {
    font-weight: 600;
  }

  .artist input {
    box-sizing: border-box;
    height: 32px;
    padding: 0 var(--space-2);
    border: 1px solid var(--hairline-strong);
    border-radius: var(--radius-control);
    background: var(--bg);
    color: var(--fg);
  }

  .artist-actions {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }

  .details {
    box-sizing: border-box;
    min-height: 0;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    padding: var(--space-5);
    border-left: 1px solid var(--hairline);
  }

  .art {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 160px;
    border: 1px solid var(--hairline);
    border-radius: var(--radius-card);
    background: var(--surface);
    font-size: 56px;
    font-weight: 800;
  }

  .named {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }

  .named h2,
  .named p,
  .picked {
    margin: 0;
    overflow-wrap: anywhere;
  }

  .named h2 {
    font-size: var(--text-title);
    line-height: var(--leading-title);
    font-weight: 650;
  }

  .picked {
    font-size: var(--text-title);
    font-weight: 650;
  }

  .fav-row {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
  }

  .toolbar :global(.k-button) {
    flex: none;
    white-space: nowrap;
  }

  .pair {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .pair > :global(.k-button) {
    flex: 1 1 auto;
    white-space: nowrap;
  }

  dl {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: var(--space-2) var(--space-4);
    margin: 0;
    padding-top: var(--space-4);
    border-top: 1px solid var(--hairline);
  }

  dt {
    color: var(--muted);
  }

  dd {
    margin: 0;
  }
  @container (max-width: 680px) {
    .tr {
      grid-template-columns: 32px minmax(0, 3fr) minmax(0, 2fr) 64px 112px;
    }

    .c-studied {
      display: none;
    }
  }

  @container (max-width: 520px) {
    .tr {
      grid-template-columns: 32px minmax(0, 3fr) minmax(0, 2fr) 104px;
    }

    .c-length {
      display: none;
    }
  }

  @container toolbar (max-width: 560px) {
    .filter kbd {
      display: none;
    }

    .details-label {
      position: absolute;
      width: 1px;
      height: 1px;
      overflow: hidden;
      clip-path: inset(50%);
      white-space: nowrap;
    }
  }
</style>
