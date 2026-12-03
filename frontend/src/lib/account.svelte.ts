import { AboutService } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/app";
import type { Feature } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/beta";
import { me, type Me } from "./auth";
import { isAppError } from "./errors";
import { forget } from "./nowPlaying.svelte";

// Who the app is for right now: the signed-in user in server mode, or the device in the desktop and phone apps.
// Null until the app has asked. features are the features still being made that they see: none unless they're on
// the beta (internal/beta).
export const account: { me: Me | null; features: Feature[] } = $state({ me: null, features: [] });

export async function loadAccount(): Promise<void> {
  let who = await me();
  if (who.mode === "local" && (await servedByServer())) {
    // The server always answers /auth/me, so an answer that isn't its own came from something in between, such as a
    // tunnel's warning page. It's asked once more; failing that, the app signs in rather than pass for one with no
    // accounts, which would hide Account, Sign out, and Admin.
    who = await me();
    if (who.mode === "local") {
      who = { mode: "server", user: null, admin: false, signUp: true };
    }
  }
  account.features = await featuresFor(who);
  account.me = who;
}

// Whether the page is served by the server build: its bound calls say so, and refuse anyone signed out as unauthorized,
// which only a server with accounts does.
async function servedByServer(): Promise<boolean> {
  try {
    return (await AboutService.Info()).platform === "server";
  } catch (err) {
    // Read without toAppError, which would take an unauthorized answer as being signed out.
    return err instanceof Error && isAppError(err.cause) && err.cause.code === "unauthorized";
  }
}

// Only someone signed in, or the device, has features to ask about. A failure leaves them off: the app works without.
async function featuresFor(who: Me): Promise<Feature[]> {
  if (who.mode === "server" && !who.user) {
    return [];
  }
  try {
    return (await AboutService.Features()) ?? [];
  } catch {
    return [];
  }
}

// Whether a feature still being made is on for whoever's using the app.
export function hasFeature(f: Feature): boolean {
  return account.features.includes(f);
}

export type { Feature };

// What each feature in development is called, for Settings.
export const featureNames: Partial<Record<Feature, string>> = {};

// After signing in, ask the server again: it says whether the user is an admin, and on the beta.
export async function signedIn(name: string): Promise<void> {
  if (account.me) {
    account.me = { ...account.me, user: name };
  }
  await loadAccount();
}

// Back to the sign-in screen: after signing out, or when a call finds the session has ended.
export function signedOut(): void {
  forget();
  if (account.me?.mode === "server") {
    account.me = { ...account.me, user: null, admin: false };
    account.features = [];
  }
}
