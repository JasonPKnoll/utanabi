import { Service as Study, type Today } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import { toastError } from "./toasts.svelte";

// Your daily goal and streak (internal/features/study, daily.go): how many cards you mean to answer a day, how many
// you've answered today, and how many days in a row you've met it. Learn shows it; You › Study (Settings › Study on
// the desktop) sets the goal. Your days run in your device's time zone, which is sent once you're in.

export interface StudyDayCalls {
  Today: () => Promise<Today>;
  SetDailyGoal: (goal: number) => Promise<void>;
  SetTimeZone: (zone: string) => Promise<void>;
}

// The goals offered, in cards a day.
export const goals = [10, 20, 30, 50, 100];

export const defaultGoal = 30;

// The goals to offer when yours is one of them, or with yours among them when it isn't.
export function goalChoices(goal: number): { value: string; label: string }[] {
  const list = goals.includes(goal) || goal <= 0 ? goals : [...goals, goal].sort((a, b) => a - b);
  return list.map((g) => ({ value: String(g), label: String(g) }));
}

// The line Learn shows: "12-day streak · 18 of 30 today", or how to start one.
export function streakLine(t: Today): string {
  const today = t.met ? `${t.doneToday} today, goal met` : `${t.doneToday} of ${t.goal} today`;
  if (t.streak === 0) {
    return t.doneToday === 0 ? `Answer ${t.goal} cards today to start a streak` : today;
  }
  return `${t.streak}-day streak · ${today}`;
}

// The device's time zone, as an IANA name, or "" when it can't say.
export function deviceZone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || "";
  } catch {
    return "";
  }
}

export class StudyDay {
  // Today's studying, once read; kept for whoever's in, so Learn shows it at once when it opens again.
  today = $state<Today | null>(null);
  readonly #calls: StudyDayCalls;
  #zoneSentFor: string | null = null;
  #who = "";
  // Whether a screen has asked for today, so it's read again for whoever comes in.
  #asked = false;

  constructor(calls: StudyDayCalls = Study) {
    this.#calls = calls;
  }

  // Whoever's in now (a signed-in name, or "" for the device): their zone is sent once, and what was kept for anyone
  // else is forgotten, and read again for them if a screen asked for it (a screen can ask before the app knows who's
  // in, as it opens).
  start(who: string, zone = deviceZone()): void {
    if (who !== this.#who) {
      this.today = null;
      this.#who = who;
      if (this.#asked) {
        void this.load();
      }
    }
    if (this.#zoneSentFor === who || zone === "") {
      return;
    }
    this.#zoneSentFor = who;
    // Only the day boundary rides on it, so a failure is left for the next start: the server's own zone stands in.
    this.#calls.SetTimeZone(zone).catch(() => (this.#zoneSentFor = null));
  }

  // Reads today's studying again. A failure keeps what was shown; Learn says nothing of it, as it's a summary.
  async load(): Promise<void> {
    this.#asked = true;
    const who = this.#who;
    try {
      const t = await this.#calls.Today();
      if (who === this.#who) {
        this.today = t;
      }
    } catch {
      // Kept as it was.
    }
  }

  // Sets the daily goal at once, then on the server; a failure puts it back and says so.
  setGoal(goal: number): void {
    const before = this.today;
    if (before?.goal === goal) {
      return;
    }
    if (before) {
      this.today = { ...before, goal, met: before.met || before.doneToday >= goal };
    }
    this.#calls.SetDailyGoal(goal).then(
      () => this.load(),
      (err: unknown) => {
        if (this.today?.goal === goal) {
          this.today = before;
        }
        toastError(err);
      },
    );
  }

  // Signed out: nothing is kept for the next one in.
  reset(): void {
    this.today = null;
    this.#zoneSentFor = null;
    this.#who = "";
    this.#asked = false;
  }
}

export const studyDay = new StudyDay();
