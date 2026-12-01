---
status: accepted
date: 2026-12-01
---

# Sign in with passkeys only, with sessions in HttpOnly cookies

## Context and problem statement

In server mode, several people share one server, each with their own library, so the server needs accounts.

## Decision drivers

- No passwords to store, leak, or reset.
- Invite-only sign-up for a small group.
- A stolen database gives away no way in.

## Considered options

- Passkeys (WebAuthn, through go-webauthn), with sessions in HttpOnly cookies
- Passwords
- Sign in with Google or another provider

## Decision outcome

Chosen option: passkeys. People sign up with an invite or the server's code, sign in with Face ID, a fingerprint, or a
device PIN, and can add more passkeys. The database keeps only session token hashes, invite hashes, and public keys.
The desktop and phone apps have no accounts; everything there belongs to the device.

### Consequences

- Good: nothing secret is stored, and phishing doesn't work.
- Bad: a lost device without a synced passkey needs an admin's help, and the page must be served over HTTPS (or
  localhost).

### Confirmation

The accounts slice's tests, and the e2e tests' virtual authenticator.

## More information

Recorded after the fact, on 2026-12-01, from the code and its docs as they stood then. See `docs/security.md`, "Identity".
