import { describe, expect, it } from "vitest";

import { enterRunsAction } from "./dialogKeys";

const key = (key: string, tagName: string, extra: Partial<KeyboardEvent> = {}) =>
  ({ key, isComposing: false, shiftKey: false, target: { tagName }, ...extra }) as unknown as KeyboardEvent;

describe("enterRunsAction", () => {
  const tests: { name: string; event: KeyboardEvent; want: boolean }[] = [
    { name: "Enter in a field", event: key("Enter", "INPUT"), want: true },
    { name: "Enter on the dialog itself", event: key("Enter", "DIALOG"), want: true },
    { name: "another key", event: key("a", "INPUT"), want: false },
    {
      name: "Enter picking kanji in an input method",
      event: key("Enter", "INPUT", { isComposing: true }),
      want: false,
    },
    { name: "Enter in a text area", event: key("Enter", "TEXTAREA"), want: false },
    { name: "Enter on a button, which presses it", event: key("Enter", "BUTTON"), want: false },
    { name: "Shift-Enter", event: key("Enter", "INPUT", { shiftKey: true }), want: false },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      expect(enterRunsAction(tt.event)).toBe(tt.want);
    });
  }
});
