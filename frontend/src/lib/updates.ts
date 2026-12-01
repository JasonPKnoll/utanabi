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

const dismissedKey = "utanabi.updateDismissed";

// The version whose notice you closed, so it stays closed until a newer one is out. Storage can refuse; then it shows
// again next time.
type Store = Pick<Storage, "getItem" | "setItem">;

export function dismissedUpdate(store: () => Store = () => window.localStorage): string {
  try {
    return store().getItem(dismissedKey) ?? "";
  } catch {
    return "";
  }
}

export function dismissUpdate(version: string, store: () => Store = () => window.localStorage): void {
  try {
    store().setItem(dismissedKey, version);
  } catch {
    // It shows again next time the app opens.
  }
}
