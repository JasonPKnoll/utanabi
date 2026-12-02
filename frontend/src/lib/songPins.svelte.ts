import {
  Service as Study,
  type Phrase,
  type PinRequest,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import { linesPin, pinOfLines } from "./pins";
import { pinnedHref } from "./route";
import { dismissToast, toast, toastError } from "./toasts.svelte";

// A song's pinned lines, and pinning or unpinning lines of it whole: Learn line by line pins its step's lines, and the
// phone's song view the line you're on. Pinned lines are kept to practise in Learn (internal/features/study).

interface PinnableLine {
  position: number;
  text: string;
}

// The bound calls, so a test can stand in for them.
export interface PinCalls {
  SongPinned(songId: number): Promise<Phrase[] | null>;
  Pin(req: PinRequest): Promise<Phrase>;
  Unpin(id: number): Promise<void>;
}

export class SongPins {
  pins = $state<Phrase[]>([]);
  busy = $state(false);
  readonly #songId: number;
  readonly #calls: PinCalls;
  // The last pin toast, so pinning and unpinning replace each other's instead of stacking up.
  #toast = 0;

  constructor(songId: number, calls: PinCalls = Study) {
    this.#songId = songId;
    this.#calls = calls;
  }

  async load(): Promise<void> {
    try {
      this.pins = (await this.#calls.SongPinned(this.#songId)) ?? [];
    } catch {
      this.pins = [];
    }
  }

  // The pin that is these lines whole, if they're pinned.
  of(lines: readonly PinnableLine[]): Phrase | undefined {
    return pinOfLines(this.pins, this.#songId, lines);
  }

  // Pins the lines whole, or unpins them when they're pinned, saying so in a toast.
  async toggle(lines: readonly PinnableLine[]): Promise<void> {
    const req = linesPin(this.#songId, lines);
    if (!req || this.busy) {
      return;
    }
    this.busy = true;
    try {
      const was = this.of(lines);
      if (was) {
        await this.#calls.Unpin(was.id);
        this.pins = this.pins.filter((p) => p.id !== was.id);
        dismissToast(this.#toast);
        this.#toast = toast.success("Unpinned");
      } else {
        const pinned = await this.#calls.Pin(req);
        this.pins = [pinned, ...this.pins.filter((p) => p.id !== pinned.id)];
        dismissToast(this.#toast);
        this.#toast = toast.success("Line pinned", { label: "See all", href: pinnedHref });
      }
    } catch (err: unknown) {
      toastError(err);
    } finally {
      this.busy = false;
    }
  }
}
