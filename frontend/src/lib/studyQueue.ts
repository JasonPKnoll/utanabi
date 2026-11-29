// The order cards come round in a study session, so there's never too much at once. A session takes a handful of
// cards (sessionSize) and keeps only a few of them in play (inPlay). The card at the front of the ones in play is
// asked: it goes to the back if you got it right, comes back a few cards later if you got it wrong, and leaves once
// it's done (learned, in the quiz). Only then does the next waiting card come into play.

export interface QueuedCard {
  id: number;
  learned: boolean;
  // Answered before, in an earlier session: these come first, since they're half learned.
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

// A session of the cards still to learn, or of every card when all of them are learned: the ones already started
// first, then the rest, shuffled.
export function startSession(
  cards: readonly QueuedCard[],
  {
    all = false,
    size = sessionSize,
    random = Math.random,
  }: { all?: boolean; size?: number; random?: () => number } = {},
): Session {
  const left = cards.filter((c) => all || !c.learned);
  const started = shuffle(
    left.filter((c) => c.started).map((c) => c.id),
    random,
  );
  const fresh = shuffle(
    left.filter((c) => !c.started).map((c) => c.id),
    random,
  );
  return sessionOf([...started, ...fresh].slice(0, size));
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

function shuffle(ids: number[], random: () => number): number[] {
  for (let i = ids.length - 1; i > 0; i--) {
    const j = Math.floor(random() * (i + 1));
    [ids[i], ids[j]] = [ids[j] as number, ids[i] as number];
  }
  return ids;
}
