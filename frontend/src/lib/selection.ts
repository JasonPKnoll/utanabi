// Selecting rows in a desktop table, as a file manager does: a click selects one row, Shift-click selects the run from
// the anchor to it, Cmd or Ctrl-click adds or takes away one row; the arrow keys move the selection, and with Shift
// widen it. ids are the rows' IDs in the order they're shown. A Selection is a value: each change returns a new one.

export type Selection = {
  // The selected IDs, in the order they were shown.
  ids: number[];
  // Where a Shift-click or Shift+arrow widens from.
  anchor: number | null;
  // The row the keyboard is on, which the arrow keys move from and Enter opens.
  focus: number | null;
};

export const noSelection: Selection = { ids: [], anchor: null, focus: null };

export type ClickKeys = { shift?: boolean; toggle?: boolean };

function run(ids: readonly number[], from: number, to: number): number[] {
  const a = ids.indexOf(from);
  const b = ids.indexOf(to);
  if (a < 0 || b < 0) {
    return [to];
  }
  return ids.slice(Math.min(a, b), Math.max(a, b) + 1);
}

// A click on the row id, with Shift (a run from the anchor) or Cmd or Ctrl (toggle) held.
export function click(sel: Selection, ids: readonly number[], id: number, keys: ClickKeys = {}): Selection {
  if (keys.shift && sel.anchor !== null) {
    const picked = new Set(run(ids, sel.anchor, id));
    if (keys.toggle) {
      sel.ids.forEach((i) => picked.add(i));
    }
    return { ids: ids.filter((i) => picked.has(i)), anchor: sel.anchor, focus: id };
  }
  if (keys.toggle) {
    const on = sel.ids.includes(id);
    const picked = on ? sel.ids.filter((i) => i !== id) : [...sel.ids, id];
    return { ids: ids.filter((i) => picked.includes(i)), anchor: id, focus: id };
  }
  return { ids: [id], anchor: id, focus: id };
}

// The arrow keys: one row up (-1) or down (1) from the focus, alone, or widening the run from the anchor with Shift.
// With nothing selected, the first row (or the last, going up).
export function move(sel: Selection, ids: readonly number[], step: number, widen = false): Selection {
  if (ids.length === 0) {
    return sel;
  }
  const at = sel.focus === null ? -1 : ids.indexOf(sel.focus);
  const next =
    at < 0 ? (step > 0 ? ids[0] : ids[ids.length - 1]) : ids[Math.max(0, Math.min(ids.length - 1, at + step))];
  if (next === undefined) {
    return sel;
  }
  if (widen && sel.anchor !== null && ids.includes(sel.anchor)) {
    return { ids: run(ids, sel.anchor, next), anchor: sel.anchor, focus: next };
  }
  return { ids: [next], anchor: next, focus: next };
}

// Home and End: the first or last row.
export function jump(sel: Selection, ids: readonly number[], end: boolean, widen = false): Selection {
  const to = end ? ids[ids.length - 1] : ids[0];
  if (to === undefined) {
    return sel;
  }
  if (widen && sel.anchor !== null && ids.includes(sel.anchor)) {
    return { ids: run(ids, sel.anchor, to), anchor: sel.anchor, focus: to };
  }
  return { ids: [to], anchor: to, focus: to };
}

export function selectAll(sel: Selection, ids: readonly number[]): Selection {
  return { ids: [...ids], anchor: sel.anchor ?? ids[0] ?? null, focus: sel.focus ?? ids[0] ?? null };
}

// What's left of a selection once the rows shown change (a new search, or a song gone): only rows still shown.
export function keep(sel: Selection, ids: readonly number[]): Selection {
  const shown = new Set(ids);
  const left = sel.ids.filter((i) => shown.has(i));
  if (left.length === sel.ids.length && (sel.focus === null || shown.has(sel.focus))) {
    return sel;
  }
  return {
    ids: left,
    anchor: sel.anchor !== null && shown.has(sel.anchor) ? sel.anchor : (left[0] ?? null),
    focus: sel.focus !== null && shown.has(sel.focus) ? sel.focus : (left[0] ?? null),
  };
}
