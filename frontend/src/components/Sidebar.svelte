<script lang="ts">
  import BookOpenTextIcon from "@lucide/svelte/icons/book-open-text";
  import EighthNotesIcon from "@lucide/svelte/icons/eighth-notes";
  import FootprintsIcon from "@lucide/svelte/icons/footprints";
  import GalleryVerticalEndIcon from "@lucide/svelte/icons/gallery-vertical-end";
  import HeartIcon from "@lucide/svelte/icons/heart";
  import CalendarCheckIcon from "@lucide/svelte/icons/calendar-check";
  import HistoryIcon from "@lucide/svelte/icons/history";
  import LanguagesIcon from "@lucide/svelte/icons/languages";
  import ListChecksIcon from "@lucide/svelte/icons/list-checks";
  import ListMusicIcon from "@lucide/svelte/icons/list-music";
  import ListPlusIcon from "@lucide/svelte/icons/list-plus";
  import PinIcon from "@lucide/svelte/icons/pin";
  import SearchIcon from "@lucide/svelte/icons/search";
  import SettingsIcon from "@lucide/svelte/icons/settings";
  import WholeWordIcon from "@lucide/svelte/icons/whole-word";
  import {
    Service as Songs,
    type Playlist,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
  import { Service as Study } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
  import { account } from "../lib/account.svelte";
  import { favourites } from "../lib/favourites.svelte";
  import { songChanges } from "../lib/deleting.svelte";
  import { holdKeyboard } from "../lib/keyboard";
  import {
    favouritesHref,
    grammarHref,
    homeHref,
    kanaHref,
    learnHref,
    learnHubHref,
    pinnedHref,
    playlistHref,
    playlistsHref,
    quizHref,
    recentHref,
    searchHref,
    settingsHref,
    studyHref,
    wordsHref,
    type Route,
  } from "../lib/route";
  import { openPalette } from "../lib/palette.svelte";
  import { formatCount, placeKeys, placeOf, studiedSong, type Place } from "../lib/sidebar";
  import { formatKeys } from "../lib/shortcuts.svelte";
  import { noFilters, songFilters } from "../lib/songList";
  import {
    addToPlaylist,
    carriesSongs,
    createPlaylist,
    deletePlaylist,
    dragged,
    endSongDrag,
    playlistCalls,
    playlists as playlistChanges,
    renamePlaylist,
  } from "../lib/playlists.svelte";
  import ContextMenu from "./kit/ContextMenu.svelte";
  import PlaylistName from "./PlaylistName.svelte";
  import Tooltip from "./kit/Tooltip.svelte";
  import Wordmark from "./Wordmark.svelte";

  // The app's navigation beside every screen, in groups: Library (Songs, with how many), Learn (Today, with how much
  // is due today, word cards and pinned lines; Words, every word in your songs; Pinned lines, with how many are due; the
  // grammar guide; the kana chart;
  // and a song's study screens while you're on one), then Settings and who's signed in at the foot.
  // As a rail, on a song and its lessons and in a narrow desktop window, it's the same places as icons alone. On the
  // desktop each icon has a tooltip naming it and its shortcut (lib/sidebar.ts's placeKeys). The current place is
  // marked for screen readers and with the accent, its one use here. route is the screen showing.
  //
  // Your playlists have a group of their own under Library: All playlists, with how many, the first few by name,
  // each with its count (songs dragged from the Library's table drop onto one, and right-click renames or deletes
  // it), and New playlist. As a rail it's the one Playlists icon.
  let { rail = false, desktop = false, route }: { rail?: boolean; desktop?: boolean; route: Route } = $props();

  // As many playlists as the sidebar lists by name; the rest are on the Playlists page.
  const shownPlaylists = 12;
  let playlistItems = $state.raw<Playlist[]>([]);
  let playlistTotal = $state(0);
  let naming = $state<{ rename?: Playlist } | null>(null);
  let dropOn = $state(0);

  let songCount = $state<number | null>(null);
  let favouriteCount = $state<number | null>(null);
  let pinsDue = $state(0);
  let wordsDue = $state(0);
  let searchOn = $state(true);

  const current = $derived(placeOf(route));
  const studied = $derived(studiedSong(route));
  const screen = $derived(route.name);

  // Only whether the link shows: the search screen says the rest.
  $effect(() => {
    Songs.SearchSources()
      .then((names) => (searchOn = (names ?? []).length > 0))
      .catch(() => (searchOn = true));
  });

  // The counts, asked again on each new screen, so adding, deleting, or practising shows on the way back. A count
  // that can't be had isn't shown: the place still works.
  $effect(() => {
    void screen;
    void songChanges.changed;
    Songs.ListPage({ query: "", sort: "", limit: 1, cursor: "" }, noFilters)
      .then((page) => (songCount = page.total))
      .catch(() => (songCount = null));
    countFavourites();
    Study.Due()
      .then((c) => {
        pinsDue = c.pins;
        wordsDue = c.words;
      })
      .catch(() => {
        pinsDue = 0;
        wordsDue = 0;
      });
  });

  // Your playlists, read again on each new screen and after each change to one.
  $effect(() => {
    void screen;
    void playlistChanges.changed;
    playlistCalls
      .list({ query: "", sort: "name", limit: shownPlaylists, cursor: "" }, { song: 0 })
      .then((page) => {
        playlistItems = page.items ?? [];
        playlistTotal = page.total;
      })
      .catch(() => {
        playlistItems = [];
        playlistTotal = 0;
      });
  });

  const openPlaylist = $derived(route.name === "playlist" ? route.id : 0);

  // Your favourites, counted again whenever a heart changes, wherever it was.
  function countFavourites() {
    Songs.ListPage({ query: "", sort: "", limit: 1, cursor: "" }, songFilters({ favourites: true }))
      .then((page) => (favouriteCount = page.matched))
      .catch(() => (favouriteCount = null));
  }
  $effect(() => {
    if (favourites.changed > 0) {
      countFavourites();
    }
  });

  type Item = {
    place: Place;
    // Its key in its group, when several share a place (each playlist); the place otherwise.
    key?: string;
    // Whether it's where you are, when that isn't its place alone.
    here?: boolean;
    // The playlist songs dropped on it go into.
    drop?: Playlist;
    label: string;
    // Where it goes; without one it's a button, which runs onclick.
    href?: string;
    icon: typeof PinIcon;
    keys?: string;
    // The count beside the label, and what it counts, for screen readers.
    count?: string;
    counted?: string;
    // A count worth a badge on the rail.
    badge?: string;
    onclick?: () => void;
  };

  const library = $derived<Item[]>([
    {
      place: "songs",
      label: "Songs",
      href: homeHref,
      icon: EighthNotesIcon,
      keys: placeKeys.songs,
      count: songCount !== null && songCount > 0 ? formatCount(songCount) : undefined,
    },
    {
      place: "favourites",
      label: "Favourites",
      href: favouritesHref,
      icon: HeartIcon,
      count: favouriteCount !== null && favouriteCount > 0 ? formatCount(favouriteCount) : undefined,
    },
    { place: "recent", label: "Recently played", href: recentHref, icon: HistoryIcon },
  ]);

  const playlistGroup = $derived<Item[]>(
    rail
      ? [{ place: "playlists", label: "Playlists", href: playlistsHref, icon: ListMusicIcon }]
      : [
          {
            place: "playlists",
            label: "All playlists",
            href: playlistsHref,
            icon: ListMusicIcon,
            here: route.name === "home" && route.view === "playlists",
            count: playlistTotal > 0 ? formatCount(playlistTotal) : undefined,
          },
          ...playlistItems.map((pl): Item => ({
            place: "playlists",
            key: `playlist-${pl.id}`,
            here: openPlaylist === pl.id,
            drop: pl,
            label: pl.name,
            href: playlistHref(pl.id),
            icon: ListMusicIcon,
            count: pl.songs > 0 ? formatCount(pl.songs) : undefined,
          })),
          {
            place: "playlists",
            key: "new-playlist",
            here: false,
            label: "New playlist…",
            icon: ListPlusIcon,
            onclick: () => (naming = {}),
          },
        ],
  );

  // Songs dropped on a playlist go into it, at its end.
  function dragOver(event: DragEvent, item: Item) {
    if (item.drop && carriesSongs(event)) {
      event.preventDefault();
      if (event.dataTransfer) {
        event.dataTransfer.dropEffect = "copy";
      }
      dropOn = item.drop.id;
    }
  }

  function drop(event: DragEvent, item: Item) {
    dropOn = 0;
    if (!item.drop || !carriesSongs(event)) {
      return;
    }
    event.preventDefault();
    const songs = dragged.songs;
    endSongDrag();
    void addToPlaylist(item.drop, songs);
  }

  function playlistMenu(pl: Playlist) {
    return [
      { label: "Rename…", onselect: () => (naming = { rename: pl }) },
      {
        label: "Delete playlist",
        danger: true,
        onselect: () =>
          void deletePlaylist(pl, undefined, openPlaylist === pl.id ? { from: playlistHref(pl.id) } : undefined),
      },
    ];
  }

  async function savePlaylist(name: string): Promise<boolean> {
    const renaming = naming?.rename;
    if (renaming) {
      return (await renamePlaylist(renaming, name)) !== null;
    }
    const made = await createPlaylist(name);
    if (made) {
      window.location.hash = playlistHref(made.id);
    }
    return made !== null;
  }

  const dueToday = $derived(wordsDue + pinsDue);
  const learn = $derived<Item[]>([
    {
      place: "today",
      label: "Today",
      href: learnHubHref,
      icon: CalendarCheckIcon,
      keys: placeKeys.today,
      count: dueToday > 0 ? formatCount(dueToday) : undefined,
      counted: dueToday > 0 ? `${dueToday} due today` : undefined,
      badge: dueToday > 0 ? (dueToday > 99 ? "99+" : String(dueToday)) : undefined,
    },
    { place: "words", label: "Words", href: wordsHref, icon: WholeWordIcon, keys: placeKeys.words },
    {
      place: "pinned",
      label: "Pinned lines",
      href: pinnedHref,
      icon: PinIcon,
      keys: placeKeys.pinned,
      count: pinsDue > 0 ? formatCount(pinsDue) : undefined,
      counted: pinsDue > 0 ? `${pinsDue} to practise` : undefined,
      // No badge on the rail: Today's already counts these.
    },
    {
      place: "grammar",
      label: "Grammar guide",
      href: grammarHref,
      icon: BookOpenTextIcon,
      keys: placeKeys.grammar,
    },
    { place: "kana", label: "Kana chart", href: kanaHref, icon: LanguagesIcon, keys: placeKeys.kana },
    ...(studied === null
      ? []
      : ([
          { place: "study", label: "Study words", href: studyHref(studied), icon: GalleryVerticalEndIcon },
          { place: "learn", label: "Learn line by line", href: learnHref(studied), icon: FootprintsIcon },
          { place: "quiz", label: "Quiz", href: quizHref(studied), icon: ListChecksIcon },
        ] satisfies Item[])),
  ]);

  const settings: Item = {
    place: "settings",
    label: "Settings",
    href: settingsHref,
    icon: SettingsIcon,
    keys: placeKeys.settings,
  };

  const user = $derived(account.me?.mode === "server" ? account.me.user : null);
  const role = $derived(
    [account.me?.admin ? "Admin" : "", account.features.length > 0 ? "Beta" : ""].filter(Boolean).join(" · "),
  );

  // A place's name for screen readers: its label, and on the rail, where its count doesn't show, what that counts.
  function nameOf(item: Item): string | undefined {
    if (!rail) {
      return undefined;
    }
    return item.counted ? `${item.label}, ${item.counted}` : item.label;
  }
</script>

{#snippet link(item: Item, props: Record<string, unknown>)}
  <svelte:element
    this={item.href === undefined ? "button" : "a"}
    {...props}
    onclick={(event: MouseEvent) => {
      // The tooltip's trigger has a click handler of its own; the place's runs too.
      (props.onclick as ((event: MouseEvent) => void) | undefined)?.(event);
      item.onclick?.();
    }}
    type={item.href === undefined ? "button" : undefined}
    class="item"
    class:field={item.place === "search" && !rail}
    class:dropping={item.drop !== undefined && dropOn === item.drop.id}
    href={item.href}
    aria-current={(item.here ?? current === item.place) ? "page" : undefined}
    aria-label={nameOf(item)}
    ondragover={item.drop && desktop ? (event: DragEvent) => dragOver(event, item) : undefined}
    ondragleave={item.drop && desktop ? () => (dropOn = 0) : undefined}
    ondrop={item.drop && desktop ? (event: DragEvent) => drop(event, item) : undefined}
  >
    <item.icon size={rail ? 20 : 16} class="icon" />
    {#if !rail}
      <span class="grow">{item.label}</span>
      {#if item.place === "search" && desktop && item.keys}<kbd class="k-kbd" aria-hidden="true"
          >{formatKeys(item.keys)}</kbd
        >{/if}
      {#if item.count}<span class="count"
          >{item.count}{#if item.counted}<span class="visually-hidden"> to practise</span>{/if}</span
        >{/if}
    {:else if item.badge}
      <span class="badge" aria-hidden="true">{item.badge}</span>
    {/if}
  </svelte:element>
{/snippet}

<!-- On the desktop, a tooltip names each icon on the rail, and gives the shortcut of a place that has one. -->
{#snippet place(item: Item)}
  {#if item.drop && desktop}
    {@const pl = item.drop}
    <ContextMenu items={playlistMenu(pl)}>
      {#snippet trigger({ props })}{@render link(item, props)}{/snippet}
    </ContextMenu>
  {:else if desktop && (rail || item.keys)}
    <Tooltip text={item.label} shortcut={item.keys ? formatKeys(item.keys) : undefined} side="right">
      {#snippet trigger({ props })}{@render link(item, props)}{/snippet}
    </Tooltip>
  {:else}
    {@render link(item, {})}
  {/if}
{/snippet}

{#snippet group(id: string, label: string, items: Item[])}
  <div class="group" role="group" aria-labelledby={id}>
    <span class="label" class:visually-hidden={rail} {id}>{label}</span>
    {#each items as item (item.key ?? item.place)}{@render place(item)}{/each}
  </div>
{/snippet}

<nav class="sidebar" class:rail class:desktop aria-label="Main">
  <a class="mark" href={homeHref} aria-label="Utanabi, your library">
    {#if rail}<span class="glyph" aria-hidden="true">歌</span>{:else}<Wordmark size="1.5rem" />{/if}
  </a>

  <!-- Search: on the desktop it opens the search palette, which finds your own songs too, so it's there even with
       online search off; elsewhere the search screen. -->
  {#if desktop}
    {@render place({
      place: "search",
      label: "Search or add songs",
      icon: SearchIcon,
      keys: placeKeys.search,
      onclick: openPalette,
    })}
  {:else if searchOn}
    {@render place({
      place: "search",
      label: "Search or add songs",
      href: searchHref,
      icon: SearchIcon,
      onclick: () => holdKeyboard(),
    })}
  {/if}

  {@render group("nav-library", "Library", library)}
  {@render group("nav-playlists", "Playlists", playlistGroup)}
  {@render group("nav-learn", "Learn", learn)}

  <span class="space"></span>

  <div class="foot">
    {@render place(settings)}
    {#if user}
      {#if rail && desktop}
        <Tooltip text={role ? `${user}, ${role}` : user} side="right">
          {#snippet trigger({ props })}
            <span {...props} class="avatar" role="img" aria-label={`Signed in as ${user}`}>
              {user.slice(0, 1).toUpperCase()}
            </span>
          {/snippet}
        </Tooltip>
      {:else if !rail}
        <p class="who">
          <span class="avatar" aria-hidden="true">{user.slice(0, 1).toUpperCase()}</span>
          <span class="name">
            <span>{user}</span>
            {#if role}<span class="role">{role}</span>{/if}
          </span>
        </p>
      {/if}
    {/if}
  </div>
</nav>

{#if naming}
  <PlaylistName
    title={naming.rename ? "Rename playlist" : "New playlist"}
    action={naming.rename ? "Rename" : "Make playlist"}
    name={naming.rename?.name ?? ""}
    {desktop}
    onsave={savePlaylist}
    onclose={() => (naming = null)}
  />
{/if}

<style>
  .sidebar {
    position: sticky;
    top: 0;
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    width: var(--sidebar-width);
    height: 100dvh;
    padding: max(var(--space-4), env(safe-area-inset-top)) var(--space-3) var(--space-4);
    border-right: 1px solid var(--hairline);
    background: color-mix(in srgb, var(--surface) 55%, var(--bg));
    overflow-y: auto;
  }

  /* The desktop's player bar runs the width of the window, under the sidebar. */
  .desktop {
    height: calc(100dvh - var(--return-bar, 0px));
  }

  .rail {
    align-items: center;
    padding-inline: 0;
  }

  .mark {
    display: flex;
    align-items: center;
    min-height: var(--space-7);
    margin: 0 var(--space-2) var(--space-2);
    color: var(--fg);
    text-decoration: none;
  }

  .rail .mark {
    justify-content: center;
    margin-inline: 0;
  }

  .glyph {
    display: flex;
    align-items: center;
    justify-content: center;
    width: var(--space-6);
    height: var(--space-6);
    border-radius: var(--radius-control);
    background: var(--accent);
    color: var(--on-accent);
    font-weight: 800;
  }

  .group {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }

  .rail .group {
    align-items: center;
    padding-top: var(--space-2);
    border-top: 1px solid var(--hairline);
  }

  .label {
    padding: var(--space-4) var(--space-2) var(--space-1);
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }

  .item {
    box-sizing: border-box;
    width: 100%;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: var(--tap);
    padding: 0 var(--space-3);
    border: 0;
    border-radius: var(--radius-control);
    background: transparent;
    color: var(--muted);
    font: inherit;
    font-size: var(--text-body);
    font-weight: 600;
    text-align: left;
    text-decoration: none;
    transition:
      background var(--duration-quick) var(--ease-out),
      color var(--duration-quick) var(--ease-out);
  }

  .desktop .item {
    gap: var(--space-2);
    min-height: var(--space-6);
    padding: 0 var(--space-2);
    font-weight: 500;
  }

  .rail .item {
    position: relative;
    justify-content: center;
    width: var(--tap);
    padding: 0;
  }

  .desktop.rail .item {
    width: 40px;
    height: 40px;
  }

  .item:hover {
    background: var(--surface);
    color: var(--fg);
  }

  /* A playlist songs are dragged over, ready to take them. */
  .item.dropping {
    outline: var(--focus-ring);
    outline-offset: -2px;
    background: var(--surface-strong);
    color: var(--fg);
  }

  /* Search looks like the field it opens. */
  .field {
    margin-bottom: var(--space-2);
    border: 1px solid var(--hairline);
    background: var(--bg);
    font-weight: 500;
  }

  .field .k-kbd {
    color: var(--muted);
  }

  .item[aria-current="page"] {
    background: var(--surface-strong);
    color: var(--fg);
    font-weight: 650;
  }

  /* The accent's one job in the sidebar: where you are. */
  .item[aria-current="page"] :global(.icon) {
    color: var(--accent);
  }

  .item :global(.icon) {
    flex: none;
  }

  .grow {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .count {
    color: var(--muted);
    font-size: var(--text-small);
    font-weight: 500;
    font-variant-numeric: tabular-nums;
  }

  .badge {
    position: absolute;
    top: 0;
    right: calc(-1 * var(--space-1));
    min-width: 20px;
    box-sizing: border-box;
    padding: 0 var(--space-1);
    border: 1px solid var(--hairline-strong);
    border-radius: var(--radius-pill);
    background: var(--surface-strong);
    color: var(--fg);
    font-size: var(--text-label);
    font-weight: 700;
    font-variant-numeric: tabular-nums;
    line-height: 16px;
    text-align: center;
  }

  .space {
    flex: 1;
  }

  .foot {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }

  .rail .foot {
    align-items: center;
    gap: var(--space-2);
  }

  .who {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: var(--space-2) 0 0;
    padding: var(--space-3) var(--space-2) 0;
    border-top: 1px solid var(--hairline);
  }

  .avatar {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    border-radius: var(--radius-pill);
    background: var(--surface-strong);
    font-size: var(--text-small);
    font-weight: 700;
  }

  .name {
    display: flex;
    flex-direction: column;
    min-width: 0;
    font-size: var(--text-body);
    font-weight: 600;
    line-height: 1.3;
  }

  .name > span:first-child {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .role {
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 500;
  }
</style>
