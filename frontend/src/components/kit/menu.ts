// An entry in a Menu or a ContextMenu: an action, or a line between groups of actions. shortcut is the text shown at
// the right ("Space", "⌘K", "Ctrl+K"); it's only shown, the screen binds the key itself. danger is for an action that
// removes or ends something. checked makes it a choice that's on or off, with a check when it's on (a menu's
// checkbox item); onselect then changes it.
export type MenuAction = {
  label: string;
  onselect: () => void;
  shortcut?: string;
  danger?: boolean;
  disabled?: boolean;
  checked?: boolean;
};

export type MenuSeparator = { separator: true };

export type MenuEntry = MenuAction | MenuSeparator;

export function isSeparator(entry: MenuEntry): entry is MenuSeparator {
  return "separator" in entry;
}

// How long the pointer rests on something before its tooltip shows, in milliseconds.
export const tooltipDelay = 500;
