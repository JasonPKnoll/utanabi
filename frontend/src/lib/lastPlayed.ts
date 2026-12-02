import { Service as Songs } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";

// When you last played each song and the line you were on (internal/features/songs, Played and Continue), for the
// Library's Recently played and the phone's Continue card.

// How often, at most, the song view tells the server the line you're on as it moves.
export const playedEveryMs = 15_000;

type Call = (id: number, line: number) => Promise<void>;

// Saves where you are in a song as the line moves: the first line at once (opening a song is playing it), then the
// latest line at most once every wait, and whatever's left when you leave (flush). A failure is let go: it's a help
// for Continue and Recently played, and the next save tries again.
export class PlayedSaver {
  readonly #id: number;
  readonly #call: Call;
  readonly #wait: number;
  readonly #now: () => number;
  #last = -Infinity;
  #saved: number | null = null;
  #pending: number | null = null;
  #timer: ReturnType<typeof setTimeout> | undefined;

  constructor(id: number, call: Call = (i, l) => Songs.Played(i, l), wait = playedEveryMs, now = Date.now) {
    this.#id = id;
    this.#call = call;
    this.#wait = wait;
    this.#now = now;
  }

  // You're on the line in position line.
  at(line: number): void {
    if (line === this.#saved && this.#pending === null) {
      return;
    }
    const since = this.#now() - this.#last;
    if (since >= this.#wait) {
      this.#send(line);
      return;
    }
    this.#pending = line;
    this.#timer ??= setTimeout(() => this.flush(), this.#wait - since);
  }

  // Leaving the song: saves the line not yet saved, if there is one.
  flush(): void {
    clearTimeout(this.#timer);
    this.#timer = undefined;
    if (this.#pending !== null && this.#pending !== this.#saved) {
      this.#send(this.#pending);
    }
    this.#pending = null;
  }

  #send(line: number): void {
    this.#last = this.#now();
    this.#saved = line;
    this.#pending = null;
    this.#call(this.#id, line).catch(() => {});
  }
}

const day = 24 * 60 * 60 * 1000;

// When a song was last played, as the Library's Last played column says it: Today, Yesterday, a weekday within the
// week, or a date (Nov 28, or Nov 28, 2025 in another year). Empty for never.
export function playedLabel(ms: number, now = new Date(), locale?: string): string {
  if (ms <= 0) {
    return "";
  }
  const then = new Date(ms);
  const start = (d: Date) => new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
  const days = Math.round((start(now) - start(then)) / day);
  if (days <= 0) {
    return "Today";
  }
  if (days === 1) {
    return "Yesterday";
  }
  if (days < 7) {
    return then.toLocaleDateString(locale, { weekday: "short" });
  }
  return then.toLocaleDateString(locale, {
    month: "short",
    day: "numeric",
    ...(then.getFullYear() === now.getFullYear() ? {} : { year: "numeric" }),
  });
}
