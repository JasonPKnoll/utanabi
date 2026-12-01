import { describe, expect, it } from "vitest";
import type { Status } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/updates";
import { dismissUpdate, dismissedUpdate, updateNotice } from "./updates";

function status(over: Partial<Status>): Status {
  return {
    current: "0.1.2",
    latest: "0.1.3",
    available: true,
    how: "self",
    notesUrl: "https://example.test/release",
    installing: false,
    done: 0,
    total: 0,
    ready: false,
    error: "",
    ...over,
  };
}

describe("updateNotice", () => {
  it("names the new version and leads to Settings to update", () => {
    expect(updateNotice(status({}))).toEqual({
      text: "Utanabi 0.1.3 is out.",
      action: { label: "Update", href: "#/settings" },
    });
  });

  it("offers the download where the app can't replace itself", () => {
    expect(updateNotice(status({ how: "download" }))?.action.label).toBe("Download");
  });

  const quiet: [string, Partial<Status>][] = [
    ["up to date", { available: false }],
    ["no updates here", { how: "none" }],
    ["already installing", { installing: true }],
    ["installed, waiting for a restart", { ready: true }],
  ];
  it.each(quiet)("says nothing when %s", (_, over) => {
    expect(updateNotice(status(over))).toBeNull();
  });
});

describe("dismissing the notice", () => {
  it("remembers the version closed, so the next one shows again", () => {
    const kept = new Map<string, string>();
    const store = () => ({
      getItem: (k: string) => kept.get(k) ?? null,
      setItem: (k: string, v: string) => void kept.set(k, v),
    });
    expect(dismissedUpdate(store)).toBe("");
    dismissUpdate("0.1.15", store);
    expect(dismissedUpdate(store)).toBe("0.1.15");
    expect(dismissedUpdate(store) === "0.1.16").toBe(false);
  });

  it("shows again when storage refuses", () => {
    const refusing = () => {
      throw new Error("no storage");
    };
    expect(() => dismissUpdate("0.1.15", refusing)).not.toThrow();
    expect(dismissedUpdate(refusing)).toBe("");
  });
});
