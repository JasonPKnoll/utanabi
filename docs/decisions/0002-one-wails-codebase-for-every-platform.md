---
status: accepted
date: 2026-12-01
---

# One Go and Svelte codebase for desktop, server, and phone, with Wails v3

## Context and problem statement

Utanabi should run as a desktop app, as a web app on a server for a few friends, and on phones, without three
codebases.

## Decision drivers

- One codebase, one language for the backend.
- Phone first: most people use it on a phone.
- A local database, with no backend API to run for the desktop and phone apps.

## Considered options

- Wails v3 (Go with a webview frontend), with its server mode and its experimental mobile builds
- Electron or Tauri, plus a separate server
- A web app only

## Decision outcome

Chosen option: Wails v3, because one Go backend and one Svelte frontend build every target: desktop with each OS's
webview, the web with `-tags server`, and iOS and Android. The frontend talks only to bound Go services.

### Consequences

- Good: features land everywhere at once, and the server and the apps share every rule.
- Bad: Wails v3's mobile support is experimental, and server mode broadcasts events to every browser, so no event
  may carry one user's data.

### Confirmation

CI builds every target: desktop on macOS, Linux, and Windows, the server with its smoke test, Android, and iOS.

## More information

Recorded after the fact, on 2026-12-01, from the code and its docs as they stood then. See `docs/architecture.md` and the Platforms section of AGENTS.md.
