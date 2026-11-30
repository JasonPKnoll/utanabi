import { describe, expect, it } from "vitest";

import { CancelError, CancellablePromise, CancelledRejectionError } from "@wailsio/runtime";
import { toAppError, wasCancelled } from "./errors";

describe("toAppError", () => {
  it("returns the app error from the cause", () => {
    const err = new Error("raw text", { cause: { code: "not_found", message: "Not found." } });
    expect(toAppError(err)).toEqual({ code: "not_found", message: "Not found." });
  });

  it("keeps the field of an invalid input error", () => {
    const cause = { code: "invalid_input", message: "title must not be empty", field: "title" };
    expect(toAppError(new Error("raw", { cause }))).toEqual(cause);
  });

  it("never shows the raw error message", () => {
    const got = toAppError(new Error("store: query failed (/Users/someone/private.db)"));
    expect(got.code).toBe("internal");
    expect(got.message).not.toContain("private.db");
  });

  it("handles values that are not errors", () => {
    expect(toAppError("boom").code).toBe("internal");
    expect(toAppError(undefined).code).toBe("internal");
  });

  it("ignores a cause without a code", () => {
    expect(toAppError(new Error("raw", { cause: { message: "hi" } })).code).toBe("internal");
  });
});

describe("wasCancelled", () => {
  it("knows a cancelled call's late answer and its cancel", () => {
    const late = { name: "RuntimeError", cause: { code: "canceled", message: "The request was canceled." } };
    expect(wasCancelled(new CancelledRejectionError(CancellablePromise.resolve(), late))).toBe(true);
    expect(wasCancelled(new CancelError("cancelled"))).toBe(true);
  });

  it("leaves any other failure to be shown", () => {
    expect(wasCancelled(new Error("boom"))).toBe(false);
    expect(wasCancelled({ code: "internal", message: "x" })).toBe(false);
  });
});
