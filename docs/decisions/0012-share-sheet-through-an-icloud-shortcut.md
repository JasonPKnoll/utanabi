---
status: accepted
date: 2026-12-01
---

# Join the iPhone share sheet through a signed shortcut that opens /?share=<link>

## Context and problem statement

People find songs in Spotify and YouTube on their phones, and want to send one straight to Utanabi. A web page can't
add itself to the iPhone's share sheet: Safari has no Web Share Target.

## Decision drivers

- One tap for the people using a server.
- iOS opens only shortcuts Apple has signed.
- A broken share must be traceable.

## Considered options

- An admin makes the shortcut once, shares it through iCloud (which signs it), and gives the server its link; the
  shortcut opens `<server>/?share=<link>`
- Sign the shortcut on a Mac with `shortcuts sign`
- The shortcut opens `#/search?q=<link>`

## Decision outcome

Chosen option: the iCloud-signed shortcut, opening `/?share=<link>`. `shortcuts sign` hung on the Mac it was tried
on. The first shortcut opened `#/search?q=`, but while it was being set up the link kept arriving empty, and nothing
after `#` reaches the server, so there was no way to see why (it was a line break before the link in the shortcut).
The query does reach the server. The app turns it into the search, then takes it out of the address.

### Consequences

- Good: members add the shortcut with one tap from Settings, and the Admin page has a step-by-step guide.
- Bad: the shortcut holds the server's address, so a new address means a new shortcut. The shared link shows in a
  reverse proxy's request log.

### Confirmation

`route.test.ts` (`sharedHref`) and the e2e test that opens `/?share=`.

## More information

Pull requests #75, #83, and #84. See `docs/share-sheet.md`.
