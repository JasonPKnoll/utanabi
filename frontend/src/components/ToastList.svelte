<script lang="ts">
  import { dismissToast, holdToasts, runToastAction, toasts } from "../lib/toasts.svelte";

  // The toasts as a strip at the top of the screen, under the safe area. The app shows it in its top-layer popover
  // (Toaster), and an open sheet shows it inside itself, since a modal sheet makes everything outside it inert, so a
  // toast's buttons could be seen but not tapped. Holding a finger, the pointer, or focus on one keeps them all up.
</script>

<div
  class="strip"
  role="region"
  aria-label="Messages"
  onpointerenter={() => holdToasts(true)}
  onpointerleave={() => holdToasts(false)}
  onfocusin={() => holdToasts(true)}
  onfocusout={() => holdToasts(false)}
>
  <ul>
    {#each toasts.list as t (t.id)}
      <li class="toast {t.kind}" role={t.kind === "error" ? "alert" : "status"}>
        <span class="icon" aria-hidden="true">
          {#if t.kind === "success"}
            <svg
              width="18"
              height="18"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
              stroke-linecap="round"
              stroke-linejoin="round"><polyline points="20 6 9 17 4 12" /></svg
            >
          {:else if t.kind === "error"}
            <svg
              width="18"
              height="18"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
              stroke-linecap="round"
              ><line x1="12" y1="7" x2="12" y2="13" /><line x1="12" y1="17" x2="12" y2="17" /></svg
            >
          {:else}
            <svg
              width="18"
              height="18"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
              stroke-linecap="round"><line x1="12" y1="11" x2="12" y2="17" /><line x1="12" y1="7" x2="12" y2="7" /></svg
            >
          {/if}
        </span>
        <span class="text">{t.text}</span>
        {#if t.action && "run" in t.action}
          <button type="button" class="action" onclick={() => runToastAction(t)}>{t.action.label}</button>
        {:else if t.action}
          <a class="action" href={t.action.href} onclick={() => dismissToast(t.id)}>{t.action.label}</a>
        {/if}
        <button type="button" class="close" aria-label="Dismiss" onclick={() => dismissToast(t.id)}>
          <svg
            width="16"
            height="16"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2.5"
            stroke-linecap="round"><line x1="6" y1="6" x2="18" y2="18" /><line x1="18" y1="6" x2="6" y2="18" /></svg
          >
        </button>
      </li>
    {/each}
  </ul>
</div>

<style>
  .strip {
    position: fixed;
    /* Under the top bar (56px), so a toast never covers Back or the bar's own buttons. */
    inset: calc(env(safe-area-inset-top) + 60px) 0 auto 0;
    z-index: 30;
    padding: 0 max(12px, env(safe-area-inset-right)) 0 max(12px, env(safe-area-inset-left));
    pointer-events: none;
  }

  ul {
    display: flex;
    flex-direction: column;
    gap: 8px;
    max-width: 480px;
    margin: 0 auto;
    padding: 0;
    list-style: none;
  }

  .toast {
    display: flex;
    align-items: center;
    gap: 10px;
    min-height: 52px;
    padding: 6px 4px 6px 14px;
    border: 1px solid var(--border);
    border-radius: 16px;
    background: var(--surface-strong);
    color: var(--fg);
    box-shadow: 0 8px 28px rgb(0 0 0 / 28%);
    font-size: 0.9375rem;
    pointer-events: auto;
    animation: drop 0.18s ease-out;
  }

  @keyframes drop {
    from {
      opacity: 0;
      transform: translateY(-8px);
    }
  }

  .icon {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 26px;
    height: 26px;
    border-radius: 50%;
  }

  .success .icon {
    background: var(--success);
    color: var(--bg);
  }

  .error .icon {
    background: var(--danger);
    color: var(--bg);
  }

  .info .icon {
    background: var(--accent);
    color: var(--on-accent);
  }

  .error {
    border-color: color-mix(in srgb, var(--danger) 55%, var(--border));
  }

  .text {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }

  .action {
    flex: none;
    display: inline-flex;
    align-items: center;
    min-height: var(--tap);
    padding: 0 8px;
    border: 0;
    border-radius: var(--radius-control);
    background: transparent;
    color: var(--link);
    font: inherit;
    font-weight: 700;
    cursor: pointer;
  }

  .close {
    flex: none;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: var(--tap);
    height: var(--tap);
    padding: 0;
    border: 0;
    border-radius: 22px;
    background: transparent;
    color: var(--muted);
    cursor: pointer;
  }

  @media (prefers-reduced-motion: reduce) {
    .toast {
      animation: none;
    }
  }
</style>
