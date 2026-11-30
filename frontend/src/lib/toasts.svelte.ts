// Toasts: short messages that pop up over whatever's on screen and go by themselves, for what happened after you did
// something: saved, pinned, deleted, or why it didn't work. A screen that can't load at all says so in its own place
// instead; a toast is for an action, so the screen you're on stays as it is.

import { toAppError, type AppError } from "./errors";

export type ToastKind = "success" | "error" | "info";

export interface ToastAction {
  label: string;
  href: string;
}

export interface Toast {
  id: number;
  kind: ToastKind;
  text: string;
  action?: ToastAction;
}

// At most this many at once: a new one pushes out the oldest.
export const maxToasts = 3;

// How long each stays: long enough to read, longer for what went wrong.
export const toastMs: Record<ToastKind, number> = { success: 4000, info: 5000, error: 7000 };

export const toasts: { list: Toast[] } = $state({ list: [] });

// How many sheets are open: while one is, it shows the toasts inside itself, where they can be tapped.
export const layers: { sheets: number } = $state({ sheets: 0 });

let nextId = 1;
// Each toast's timer, by its ID. Not state: nothing shows it.
const timers: Record<number, ReturnType<typeof setTimeout>> = {};

function arm(id: number, kind: ToastKind) {
  clearTimeout(timers[id]);
  timers[id] = setTimeout(() => dismissToast(id), toastMs[kind]);
}

// Shows a toast and returns its ID. The same message again, while it's still up, only restarts its time, so a
// failure that repeats doesn't stack up.
export function showToast(kind: ToastKind, text: string, action?: ToastAction): number {
  const same = toasts.list.find((t) => t.kind === kind && t.text === text);
  if (same) {
    arm(same.id, kind);
    return same.id;
  }
  const id = nextId++;
  const list = [...toasts.list, { id, kind, text, ...(action ? { action } : {}) }];
  for (const gone of list.slice(0, Math.max(0, list.length - maxToasts))) {
    clearTimeout(timers[gone.id]);
    delete timers[gone.id];
  }
  toasts.list = list.slice(-maxToasts);
  arm(id, kind);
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
      arm(t.id, t.kind);
    }
  }
}

export const toast = {
  success: (text: string, action?: ToastAction) => showToast("success", text, action),
  info: (text: string, action?: ToastAction) => showToast("info", text, action),
  error: (text: string, action?: ToastAction) => showToast("error", text, action),
};

// For a failed action: shows its message as a toast, and returns the error for anything else the caller does with it.
export function toastError(err: unknown): AppError {
  const e = toAppError(err);
  toast.error(e.message);
  return e;
}
