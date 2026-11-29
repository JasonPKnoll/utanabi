import { describe, expect, it } from "vitest";

import { loadQuizFurigana, saveQuizFurigana } from "./quizFurigana";

function memory(): Pick<Storage, "getItem" | "setItem"> {
  const kept = new Map<string, string>();
  return { getItem: (k) => kept.get(k) ?? null, setItem: (k, v) => void kept.set(k, v) };
}

describe("the quiz's furigana choice", () => {
  it("is off until it's switched on, and remembered", () => {
    const store = memory();
    expect(loadQuizFurigana(() => store)).toBe(false);
    expect(saveQuizFurigana(true, () => store)).toBe(true);
    expect(loadQuizFurigana(() => store)).toBe(true);
    expect(saveQuizFurigana(false, () => store)).toBe(true);
    expect(loadQuizFurigana(() => store)).toBe(false);
  });

  it("is off when storage refuses", () => {
    const refusing = () => {
      throw new Error("blocked");
    };
    expect(loadQuizFurigana(refusing)).toBe(false);
    expect(saveQuizFurigana(true, refusing)).toBe(false);
  });
});
