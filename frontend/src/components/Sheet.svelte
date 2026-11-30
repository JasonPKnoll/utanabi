<script lang="ts">
  import { untrack, type Snippet } from "svelte";

  import { layers } from "../lib/toasts.svelte";
  import ToastList from "./ToastList.svelte";

  // A sheet that slides up from the bottom. It's a native <dialog> opened with showModal, so focus stays inside it,
  // Escape closes it, and focus goes back to whatever opened it. A tap on the dimmed backdrop closes it too.
  // children gets a close function for its own buttons.
  //
  // On opening, the sheet itself takes focus, not its first button: Safari draws a keyboard focus ring around a
  // button focused this way even after a tap, which put a big circle around Close every time. Screen readers still
  // start in the sheet, and the first Tab still reaches Close, with its ring.
  let {
    labelledby,
    onclose,
    children,
  }: {
    labelledby: string;
    onclose: () => void;
    children: Snippet<[() => void]>;
  } = $props();

  let dialog: HTMLDialogElement | undefined = $state();

  $effect(() => {
    dialog?.showModal();
    dialog?.focus();
  });

  // While it's open, toasts show inside it: outside a modal dialog they'd be inert.
  $effect(() => {
    untrack(() => layers.sheets++);
    return () => {
      untrack(() => layers.sheets--);
    };
  });

  function close() {
    dialog?.close();
  }

  function backdropClose(event: MouseEvent) {
    if (event.target === dialog) {
      close();
    }
  }
</script>

<dialog bind:this={dialog} class="sheet" tabindex="-1" aria-labelledby={labelledby} {onclose} onclick={backdropClose}>
  <div class="grabber" aria-hidden="true"></div>
  <div class="body">
    {@render children(close)}
  </div>
  <ToastList />
</dialog>

<style>
  dialog:focus {
    outline: none;
  }

  .grabber {
    width: 36px;
    height: 4px;
    margin: 8px auto 0;
    border-radius: 2px;
    background: var(--surface-strong);
  }

  .body {
    padding: 4px max(20px, env(safe-area-inset-right)) max(24px, env(safe-area-inset-bottom))
      max(20px, env(safe-area-inset-left));
  }

  /* The sheet's header, its title and Close, stays at the top while the sheet scrolls, so Close is always in reach.
     It spans the sheet edge to edge, in the sheet's own colour, so what scrolls under it is hidden; a hairline
     shows under it only once there's something under it (scroll-driven where the browser has it). */
  .body > :global(header:first-child) {
    position: sticky;
    top: 0;
    z-index: 1;
    margin-inline: calc(-1 * max(20px, env(safe-area-inset-left))) calc(-1 * max(20px, env(safe-area-inset-right)));
    padding: 8px max(20px, env(safe-area-inset-right)) 8px max(20px, env(safe-area-inset-left));
    background: var(--surface);
  }

  @supports (animation-timeline: scroll()) {
    .body > :global(header:first-child) {
      animation: sheet-header-line linear both;
      animation-timeline: scroll(nearest block);
      animation-range: 0 24px;
    }

    @keyframes sheet-header-line {
      to {
        box-shadow: 0 1px 0 var(--border);
      }
    }
  }
</style>
