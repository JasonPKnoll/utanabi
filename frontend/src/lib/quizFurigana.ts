// Whether the quiz shows furigana over the line a word is sung in. Off at first, since the quiz is a test; the choice
// is remembered on this device.

const storageKey = "utanabi.quizFurigana";

type Store = Pick<Storage, "getItem" | "setItem">;

export function loadQuizFurigana(store: () => Store = () => window.localStorage): boolean {
  try {
    return store().getItem(storageKey) === "on";
  } catch {
    return false;
  }
}

// Remembers the choice on this device. It returns false when storage refuses, and the choice then lasts only until
// the screen closes.
export function saveQuizFurigana(on: boolean, store: () => Store = () => window.localStorage): boolean {
  try {
    store().setItem(storageKey, on ? "on" : "off");
    return true;
  } catch {
    return false;
  }
}
