// The arithmetic behind kit/VirtualList: where each row starts, and which rows a scrolled box shows. Rows have an
// estimated height until they're drawn and measured; a fixed height is an estimate that's always right.

// Where each row starts, and (last) where the list ends: offsets[i] is the top of row i.
// measured gives a drawn row's height, or undefined for one not drawn yet.
export function rowOffsets(count: number, estimate: number, measured: (row: number) => number | undefined): number[] {
  const offsets = [0];
  let y = 0;
  for (let i = 0; i < count; i++) {
    y += measured(i) ?? estimate;
    offsets.push(y);
  }
  return offsets;
}

// The first row at or below y: the row y falls in.
export function rowAt(offsets: readonly number[], y: number): number {
  let lo = 0;
  let hi = offsets.length - 2;
  if (hi < 0) {
    return 0;
  }
  while (lo < hi) {
    const mid = (lo + hi + 1) >> 1;
    if ((offsets[mid] ?? Infinity) <= y) {
      lo = mid;
    } else {
      hi = mid - 1;
    }
  }
  return lo;
}

// The rows to draw for a box scrolled to top and height tall: those in view, and overscan more either side, so a
// quick scroll doesn't show a gap. end is one past the last.
export function visibleRange(
  offsets: readonly number[],
  top: number,
  height: number,
  overscan: number,
): { start: number; end: number } {
  const count = offsets.length - 1;
  if (count <= 0) {
    return { start: 0, end: 0 };
  }
  const first = rowAt(offsets, Math.max(0, top));
  const last = rowAt(offsets, top + Math.max(0, height));
  return { start: Math.max(0, first - overscan), end: Math.min(count, last + 1 + overscan) };
}
