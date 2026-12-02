<script lang="ts">
  import Wordmark from "../../components/Wordmark.svelte";
  import { AboutScreen } from "../../lib/about.svelte";
  import { settingsHref } from "../../lib/route";

  // About on the desktop: the same version and credits as the phone's, laid out for a wide window, with the app beside
  // its sources rather than above them, and a breadcrumb back to Settings rather than a back arrow.
  const screen = new AboutScreen();
</script>

<div class="page">
  <header class="toolbar">
    <nav aria-label="Breadcrumb" class="crumbs">
      <a href={settingsHref}>Settings</a>
      <span aria-hidden="true">/</span>
      <h1>About</h1>
    </nav>
  </header>

  <main>
    {#if screen.failure}
      <p class="alert" role="alert">{screen.failure.message}</p>
    {:else}
      {#if screen.loading}<p class="visually-hidden" role="status">Loading</p>{/if}
      <div
        class="content"
        class:skeleton-wait={screen.loading}
        inert={screen.loading}
        aria-hidden={screen.loading ? "true" : undefined}
      >
        <section class="app" aria-label="Utanabi">
          <p class="mark"><Wordmark size="2.5rem" /></p>
          <p class="muted">Learn Japanese through song lyrics.</p>
          <p class="version" data-testid={screen.loading ? undefined : "about"}>
            <span class:ph={screen.loading}>{screen.shown.name} {screen.shown.version} · {screen.shown.platform}</span>
          </p>
        </section>

        <section aria-labelledby="sources">
          <h2 id="sources">Sources</h2>
          <ul class="sources">
            <li>
              <p class="name">LRCLIB</p>
              <p class="muted">Song search and lyrics. A free, community-run lyrics database at lrclib.net.</p>
            </li>
            {#each screen.shown.credits ?? [] as credit (credit.name)}
              <li>
                <p class="name"><span class:ph={screen.loading}>{credit.name}</span></p>
                <p class="muted"><span class:ph={screen.loading}>{credit.text}</span></p>
              </li>
            {/each}
          </ul>
        </section>
      </div>
    {/if}
  </main>
</div>

<style>
  .page {
    min-height: 100dvh;
    display: flex;
    flex-direction: column;
  }

  .toolbar {
    height: 64px;
    flex: none;
    display: flex;
    align-items: center;
    padding: 0 var(--space-5);
    border-bottom: 1px solid var(--hairline);
    user-select: none;
  }

  .crumbs {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    color: var(--muted);
  }

  .crumbs a {
    color: var(--muted);
    text-decoration: none;
  }

  .crumbs a:hover {
    color: var(--fg);
  }

  h1 {
    margin: 0;
    font-size: var(--text-title);
    line-height: var(--leading-title);
    font-weight: 650;
    color: var(--fg);
  }

  main {
    width: 100%;
    max-width: 1100px;
    box-sizing: border-box;
    padding: var(--space-6) var(--space-5);
  }

  .content {
    display: grid;
    grid-template-columns: minmax(240px, 1fr) minmax(0, 2fr);
    gap: var(--space-6);
    align-items: start;
  }

  p {
    margin: 0;
  }

  .app {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-1);
    padding: var(--space-6) var(--space-4);
    border: 1px solid var(--hairline);
    border-radius: var(--radius-card);
    background: var(--surface);
    text-align: center;
  }

  .mark {
    line-height: 1;
    margin-bottom: var(--space-2);
  }

  .version {
    margin-top: var(--space-2);
    font-size: var(--text-small);
    color: var(--muted);
  }

  h2 {
    margin: 0 0 var(--space-3);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
    color: var(--muted);
    user-select: none;
  }

  .sources {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .sources li {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    padding: var(--space-4) 0;
    border-top: 1px solid var(--hairline);
  }

  .name {
    font-weight: 650;
  }

  .muted {
    color: var(--muted);
    font-size: var(--text-body);
    line-height: var(--leading-body);
  }
</style>
