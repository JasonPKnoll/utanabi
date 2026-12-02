import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  dismissToast,
  holdToasts,
  maxToasts,
  runToastAction,
  toast,
  toastError,
  toastMs,
  toasts,
  undoMs,
} from "./toasts.svelte";

beforeEach(() => {
  vi.useFakeTimers();
  for (const t of toasts.list) {
    dismissToast(t.id);
  }
});

afterEach(() => {
  vi.useRealTimers();
});

describe("toasts", () => {
  it("go by themselves, an error later than a success", () => {
    toast.success("Saved");
    toast.error("Couldn't save");
    vi.advanceTimersByTime(toastMs.success);
    expect(toasts.list.map((t) => t.text)).toEqual(["Couldn't save"]);
    vi.advanceTimersByTime(toastMs.error - toastMs.success);
    expect(toasts.list).toEqual([]);
  });

  it("show the same message once, restarting its time", () => {
    toast.error("Offline");
    vi.advanceTimersByTime(toastMs.error - 100);
    toast.error("Offline");
    vi.advanceTimersByTime(200);
    expect(toasts.list).toHaveLength(1);
  });

  it("keep only the newest few", () => {
    for (let i = 0; i < maxToasts + 2; i++) {
      toast.info(`n${i}`);
    }
    expect(toasts.list.map((t) => t.text)).toEqual(["n2", "n3", "n4"]);
  });

  it("carry an action, and close when dismissed", () => {
    const id = toast.success("Pinned", { label: "See all", href: "#/pinned" });
    expect(toasts.list[0]?.action).toEqual({ label: "See all", href: "#/pinned" });
    dismissToast(id);
    expect(toasts.list).toEqual([]);
  });

  it("offer Undo for about 8 seconds, and undo once when tapped", () => {
    const undo = vi.fn();
    toast.undo("Deleted", undo);
    vi.advanceTimersByTime(toastMs.success);
    expect(toasts.list).toHaveLength(1);
    const shown = toasts.list[0];
    if (!shown) {
      throw new Error("no toast");
    }
    runToastAction(shown);
    expect(undo).toHaveBeenCalledOnce();
    expect(toasts.list).toEqual([]);
  });

  it("let an Undo go after its time without undoing", () => {
    const undo = vi.fn();
    toast.undo("Deleted", undo);
    vi.advanceTimersByTime(undoMs);
    expect(toasts.list).toEqual([]);
    expect(undo).not.toHaveBeenCalled();
  });

  it("keep two Undos with the same words apart", () => {
    toast.undo("Deleted", vi.fn());
    toast.undo("Deleted", vi.fn());
    expect(toasts.list).toHaveLength(2);
  });

  it("wait while held", () => {
    toast.success("Saved");
    holdToasts(true);
    vi.advanceTimersByTime(toastMs.success * 3);
    expect(toasts.list).toHaveLength(1);
    holdToasts(false);
    vi.advanceTimersByTime(toastMs.success);
    expect(toasts.list).toEqual([]);
  });

  it("show a failed call's safe message, never its raw one", () => {
    const err = new Error("raw driver text", { cause: { code: "conflict", message: "That's already pinned." } });
    expect(toastError(err).code).toBe("conflict");
    expect(toastError(new Error("boom")).code).toBe("internal");
    expect(toasts.list.map((t) => t.text)).toEqual([
      "That's already pinned.",
      "Something went wrong. Please try again.",
    ]);
  });
});
