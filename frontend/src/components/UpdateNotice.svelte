<script lang="ts">
  import {
    Service as Updates,
    type Status,
  } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/updates";
  import { dismissedUpdate, dismissUpdate, updateNotice } from "../lib/updates";
  import UpdatesCard from "./UpdatesCard.svelte";

  // A newer Utanabi, in the bottom right of the desktop and Android apps: Update now, its progress, and Restart, as in
  // Settings. It stays until you update or close it, and a closed one stays closed until the next version is out. It
  // asks when the app opens, and every hour after, in case one comes out meanwhile.
  let status = $state<Status | null>(null);
  let closed = $state(false);

  function ask() {
    Updates.Status()
      .then((s) => {
        status = s;
        closed = dismissedUpdate() === s.latest;
      })
      .catch(() => undefined);
  }

  $effect(() => {
    ask();
    const timer = window.setInterval(ask, 60 * 60 * 1000);
    return () => window.clearInterval(timer);
  });

  // Once it's installing or installed, it stays: closing it then would lose Restart.
  let shown = $derived(
    status !== null && !closed && (updateNotice(status) !== null || status.installing || status.ready),
  );

  function close() {
    if (status) {
      dismissUpdate(status.latest);
    }
    closed = true;
  }
</script>

{#if shown && status}
  <aside class="notice" aria-label="Update">
    <button type="button" class="close" aria-label="Close" onclick={close}>
      <svg
        width="18"
        height="18"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="2.25"
        stroke-linecap="round"
        aria-hidden="true"><line x1="6" y1="6" x2="18" y2="18" /><line x1="18" y1="6" x2="6" y2="18" /></svg
      >
    </button>
    <UpdatesCard {status} />
  </aside>
{/if}

<style>
  .notice {
    position: fixed;
    right: max(16px, env(safe-area-inset-right));
    bottom: calc(max(16px, env(safe-area-inset-bottom)) + var(--return-bar, 0px));
    z-index: 15;
    width: min(340px, calc(100vw - 32px));
    border-radius: 16px;
    box-shadow: 0 8px 32px rgb(0 0 0 / 28%);
  }

  .close {
    position: absolute;
    top: 6px;
    right: 6px;
    display: flex;
    align-items: center;
    justify-content: center;
    width: var(--tap);
    height: var(--tap);
    border: 0;
    border-radius: 12px;
    background: transparent;
    color: var(--muted);
    cursor: pointer;
  }

  .close:hover {
    color: var(--fg);
  }

  /* Room for the close button beside the card's first line. */
  .notice :global(.updates > p:first-child) {
    padding-right: 36px;
  }
</style>
