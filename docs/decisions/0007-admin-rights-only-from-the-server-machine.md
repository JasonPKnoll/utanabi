---
status: accepted
date: 2026-12-01
---

# Admin rights are granted only with the admin command on the server's machine

## Context and problem statement

The Admin page manages people: invites, the beta, signing out everywhere, and suspending. If the page could also make
or unmake admins, a stolen admin session could lock out the real admins.

## Decision drivers

- A stolen browser session can't take over the server.
- No account deletion: suspending keeps someone's songs and progress.

## Considered options

- Grant and revoke admin rights only with `cmd/admin` on the server's machine
- Manage admins from the Admin page too

## Decision outcome

Chosen option: the admin command alone grants or revokes admin rights. The Admin page can't suspend or sign out
another admin, and nothing deletes an account.

### Consequences

- Good: taking over the server takes access to its machine, not just a session.
- Bad: making someone an admin needs a shell on the server.

### Confirmation

The accounts slice's tests refuse acting on another admin, and the Admin e2e test checks your own account has no
Suspend.

## More information

Recorded after the fact, on 2026-12-01, from the code and its docs as they stood then. See `cmd/admin` and record 0014, which moved the actions onto each account's own page.
