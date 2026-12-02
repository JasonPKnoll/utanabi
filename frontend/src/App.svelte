<script lang="ts">
  import { account, loadAccount, signedOut } from "./lib/account.svelte";
  import { whenSignedOut } from "./lib/errors";
  import { homeHref, parseRoute, searchHref, settingsHref, sharedHref } from "./lib/route";
  import { listenForShortcuts, register } from "./lib/shortcuts.svelte";
  import ShortcutSheet from "./components/desktop/ShortcutSheet.svelte";
  import UpdateNotice from "./components/UpdateNotice.svelte";
  import PhoneAbout from "./screens/phone/About.svelte";
  import DesktopAbout from "./screens/desktop/About.svelte";
  import AddSong from "./screens/AddSong.svelte";
  import Home from "./screens/Home.svelte";
  import Admin from "./screens/Admin.svelte";
  import AdminMember from "./screens/AdminMember.svelte";
  import ShortcutGuide from "./screens/ShortcutGuide.svelte";
  import Invites from "./screens/Invites.svelte";
  import Learn from "./screens/Learn.svelte";
  import LearnHub from "./screens/LearnHub.svelte";
  import Pinned from "./screens/Pinned.svelte";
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
  import SongView from "./screens/SongView.svelte";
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
  // The screens where the sidebar is a rail, so the lyrics and lessons get the room.
  const railed = ["song", "study", "learn", "quiz"];
  // The sidebar's width, on the page, so what sits outside the shell (the bar back to the song) lines up with it.
  $effect(() => {
    const width = !layout.expanded || tabbed ? "0px" : railed.includes(route.name) ? "72px" : "248px";
    document.documentElement.style.setProperty("--sidebar-width", width);
  });

  const inside = $derived(account.me !== null && (account.me.mode !== "server" || !!account.me.user));

  // The phone's tab bar (lib/tabs.svelte.ts), on every screen but the song and its lessons. It's the phone's way
  // between spaces, so a wide phone, such as an iPad, has it in place of the sidebar.
  const tabbed = $derived(inside && layout.interface === "phone" && showsTabBar(route.name));
  $effect(() => {
    tabBar.shown = tabbed;
  });

  // The desktop's keyboard shortcuts (lib/shortcuts.svelte.ts): the app-wide ones here, a screen's own on the screen.
  // The phone has no keyboard to speak of, so nothing listens there.
  $effect(() => {
    if (layout.interface !== "desktop" || !inside) {
      return;
    }
    const stops = [
      listenForShortcuts(),
      register("search", "Mod+K", "Search songs", "General", () => {
        const field = document.getElementById("search-query");
        if (field instanceof HTMLInputElement) {
          field.focus();
          field.select();
        } else {
          window.location.hash = searchHref;
        }
      }),
      register("settings", "Mod+,", "Open Settings", "General", () => {
        window.location.hash = settingsHref;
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
    <Home />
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
    <LearnHub />
  {:else if route.name === "pinned"}
    <Pinned />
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
      <SongView id={route.id} line={route.line} />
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
{:else if layout.expanded && tabbed}
  <div class="content" style:--pane-width={layout.panes > 0 ? "400px" : "0px"}>{@render screen()}</div>
{:else if layout.expanded}
  <!-- The expanded layout: the sidebar beside the screen, as a rail on a song and its lessons. -->
  <div class="shell">
    <Sidebar rail={railed.includes(route.name)} active={route.name} />
    <div class="content" style:--pane-width={layout.panes > 0 ? "400px" : "0px"}>{@render screen()}</div>
  </div>
{:else}
  {@render screen()}
{/if}

{#if tabbed}
  <!-- The phone's tab bar, with the song playing in a mini player above it. -->
  <TabBar {route} />
{:else if inside && route.name !== "song"}
  <!-- The song you were listening to, on every other screen but the song view, once you're in. -->
  <ReturnBar />
{/if}

{#if account.me && account.me.mode !== "server"}
  <UpdateNotice />
{/if}
<Toaster />
{#if inside && layout.interface === "desktop"}
  <ShortcutSheet />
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
