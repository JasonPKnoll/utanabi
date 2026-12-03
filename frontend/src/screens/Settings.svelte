<script lang="ts">
  import ChevronLeftIcon from "@lucide/svelte/icons/chevron-left";
  import ChevronRightIcon from "@lucide/svelte/icons/chevron-right";
  import { toast, toastError } from "../lib/toasts.svelte";
  import { AboutService } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/app";
  import {
    Service as Spotify,
    type Status as SpotifyStatus,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/spotify";
  import {
    Service as YouTube,
    type Status as YouTubeStatus,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/youtube";
  import ReadingChoices from "../components/ReadingChoices.svelte";
  import Segmented from "../components/kit/Segmented.svelte";
  import Switch from "../components/kit/Switch.svelte";
  import ThemePicker from "../components/ThemePicker.svelte";
  import TranslationSettings from "../components/TranslationSettings.svelte";
  import UpdatesCard from "../components/UpdatesCard.svelte";
  import { account, featureNames, signedOut } from "../lib/account.svelte";
  import { layout } from "../lib/layout.svelte";
  import { tabBar } from "../lib/tabs.svelte";
  import { addPasskey, rememberAccountHere, signOut } from "../lib/auth";
  import { autoplay, setAutoplay } from "../lib/queue.svelte";
  import { aboutHref, adminHref, homeHref } from "../lib/route";
  import { defaultGoal, goalChoices, studyDay } from "../lib/studyDay.svelte";
  import {
    Service as Updates,
    type Status as UpdateStatus,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/updates";

  // The choices you make about the app, first, where they're quick to reach: your reading settings, the theme, and
  // your account. The version and the credits are a tap away on About, so they never push the settings down.

  // Spotify, when this server has it set up: connecting goes through Spotify's own sign-in page and back.
  let spotify = $state<SpotifyStatus | null>(null);
  let spotifyNote = $state(spotifyBack());

  // Back from Spotify's sign-in when it didn't connect: the server says why in the query, which is then taken off
  // the address so a reload doesn't say it again.
  function spotifyBack(): string {
    const reason = new URLSearchParams(window.location.search).get("spotify");
    if (reason === null) {
      return "";
    }
    history.replaceState(null, "", window.location.pathname + window.location.hash);
    if (reason !== "not-allowed") {
      return "Spotify couldn't be connected. Try again.";
    }
    return account.me?.admin
      ? "Spotify didn't let this account in. Your Spotify app is in development mode, so Spotify lets in only the " +
          "accounts you add: on developer.spotify.com, open the app, go to User Management, and add the person's " +
          "name and Spotify email. Then connect again."
      : "Spotify didn't let this account in. This server's Spotify app lets in only the Spotify accounts its owner " +
          "has added. Ask them to add yours (they'll need the email you use for Spotify), then connect again.";
  }

  Spotify.Status()
    .then((s) => (spotify = s))
    .catch(() => (spotify = null));

  // YouTube, on a server: a song can play along with its video instead of Spotify.
  let youtube = $state<YouTubeStatus | null>(null);

  YouTube.Status()
    .then((s) => (youtube = s))
    .catch(() => (youtube = null));

  // An admin's YouTube Data API key, for songs to find their videos: checked with Google, then kept sealed.
  let ytKey = $state("");
  let ytBusy = $state(false);
  const ytKeyId = $props.id();

  async function saveKey() {
    ytBusy = true;
    try {
      await YouTube.SetAPIKey(ytKey);
      ytKey = "";
      youtube = await YouTube.Status();
      toast.success("YouTube key saved. Songs now find their videos by themselves.");
    } catch (err) {
      toastError(err);
    } finally {
      ytBusy = false;
    }
  }

  async function clearKey() {
    ytBusy = true;
    try {
      await YouTube.ClearAPIKey();
      youtube = await YouTube.Status();
      toast.success("YouTube key removed");
    } catch (err) {
      toastError(err);
    } finally {
      ytBusy = false;
    }
  }

  async function disconnect() {
    spotifyNote = "";
    try {
      await Spotify.Disconnect();
      spotify = await Spotify.Status();
      toast.success("Spotify disconnected");
    } catch (err) {
      toastError(err);
    }
  }

  let busy = $state(false);

  async function add() {
    busy = true;
    try {
      await addPasskey();
      rememberAccountHere();
      toast.success("Passkey added. You can sign in with it on that device now.");
    } catch (err) {
      toastError(err);
    } finally {
      busy = false;
    }
  }

  async function out() {
    busy = true;
    try {
      await signOut();
      // Whoever signs in next starts at their own library, not on this screen.
      window.location.hash = homeHref;
      signedOut();
    } catch (err) {
      toastError(err);
      busy = false;
    }
  }

  // Updates, in the desktop and Android apps; a server or the iPhone app has none (how is "none"). When GitHub can't be
  // reached the section just isn't there; the launch check says nothing either.
  let updates = $state<UpdateStatus | null>(null);
  // The iCloud link of the shortcut that puts this server in the iPhone share sheet, when the server has one.
  let shortcutLink = $state("");
  AboutService.Info()
    .then((info) => (shortcutLink = info.shortcutLink))
    .catch(() => (shortcutLink = ""));
  Updates.Status()
    .then((s) => (updates = s))
    .catch(() => (updates = null));

  // Your daily goal, read as Settings opens; the usual 30 stands in until then.
  void studyDay.load();
  const goal = $derived(studyDay.today?.goal ?? defaultGoal);

  // The sections there are, for the list beside them on a wide window.
  let sections = $derived(
    [
      { id: "account", label: "Account", on: account.me?.mode === "server" && !!account.me.user },
      { id: "reading", label: "Reading", on: true },
      { id: "study", label: "Study", on: true },
      { id: "theme", label: "Theme", on: true },
      { id: "playback", label: "Playback", on: true },
      { id: "translation", label: "Translation", on: true },
      { id: "spotify", label: "Spotify", on: !!spotify?.enabled },
      { id: "youtube", label: "YouTube", on: !!youtube?.enabled },
      { id: "share", label: "Share to Utanabi", on: shortcutLink !== "" },
      { id: "beta", label: "Beta", on: account.features.length > 0 },
      { id: "updates", label: "Updates", on: !!updates && updates.how !== "none" },
      { id: "about", label: "About Utanabi", on: true },
    ].filter((x) => x.on),
  );

  function goTo(id: string) {
    const still = window.matchMedia?.("(prefers-reduced-motion: reduce)").matches ?? false;
    document.getElementById(id)?.scrollIntoView({ block: "start", behavior: still ? "auto" : "smooth" });
  }
</script>

<div class="screen">
  <header class="topbar">
    <!-- A tab of its own on a phone, and the sidebar's on a wide window: only a narrow desktop window needs the way
         back. -->
    {#if !layout.expanded && !tabBar.shown}<a class="icon-button" href={homeHref} aria-label="Back to your songs">
        <ChevronLeftIcon size={22} />
      </a>{/if}
    <div class="topbar-title"><h1>Settings</h1></div>
  </header>

  <div class="layout">
    {#if layout.expanded}
      <!-- The sections, a click from each other, on a wide window; the sidebar has the way back. -->
      <nav class="sections" aria-label="Settings sections">
        {#each sections as section (section.id)}
          <button type="button" class="section-link" onclick={() => goTo(section.id)}>{section.label}</button>
        {/each}
      </nav>
    {/if}
    <main>
      {#if account.me?.mode === "server" && account.me.user}
        <section id="account" class="wide">
          <h2>Account</h2>
          <div class="card account">
            <p>
              Signed in as <strong>{account.me.user}</strong>{#if account.me.admin}<span class="chip accent badge"
                  >Admin</span
                >{/if}{#if account.features.length > 0}<span class="chip accent badge">Beta</span>{/if}
            </p>
            {#if account.me.admin}
              <a class="button primary" href={adminHref}>Admin: people and invites</a>
            {/if}
            <p class="muted small">Add a passkey on each device you use, so losing one doesn't lock you out.</p>
            <button type="button" class="button" disabled={busy} onclick={add}>Add a passkey on this device</button>
            <button type="button" class="button danger" disabled={busy} onclick={out}>Sign out</button>
          </div>
        </section>
      {/if}

      <section id="reading">
        <h2>Reading</h2>
        <div class="card aids"><ReadingChoices /></div>
        <p class="muted small">
          What every song shows with its lyrics. The same settings as in the song view: change them in either place.
        </p>
      </section>

      <section id="study">
        <h2>Study</h2>
        <div class="card account">
          <span class="field-label" aria-hidden="true">Daily goal, in cards</span>
          <Segmented
            label="Daily goal, in cards"
            options={goalChoices(goal)}
            value={String(goal)}
            onchange={(v: string) => studyDay.setGoal(Number(v))}
          />
          <p class="muted small">
            How many cards you mean to answer a day, pinned lines included. Meet it day after day for a streak.
          </p>
        </div>
      </section>

      <section id="theme">
        <h2>Theme</h2>
        <div class="card"><ThemePicker /></div>
      </section>

      <section id="playback">
        <h2>Playback</h2>
        <div class="card switch-row">
          <span class="switch-text">
            <span class="switch-label">Autoplay</span>
            <span class="muted small-text">
              When a song ends, the next one in the list you opened it from plays. Remembered on this device.
            </span>
          </span>
          <Switch label="Autoplay" checked={autoplay.on} onchange={setAutoplay} />
        </div>
      </section>

      <section id="translation">
        <h2>Translation</h2>
        <TranslationSettings onServer={account.me?.mode === "server"} />
      </section>

      {#if spotify?.enabled}
        <section id="spotify">
          <h2>Spotify</h2>
          <div class="card account">
            {#if spotify.connected}
              <p>Connected as <strong>{spotify.name}</strong></p>
              <p class="muted small">
                Songs have a Play button that plays them on your Spotify, or right here in the browser, and their lyrics
                follow along.
              </p>
              {#if !spotify.canPlayHere}
                <p class="note" role="status">
                  Reconnect once so songs can play in this browser too, without opening the Spotify app.
                </p>
              {/if}
              <a class="button" class:primary={!spotify.canPlayHere} href="/auth/spotify/connect">Reconnect Spotify</a>
              <button type="button" class="button" onclick={disconnect}>Disconnect Spotify</button>
            {:else}
              <p class="muted small">
                Play songs on your Spotify, on this phone or any of your devices, and their lyrics follow along. Needs
                Spotify Premium.
              </p>
              <a class="button primary" href="/auth/spotify/connect">Connect Spotify</a>
            {/if}
            {#if spotifyNote}<p class="alert" role="alert">{spotifyNote}</p>{/if}
          </div>
        </section>
      {/if}

      {#if shortcutLink}
        <section id="share">
          <h2>Share to Utanabi</h2>
          <div class="card account">
            <p class="small">
              Put Utanabi in your iPhone's share sheet. Then in Spotify or YouTube, tap Share, then More, and scroll
              down to <strong>Add to Utanabi</strong> in the list of actions: the song is added here with its lyrics.
            </p>
            <a class="button primary" href={shortcutLink} target="_blank" rel="noopener noreferrer"
              >Add to the share sheet</a
            >
            <p class="muted small">It opens the Shortcuts app: tap Add Shortcut, and that's it.</p>
          </div>
        </section>
      {/if}

      {#if youtube?.enabled}
        <section id="youtube">
          <h2>YouTube</h2>
          <div class="card account">
            <p class="small">
              Songs can also play along with their YouTube video, right here in the page. On a song, tap
              <strong>YouTube</strong> in the player bar, or choose it in the song's Aa menu under Play along with.
            </p>
            <p class="muted small">
              {youtube.searchable
                ? "Each song finds its video on YouTube by itself; you can paste a different link."
                : youtube.canSetKey
                  ? "Paste each song's YouTube or YouTube Music link. Add a YouTube key below, and every song finds its video by itself."
                  : "Paste each song's YouTube or YouTube Music link. Once an admin adds a YouTube key in their Settings, songs find their videos by themselves."}
            </p>
            {#if youtube.canSetKey}
              <form
                class="key"
                onsubmit={(event) => {
                  event.preventDefault();
                  void saveKey();
                }}
              >
                <label for={ytKeyId}>
                  {youtube.keyFrom === "settings" ? "Replace the YouTube API key" : "YouTube Data API key"}
                </label>
                <input
                  id={ytKeyId}
                  type="password"
                  autocomplete="off"
                  spellcheck="false"
                  placeholder="AIza…"
                  bind:value={ytKey}
                  disabled={ytBusy}
                />
                <p class="muted small">
                  {youtube.keyFrom === "server"
                    ? "The server has a key of its own; one saved here is used instead."
                    : "Make one in Google Cloud for the YouTube Data API v3, or run make youtube-key on the server. It's checked with Google, then kept sealed on the server for everyone's searches."}
                </p>
                <button type="submit" class="button primary" disabled={ytBusy || ytKey.trim() === ""}>
                  {ytBusy ? "Checking…" : "Save key"}
                </button>
              </form>
              {#if youtube.keyFrom === "settings"}
                <button type="button" class="button danger" disabled={ytBusy} onclick={clearKey}>Remove the key</button>
              {/if}
            {/if}
          </div>
        </section>
      {/if}

      {#if account.features.length > 0}
        <section id="beta">
          <h2>Beta</h2>
          <div class="card account">
            <p class="small">
              {account.me?.mode === "server" ? "You're on the beta" : "This app is on the beta"}, so you see features
              that are still being made. They may change, or go.
            </p>
            <ul class="features">
              {#each account.features as f (f)}<li>{featureNames[f] ?? f}</li>{/each}
            </ul>
          </div>
        </section>
      {/if}

      {#if updates && updates.how !== "none"}
        <section id="updates">
          <h2>Updates</h2>
          <UpdatesCard status={updates} />
        </section>
      {/if}

      <section id="about" class="wide">
        <a class="nav-row" href={aboutHref}>
          <span class="text">
            <span class="label">About Utanabi</span>
            <span class="hint">Version, sources, and credits</span>
          </span>
          <ChevronRightIcon size={20} />
        </a>
      </section>
    </main>
  </div>
</div>

<style>
  main {
    display: flex;
    flex-direction: column;
    gap: 24px;
    padding: 12px 0 max(32px, env(safe-area-inset-bottom));
  }

  /* On a wide window: the sections' list on the left, and the sections two to a row beside it. */
  :global(:root[data-layout="expanded"]) .layout {
    display: flex;
    align-items: flex-start;
    gap: 32px;
  }

  :global(:root[data-layout="expanded"]) main {
    flex: 1;
    min-width: 0;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    align-items: start;
  }

  :global(:root[data-layout="expanded"]) section {
    scroll-margin-top: 72px;
  }

  :global(:root[data-layout="expanded"]) .wide {
    grid-column: span 2;
  }

  .sections {
    position: sticky;
    top: 72px;
    flex: none;
    display: flex;
    flex-direction: column;
    gap: 2px;
    width: 200px;
    padding-top: 12px;
  }

  .section-link {
    display: flex;
    align-items: center;
    min-height: 40px;
    padding: 0 12px;
    border: 0;
    border-radius: 10px;
    background: transparent;
    color: var(--muted);
    font: inherit;
    font-weight: 600;
    text-align: left;
  }

  .section-link:hover {
    background: var(--surface);
    color: var(--fg);
  }

  p {
    margin: 0;
  }

  h2 {
    margin: 0 0 8px;
    font-size: 0.8125rem;
    font-weight: 650;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--muted);
  }

  .aids {
    --preview-bg: var(--bg);
    padding: var(--space-4);
  }

  .small {
    margin-top: 8px;
    font-size: 0.875rem;
  }

  .field-label {
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
    color: var(--muted);
  }

  .features {
    margin: 0;
    padding-left: 20px;
  }

  .card {
    padding: 8px;
    border-radius: 16px;
    background: var(--surface);
  }

  .switch-row {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-4);
  }

  .switch-text {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }

  .switch-label {
    font-weight: 600;
  }

  .small-text {
    font-size: var(--text-small);
  }

  .account {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 16px;
  }

  .account .small {
    margin-top: 0;
  }

  .account .button {
    flex: none;
  }

  .key {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .key label {
    font-size: 0.875rem;
    font-weight: 600;
  }

  .key input {
    min-height: var(--tap);
    padding: 0 12px;
    border: 1px solid var(--border);
    border-radius: 12px;
    background: var(--bg);
    color: var(--fg);
    font: inherit;
    font-size: 1rem;
  }

  .badge {
    margin-left: 8px;
    vertical-align: middle;
  }

  .nav-row {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 60px;
    padding: 8px 12px 8px 16px;
    border-radius: 16px;
    background: var(--surface);
    color: var(--fg);
    text-decoration: none;
  }

  .nav-row:hover {
    color: var(--fg);
    background: var(--surface-strong);
  }

  .nav-row :global(svg) {
    flex: none;
    color: var(--muted);
  }

  .text {
    flex: 1;
    display: flex;
    flex-direction: column;
  }

  .label {
    font-weight: 600;
  }

  .hint {
    font-size: 0.8125rem;
    color: var(--muted);
  }
</style>
