// The order cards come round in a study session, so there's never too much at once. A session takes a handful of
// cards (sessionSize) and keeps only a few of them in play (inPlay). The card at the front of the ones in play is
// asked: it goes to the back if you got it right, comes back a few cards later if you got it wrong, and leaves once
// it's done (learned, in the quiz). Only then does the next waiting card come into play. A learned card comes back
// when it's due for review, which the server works out, a day after it's learned and longer each time after that.

export interface QueuedCard {
  id: number;
  learned: boolean;
  // Learned, and due for review now: these come first, so what's learned stays learned.
  due: boolean;
  // Answered before, in an earlier session: these come next, since they're half learned.
  started: boolean;
}

export interface Session {
  // The cards in play, the one asked first at the front.
  playing: number[];
  // The session's other cards, in the order they come into play.
  waiting: number[];
  // How many of the session's cards are done.
  done: number;
}

// How many cards a session takes, and how many of them are in play at once.
export const sessionSize = 10;
export const inPlay = 3;

// How many other cards come before a card you got wrong is asked again.
export const wrongComesBack = 3;

// A session of the cards due for review, then the ones already started, then new ones, each lot shuffled. With all,
// learned cards not due yet come last, so every card can be gone over again.
export function startSession(
  cards: readonly QueuedCard[],
  {
    all = false,
    size = sessionSize,
    random = Math.random,
  }: { all?: boolean; size?: number; random?: () => number } = {},
): Session {
  const rank = (c: QueuedCard) => (c.learned ? (c.due ? 0 : 3) : c.started ? 1 : 2);
  const ids = [0, 1, 2, 3]
    .filter((r) => all || r < 3)
    .flatMap((r) =>
      shuffle(
        cards.filter((c) => rank(c) === r).map((c) => c.id),
        random,
      ),
    );
  return sessionOf(ids.slice(0, size));
}

// A session of these cards, brought into play in this order.
export function sessionOf(ids: readonly number[]): Session {
  return { playing: ids.slice(0, inPlay), waiting: ids.slice(inPlay), done: 0 };
}

// The session after the card at the front was answered. leaves: the card is done for this session.
export function afterAnswer(session: Session, right: boolean, leaves: boolean): Session {
  const [card, ...rest] = session.playing;
  if (card === undefined) {
    return session;
  }
  if (leaves) {
    const [coming, ...waiting] = session.waiting;
    return { playing: coming === undefined ? rest : [...rest, coming], waiting, done: session.done + 1 };
  }
  if (right) {
    return { ...session, playing: [...rest, card] };
  }
  const at = Math.min(wrongComesBack, rest.length);
  return { ...session, playing: [...rest.slice(0, at), card, ...rest.slice(at)] };
}

// The card asked next, if the session isn't over.
export function front(session: Session): number | undefined {
  return session.playing[0];
}

// How many cards the session has in all.
export function sessionCount(session: Session): number {
  return session.done + session.playing.length + session.waiting.length;
}

// When a card is next due, in words: "in 5 hours", "tomorrow", "in 3 days", "in 2 weeks", "in 2 months".
export function reviewIn(dueAt: number, now: number): string {
  const hours = (dueAt - now) / 3_600_000;
  if (hours <= 0) {
    return "now";
  }
  if (hours < 20) {
    const h = Math.max(1, Math.round(hours));
    return h === 1 ? "in an hour" : `in ${h} hours`;
  }
  const days = Math.round(hours / 24);
  if (days <= 1) {
    return "tomorrow";
  }
  if (days < 14) {
    return `in ${days} days`;
  }
  if (days < 60) {
    return `in ${Math.round(days / 7)} weeks`;
  }
  return `in ${Math.round(days / 30)} months`;
}

function shuffle(ids: number[], random: () => number): number[] {
  for (let i = ids.length - 1; i > 0; i--) {
    const j = Math.floor(random() * (i + 1));
    [ids[i], ids[j]] = [ids[j] as number, ids[i] as number];
  }
  return ids;
}
