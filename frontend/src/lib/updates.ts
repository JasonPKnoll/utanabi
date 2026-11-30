import type { Status } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/updates";
import { settingsHref } from "./route";
import type { ToastAction } from "./toasts.svelte";

// What the app says when it opens and a newer version is out: a line, and the way to Settings' Updates, where
// Update now is. Nothing when it's up to date, installing already, or can't update here at all.
export function updateNotice(status: Status): { text: string; action: ToastAction } | null {
  if (status.how === "none" || !status.available || status.installing || status.ready) {
    return null;
  }
  return {
    text: `Utanabi ${status.latest} is out.`,
    action: { label: status.how === "self" ? "Update" : "Download", href: settingsHref },
  };
}
