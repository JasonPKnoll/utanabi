<script lang="ts">
  import { formatKeys, grouped, isMac, register, shortcuts } from "../../lib/shortcuts.svelte";

  // The desktop's shortcut sheet: every registered shortcut, by group, in a dialog that ? opens and closes. Mounted
  // once, in App.svelte, for the desktop interface only. A native modal <dialog>, so focus stays inside it, Escape
  // closes it, and focus goes back to whatever had it before.
  let { open = $bindable(false) }: { open?: boolean } = $props();

  const mac = isMac();
  const id = $props.id();
  let dialog: HTMLDialogElement | undefined = $state();

  $effect(() => register("shortcuts", "?", "Show keyboard shortcuts", "General", () => (open = !open)));

  $effect(() => {
    if (!open || !dialog) {
      return;
    }
    const opener = document.activeElement;
    dialog.showModal();
    return () => {
      if (opener instanceof HTMLElement && opener.isConnected) {
        opener.focus();
      }
    };
  });

  // A click on the dimmed window around it closes it, as a click outside a menu does.
  function onclick(event: MouseEvent) {
    if (event.target === dialog) {
      dialog?.close();
    }
  }
</script>

{#if open}
  <dialog bind:this={dialog} class="shortcuts" aria-labelledby={id} onclose={() => (open = false)} {onclick}>
    <div class="head">
      <h2 {id}>Keyboard shortcuts</h2>
      <button type="button" class="close" aria-label="Close" onclick={() => dialog?.close()}>
        <svg
          width="16"
          height="16"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"><line x1="18" y1="6" x2="6" y2="18" /><line x1="6" y1="6" x2="18" y2="18" /></svg
        >
      </button>
    </div>
    {#each grouped(shortcuts.list) as g (g.group)}
      <section aria-label={g.group}>
        <h3>{g.group}</h3>
        <dl>
          {#each g.shortcuts as s (s.id)}
            <div class="row">
              <dt>{s.label}</dt>
              <dd><kbd>{formatKeys(s.keys, mac)}</kbd></dd>
            </div>
          {/each}
        </dl>
      </section>
    {/each}
  </dialog>
{/if}

<style>
  .shortcuts {
    width: min(480px, calc(100vw - 2 * var(--space-5)));
    max-height: min(640px, calc(100dvh - 2 * var(--space-6)));
    box-sizing: border-box;
    padding: var(--space-5);
    border: 1px solid var(--hairline-strong);
    border-radius: var(--radius-card);
    background: var(--surface);
    color: var(--fg);
    overflow-y: auto;
    user-select: none;
    animation: shortcuts-in var(--duration-panel) var(--ease-out);
  }

  .shortcuts::backdrop {
    background: rgb(0 0 0 / 45%);
  }

  @keyframes shortcuts-in {
    from {
      opacity: 0;
      transform: scale(0.98);
    }
  }

  .head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
    margin-bottom: var(--space-2);
  }

  h2 {
    margin: 0;
    font-size: var(--text-title);
    line-height: var(--leading-title);
    font-weight: 650;
  }

  .close {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    padding: 0;
    border: 0;
    border-radius: var(--radius-control);
    background: transparent;
    color: var(--muted);
    transition: background var(--duration-quick) var(--ease-out);
  }

  .close:hover {
    background: var(--surface-strong);
    color: var(--fg);
  }

  section + section {
    margin-top: var(--space-4);
  }

  h3 {
    margin: 0 0 var(--space-1);
    color: var(--muted);
    font-size: var(--text-label);
    font-weight: 650;
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
  }

  dl {
    margin: 0;
  }

  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-4);
    min-height: 36px;
    border-bottom: 1px solid var(--hairline);
  }

  .row:last-child {
    border-bottom: 0;
  }

  dt {
    font-size: var(--text-body);
  }

  dd {
    margin: 0;
  }

  kbd {
    display: inline-block;
    min-width: 24px;
    box-sizing: border-box;
    padding: 0 var(--space-2);
    border: 1px solid var(--hairline-strong);
    border-radius: var(--radius-control);
    background: var(--surface-strong);
    color: var(--fg);
    font: inherit;
    font-size: var(--text-small);
    font-variant-numeric: tabular-nums;
    line-height: 24px;
    text-align: center;
  }
</style>
