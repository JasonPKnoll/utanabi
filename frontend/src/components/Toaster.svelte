<script lang="ts">
  import { toAppError, wasCancelled } from "../lib/errors";
  import { dismissToast, layers, toast, toasts } from "../lib/toasts.svelte";
  import ToastList from "./ToastList.svelte";

  // The toasts, over everything: a manual popover in the page's top layer. While a sheet is open the sheet shows them
  // instead (see ToastList), since a modal sheet goes on top of the popover and makes it inert. Errors are
  // announced at once (role="alert"), the rest politely. It also says when the connection drops and comes back, and
  // turns a failure nothing else caught into a toast rather than nothing at all.
  let box: HTMLDivElement | undefined = $state();

  $effect(() => {
    const el = box;
    if (!el || typeof el.showPopover !== "function") {
      return;
    }
    const open = el.matches(":popover-open");
    const wanted = toasts.list.length > 0 && layers.sheets === 0;
    if (open && !wanted) {
      el.hidePopover();
    } else if (!open && wanted) {
      el.showPopover();
    }
  });

  $effect(() => {
    let away = 0;
    const offline = () => (away = toast.error("You're offline. Changes won't save until you're back."));
    const online = () => {
      dismissToast(away);
      toast.success("Back online.");
    };
    const uncaught = (event: PromiseRejectionEvent) => {
      if (wasCancelled(event.reason)) {
        event.preventDefault();
        return;
      }
      // A call's own failure has a message for you; anything else gets the general one.
      toast.error(toAppError(event.reason).message);
      console.error("uncaught failure", event.reason);
    };
    window.addEventListener("offline", offline);
    window.addEventListener("online", online);
    window.addEventListener("unhandledrejection", uncaught);
    return () => {
      window.removeEventListener("offline", offline);
      window.removeEventListener("online", online);
      window.removeEventListener("unhandledrejection", uncaught);
    };
  });
</script>

<div class="toaster" popover="manual" bind:this={box}>
  {#if layers.sheets === 0}<ToastList />{/if}
</div>

<style>
  /* A popover is centred, with a border and a background, by default; this one only holds the strip. */
  .toaster {
    inset: 0 auto auto 0;
    width: 0;
    height: 0;
    margin: 0;
    padding: 0;
    border: 0;
    background: transparent;
    overflow: visible;
  }
</style>
