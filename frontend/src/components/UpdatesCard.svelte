<script lang="ts">
  import {
    Service as Updates,
    type Status,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/updates";
  import { untrack } from "svelte";
  import { toastError } from "../lib/toasts.svelte";

  // Settings' Updates: the version you have, and when a newer one is out, Update now, which downloads it, checks it,
  // and puts it in place, then Restart to open it. Where the app can't replace itself (a .deb or .rpm install, or
  // Android) it's Download instead, which opens the release. status is the first answer, from Settings.
  let { status: first }: { status: Status } = $props();

  let status = $state<Status>(untrack(() => first));
  let busy = $state(false);
  let checked = $state(false);

  let percent = $derived(status.total > 0 ? Math.min(100, Math.round((100 * status.done) / status.total)) : 0);

  // While it downloads, how far it is, every second.
  $effect(() => {
    if (!status.installing) {
      return;
    }
    const timer = setInterval(() => {
      Updates.Status()
        .then((s) => (status = s))
        .catch(() => undefined);
    }, 1000);
    return () => clearInterval(timer);
  });

  // The app quits once the new version is opening, so there's nothing to ask after.
  async function restart() {
    busy = true;
    try {
      await Updates.Restart();
    } catch (err) {
      toastError(err);
      busy = false;
    }
  }

  async function act(f: () => Promise<unknown>) {
    busy = true;
    try {
      await f();
      status = await Updates.Status();
    } catch (err) {
      toastError(err);
    } finally {
      busy = false;
    }
  }

  async function check() {
    busy = true;
    try {
      status = await Updates.Check();
      checked = true;
    } catch (err) {
      toastError(err);
    } finally {
      busy = false;
    }
  }
</script>

<div class="updates">
  {#if status.ready}
    <p><strong>Utanabi {status.latest}</strong> is installed. Restart to start using it.</p>
    <button type="button" class="button primary" disabled={busy} onclick={restart}> Restart Utanabi </button>
  {:else if status.installing}
    <p>Downloading Utanabi {status.latest}…</p>
    <div
      class="bar"
      role="progressbar"
      aria-label="Update downloaded"
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={percent}
    >
      <span style:width={`${percent}%`}></span>
    </div>
    <p class="muted small">{percent}%</p>
  {:else if status.available}
    <p>
      <strong>Utanabi {status.latest}</strong> is out. You have {status.current}.
    </p>
    {#if status.error}<p class="alert small" role="alert">{status.error}</p>{/if}
    {#if status.how === "self"}
      <button type="button" class="button primary" disabled={busy} onclick={() => act(() => Updates.Install())}>
        {status.error ? "Try again" : "Update now"}
      </button>
      <button type="button" class="link" disabled={busy} onclick={() => act(() => Updates.OpenDownload())}>
        What's new
      </button>
    {:else}
      <p class="muted small">This copy can't update itself, so download the new version and install it.</p>
      <button type="button" class="button primary" disabled={busy} onclick={() => act(() => Updates.OpenDownload())}>
        Download {status.latest}
      </button>
    {/if}
  {:else}
    <p>
      Utanabi {status.current}.
      {checked ? "That's the newest version." : "You have the newest version."}
    </p>
    <button type="button" class="button" disabled={busy} onclick={check}>
      {busy ? "Checking…" : "Check for updates"}
    </button>
  {/if}
</div>

<style>
  .updates {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
    padding: 16px;
    border-radius: 16px;
    background: var(--surface);
  }

  .small {
    font-size: 0.875rem;
  }

  .updates p {
    margin: 0;
  }

  .updates .button {
    flex: none;
  }

  .bar {
    width: 100%;
    height: 8px;
    border-radius: 4px;
    background: var(--surface-strong);
    overflow: hidden;
  }

  .bar span {
    display: block;
    height: 100%;
    background: var(--accent);
    transition: width 0.3s;
  }

  .link {
    min-height: var(--tap);
    padding: 0;
    border: 0;
    background: none;
    color: var(--link);
    font: inherit;
    text-decoration: underline;
    cursor: pointer;
  }

  @media (prefers-reduced-motion: reduce) {
    .bar span {
      transition: none;
    }
  }
</style>
