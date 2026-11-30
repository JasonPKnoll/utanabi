<script lang="ts">
  import { untrack, type Snippet } from "svelte";

  import { layout } from "../lib/layout.svelte";
  import { layers } from "../lib/toasts.svelte";
  import ToastList from "./ToastList.svelte";

  // A sheet that slides up from the bottom. It's a native <dialog> opened with showModal, so focus stays inside it,
  // Escape closes it, and focus goes back to whatever opened it. A tap on the dimmed backdrop closes it too.
  // children gets a close function for its own buttons.
  //
  // On opening, the sheet itself takes focus, not its first button: Safari draws a keyboard focus ring around a
  // button focused this way even after a tap, which put a big circle around Close every time. Screen readers still
  // start in the sheet, and the first Tab still reaches Close, with its ring.
  //
  // In the expanded layout it's a side pane instead: docked on the right, the full height of the window, and not
  // modal, so the screen beside it still works (another word can be tapped while one is open) and moves over to make
  // room. Escape still closes it. Which it is is decided when it opens.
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
  const pane = untrack(() => layout.expanded);

  $effect(() => {
    if (pane) {
      dialog?.show();
    } else {
      dialog?.showModal();
    }
    dialog?.focus();
  });

  // While a modal sheet is open, toasts show inside it, since outside it they'd be inert. A pane isn't modal, so the
  // page's own toasts work; it only needs the room.
  $effect(() => {
    untrack(() => (pane ? layout.panes++ : layers.sheets++));
    return () => {
      untrack(() => (pane ? layout.panes-- : layers.sheets--));
    };
  });

  // A pane isn't modal, so the browser doesn't close it on Escape by itself.
  $effect(() => {
    if (!pane) {
      return;
    }
    const onkey = (event: KeyboardEvent) => {
      if (event.key === "Escape" && !event.defaultPrevented) {
        close();
      }
    };
    window.addEventListener("keydown", onkey);
    return () => window.removeEventListener("keydown", onkey);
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

<dialog
  bind:this={dialog}
  class="sheet"
  class:pane
  tabindex="-1"
  aria-labelledby={labelledby}
  {onclose}
  onclick={backdropClose}
>
  {#if !pane}<div class="grabber" aria-hidden="true"></div>{/if}
  <div class="body">
    {@render children(close)}
  </div>
  {#if !pane}<ToastList />{/if}
</dialog>

<style>
  dialog:focus {
    outline: none;
  }

  /* The side pane: docked on the right under nothing, the window's full height. Its width is the room the screen
     makes for it (--pane-width in App). */
  .sheet.pane {
    position: fixed;
    inset: 0 0 0 auto;
    z-index: 30;
    width: var(--pane-size, 400px);
    max-width: 100vw;
    height: 100dvh;
    max-height: none;
    margin: 0;
    border-left: 1px solid var(--border);
    border-radius: 0;
    box-shadow: none;
    animation: pane-in 0.18s ease-out;
  }

  .pane .body {
    padding-top: max(8px, env(safe-area-inset-top));
  }

  @keyframes pane-in {
    from {
      transform: translateX(24px);
      opacity: 0;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .sheet.pane {
      animation: none;
    }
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
