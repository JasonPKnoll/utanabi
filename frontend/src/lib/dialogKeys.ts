// Whether Enter in a dialog should run its action. Not while an input method is composing (Enter there picks the
// kanji), not in a text area (Enter is a new line), and not on a button or link, which Enter already presses.
export function enterRunsAction(event: Pick<KeyboardEvent, "key" | "isComposing" | "shiftKey" | "target">): boolean {
  if (event.key !== "Enter" || event.isComposing || event.shiftKey) {
    return false;
  }
  const el = event.target as { tagName?: string } | null;
  const tag = el?.tagName?.toLowerCase();
  return tag !== "textarea" && tag !== "button" && tag !== "a" && tag !== "select";
}
