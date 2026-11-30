# Security

## The bound-method surface

- Every exported method on every service passed to `app.New` can be called by the frontend. In server mode, that means anyone who can reach the server.
- Bind only what the UI needs. Keep helpers unexported, or put them on a type that is not a service.
- A service struct must not expose setters, debug methods, or methods that take a file path or SQL from the caller.
- `ServiceStartup`, `ServiceShutdown`, and `ServiceName` are never bound. That is why the shutdown hook in `internal/app` is safe to register.
- Review the generated `frontend/bindings` diff in every PR. A new file there is a new attack surface.

## Input validation

- Treat every argument of a bound method as untrusted, on every platform.
- Validate in the use case, not in the frontend. Frontend checks are only for the user's convenience.
- Return `fault.Invalid(field, reason)` for bad input. The frontend gets `invalid_input` with the field name.
- Use bound parameters (`?`) in SQL. Never build SQL from input.
- Limit sizes (string length, list length) wherever a caller could send a huge value.

## Identity

- Identity never comes from a method's arguments. A method never takes a user ID, role, or token to decide who the caller is.
- On desktop and mobile, there is one user: the person using the device. Everything saved there is the device's (owner `0`).
- In server mode, people sign in with **passkeys** (WebAuthn), and the accounts middleware (`internal/features/accounts/http.go`, through `application.AssetOptions.Middleware`) puts the signed-in user in the request context. Wails hands that context to each bound method, and `internal/identity` reads it.

### Passkeys and sessions

- **No passwords.** A passkey's private key stays on the user's device or in their password manager. The server stores only the public key (`passkeys`), which can't sign anyone in, so a leaked database has nothing to crack.
- **Every passkey must check who's using it** (Face ID, a fingerprint, or a PIN: user verification is required), and is discoverable, so signing in needs no username. New passkeys are asked for on the device itself first (the `client-device` hint). The sign-in screen also waits in the background for a passkey picked from the username field's autofill (conditional mediation); that ceremony has its own cookie, so it never gets in the way of signing up.
- **Each ceremony is one-time and bound to its site.** The challenge is kept server-side for five minutes, in memory, under a random ID in an HttpOnly, SameSite=Strict cookie; it's taken once, and only for the same kind of ceremony on the same host and origin it began on. go-webauthn checks the relying party ID, origin, challenge, and signature.
- **A copied passkey can't sign in.** A sign count that goes backwards (go-webauthn's clone warning) is refused.
- **Sessions are random 256-bit tokens** in an `HttpOnly`, `Secure` (except on localhost, which is plain HTTP), `SameSite=Lax` cookie that lasts 30 days. The database keeps only the token's SHA-256, so the `sessions` table alone signs no one in. Signing out deletes the session; run-out sessions are cleared when the next one is made.
- **Sign-up needs a code:** an **invite** from an admin, which makes one account within a week, or the server's own code, `UTANABI_SIGNUP_CODE` (at least 12 characters, any number of accounts; unset turns it off). An invite is checked when sign-up begins and used up in the same transaction that makes the account, so it can't make two. Invite codes are 16 random characters from 31 that don't look alike (about 79 bits); the server keeps only their SHA-256, and an invite link carries the code in the URL's hash, which is never sent to the server or written in its logs or ngrok's. The server's code is compared in constant time. At most 20 wrong codes are tried in any 10 minutes, server-wide, and at most 30 accounts are made in any hour, before sign-up pauses.
- **Admins** can make, list, and revoke invites (the accounts `Service`, which checks the session's user is an admin, or fails with `forbidden`). Being an admin is a column on `users` that only the admin command sets, run on the server's own machine (`go run ./cmd/admin -grant <name>`): nothing in the app can make anyone one. Admins also get the song tools when the server turns them on with `UTANABI_SONG_TOOLS=on` (off by default): finding and adding songs from the word timing database, and building a song again as if just added, which replaces its lines for everyone who has it, and with them everyone's word times and line cards for it. They're for testing a server you run alone; each method checks the user is an admin (`identity.Admin`), and with the flag off they answer not found.
- **Adding a passkey on another device** (About, "Add a passkey on this device") needs the account signed in, and the ceremony is tied to that account.

### What the middleware enforces

- **Every call to a bound service needs a session.** Everything under `/wails/` but the three runtime scripts is refused with 401 and `unauthorized` without one. The page and its assets load signed out, so the sign-in screen can show.
- **A request that changes anything must come from the app's own origin** (its `Origin` header), on top of the `SameSite` cookies. `/auth/` requests must also be JSON, which a cross-site form can't send.
- **Every request is checked against the app's sites**: the exact hosts in `UTANABI_ALLOWED_ORIGINS`, over HTTPS, and `localhost` on `WAILS_SERVER_PORT`. A passkey only ever works on the host it was made on.
- **Each slice's repository scopes every query to the caller** (`identity.Owners`): a user reads and changes only their own library, cards, and progress, and someone else's song or card is simply not found. In server mode a call with no user is refused rather than treated as the device's, so a call that somehow skipped the middleware sees nothing.
- **Security headers on every response**: a Content-Security-Policy that keeps the page to its own scripts, styles, and connections and can't be framed (`frame-ancestors 'none'`), with two exceptions, the players that let the page play a song itself: Spotify's Web Playback SDK, whose script and frame come from `https://sdk.scdn.co`, and YouTube's embedded player, whose script comes from `https://www.youtube.com` and whose frame from `https://www.youtube-nocookie.com` (`script-src` and `frame-src`). YouTube's player refuses to play without knowing the page it's on, so its frame alone sends the page's origin as its referrer (`referrerpolicy="strict-origin-when-cross-origin"`), not the full address, `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, and `Referrer-Policy: no-referrer`.

### Known limits

- The `/wails/events` and `/wails/stream/ws` WebSockets are served by Wails before the middleware runs, so they aren't signed in. The app sends no events and opens no streams; never put a user's data in one.
- Passkey ceremonies waiting for their second half are capped at 10,000 server-wide, so a flood of unfinished sign-ins can make others wait up to five minutes. Behind a proxy every request comes from the proxy's address, so there's no limit per person yet.
- Songs saved before accounts existed (owner `0`) aren't in any account's library on a server.
- A free ngrok tunnel decrypts HTTPS at ngrok's servers, so ngrok can see the traffic (never private keys). For real use, end TLS on a machine you control.

## Secrets on the device

- Never ship secrets in the app: no API keys, database credentials, signing keys, or tokens in code, config files, `ldflags`, or `frontend/`. Anyone can unpack the binary and read them.
- A value that must stay secret belongs on a server you control, not in the app.
- In server mode a user's session token lives only in an `HttpOnly` cookie, and the database keeps its hash. When the desktop and phone apps sign in to sync, their token goes in the OS keychain (Keychain on macOS and iOS, Credential Manager on Windows, Secret Service on Linux, Keystore on Android). Never in `settings.json`, the database, or a log.
- **Server secrets** (`server_secrets`, from 013) are sealed with AES-256-GCM (`internal/common/secretbox`), each tied to its name so a sealed value can't be moved to stand for another, under the server's own 32-byte key in `secret.key` in the data folder. The server makes that file on first start, readable only by its user (0600), and it's never in the database, so a copy of the database alone, such as a backup, doesn't give the secrets away; keep the key file out of such copies. A value sealed under another key reads as missing. Lose the key file and the secrets must be entered again.
- **The YouTube API key** is entered by an admin in Settings (`SetAPIKey`, admins only, as `ClearAPIKey`), or saved on the server's machine with `cmd/admin -youtube-key` (`make youtube-key` makes one with `gcloud` and saves it so, never printing it), or set as `UTANABI_YOUTUBE_API_KEY`; one saved in Settings is used over the variable. Before saving, it's checked with Google by reading one video (1 unit). It's kept sealed in `server_secrets` and read for each search, as a `redact.Secret` that stays on the server: it goes to YouTube's Data API in the `X-Goog-Api-Key` header, never in a URL, so no request log or error can carry it, and the frontend only learns whether search is on and where the key is from (`settings` or `server`). It spends the key's daily quota (a search is 101 of 10,000 units), so each song is searched once per owner, and a pasted link costs at most 1.
- **Spotify tokens** (server mode, only when `UTANABI_SPOTIFY_CLIENT_ID` is set) stay on the server, in `spotify_links`, one row per owner, and never reach a log or an event. The refresh token never leaves the server. The access token goes to one place: the owner's own page, through the bound `BrowserToken`, because Spotify's Web Playback SDK plays in the browser and needs it there. It's the owner's own, runs out within the hour, and is refreshed on the server first when it's within 5 minutes of that. The app signs in to Spotify as a public client with PKCE (authorization code with a code verifier), so it has no client secret to keep; the client ID isn't a secret. Each sign-in's `state` is random, works once, is bound to the signed-in user who started it, and runs out after 10 minutes. Spotify only sends people back to the app's own addresses (`UTANABI_ALLOWED_ORIGINS`, and `http://127.0.0.1:<port>`), registered on Spotify's dashboard. A refresh token Spotify turns down is deleted, and Disconnect deletes the row.
- Carry secrets in memory as `redact.Secret`, so they never reach a log or an error message.
- Files the app writes get mode `0600`, and folders `0700`.

## No remote content in the app window

- The window loads only the embedded frontend (`frontend/dist`). Never point a window at a remote URL.
- Never render HTML from a remote source or from user input with `{@html}`. Lyrics and other text are shown as text.
- Open external links in the system browser (`app.Browser.OpenURL(url)` on the Wails app, from Go), never inside the app window.
- Never load scripts, styles, or fonts from a CDN. Bundle them with Vite.
- The frontend never calls a URL of its own. ESLint forbids `fetch`, `XMLHttpRequest`, `WebSocket`, and `EventSource` in `frontend/src`. Remote APIs are called from Go adapters. The one exception is `frontend/src/lib/auth.ts`, which may `fetch` the app's own `/auth/` endpoints: a session must be a cookie scripts can't read, and only an HTTP response can set one.

## Outgoing requests

- **Every outside lyrics service can be switched off** with the `lyrics_sources` setting (`settings.json`, `UTANABI_LYRICS_SOURCES` in server mode, or a build-time default). Set it to `[]` or `none` and restart: the app makes no outgoing requests at all, and search is hidden. Use it the moment a source has a problem: downtime, a change in its terms, or a licensing question.
- The app talks to one outside service: **LRCLIB** (`https://lrclib.net`), from `internal/features/songs/lrclib_api.go`. It sends only what you type into song search, and the ID of a song you add. Nothing about you or your library is sent.
- A search goes out once you stop typing for a moment (or press Search), never on each key, and an answer that comes after a newer search is dropped, to respect LRCLIB's rate limits.
- Requests name the app in the `User-Agent` (`Utanabi <version> (https://github.com/JasonPKnoll/utanabi)`), as LRCLIB asks. No API key is used or needed.
- Every request has a timeout, and responses are capped in size before they are read.
- Everything from a source is untrusted: it is normalized, checked against the same limits as your own input, and shown as text.
- A new source gets its own `<source>_api.go` and a line here.
- **YouTube** (server mode): the page loads YouTube's player API (`https://www.youtube.com/iframe_api`) and plays a song's video in a frame from `https://www.youtube-nocookie.com`, which sets no YouTube cookies until the video plays, only once you've chosen YouTube for a song. With `UTANABI_YOUTUBE_API_KEY` set, the server sends a song's artist and title once to YouTube's Data API (`https://www.googleapis.com/youtube/v3`, from `internal/features/youtube/youtube_api.go`) to find its video, and a pasted video's ID to read its title and length.
- **Spotify** (`https://accounts.spotify.com`, `https://api.spotify.com`), from `internal/features/spotify/spotify_api.go`, and from the page, Spotify's Web Playback SDK (`https://sdk.scdn.co`, loaded by `frontend/src/lib/webPlayer.svelte.ts` on a song's page once Spotify is connected, which talks to Spotify from its own frame), only for an owner who connected it, and only when `UTANABI_SPOTIFY_CLIENT_ID` is set. It sends a song's title and artist once to find its track, and asks what's playing every 2 to 5 seconds while a song is open on screen. Playing, pausing, and seeking happen only on a tap. Leave the setting unset and the app makes no request to Spotify.
- **Translation** is off until someone turns it on in Settings (an admin, on a server), and then goes out only one of two ways, from `internal/features/translations`:
    - **The built-in model.** "Install the translation model" downloads two files from their makers: llama.cpp's server program for this platform (`https://github.com/ggml-org/llama.cpp/releases`, release `b12855`, from `llama_api.go`) and Liquid AI's LFM2-350M-ENJP-MT (`https://huggingface.co/LiquidAI`, pinned to one commit). Each is refused unless its size and SHA-256 match the ones pinned in the code, and only then unpacked (just the server program and its libraries, flat, with links only to a file beside them) into the data folder's `translation` folder, readable only by the app's user. The app then runs that program itself, bound to `127.0.0.1` on a free port, with `--offline`, only while songs are being translated, and stops it after five idle minutes and when the app quits. Lyrics go to it and nowhere else. It can't run on the phones, or on Linux without glibc, such as the server's container image.
    - **A model server of your own**, at the address entered in Settings: each song's lines (or one line at a time) go to its `/v1/chat/completions`, with its API key as a bearer token when it has one. The address must be `http` or `https`, with no name, password, or query in it. On a server only an admin can set it, since the server makes the requests. The key is kept sealed in `server_secrets` and never sent to the page.
- **Updates** (the desktop and Android apps), from `internal/features/updates/github_api.go`: when Settings opens or the app starts, one unauthenticated request to GitHub's API (`https://api.github.com/repos/JasonPKnoll/utanabi/releases/latest`), at most every 15 minutes, which sends nothing about you. Only Update now (or Download) goes further: it downloads this machine's file from that release and its `.sha256`, refuses the file unless the SHA-256 matches, and only then puts it in place, replacing the app beside the old one and putting the old one back if that fails. Nothing runs until you restart. The checksum comes from the same release as the file, so this guards against a broken or swapped download, not against someone who can publish a release; the Mac app is also checked by macOS's own signature checks when it opens. The server and iOS make no such request, nor does a build that isn't a release.
- **The app makes no request for the dictionary.** `dictionary.db` is a local file, opened read-only. Only the build step, `task dictionary`, goes online: it downloads one pinned jmdict-simplified release from GitHub (`https://github.com/scriptin/jmdict-simplified/releases`) and refuses it unless its SHA-256 matches the one pinned in `internal/dictionary/dictbuild/source.go`. A verified copy is kept in `.cache/dictionary`, so a rebuild works offline. The download has a time limit and a size cap.

## Server mode

- Bind to localhost (the default, `WAILS_SERVER_HOST=localhost`). In production, put a reverse proxy in front that terminates TLS.
- Set `UTANABI_ALLOWED_ORIGINS` to the proxy's public origin, which becomes `WebSocketOriginPatterns`. Never set `WebSocketAllowAllOrigins`. Config rejects a bare `*`.
- On a loopback bind, Wails rejects requests whose `Host` header is not localhost, an IP, or an allowed origin. This blocks DNS rebinding.
- Events from Go are broadcast to every connected browser. Never put one user's data in an event.
- `/health` is public and returns only `{"status":"ok"}`.
- Responses are gzipped for a browser that takes them (`internal/app/compress.go`), since a song's JSON shrinks about eight times. A compressed response's size can give away a secret in it when the same response also repeats text an attacker chose and the attacker can make the browser ask many times (BREACH). So the sign-in under `/auth/`, any response that sets a cookie, and responses under 1KB are sent as they are, and a bound method whose answer is a secret calls `app.Uncompressed(ctx)`, as `BrowserToken` does for the Spotify access token. The session cookie is SameSite=Lax, so another site can't make the browser call the app as you. The server only compresses what it sends; it never unpacks a compressed request.
- Keep `UTANABI_DATA_DIR` outside the web root, and back it up.

## Dependencies and builds

- Every Go module, npm package, Node version, and CI action is pinned to an exact version. Actions are pinned by commit SHA.
- `frontend/.npmrc` asks for packages at least 7 days old. pnpm and bun enforce it. With npm, pick versions by hand or with `npm install --before=<date>`.
- `govulncheck` runs in CI on every pull request.
- Release builds are signed and notarized only in a release workflow, with the certificates in CI secrets. No release workflow exists yet. Never commit a certificate or a keystore.
