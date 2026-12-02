import { untrack } from "svelte";

// The desktop interface's keyboard shortcuts ("Keyboard first" in docs/ui.md): one registry that every screen adds
// its shortcuts to, one listener on the window (App.svelte, desktop only), and the shortcut sheet (?) that lists
// them all from here.
//
// keys is a combination written as "Mod+K", "Shift+Mod+P", "?", or "Escape": modifiers then the key, joined by +.
// Mod is Cmd on macOS and Ctrl on Windows and Linux, so one shortcut reads right on both.

export type Shortcut = {
  id: string;
  keys: string;
  label: string;
  group: string;
  // Returns false to pass the key on, when it isn't this shortcut's where the focus is (Enter on a button): the
  // browser, or a shortcut registered before it, gets it.
  handler: (event: KeyboardEvent) => void | boolean;
};

export const shortcuts: { list: Shortcut[] } = $state({ list: [] });

// Adds a shortcut, replacing one with the same id, and returns the way to take it away again.
export function register(
  id: string,
  keys: string,
  label: string,
  group: string,
  handler: (event: KeyboardEvent) => void | boolean,
): () => void {
  parseKeys(keys);
  const shortcut = { id, keys, label, group, handler };
  // Untracked, since a shortcut is registered from an $effect, which would otherwise depend on the list it changes.
  untrack(() => {
    shortcuts.list = [...shortcuts.list.filter((s) => s.id !== id), shortcut];
  });
  return () =>
    untrack(() => {
      shortcuts.list = shortcuts.list.filter((s) => s.handler !== handler || s.id !== id);
    });
}

// The shortcuts by group, in the order the groups were first registered.
export function grouped(list: Shortcut[] = shortcuts.list): { group: string; shortcuts: Shortcut[] }[] {
  const groups = list.map((s) => s.group).filter((g, i, all) => all.indexOf(g) === i);
  return groups.map((group) => ({ group, shortcuts: list.filter((s) => s.group === group) }));
}

type Platform = { userAgentData?: { platform?: string }; platform?: string };

// Whether Mod is Cmd: on a Mac (and an iPad with a keyboard).
export function isMac(nav: Platform | undefined = globalThis.navigator as Platform | undefined): boolean {
  return /mac|iphone|ipad|ipod/i.test(nav?.userAgentData?.platform ?? nav?.platform ?? "");
}

type Combo = { mod: boolean; ctrl: boolean; alt: boolean; shift: boolean; meta: boolean; key: string };

const modifiers = ["Mod", "Ctrl", "Alt", "Shift", "Meta"] as const;

function parseKeys(keys: string): Combo {
  // A + on its own is the key, as in "Mod++".
  const parts = keys.endsWith("++") ? [...keys.slice(0, -2).split("+").filter(Boolean), "+"] : keys.split("+");
  const key = parts.pop();
  if (!key || parts.some((p) => !(modifiers as readonly string[]).includes(p))) {
    throw new Error(`shortcuts: unknown keys (${keys})`);
  }
  return {
    mod: parts.includes("Mod"),
    ctrl: parts.includes("Ctrl"),
    alt: parts.includes("Alt"),
    shift: parts.includes("Shift"),
    meta: parts.includes("Meta"),
    key,
  };
}

type KeyEvent = Pick<KeyboardEvent, "key" | "code" | "ctrlKey" | "metaKey" | "altKey" | "shiftKey"> & {
  isComposing?: boolean;
  keyCode?: number;
};

// Whether a key press is the combination keys, on a Mac or elsewhere.
export function matches(keys: string, event: KeyEvent, mac = isMac()): boolean {
  const combo = parseKeys(keys);
  const ctrl = combo.ctrl || (combo.mod && !mac);
  const meta = combo.meta || (combo.mod && mac);
  if (event.ctrlKey !== ctrl || event.metaKey !== meta || event.altKey !== combo.alt) {
    return false;
  }
  const letter = /^[a-z]$/i.test(combo.key);
  const symbol = combo.key.length === 1 && !letter && !/^[0-9]$/.test(combo.key);
  // A symbol such as ? already says whether Shift is down, and which keys make it depends on the keyboard's layout.
  if (!symbol && event.shiftKey !== combo.shift) {
    return false;
  }
  if (combo.key === "Space") {
    return event.key === " ";
  }
  if (letter) {
    // By the letter typed, or by the key's place when the layout types another script (Ctrl+K on a Russian layout).
    return event.key.toLowerCase() === combo.key.toLowerCase() || event.code === `Key${combo.key.toUpperCase()}`;
  }
  return event.key === combo.key;
}

type Target = { tagName?: string; isContentEditable?: boolean; type?: string } | null;

const textInputs = ["text", "search", "email", "url", "password", "number", "tel", "date", "time", "month", "week"];

// Whether the key press is someone typing into a field, where a bare key is text and not a shortcut.
export function inField(target: EventTarget | Target): boolean {
  const el = target as Target;
  if (!el) {
    return false;
  }
  if (el.isContentEditable) {
    return true;
  }
  const tag = el.tagName?.toLowerCase();
  if (tag === "textarea" || tag === "select") {
    return true;
  }
  return tag === "input" && textInputs.includes((el.type ?? "text").toLowerCase());
}

// Runs the shortcut a key press is, if any, and says whether one ran. Never while an input method is composing (its
// keys pick the kanji), and in a field only a shortcut with Ctrl, Cmd, or Alt, since a bare key there is typing.
export function handleKey(
  event: KeyEvent & Pick<KeyboardEvent, "target" | "defaultPrevented" | "preventDefault">,
  list: Shortcut[] = shortcuts.list,
  mac = isMac(),
): boolean {
  if (event.defaultPrevented || event.isComposing || event.keyCode === 229) {
    return false;
  }
  const typing = inField(event.target);
  for (const s of [...list].reverse()) {
    if (!matches(s.keys, event, mac)) {
      continue;
    }
    const combo = parseKeys(s.keys);
    if (typing && !combo.mod && !combo.ctrl && !combo.meta && !combo.alt) {
      continue;
    }
    if (s.handler(event as KeyboardEvent) === false) {
      continue;
    }
    event.preventDefault();
    return true;
  }
  return false;
}

// Listens for the registered shortcuts on the window, and returns the way to stop.
export function listenForShortcuts(win: Pick<Window, "addEventListener" | "removeEventListener"> = window) {
  const onkeydown = (event: KeyboardEvent) => {
    handleKey(event);
  };
  win.addEventListener("keydown", onkeydown);
  return () => win.removeEventListener("keydown", onkeydown);
}

const macSymbols: Record<string, string> = { Ctrl: "⌃", Alt: "⌥", Shift: "⇧", Mod: "⌘", Meta: "⌘" };
const macOrder = ["Ctrl", "Alt", "Shift", "Mod", "Meta"];
const otherOrder = ["Mod", "Ctrl", "Meta", "Alt", "Shift"];
const keyNames: Record<string, string> = {
  Escape: "Esc",
  ArrowUp: "↑",
  ArrowDown: "↓",
  ArrowLeft: "←",
  ArrowRight: "→",
};

// How a combination is shown: ⌘K and ⇧⌘P on a Mac, Ctrl+K and Ctrl+Shift+P elsewhere.
export function formatKeys(keys: string, mac = isMac()): string {
  const combo = parseKeys(keys);
  const held = (mac ? macOrder : otherOrder).filter(
    (m) => combo[m.toLowerCase() as "mod" | "ctrl" | "alt" | "shift" | "meta"],
  );
  const key = keyNames[combo.key] ?? (combo.key.length === 1 ? combo.key.toUpperCase() : combo.key);
  if (mac) {
    return held.map((m) => macSymbols[m]).join("") + key;
  }
  return [...held.map((m) => (m === "Mod" ? "Ctrl" : m === "Meta" ? "Win" : m)), key].join("+");
}
