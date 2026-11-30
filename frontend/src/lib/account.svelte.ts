import { AboutService } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/app";
import { Feature } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/beta";
import { me, type Me } from "./auth";

// Who the app is for right now: the signed-in user in server mode, or the device in the desktop and phone apps.
// Null until the app has asked. features are the features still being made that they see: none unless they're on
// the beta (internal/beta).
export const account: { me: Me | null; features: Feature[] } = $state({ me: null, features: [] });

export async function loadAccount(): Promise<void> {
  const who = await me();
  account.features = await featuresFor(who);
  account.me = who;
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

export { Feature };

// What each feature in development is called, for Settings.
export const featureNames: Partial<Record<Feature, string>> = { [Feature.Pins]: "Pinned phrases" };

// After signing in, ask the server again: it says whether the user is an admin, and on the beta.
export async function signedIn(name: string): Promise<void> {
  if (account.me) {
    account.me = { ...account.me, user: name };
  }
  await loadAccount();
}

// Back to the sign-in screen: after signing out, or when a call finds the session has ended.
export function signedOut(): void {
  if (account.me?.mode === "server") {
    account.me = { ...account.me, user: null, admin: false };
    account.features = [];
  }
}
