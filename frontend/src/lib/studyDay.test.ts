import { afterEach, describe, expect, it } from "vitest";

import type { Today } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import { goalChoices, streakLine, StudyDay, type StudyDayCalls } from "./studyDay.svelte";
import { toasts } from "./toasts.svelte";

afterEach(() => {
  toasts.list = [];
});

const today = (change: Partial<Today> = {}): Today => ({
  goal: 30,
  doneToday: 0,
  met: false,
  streak: 0,
  bestStreak: 0,
  ...change,
});

const settle = () => new Promise((resolve) => setTimeout(resolve, 0));

// A server keeping a goal and the zones it was sent; failing makes the goal's save fail.
function server(start: Today, failing = false) {
  let t = { ...start };
  const zones: string[] = [];
  const calls: StudyDayCalls = {
    Today: () => Promise.resolve({ ...t }),
    SetDailyGoal: (goal) => {
      if (failing) {
        return Promise.reject(new Error("no"));
      }
      t = { ...t, goal };
      return Promise.resolve();
    },
    SetTimeZone: (zone) => {
      zones.push(zone);
      return Promise.resolve();
    },
  };
  return { calls, zones };
}

describe("streakLine", () => {
  it.each([
    { t: today(), want: "Answer 30 cards today to start a streak" },
    { t: today({ doneToday: 12 }), want: "12 of 30 today" },
    { t: today({ doneToday: 18, streak: 12 }), want: "12-day streak · 18 of 30 today" },
    { t: today({ doneToday: 31, met: true, streak: 1 }), want: "1-day streak · 31 today, goal met" },
  ])("says $want", ({ t, want }) => {
    expect(streakLine(t)).toBe(want);
  });
});

describe("goalChoices", () => {
  it("offers the usual goals, with one of yours among them", () => {
    expect(goalChoices(30).map((c) => c.value)).toEqual(["10", "20", "30", "50", "100"]);
    expect(goalChoices(42).map((c) => c.value)).toEqual(["10", "20", "30", "42", "50", "100"]);
  });
});

describe("StudyDay", () => {
  it("sends the device's time zone once for each person in", () => {
    const s = server(today());
    const d = new StudyDay(s.calls);
    d.start("", "Asia/Tokyo");
    d.start("", "Asia/Tokyo");
    d.start("hana", "Asia/Tokyo");
    d.start("hana", "");
    expect(s.zones).toEqual(["Asia/Tokyo", "Asia/Tokyo"]);
  });

  it("reads today, and forgets it when someone else comes in", async () => {
    const d = new StudyDay(server(today({ doneToday: 5, streak: 2 })).calls);
    d.start("hana", "UTC");
    await d.load();
    expect(d.today?.streak).toBe(2);
    d.start("kaze", "UTC");
    expect(d.today).toBeNull();
  });

  it("reads today again for whoever comes in after a screen asked for it", async () => {
    const d = new StudyDay(server(today({ streak: 3 })).calls);
    const asked = d.load();
    d.start("hana", "UTC");
    await asked;
    await settle();
    expect(d.today?.streak).toBe(3);
  });

  it("changes the goal at once, then reads today again", async () => {
    const d = new StudyDay(server(today({ doneToday: 12 })).calls);
    await d.load();
    d.setGoal(10);
    expect(d.today).toMatchObject({ goal: 10, met: true });
    await settle();
    expect(d.today?.goal).toBe(10);
  });

  it("puts the goal back and says so when it can't be saved", async () => {
    const d = new StudyDay(server(today(), true).calls);
    await d.load();
    d.setGoal(50);
    expect(d.today?.goal).toBe(50);
    await settle();
    expect(d.today?.goal).toBe(30);
    expect(toasts.list).toHaveLength(1);
  });
});
