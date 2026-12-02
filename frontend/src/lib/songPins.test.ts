import { describe, expect, it, vi } from "vitest";

import type { Phrase, PinRequest } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import { SongPins, type PinCalls } from "./songPins.svelte";

const toasts = vi.hoisted(() => ({ success: vi.fn(() => 1), error: vi.fn() }));
vi.mock("./toasts.svelte", () => ({
  toast: { success: toasts.success },
  dismissToast: vi.fn(),
  toastError: toasts.error,
}));

const line = { position: 3, text: "夜の空に" };

function phraseOf(req: PinRequest, id: number): Phrase {
  return { ...req, id, title: "", text: "", streak: 0, due: false } as unknown as Phrase;
}

function server(start: Phrase[] = []) {
  let pins = [...start];
  let next = 10;
  const calls: PinCalls = {
    SongPinned: () => Promise.resolve(pins),
    Pin: (req) => {
      const p = phraseOf(req, next++);
      pins = [p, ...pins];
      return Promise.resolve(p);
    },
    Unpin: (id) => {
      pins = pins.filter((p) => p.id !== id);
      return Promise.resolve();
    },
  };
  return calls;
}

describe("SongPins", () => {
  it("pins the line whole, then unpins it, saying so each time", async () => {
    const pins = new SongPins(7, server());
    await pins.load();
    expect(pins.of([line])).toBeUndefined();

    await pins.toggle([line]);
    expect(pins.of([line])).toMatchObject({ songId: 7, firstLine: 3, firstChar: 0, lastLine: 3, endChar: 4 });
    expect(toasts.success).toHaveBeenLastCalledWith("Line pinned", expect.objectContaining({ label: "See all" }));

    await pins.toggle([line]);
    expect(pins.of([line])).toBeUndefined();
    expect(toasts.success).toHaveBeenLastCalledWith("Unpinned");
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
    expect(pins.busy).toBe(false);
    expect(pins.of([line])).toBeUndefined();
  });
});
