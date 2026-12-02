// Toasts: short messages that pop up over whatever's on screen and go by themselves, for what happened after you did
// something: saved, pinned, deleted, or why it didn't work. A screen that can't load at all says so in its own place
// instead; a toast is for an action, so the screen you're on stays as it is.

import { toAppError, type AppError } from "./errors";

export type ToastKind = "success" | "error" | "info";

// A toast's one action: a link to go somewhere, or a button that runs something (Undo) and closes the toast.
export type ToastAction = { label: string; href: string } | { label: string; run: () => void };

export interface Toast {
  id: number;
  kind: ToastKind;
  text: string;
  action?: ToastAction;
  ms?: number;
}

// At most this many at once: a new one pushes out the oldest.
export const maxToasts = 3;

// How long each stays: long enough to read, longer for what went wrong.
export const toastMs: Record<ToastKind, number> = { success: 4000, info: 5000, error: 7000 };

// An Undo stays longer, so there's time to change your mind.
export const undoMs = 8000;

export const toasts: { list: Toast[] } = $state({ list: [] });

// How many sheets are open: while one is, it shows the toasts inside itself, where they can be tapped.
export const layers: { sheets: number } = $state({ sheets: 0 });

let nextId = 1;
// Each toast's timer, by its ID. Not state: nothing shows it.
const timers: Record<number, ReturnType<typeof setTimeout>> = {};

function arm(t: Pick<Toast, "id" | "kind" | "ms">) {
  clearTimeout(timers[t.id]);
  timers[t.id] = setTimeout(() => dismissToast(t.id), t.ms ?? toastMs[t.kind]);
}

function undoable(action: ToastAction | undefined): boolean {
  return action !== undefined && "run" in action;
}

// Shows a toast and returns its ID. The same message again, while it's still up, only restarts its time, so a
// failure that repeats doesn't stack up.
export function showToast(kind: ToastKind, text: string, action?: ToastAction, ms?: number): number {
  const same = undoable(action)
    ? undefined
    : toasts.list.find((t) => t.kind === kind && t.text === text && !undoable(t.action));
  if (same) {
    arm(same);
    return same.id;
  }
  const id = nextId++;
  const shown: Toast = { id, kind, text, ...(action ? { action } : {}), ...(ms ? { ms } : {}) };
  const list = [...toasts.list, shown];
  for (const gone of list.slice(0, Math.max(0, list.length - maxToasts))) {
    clearTimeout(timers[gone.id]);
    delete timers[gone.id];
  }
  toasts.list = list.slice(-maxToasts);
  arm(shown);
  return id;
}

export function dismissToast(id: number): void {
  clearTimeout(timers[id]);
  delete timers[id];
  toasts.list = toasts.list.filter((t) => t.id !== id);
}

// Holds every toast while you're reading or tabbing through them, and starts their time again after.
export function holdToasts(held: boolean): void {
  for (const t of toasts.list) {
    if (held) {
      clearTimeout(timers[t.id]);
    } else {
      arm(t);
    }
  }
}

export const toast = {
  success: (text: string, action?: ToastAction) => showToast("success", text, action),
  info: (text: string, action?: ToastAction) => showToast("info", text, action),
  error: (text: string, action?: ToastAction) => showToast("error", text, action),
  // Says what was just done, with Undo for about 8 seconds. Each undoable action gets its own toast, even with the
  // same words, since each undoes something different.
  undo: (text: string, undo: () => void) => showToast("success", text, { label: "Undo", run: undo }, undoMs),
};

// Runs a toast's action and closes it.
export function runToastAction(t: Toast): void {
  dismissToast(t.id);
  if (t.action && "run" in t.action) {
    t.action.run();
  }
}

// For a failed action: shows its message as a toast, and returns the error for anything else the caller does with it.
export function toastError(err: unknown): AppError {
  const e = toAppError(err);
  toast.error(e.message);
  return e;
}
