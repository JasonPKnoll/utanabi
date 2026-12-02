import { describe, expect, it } from "vitest";

import { rowAt, rowOffsets, visibleRange } from "./virtual";

describe("rowOffsets", () => {
  it("adds up measured heights, and the estimate for rows not yet drawn", () => {
    expect(rowOffsets(4, 50, (i) => (i === 1 ? 80 : undefined))).toEqual([0, 50, 130, 180, 230]);
    expect(rowOffsets(0, 50, () => undefined)).toEqual([0]);
  });
});

describe("rowAt", () => {
  const offsets = [0, 50, 130, 180, 230];

  it("finds the row a point falls in", () => {
    expect(rowAt(offsets, 0)).toBe(0);
    expect(rowAt(offsets, 49)).toBe(0);
    expect(rowAt(offsets, 50)).toBe(1);
    expect(rowAt(offsets, 129)).toBe(1);
    expect(rowAt(offsets, 200)).toBe(3);
  });

  it("stays on the last row past the end", () => {
    expect(rowAt(offsets, 5000)).toBe(3);
    expect(rowAt([0], 10)).toBe(0);
  });
});

describe("visibleRange", () => {
  const offsets = rowOffsets(10000, 40, () => undefined);

  it("draws the rows in view and the overscan either side", () => {
    expect(visibleRange(offsets, 0, 400, 5)).toEqual({ start: 0, end: 16 });
    expect(visibleRange(offsets, 40000, 400, 5)).toEqual({ start: 995, end: 1016 });
  });

  it("stops at the ends of the list", () => {
    expect(visibleRange(offsets, 399600, 800, 5)).toEqual({ start: 9985, end: 10000 });
    expect(visibleRange([0], 0, 400, 5)).toEqual({ start: 0, end: 0 });
  });
});
