<script lang="ts">
  import { account, loadAccount, signedOut } from "./lib/account.svelte";
  import { whenSignedOut } from "./lib/errors";
  import {
    dictionaryHref,
    grammarHref,
    homeHref,
    kanaHref,
    learnHubHref,
    parseRoute,
    pinnedHref,
    settingsHref,
    sharedHref,
    wordsHref,
  } from "./lib/route";
  import { togglePalette } from "./lib/palette.svelte";
  import { reading } from "./lib/reading.svelte";
  import { learn } from "./lib/learn.svelte";
  import { grammar } from "./lib/grammar.svelte";
  import { dictionary, lookupKeys } from "./lib/dictionary.svelte";
  import { studyDay } from "./lib/studyDay.svelte";
  import { isRail, placeKeys, sidebarWidth } from "./lib/sidebar";
  import { listenForShortcuts, register } from "./lib/shortcuts.svelte";
  import PlayerBar from "./components/desktop/PlayerBar.svelte";
  import SearchPalette from "./components/desktop/SearchPalette.svelte";
  import ShortcutSheet from "./components/desktop/ShortcutSheet.svelte";
  import UpdateNotice from "./components/UpdateNotice.svelte";
  import PhoneAbout from "./screens/phone/About.svelte";
  import DesktopAbout from "./screens/desktop/About.svelte";
  import AddSong from "./screens/AddSong.svelte";
  import PhoneLibrary from "./screens/phone/Library.svelte";
  import DesktopLibrary from "./screens/desktop/Library.svelte";
  import DesktopPlaylists from "./screens/desktop/Playlists.svelte";
  import PhonePlaylist from "./screens/phone/Playlist.svelte";
  import Admin from "./screens/Admin.svelte";
  import AdminMember from "./screens/AdminMember.svelte";
  import ShortcutGuide from "./screens/ShortcutGuide.svelte";
  import Invites from "./screens/Invites.svelte";
  import Learn from "./screens/Learn.svelte";
  import PhoneLearn from "./screens/phone/Learn.svelte";
  import DesktopLearn from "./screens/desktop/Learn.svelte";
  import PhoneWords from "./screens/phone/Words.svelte";
  import DesktopWords from "./screens/desktop/Words.svelte";
  import PhoneGrammar from "./screens/phone/Grammar.svelte";
  import DesktopGrammar from "./screens/desktop/Grammar.svelte";
  import PhoneKana from "./screens/phone/Kana.svelte";
  import DesktopKana from "./screens/desktop/Kana.svelte";
  import PhoneDictionary from "./screens/phone/Dictionary.svelte";
  import DesktopDictionary from "./screens/desktop/Dictionary.svelte";
  import Pinned from "./screens/Pinned.svelte";
  import Review from "./screens/Review.svelte";
  import ReturnBar from "./components/ReturnBar.svelte";
  import TabBar from "./components/phone/TabBar.svelte";
  import { showsTabBar, tabBar } from "./lib/tabs.svelte";
  import Sidebar from "./components/Sidebar.svelte";
  import { layout, watchLayout } from "./lib/layout.svelte";
  import Toaster from "./components/Toaster.svelte";
  import Quiz from "./screens/Quiz.svelte";
  import Search from "./screens/Search.svelte";
  import Settings from "./screens/Settings.svelte";
  import SignIn from "./screens/SignIn.svelte";
  import SongTools from "./screens/SongTools.svelte";
  import PhoneSong from "./screens/phone/Song.svelte";
  import DesktopSong from "./screens/desktop/Song.svelte";
  import Study from "./screens/Study.svelte";

  // A link shared in from another app becomes the search it asks for, and leaves the address, so a reload or Back
  // doesn't run it again.
  const shared = sharedHref(window.location.search);
  if (shared !== null) {
    window.history.replaceState(null, "", window.location.pathname + shared);
  }

  let route = $state(parseRoute(window.location.hash));

  // On a server with accounts, nothing shows until someone signs in; a call that finds the session ended comes back
  // here. The desktop and phone apps have no accounts and go straight in.
  void loadAccount();
  whenSignedOut(signedOut);

  // When the app opens and a newer version is out, it says so once. A server has no updates, so it's only asked on
  // the desktop and phone apps; offline, it says nothing.

  // A wide window gets the expanded layout; see lib/layout.svelte.ts.
  $effect(() => watchLayout());
  const desktop = $derived(layout.interface === "desktop");
  const inside = $derived(account.me !== null && (account.me.mode !== "server" || !!account.me.user));

  // Your reading settings, read once you're in (and again for whoever signs in next), so every song and Settings show
  // the same; until then, this device's copy of them stands in. Your study days run in this device's time zone, which
  // is sent once you're in too.
  $effect(() => {
    if (inside) {
      void reading.load(account.me?.user ?? "");
      studyDay.start(account.me?.user ?? "");
      learn.start(account.me?.user ?? "");
      grammar.start(account.me?.user ?? "");
      dictionary.start(account.me?.user ?? "");
    } else {
      reading.reset();
      studyDay.reset();
      learn.reset();
      grammar.reset();
      dictionary.reset();
    }
  });

  // The phone's tab bar (lib/tabs.svelte.ts), on every screen but the song and its lessons. It's the phone's way
  // between spaces, so a wide phone, such as an iPad, has it in place of the sidebar.
  const tabbed = $derived(inside && layout.interface === "phone" && showsTabBar(route.name));
  $effect(() => {
    tabBar.shown = tabbed;
  });

  // The sidebar: always on the desktop, as a rail in a narrow window; on a wide phone only where the tab bar isn't
  // (a song and its lessons). A rail on a song and its lessons, so the lyrics get the room (lib/sidebar.ts).
  const withSidebar = $derived(desktop || (layout.expanded && !tabbed));
  const rail = $derived(isRail(route, layout.expanded, desktop));
  // The sidebar's width, on the page, so what sits outside the shell (the bar back to the song) lines up with it.
  $effect(() => {
    document.documentElement.style.setProperty("--sidebar-width", sidebarWidth(withSidebar, rail, desktop));
  });

  // The desktop's keyboard shortcuts (lib/shortcuts.svelte.ts): the app-wide ones here, a screen's own on the screen.
  // The phone has no keyboard to speak of, so nothing listens there.
  $effect(() => {
    if (layout.interface !== "desktop" || !inside) {
      return;
    }
    const stops = [
      listenForShortcuts(),
      register("search", placeKeys.search, "Search or add songs", "General", togglePalette),
      register("settings", placeKeys.settings, "Open Settings", "General", () => {
        window.location.hash = settingsHref;
      }),
      // The sidebar's places, in its order; their tooltips show these.
      register("go-songs", placeKeys.songs, "Songs", "Go to", () => {
        window.location.hash = homeHref;
      }),
      register("go-today", placeKeys.today, "Today", "Go to", () => {
        window.location.hash = learnHubHref;
      }),
      register("go-words", placeKeys.words, "Words", "Go to", () => {
        window.location.hash = wordsHref;
      }),
      register("go-pinned", placeKeys.pinned, "Pinned lines", "Go to", () => {
        window.location.hash = pinnedHref;
      }),
      register("go-grammar", placeKeys.grammar, "Grammar guide", "Go to", () => {
        window.location.hash = grammarHref;
      }),
      register("go-kana", placeKeys.kana, "Kana chart", "Go to", () => {
        window.location.hash = kanaHref;
      }),
      // The dictionary has no place in the sidebar; this opens it from anywhere, with the cursor in its search.
      register("go-dictionary", lookupKeys, "Look up a word in the dictionary", "Go to", () => {
        if (route.name !== "dictionary") {
          window.location.hash = dictionaryHref;
        }
        dictionary.askFocus();
      }),
    ];
    return () => stops.forEach((stop) => stop());
  });

  $effect(() => {
    const onHashChange = () => {
      route = parseRoute(window.location.hash);
      window.scrollTo(0, 0);
    };
    window.addEventListener("hashchange", onHashChange);
    return () => window.removeEventListener("hashchange", onHashChange);
  });
</script>

{#snippet screen()}
  {#if route.name === "home" || route.name === "join"}
    <!-- Keyed by what it shows, so Songs and Favourites each read their own list. -->
    {#key route.name === "home" ? route.view : undefined}
      {#if layout.interface === "desktop" && route.name === "home" && route.view === "playlists"}
        <DesktopPlaylists />
      {:else if layout.interface === "desktop"}
        <DesktopLibrary view={route.name === "home" ? route.view : undefined} />
      {:else}
        <PhoneLibrary view={route.name === "home" ? route.view : undefined} />
      {/if}
    {/key}
  {:else if route.name === "playlist"}
    <!-- A playlist's songs: the desktop's table in its order, or the phone's own screen. -->
    {#key route.id}
      {#if layout.interface === "desktop"}
        <DesktopLibrary playlist={route.id} />
      {:else}
        <PhonePlaylist id={route.id} />
      {/if}
    {/key}
  {:else if route.name === "admin"}
    <Admin />
  {:else if route.name === "member"}
    {#key route.id}
      <AdminMember id={route.id} />
    {/key}
  {:else if route.name === "shortcutGuide"}
    <ShortcutGuide />
  {:else if route.name === "invites"}
    <Invites />
  {:else if route.name === "tools"}
    <SongTools />
  {:else if route.name === "learnHub"}
    <!-- Learn: the phone's Learn tab, the desktop's Learn › Today. -->
    {#if layout.interface === "desktop"}<DesktopLearn />{:else}<PhoneLearn />{/if}
  {:else if route.name === "words"}
    <!-- Learn › Words: the phone's list with the word sheet, the desktop's table with a details pane. -->
    {#if layout.interface === "desktop"}<DesktopWords />{:else}<PhoneWords />{/if}
  {:else if route.name === "grammar"}
    <!-- Learn › Grammar guide: the phone's list and a page per point, the desktop's list beside the point. -->
    {#if layout.interface === "desktop"}<DesktopGrammar id={route.id} />{:else}<PhoneGrammar id={route.id} />{/if}
  {:else if route.name === "kana"}
    <!-- Learn › Kana chart: a sheet for a kana on the phone, a pane on the desktop. -->
    {#if layout.interface === "desktop"}<DesktopKana />{:else}<PhoneKana />{/if}
  {:else if route.name === "dictionary"}
    <!-- Learn › Dictionary: the phone's search and a page per word, the desktop's results beside the word. -->
    {#if layout.interface === "desktop"}
      <DesktopDictionary id={route.id} query={route.query} />
    {:else}
      <PhoneDictionary id={route.id} query={route.query} />
    {/if}
  {:else if route.name === "review"}
    <Review {desktop} />
  {:else if route.name === "pinned"}
    <!-- In Learn: a back to Learn on the phone, a breadcrumb on the desktop. Keyed so practising from today's review
         starts afresh. -->
    {#key route.practise}
      <Pinned {desktop} practise={route.practise} />
    {/key}
  {:else if route.name === "search"}
    {#key route.query}
      <Search query={route.query} />
    {/key}
  {:else if route.name === "settings"}
    <Settings />
  {:else if route.name === "about"}
    <!-- A screen built for both interfaces: one layout each, picked here and nowhere else (docs/ui.md). -->
    {#if layout.interface === "desktop"}<DesktopAbout />{:else}<PhoneAbout />{/if}
  {:else if route.name === "add"}
    <AddSong />
  {:else if route.name === "song"}
    {#key route.id}
      {#if layout.interface === "desktop"}
        <DesktopSong id={route.id} line={route.line} />
      {:else}
        <PhoneSong id={route.id} line={route.line} />
      {/if}
    {/key}
  {:else if route.name === "study"}
    <!-- Keyed by song only, so stepping from card to card keeps the deck. -->
    {#key route.id}
      <Study songId={route.id} cardId={route.card} />
    {/key}
  {:else if route.name === "learn"}
    {#key route.id}
      <Learn songId={route.id} />
    {/key}
  {:else if route.name === "quiz"}
    {#key route.id}
      <Quiz songId={route.id} />
    {/key}
  {:else}
    <main class="screen missing">
      <h1>Nothing here</h1>
      <p class="muted">This page doesn't exist.</p>
      <a class="button primary" href={homeHref}>Back to your songs</a>
    </main>
  {/if}
{/snippet}

{#if account.me === null}
  <main class="screen missing"><p class="muted">Loading…</p></main>
{:else if account.me.mode === "server" && !account.me.user}
  <SignIn canSignUp={account.me.signUp} invite={route.name === "join" ? route.code : ""} />
{:else if withSidebar}
  <!-- The sidebar beside the screen, as a rail on a song and its lessons, and in a narrow desktop window. -->
  <div class="shell">
    <Sidebar {rail} {desktop} {route} />
    <div class="content" style:--pane-width={layout.panes > 0 ? "400px" : "0px"}>{@render screen()}</div>
  </div>
{:else if layout.expanded && tabbed}
  <div class="content" style:--pane-width={layout.panes > 0 ? "400px" : "0px"}>{@render screen()}</div>
{:else}
  {@render screen()}
{/if}

{#if tabbed}
  <!-- The phone's tab bar, with the song playing in a mini player above it. -->
  <TabBar {route} />
{:else if inside && route.name !== "song"}
  <!-- The song you were listening to, on every other screen but the song view (which has its own player), once
       you're in: the desktop's player bar, or the phone's bar back to it. -->
  {#if desktop}<PlayerBar />{:else}<ReturnBar />{/if}
{/if}

{#if account.me && account.me.mode !== "server"}
  <UpdateNotice />
{/if}
<Toaster />
{#if inside && layout.interface === "desktop"}
  <ShortcutSheet />
  <SearchPalette />
{/if}

<style>
  .shell {
    display: grid;
    grid-template-columns: var(--sidebar-width) minmax(0, 1fr);
    min-height: 100dvh;
  }

  /* Room for a sheet open as a side pane, which the content moves over for rather than going under. */
  .content {
    min-width: 0;
    padding-right: var(--pane-width, 0px);
  }

  .missing {
    justify-content: center;
    gap: 12px;
    text-align: center;
  }

  .missing h1,
  .missing p {
    margin: 0;
  }

  .missing .button {
    flex: none;
    margin-top: 12px;
  }
</style>
