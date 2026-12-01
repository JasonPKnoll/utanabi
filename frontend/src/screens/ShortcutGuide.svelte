<script lang="ts">
  import { AboutService } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/app";
  import inputTypes from "../assets/shortcut/input-types.jpg";
  import shareSheet from "../assets/shortcut/share-sheet.jpg";
  import finished from "../assets/shortcut/shortcut.jpg";
  import { adminHref } from "../lib/route";
  import { toast } from "../lib/toasts.svelte";

  // For admins: how to make the iPhone shortcut that puts this server in the share sheet, step by step, with
  // screenshots. A web page can't add itself to the iOS share sheet, and iOS opens only shortcuts Apple has signed,
  // so an admin makes it once on an iPhone and gives the server its iCloud link; everyone else then adds it with one
  // tap from Settings. docs/share-sheet.md has the same steps.
  let shortcutLink = $state<string | null>(null);
  AboutService.Info()
    .then((info) => (shortcutLink = info.shortcutLink))
    .catch(() => (shortcutLink = null));

  // The address the shortcut opens: this server's own, which the screenshots can't show.
  const address = `${window.location.origin}/?share=`;
  const freeTunnel = /\.ngrok-free\.(app|dev)$/.test(window.location.hostname);

  async function copy() {
    try {
      await navigator.clipboard.writeText(address);
      toast.success("Address copied");
    } catch {
      toast.error("Couldn't copy it. Press and hold the address to copy it instead.");
    }
  }
</script>

<div class="screen">
  <header class="topbar">
    <a class="icon-button" href={adminHref} aria-label="Back to Admin">
      <svg
        width="22"
        height="22"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"><polyline points="15 18 9 12 15 6" /></svg
      >
    </a>
    <div class="topbar-title"><h1>Share-sheet shortcut</h1></div>
  </header>

  <main>
    <section class="status" class:done={shortcutLink} aria-live="polite">
      {#if shortcutLink === null}
        <p class="muted">Checking this server's setup…</p>
      {:else if shortcutLink}
        <p><strong>Set up.</strong> Everyone signed in sees <strong>Share to Utanabi</strong> in Settings.</p>
        <a class="button" href={shortcutLink} target="_blank" rel="noopener noreferrer">Open the shortcut</a>
      {:else}
        <p>
          <strong>Not set up yet.</strong> Follow the steps below on an iPhone, then give the server the shortcut's iCloud
          link (step 8).
        </p>
      {/if}
    </section>

    <p>
      With the shortcut, a song shared from Spotify or YouTube opens this server's song search with its link: Utanabi
      finds the lyrics that fit the track and adds the song. A web page can't put itself in the iPhone's share sheet,
      and iOS opens only shortcuts Apple has signed, so an admin makes it once, here, and shares it through iCloud,
      which is how Apple signs it. After that, everyone else adds it with one tap.
    </p>

    <section class="address" aria-labelledby="address-label">
      <h2 id="address-label">This server's share address</h2>
      <p class="muted small">
        You'll type this in step 6. It's this server's own address; the screenshots show a stand-in.
      </p>
      <code>{address}</code>
      <button type="button" class="button" onclick={copy}>Copy the address</button>
    </section>

    <ol class="steps">
      <li>
        <h2>Make a new shortcut</h2>
        <p>
          In the <strong>Shortcuts</strong> app, tap <strong>+</strong>. If it asks
          <em>What do you want your shortcut to do?</em>, tap <strong>Edit</strong> to build it yourself. Tap the name
          at the top and call it <strong>Add to Utanabi</strong>: that's the name people see when they share.
        </p>
      </li>

      <li>
        <h2>Show it in the share sheet</h2>
        <p>
          Tap <strong>ⓘ</strong> (Details) and turn on <strong>Show in Share Sheet</strong>. A
          <strong>Receive … from Share Sheet</strong> step appears at the top.
        </p>
      </li>

      <li>
        <h2>Choose what it takes</h2>
        <p>
          In the Receive step, tap the input types and turn on <strong>Text</strong>, <strong>Rich Text</strong>,
          <strong>Safari Web Pages</strong>, and <strong>URLs</strong>, and nothing else. Apps share a song in different
          ways; the next step finds the link in any of them.
        </p>
        <figure>
          <img src={inputTypes} alt="The Shortcut Input list, with Text, Rich Text, Safari Web Pages, and URLs on." />
        </figure>
        <p>
          Under <strong>If there's no input</strong>, choose <strong>Stop and Respond</strong> and type a short message,
          such as <em>No link</em>, so a share with nothing in it says so and doesn't open an empty search.
        </p>
      </li>

      <li>
        <h2>Pull out the link</h2>
        <p>
          Add the action <strong>Get URLs from Input</strong>, with <strong>Shortcut Input</strong>. Spotify sometimes
          shares the song's name and its link together as text; this keeps just the link.
        </p>
      </li>

      <li>
        <h2>Encode it</h2>
        <p>
          Add the action <strong>URL Encode</strong>, and make it encode <strong>URLs</strong> (the result of the step before;
          tap its input and pick it), not Shortcut Input.
        </p>
      </li>

      <li>
        <h2>Open this server with it</h2>
        <p>
          Add the action <strong>Open URLs</strong>. Tap its URL, clear it, and type this server's share address
          (above). Then, <strong>without pressing space or return</strong>, tap <strong>URL Encoded Text</strong> in the bar
          above the keyboard, and tap ✓.
        </p>
        <figure>
          <img
            src={finished}
            alt="The finished shortcut: Receive from Share Sheet, Get URLs from Shortcut Input, URL Encode URLs, then Open the server's address followed by share= and URL Encoded Text."
          />
          <figcaption>
            The finished shortcut. URL Encoded Text sits right after <code>share=</code>, with no gap: a gap there is a
            line break, and the shortcut then opens the address with nothing after it.
          </figcaption>
        </figure>
      </li>

      <li>
        <h2>Try it</h2>
        <p>
          In Spotify, open a song, tap <strong>Share</strong>, then <strong>More</strong>. Scroll down past the row of
          apps to the list of actions: <strong>Add To Utanabi</strong> is there. Shortcuts never show in the row of apps.
        </p>
        <figure>
          <img src={shareSheet} alt="The share sheet's list of actions, with Add To Utanabi last." />
        </figure>
        <p>
          Utanabi opens with the song's link in its search, and adds the song with the lyrics that fit it. If it isn't
          in the list, tap <strong>Edit Actions</strong> and add it with the green <strong>+</strong>, so it stays near
          the top.
        </p>
      </li>

      <li>
        <h2>Give the server its link</h2>
        <p>
          In the Shortcuts app, touch and hold <strong>Add to Utanabi</strong>, then tap <strong>Share</strong>, then
          <strong>Copy iCloud Link</strong>. On the server's machine, set it in the server's settings file (<code
            >.env</code
          >):
        </p>
        <code class="block">UTANABI_SHORTCUT_LINK=https://www.icloud.com/shortcuts/…</code>
        <p>
          and restart the server. Settings then shows <strong>Share to Utanabi</strong> to everyone signed in, with
          <strong>Add to the share sheet</strong>: one tap opens the Shortcuts app at <strong>Add Shortcut</strong>.
        </p>
      </li>
    </ol>

    <section class="trouble" aria-labelledby="trouble">
      <h2 id="trouble">If it doesn't work</h2>
      <details>
        <summary>It opens in Chrome, or another browser</summary>
        <p>
          Open URLs uses the iPhone's default browser. Either sign in to Utanabi in that browser once (a passkey works
          there too), or make Safari the default: iPhone Settings, then Apps, then Default Browser App.
        </p>
      </details>
      <details>
        <summary>Utanabi opens with an empty search</summary>
        <p>
          The link didn't make it into the address. In the Open URLs step, look for a gap between
          <code>share=</code> and URL Encoded Text, and retype the address if there is one. Check that Get URLs from Input
          comes before URL Encode, and that URL Encode encodes URLs.
        </p>
      </details>
      <details>
        <summary>It says "No link"</summary>
        <p>
          What was shared had no link in it. Share the song itself (in Spotify, from the song's own menu), not an image
          or a story.
        </p>
      </details>
      <details>
        <summary>Add To Utanabi isn't in the share sheet</summary>
        <p>
          Check that Show in Share Sheet is on (step 2) and that URLs is one of the input types (step 3). Then scroll to
          the bottom of the share sheet, tap Edit Actions, and add it.
        </p>
      </details>
      {#if freeTunnel}
        <details>
          <summary>A warning page from ngrok shows first</summary>
          <p>
            This server is reached through ngrok's free plan, which shows a warning page to each browser once. Tap
            <strong>Visit Site</strong>; the search still runs.
          </p>
        </details>
      {/if}
      <details>
        <summary>The server's address changed</summary>
        <p>
          The shortcut holds the address it opens, so a new address means a new shortcut: change the Open URLs step (or
          make it again), copy its iCloud link, and set the new link on the server.
        </p>
      </details>
    </section>
  </main>
</div>

<style>
  main {
    display: flex;
    flex-direction: column;
    gap: 20px;
    padding: 12px 0 max(32px, env(safe-area-inset-bottom));
    line-height: 1.5;
  }

  p {
    margin: 0;
  }

  h2 {
    margin: 0;
    font-size: 1.0625rem;
  }

  .small {
    font-size: 0.875rem;
  }

  .status,
  .address {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 14px 16px;
    border-radius: 16px;
    background: var(--surface);
  }

  .status.done {
    border: 1px solid var(--success);
  }

  .address h2 {
    font-size: 0.8125rem;
    font-weight: 650;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--muted);
  }

  code {
    font-size: 0.9375rem;
    overflow-wrap: anywhere;
  }

  .address code,
  code.block {
    display: block;
    padding: 10px 12px;
    border-radius: 10px;
    background: var(--bg);
    user-select: all;
  }

  .steps {
    display: flex;
    flex-direction: column;
    gap: 28px;
    margin: 0;
    padding: 0;
    list-style: none;
    counter-reset: step;
  }

  .steps li {
    display: flex;
    flex-direction: column;
    gap: 10px;
    counter-increment: step;
  }

  .steps h2::before {
    content: counter(step) ". ";
    color: var(--accent);
  }

  figure {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin: 4px 0;
  }

  img {
    display: block;
    width: 100%;
    max-width: 360px;
    height: auto;
    border: 1px solid var(--border);
    border-radius: 16px;
  }

  figcaption {
    color: var(--muted);
    font-size: 0.875rem;
  }

  .trouble {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .trouble > h2 {
    margin-bottom: 4px;
  }

  details {
    padding: 0 16px;
    border-radius: 14px;
    background: var(--surface);
  }

  summary {
    display: flex;
    align-items: center;
    min-height: var(--tap);
    font-weight: 600;
    cursor: pointer;
  }

  details p {
    padding-bottom: 14px;
  }

  @media (min-width: 700px) {
    main {
      max-width: 640px;
    }
  }
</style>
