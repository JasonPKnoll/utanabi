// Searching as you type: a search starts once you've stopped typing for a moment (debounced), so a lyrics service
// isn't asked at every keystroke. Only the newest search counts: a newer one cancels the one still under way, and a
// slow answer to an older query never replaces a newer one's. Enter searches at once.

// How long typing has to pause before it searches.
export const typingPauseMs = 400;

// Whether a query is worth searching while typing: two characters, or one that isn't a Latin letter, since a single
// kanji (花) can be a whole title. Shorter ones wait for more, or for Enter.
export function worthSearching(query: string): boolean {
  const q = query.trim();
  return q.length >= 2 || [...q].some((c) => c.charCodeAt(0) > 0x7f);
}

type Cancellable<T> = Promise<T> & { cancel?: () => void };

export interface LiveSearch {
  // The query as you type it: searched once you pause, if it's worth searching; otherwise what's shown is cleared.
  type(query: string): void;
  // Enter: search now, whatever the query.
  now(query: string): void;
  // Leaving the screen: nothing more is searched or answered.
  stop(): void;
}

export function liveSearch<T>(opts: {
  run: (query: string) => Cancellable<T>;
  // A search starts, or (false) none is under way any more.
  onbusy: (busy: boolean) => void;
  onresult: (query: string, result: T) => void;
  onerror: (err: unknown) => void;
  // The query was cleared or is too short: what's shown should go.
  onclear: () => void;
  wait?: number;
}): LiveSearch {
  const wait = opts.wait ?? typingPauseMs;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let latest = 0;
  let running: Cancellable<T> | null = null;
  let stopped = false;

  function start(query: string) {
    if (stopped) {
      return;
    }
    const id = ++latest;
    running?.cancel?.();
    opts.onbusy(true);
    const p = opts.run(query);
    running = p;
    p.then(
      (result) => {
        if (id === latest && !stopped) {
          opts.onresult(query.trim(), result);
        }
      },
      (err: unknown) => {
        // A search a newer one cancelled, or one answered after the screen closed, says nothing.
        if (id === latest && !stopped) {
          opts.onerror(err);
        }
      },
    ).finally(() => {
      if (id === latest && !stopped) {
        running = null;
        opts.onbusy(false);
      }
    });
  }

  return {
    type(query) {
      clearTimeout(timer);
      if (!worthSearching(query)) {
        // Anything under way is for a query you've typed past.
        latest++;
        running?.cancel?.();
        running = null;
        opts.onbusy(false);
        opts.onclear();
        return;
      }
      timer = setTimeout(() => start(query), wait);
    },
    now(query) {
      clearTimeout(timer);
      start(query);
    },
    stop() {
      stopped = true;
      clearTimeout(timer);
      running?.cancel?.();
    },
  };
}
