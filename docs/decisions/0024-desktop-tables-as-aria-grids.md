---
status: accepted
date: 2026-12-02
---

# Draw desktop tables as an ARIA grid over the virtual list, with their keys in the shortcut registry

## Context and problem statement

The desktop Library (#109, R2.5) is a table of up to 10,000 songs: sortable columns, rows selected by click,
Shift-click, and Cmd or Ctrl-click, the arrow keys and Enter, a right-click menu, and more rows read as it scrolls.
A `<table>` draws every row it's given, and `kit/VirtualList` was a list of rows, not a table. How should a long
desktop table be built, and where do its keys live? Words, people, and pins get tables like it next.

## Decision drivers

- Never freeze: only the rows in view are drawn (docs/ui.md, "Built for scale" and "Never freeze").
- Screen readers hear a table: column headers, which rows are selected, and how many rows there are in all.
- One registry for every shortcut, so the shortcut sheet (?) lists the table's keys too.
- Enter and the arrow keys still belong to a button, a field, or a menu when one of them has the focus.

## Considered options

- An ARIA grid drawn by `kit/VirtualList` (as a grid, with a sticky header row), the box holding the focus and
  pointing `aria-activedescendant` at the row the keyboard is on; the keys registered in `lib/shortcuts.svelte.ts`,
  whose handlers may now return false to pass a key on
- A `<table>` with every row read so far drawn, and the keys on the table's own `keydown`
- A `<table>` virtualised with spacer rows

## Decision outcome

Chosen option: the ARIA grid over `kit/VirtualList`, because it draws only the rows in view, gives screen readers the
grid's row count, selection, and sort (`aria-rowcount`, `aria-selected`, `aria-sort`), and lists its keys in the
shortcut sheet. Selecting rows is plain functions in `lib/selection.ts`, held by the screen's controller.

### Consequences

- Good: a table of 10,000 songs scrolls smoothly, and the next desktop tables reuse the grid, the selection, and the
  pass-on rule.
- Good: the keys show in the shortcut sheet with the rest.
- Bad: a grid's cells line up through CSS grid columns, not table layout, so each table sets its own column widths
  (and drops columns in a narrow pane with container queries).
- Bad: a handler that passes a key on has to say when the key is its own (the Library checks the focus is the grid
  or nothing).

### Confirmation

`kit.test.ts` renders the grid's roles and counts, `selection.test.ts` and `library.test.ts` the selection,
`shortcuts.test.ts` the pass-on rule, and the e2e test selects a row, opens its menu, and plays it with Enter.

## Pros and cons of the options

### ARIA grid over VirtualList

- Good, because only what's in view is drawn.
- Good, because the focus stays on one element, so the arrow keys never lose it to a row scrolled away.
- Bad, because the grid's roles are written by hand rather than coming from table elements.

### A plain table, every row drawn

- Good, because it's the simplest markup.
- Bad, because 10,000 rows freeze the window.

### A table virtualised with spacer rows

- Good, because table elements give the roles.
- Bad, because column widths jump as different rows are drawn, and sticky headers inside a scrolled table are
  fragile.

## More information

`frontend/src/components/kit/VirtualList.svelte`, `frontend/src/lib/selection.ts`,
`frontend/src/lib/shortcuts.svelte.ts`, `frontend/src/screens/desktop/Library.svelte`. Builds on record
[0019](0019-cursor-paging-for-long-lists.md) and [0017](0017-bits-ui-for-desktop-menus-and-tooltips.md).
