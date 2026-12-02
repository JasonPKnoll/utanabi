<script lang="ts">
  import type { Snippet } from "svelte";

  import { enterRunsAction } from "../../lib/dialogKeys";
  import Button from "./Button.svelte";

  // The desktop's dialog: centred over a dimmed window, with a title, what it's about, and Cancel beside the action.
  // Enter runs the action and Escape cancels, as on every desktop. It's a native modal <dialog>, so focus stays inside
  // it; it starts on the action, or on Cancel when the action removes something, and goes back to whatever had it
  // before. Desktop only: the phone uses Sheet. Prefer Undo over a dialog for anything that can be undone.
  //
  // Without an action it's a panel of its own controls, such as a list to pick from, with one button that closes it
  // (cancel names it). A field marked data-autofocus takes the focus first, for a dialog that asks for a name.
  let {
    title,
    action,
    cancel: cancelLabel = "Cancel",
    danger = false,
    busy = false,
    onaction,
    onclose,
    children,
  }: {
    title: string;
    action?: string;
    cancel?: string;
    danger?: boolean;
    busy?: boolean;
    onaction?: () => void;
    onclose: () => void;
    children?: Snippet;
  } = $props();

  const id = $props.id();
  let dialog: HTMLDialogElement | undefined = $state();

  $effect(() => {
    const opener = document.activeElement;
    dialog?.showModal();
    const first =
      dialog?.querySelector<HTMLElement>("[data-autofocus]") ??
      dialog?.querySelectorAll<HTMLButtonElement>(".buttons button")[danger || !action ? 0 : 1];
    first?.focus();
    return () => {
      if (opener instanceof HTMLElement && opener.isConnected) {
        opener.focus();
      }
    };
  });

  function cancel() {
    dialog?.close();
  }

  function act() {
    if (!busy) {
      onaction?.();
    }
  }

  function onkeydown(event: KeyboardEvent) {
    if (action && enterRunsAction(event)) {
      event.preventDefault();
      act();
    }
  }
</script>

<dialog bind:this={dialog} class="k-dialog" aria-labelledby={id} {onclose} {onkeydown}>
  <h2 {id}>{title}</h2>
  {#if children}<div class="body">{@render children()}</div>{/if}
  <div class="buttons">
    <Button onclick={cancel}>{cancelLabel}</Button>
    {#if action}<Button variant={danger ? "danger" : "primary"} disabled={busy} onclick={act}>{action}</Button>{/if}
  </div>
</dialog>

<style>
  .k-dialog {
    width: min(440px, calc(100vw - 2 * var(--space-5)));
    box-sizing: border-box;
    padding: var(--space-5);
    border: 1px solid var(--hairline-strong);
    border-radius: var(--radius-card);
    background: var(--surface);
    color: var(--fg);
    animation: dialog-in var(--duration-panel) var(--ease-out);
  }

  .k-dialog::backdrop {
    background: rgb(0 0 0 / 45%);
  }

  @keyframes dialog-in {
    from {
      opacity: 0;
      transform: scale(0.98);
    }
  }

  h2 {
    margin: 0 0 var(--space-2);
    font-size: var(--text-title);
    line-height: var(--leading-title);
    font-weight: 650;
    user-select: none;
  }

  .body {
    color: var(--muted);
    font-size: var(--text-body);
    line-height: var(--leading-body);
  }

  .buttons {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    margin-top: var(--space-5);
  }
</style>
