import { describe, expect, it } from "vitest";

import { click, jump, keep, move, noSelection, selectAll, type Selection } from "./selection";

const rows = [10, 20, 30, 40, 50];

describe("click", () => {
  it("selects one row, and makes it where Shift widens from", () => {
    expect(click(noSelection, rows, 30)).toEqual({ ids: [30], anchor: 30, focus: 30 });
  });

  it("selects the run from the anchor with Shift, either way", () => {
    const one = click(noSelection, rows, 20);
    expect(click(one, rows, 40, { shift: true }).ids).toEqual([20, 30, 40]);
    expect(click(one, rows, 10, { shift: true })).toEqual({ ids: [10, 20], anchor: 20, focus: 10 });
  });

  it("adds a row with Cmd or Ctrl, and takes it away again", () => {
    let sel = click(noSelection, rows, 40);
    sel = click(sel, rows, 10, { toggle: true });
    expect(sel.ids).toEqual([10, 40]);
    sel = click(sel, rows, 40, { toggle: true });
    expect(sel.ids).toEqual([10]);
  });

  it("adds a run to what's selected with Shift and Cmd or Ctrl", () => {
    let sel = click(noSelection, rows, 10);
    sel = click(sel, rows, 40, { toggle: true });
    sel = click(sel, rows, 50, { shift: true, toggle: true });
    expect(sel.ids).toEqual([10, 40, 50]);
  });
});

describe("move", () => {
  it("starts at the first row going down, and the last going up", () => {
    expect(move(noSelection, rows, 1).ids).toEqual([10]);
    expect(move(noSelection, rows, -1).ids).toEqual([50]);
  });

  it("moves one row and stops at the ends", () => {
    const at: Selection = { ids: [20], anchor: 20, focus: 20 };
    expect(move(at, rows, 1).ids).toEqual([30]);
    expect(move(move(at, rows, -1), rows, -1).ids).toEqual([10]);
  });

  it("widens from the anchor with Shift, and narrows going back", () => {
    let sel = click(noSelection, rows, 20);
    sel = move(sel, rows, 1, true);
    sel = move(sel, rows, 1, true);
    expect(sel).toEqual({ ids: [20, 30, 40], anchor: 20, focus: 40 });
    sel = move(sel, rows, -1, true);
    expect(sel.ids).toEqual([20, 30]);
  });

  it("does nothing in an empty list", () => {
    expect(move(noSelection, [], 1)).toBe(noSelection);
  });
});

describe("jump, selectAll, and keep", () => {
  it("goes to either end, widening with Shift", () => {
    const sel = click(noSelection, rows, 30);
    expect(jump(sel, rows, true).ids).toEqual([50]);
    expect(jump(sel, rows, false, true).ids).toEqual([10, 20, 30]);
  });

  it("selects every row shown", () => {
    expect(selectAll(noSelection, rows).ids).toEqual(rows);
  });

  it("keeps only rows still shown", () => {
    const sel: Selection = { ids: [20, 30], anchor: 20, focus: 30 };
    expect(keep(sel, rows)).toBe(sel);
    expect(keep(sel, [10, 30])).toEqual({ ids: [30], anchor: 30, focus: 30 });
    expect(keep(sel, [10])).toEqual({ ids: [], anchor: null, focus: null });
  });
});
