import { afterEach, describe, expect, it, vi } from "vitest";

import { formatKeys, grouped, handleKey, inField, isMac, matches, register, shortcuts } from "./shortcuts.svelte";

type Press = Partial<Pick<KeyboardEvent, "key" | "code" | "ctrlKey" | "metaKey" | "altKey" | "shiftKey">> & {
  isComposing?: boolean;
  keyCode?: number;
  target?: unknown;
};

function press(p: Press) {
  return {
    key: "",
    code: "",
    ctrlKey: false,
    metaKey: false,
    altKey: false,
    shiftKey: false,
    isComposing: false,
    keyCode: 0,
    target: null,
    defaultPrevented: false,
    preventDefault: vi.fn(),
    ...p,
  } as unknown as KeyboardEvent;
}

afterEach(() => {
  shortcuts.list = [];
});

describe("isMac", () => {
  it("reads the platform from userAgentData first, then navigator.platform", () => {
    expect(isMac({ userAgentData: { platform: "macOS" }, platform: "Win32" })).toBe(true);
    expect(isMac({ platform: "MacIntel" })).toBe(true);
    expect(isMac({ userAgentData: { platform: "Windows" } })).toBe(false);
    expect(isMac({ platform: "Linux x86_64" })).toBe(false);
    expect(isMac({})).toBe(false);
  });
});

describe("matches", () => {
  const tests: { name: string; keys: string; event: Press; mac: boolean; want: boolean }[] = [
    { name: "Mod is Cmd on a Mac", keys: "Mod+K", event: { key: "k", metaKey: true }, mac: true, want: true },
    { name: "Mod isn't Ctrl on a Mac", keys: "Mod+K", event: { key: "k", ctrlKey: true }, mac: true, want: false },
    { name: "Mod is Ctrl elsewhere", keys: "Mod+K", event: { key: "k", ctrlKey: true }, mac: false, want: true },
    { name: "Mod isn't Win elsewhere", keys: "Mod+K", event: { key: "k", metaKey: true }, mac: false, want: false },
    { name: "a bare key", keys: "K", event: { key: "k", ctrlKey: true }, mac: false, want: false },
    {
      name: "an extra Shift is another shortcut",
      keys: "Mod+K",
      event: { key: "K", metaKey: true, shiftKey: true },
      mac: true,
      want: false,
    },
    {
      name: "a letter by its place on another layout",
      keys: "Mod+K",
      event: { key: "л", code: "KeyK", ctrlKey: true },
      mac: false,
      want: true,
    },
    { name: "? whatever makes it", keys: "?", event: { key: "?", shiftKey: true }, mac: false, want: true },
    { name: "/ isn't ?", keys: "?", event: { key: "/" }, mac: false, want: false },
    { name: "Mod+, for settings", keys: "Mod+,", event: { key: ",", metaKey: true }, mac: true, want: true },
    { name: "Space", keys: "Space", event: { key: " " }, mac: false, want: true },
    { name: "a named key", keys: "Escape", event: { key: "Escape" }, mac: true, want: true },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      const got = matches(tt.keys, press(tt.event), tt.mac);
      expect(got, `matches(${tt.keys}) got ${got}, want ${tt.want}`).toBe(tt.want);
    });
  }

  it("refuses keys it can't read", () => {
    expect(() => matches("Hyper+K", press({ key: "k" }), false)).toThrow(/unknown keys/);
  });
});

describe("formatKeys", () => {
  const tests: { keys: string; mac: string; other: string }[] = [
    { keys: "Mod+K", mac: "⌘K", other: "Ctrl+K" },
    { keys: "Shift+Mod+P", mac: "⇧⌘P", other: "Ctrl+Shift+P" },
    { keys: "Mod+,", mac: "⌘,", other: "Ctrl+," },
    { keys: "Alt+Ctrl+S", mac: "⌃⌥S", other: "Ctrl+Alt+S" },
    { keys: "?", mac: "?", other: "?" },
    { keys: "Escape", mac: "Esc", other: "Esc" },
    { keys: "Mod++", mac: "⌘+", other: "Ctrl++" },
  ];
  for (const tt of tests) {
    it(`shows ${tt.keys}`, () => {
      expect(formatKeys(tt.keys, true)).toBe(tt.mac);
      expect(formatKeys(tt.keys, false)).toBe(tt.other);
    });
  }
});

describe("inField", () => {
  it("is typing in a text field, a text area, a select, or editable text, and not on a button or checkbox", () => {
    expect(inField({ tagName: "INPUT", type: "search" } as unknown as EventTarget)).toBe(true);
    expect(inField({ tagName: "INPUT" } as unknown as EventTarget)).toBe(true);
    expect(inField({ tagName: "TEXTAREA" } as unknown as EventTarget)).toBe(true);
    expect(inField({ tagName: "SELECT" } as unknown as EventTarget)).toBe(true);
    expect(inField({ tagName: "DIV", isContentEditable: true } as unknown as EventTarget)).toBe(true);
    expect(inField({ tagName: "INPUT", type: "checkbox" } as unknown as EventTarget)).toBe(false);
    expect(inField({ tagName: "BUTTON" } as unknown as EventTarget)).toBe(false);
    expect(inField(null)).toBe(false);
  });
});

describe("handleKey", () => {
  it("runs the shortcut pressed, once, and stops the browser's own", () => {
    const search = vi.fn();
    const sheet = vi.fn();
    register("search", "Mod+K", "Search songs", "General", search);
    register("sheet", "?", "Keyboard shortcuts", "General", sheet);
    const event = press({ key: "k", metaKey: true });
    expect(handleKey(event, shortcuts.list, true)).toBe(true);
    expect(search).toHaveBeenCalledOnce();
    expect(sheet).not.toHaveBeenCalled();
    expect(event.preventDefault).toHaveBeenCalled();
    expect(handleKey(press({ key: "j", metaKey: true }), shortcuts.list, true)).toBe(false);
  });

  it("passes a key on when the shortcut says it isn't its own", () => {
    const older = vi.fn();
    register("older", "Enter", "Older", "General", older);
    register("newer", "Enter", "Newer", "General", () => false);
    const event = press({ key: "Enter" });
    expect(handleKey(event, shortcuts.list, false)).toBe(true);
    expect(older).toHaveBeenCalledOnce();
    register("older", "Enter", "Older", "General", () => false);
    const passed = press({ key: "Enter" });
    expect(handleKey(passed, shortcuts.list, false)).toBe(false);
    expect(passed.preventDefault).not.toHaveBeenCalled();
  });

  it("leaves a bare key to a field being typed in, but not a Mod shortcut", () => {
    const sheet = vi.fn();
    const search = vi.fn();
    register("sheet", "?", "Keyboard shortcuts", "General", sheet);
    register("search", "Mod+K", "Search songs", "General", search);
    const field = { tagName: "INPUT", type: "text" };
    expect(handleKey(press({ key: "?", shiftKey: true, target: field }), shortcuts.list, false)).toBe(false);
    expect(sheet).not.toHaveBeenCalled();
    expect(handleKey(press({ key: "k", ctrlKey: true, target: field }), shortcuts.list, false)).toBe(true);
    expect(search).toHaveBeenCalledOnce();
  });

  it("ignores keys while an input method is composing", () => {
    const search = vi.fn();
    register("search", "Mod+K", "Search songs", "General", search);
    expect(handleKey(press({ key: "k", ctrlKey: true, isComposing: true }), shortcuts.list, false)).toBe(false);
    expect(handleKey(press({ key: "Process", ctrlKey: true, keyCode: 229 }), shortcuts.list, false)).toBe(false);
    expect(search).not.toHaveBeenCalled();
  });

  it("ignores a key something else already handled", () => {
    const sheet = vi.fn();
    register("sheet", "?", "Keyboard shortcuts", "General", sheet);
    const event = press({ key: "?" });
    Object.assign(event, { defaultPrevented: true });
    expect(handleKey(event, shortcuts.list, false)).toBe(false);
    expect(sheet).not.toHaveBeenCalled();
  });
});

describe("register", () => {
  it("replaces a shortcut with the same id, and its unregister takes only its own away", () => {
    const first = vi.fn();
    const second = vi.fn();
    const unregisterFirst = register("search", "Mod+K", "Search songs", "General", first);
    const unregisterSecond = register("search", "Mod+K", "Search songs", "General", second);
    expect(shortcuts.list).toHaveLength(1);
    unregisterFirst();
    expect(shortcuts.list).toHaveLength(1);
    unregisterSecond();
    expect(shortcuts.list).toHaveLength(0);
  });

  it("groups shortcuts in the order their groups came", () => {
    register("search", "Mod+K", "Search songs", "General", vi.fn());
    register("play", "Space", "Play or pause", "Song", vi.fn());
    register("settings", "Mod+,", "Settings", "General", vi.fn());
    expect(grouped().map((g) => [g.group, g.shortcuts.map((s) => s.id)])).toEqual([
      ["General", ["search", "settings"]],
      ["Song", ["play"]],
    ]);
  });
});
