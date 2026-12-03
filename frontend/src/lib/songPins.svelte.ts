import {
  Service as Study,
  type Phrase,
  type PinRequest,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import { linesPin, pinOfLines } from "./pins";
import { dismissToast, toast, toastError } from "./toasts.svelte";

// A song's pinned lines, and pinning or unpinning lines of it whole: Learn line by line pins its step's lines, and the
// song view the line you're on. Pinned lines are kept to practise in Learn › Pinned lines (internal/features/study).
// Either happens at once, with Undo in a toast: Undo of a pin unpins it, and Undo of an unpin brings the pin back as it
// was, note and progress too (Repin), since the server keeps an unpinned line a while for that.

interface PinnableLine {
  position: number;
  text: string;
}

// The bound calls, so a test can stand in for them.
export interface PinCalls {
  SongPinned(songId: number): Promise<Phrase[] | null>;
  Pin(req: PinRequest): Promise<Phrase>;
  Unpin(id: number): Promise<void>;
  Repin(id: number): Promise<Phrase>;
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

  // Pins the lines whole, or unpins them when they're pinned, saying so in a toast with Undo.
  async toggle(lines: readonly PinnableLine[]): Promise<void> {
    const req = linesPin(this.#songId, lines);
    if (!req || this.busy) {
      return;
    }
    const was = this.of(lines);
    if (was) {
      if (await this.#unpin(was.id)) {
        this.#say("Unpinned", () => void this.#repin(was.id));
      }
      return;
    }
    const pinned = await this.#run(() => this.#calls.Pin(req));
    if (pinned) {
      this.#add(pinned);
      this.#say("Line pinned to Learn", () => void this.#unpin(pinned.id));
    }
  }

  #say(text: string, undo: () => void) {
    dismissToast(this.#toast);
    this.#toast = toast.undo(text, undo);
  }

  async #unpin(id: number): Promise<boolean> {
    const done = await this.#run(() => this.#calls.Unpin(id).then(() => true));
    if (done) {
      this.pins = this.pins.filter((p) => p.id !== id);
    }
    return done === true;
  }

  async #repin(id: number): Promise<void> {
    const back = await this.#run(() => this.#calls.Repin(id));
    if (back) {
      this.#add(back);
    }
  }

  #add(p: Phrase) {
    this.pins = [p, ...this.pins.filter((x) => x.id !== p.id)];
  }

  // Runs a call while nothing else does, and says what went wrong when the server refuses.
  async #run<T>(call: () => Promise<T>): Promise<T | undefined> {
    this.busy = true;
    try {
      return await call();
    } catch (err: unknown) {
      toastError(err);
      return undefined;
    } finally {
      this.busy = false;
    }
  }
}
