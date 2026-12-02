import { beforeEach, describe, expect, it, vi } from "vitest";

import type { Phrase, PinRequest } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import { SongPins, type PinCalls } from "./songPins.svelte";

const toasts = vi.hoisted(() => ({ undo: vi.fn<(text: string, undo: () => void) => number>(() => 1), error: vi.fn() }));
vi.mock("./toasts.svelte", () => ({
  toast: { undo: toasts.undo },
  dismissToast: vi.fn(),
  toastError: toasts.error,
}));

const line = { position: 3, text: "夜の空に" };

function phraseOf(req: PinRequest, id: number): Phrase {
  return { ...req, id, title: "", text: "", streak: 0, due: false } as unknown as Phrase;
}

// A server that keeps an unpinned pin, as the study slice does, so Repin brings it back as it was.
function server(start: Phrase[] = []) {
  let pins = [...start];
  let unpinned: Phrase[] = [];
  let next = 10;
  const calls: PinCalls = {
    SongPinned: () => Promise.resolve(pins),
    Pin: (req) => {
      const p = phraseOf(req, next++);
      pins = [p, ...pins];
      return Promise.resolve(p);
    },
    Unpin: (id) => {
      unpinned = [...unpinned, ...pins.filter((p) => p.id === id)];
      pins = pins.filter((p) => p.id !== id);
      return Promise.resolve();
    },
    Repin: (id) => {
      const p = unpinned.find((u) => u.id === id);
      if (!p) {
        return Promise.reject(new Error("not found"));
      }
      unpinned = unpinned.filter((u) => u !== p);
      pins = [p, ...pins];
      return Promise.resolve(p);
    },
  };
  return calls;
}

// Runs the Undo of the last toast, and waits for it.
async function undoLast() {
  const undo = toasts.undo.mock.lastCall?.[1];
  undo?.();
  await new Promise((resolve) => setTimeout(resolve, 0));
}

beforeEach(() => {
  toasts.undo.mockClear();
  toasts.error.mockClear();
});

describe("SongPins", () => {
  it("pins the line whole, then unpins it, with Undo each time", async () => {
    const pins = new SongPins(7, server());
    await pins.load();
    expect(pins.of([line])).toBeUndefined();

    await pins.toggle([line]);
    expect(pins.of([line])).toMatchObject({ songId: 7, firstLine: 3, firstChar: 0, lastLine: 3, endChar: 4 });
    expect(toasts.undo).toHaveBeenLastCalledWith("Line pinned to Learn", expect.any(Function));

    await pins.toggle([line]);
    expect(pins.of([line])).toBeUndefined();
    expect(toasts.undo).toHaveBeenLastCalledWith("Unpinned", expect.any(Function));
  });

  it("takes a pin away again with Undo", async () => {
    const calls = server();
    const pins = new SongPins(7, calls);
    await pins.toggle([line]);
    const pinned = pins.of([line]);
    await undoLast();
    expect(pins.of([line])).toBeUndefined();
    expect(await calls.SongPinned(7)).toEqual([]);
    expect(pinned).toBeDefined();
  });

  it("brings an unpinned line back as it was with Undo", async () => {
    const was = phraseOf({ songId: 7, firstLine: 3, firstChar: 0, lastLine: 3, endChar: 4, note: "stars" }, 1);
    const calls = server([was]);
    const pins = new SongPins(7, calls);
    await pins.load();
    await pins.toggle([line]);
    expect(pins.of([line])).toBeUndefined();
    await undoLast();
    expect(pins.of([line])).toBe(was);
    expect(await calls.SongPinned(7)).toEqual([was]);
  });

  it("reads the song's pins, so a pinned line shows as pinned", async () => {
    const pinned = phraseOf({ songId: 7, firstLine: 3, firstChar: 0, lastLine: 3, endChar: 4, note: "" }, 1);
    const pins = new SongPins(7, server([pinned]));
    await pins.load();
    expect(pins.of([line])?.id).toBe(1);
  });

  it("does nothing for an empty line, and says what went wrong when the server refuses", async () => {
    const calls = server();
    const pin = vi.spyOn(calls, "Pin");
    const pins = new SongPins(7, calls);
    await pins.toggle([{ position: 0, text: "" }]);
    expect(pin).not.toHaveBeenCalled();

    pin.mockRejectedValueOnce(new Error("offline"));
    await pins.toggle([line]);
    expect(toasts.error).toHaveBeenCalled();
    expect(toasts.undo).not.toHaveBeenCalled();
    expect(pins.busy).toBe(false);
    expect(pins.of([line])).toBeUndefined();
  });

  it("says so when Undo fails, and keeps the line as it is", async () => {
    const calls = server();
    const pins = new SongPins(7, calls);
    await pins.toggle([line]);
    vi.spyOn(calls, "Unpin").mockRejectedValueOnce(new Error("offline"));
    await undoLast();
    expect(toasts.error).toHaveBeenCalled();
    expect(pins.of([line])).toBeDefined();
  });
});
