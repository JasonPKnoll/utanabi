import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { PlayedSaver, playedLabel } from "./lastPlayed";

describe("PlayedSaver", () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  function saver() {
    const saved: [number, number][] = [];
    const call = (id: number, line: number) => {
      saved.push([id, line]);
      return Promise.resolve();
    };
    return { saved, played: new PlayedSaver(4, call, 1000, () => Date.now()) };
  }

  it("saves the first line at once, then the latest line at most once a wait", () => {
    const { saved, played } = saver();
    played.at(0);
    expect(saved).toEqual([[4, 0]]);
    played.at(1);
    played.at(2);
    expect(saved).toEqual([[4, 0]]);
    vi.advanceTimersByTime(1000);
    expect(saved).toEqual([
      [4, 0],
      [4, 2],
    ]);
  });

  it("doesn't save the same line twice", () => {
    const { saved, played } = saver();
    played.at(3);
    vi.advanceTimersByTime(5000);
    played.at(3);
    expect(saved).toEqual([[4, 3]]);
  });

  it("saves what's left on leaving, and nothing more after", () => {
    const { saved, played } = saver();
    played.at(0);
    played.at(5);
    played.flush();
    expect(saved).toEqual([
      [4, 0],
      [4, 5],
    ]);
    vi.advanceTimersByTime(5000);
    expect(saved).toHaveLength(2);
  });

  it("lets a failed save go", async () => {
    const played = new PlayedSaver(4, () => Promise.reject(new Error("offline")), 1000);
    played.at(0);
    await Promise.resolve();
  });
});

describe("playedLabel", () => {
  const now = new Date(2026, 11, 2, 15, 0);

  it("says today, yesterday, a weekday, or a date", () => {
    expect(playedLabel(new Date(2026, 11, 2, 1, 0).getTime(), now, "en-US")).toBe("Today");
    expect(playedLabel(new Date(2026, 11, 1, 23, 0).getTime(), now, "en-US")).toBe("Yesterday");
    expect(playedLabel(new Date(2026, 10, 30, 12, 0).getTime(), now, "en-US")).toBe("Mon");
    expect(playedLabel(new Date(2026, 10, 20, 12, 0).getTime(), now, "en-US")).toBe("Nov 20");
    expect(playedLabel(new Date(2025, 10, 20, 12, 0).getTime(), now, "en-US")).toBe("Nov 20, 2025");
  });

  it("says nothing for a song never played", () => {
    expect(playedLabel(0, now)).toBe("");
  });
});
