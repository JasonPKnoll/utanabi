import { afterEach, describe, expect, it } from "vitest";

import { favouriteLabel, favourites, setFavourite } from "./favourites.svelte";
import { toasts } from "./toasts.svelte";

afterEach(() => {
  toasts.list = [];
});

describe("favouriteLabel", () => {
  it("says what pressing the heart does", () => {
    expect(favouriteLabel(false)).toBe("Add to favourites");
    expect(favouriteLabel(true)).toBe("Remove from favourites");
  });
});

describe("setFavourite", () => {
  it("shows the heart at once, asks the server, and counts the change", async () => {
    const shown: boolean[] = [];
    const asked: [number, boolean][] = [];
    const before = favourites.changed;
    const left = await setFavourite(
      7,
      true,
      (on) => shown.push(on),
      (id, on) => {
        asked.push([id, on]);
        return Promise.resolve();
      },
    );
    expect(left).toBe(true);
    expect(shown).toEqual([true]);
    expect(asked).toEqual([[7, true]]);
    expect(favourites.changed).toBe(before + 1);
  });

  it("puts the heart back and says why when the server says no", async () => {
    const shown: boolean[] = [];
    const before = favourites.changed;
    const left = await setFavourite(
      7,
      false,
      (on) => shown.push(on),
      () =>
        Promise.reject(
          new Error("raw", { cause: { code: "not_found", message: "That song is not in your library." } }),
        ),
    );
    expect(left).toBe(true);
    expect(shown).toEqual([false, true]);
    expect(favourites.changed).toBe(before);
    expect(toasts.list.at(-1)?.text).toBe("That song is not in your library.");
  });
});
