# AGENTS.md

The one guide for anyone changing this code, person or agent. Read it before your first change.

## What this is

Utanabi is an app for learning Japanese through song lyrics. It is a Go app built with Wails v3, with a Svelte and TypeScript frontend. One codebase builds a desktop app (Windows, macOS, Linux), a web app (Wails server mode), and iOS and Android apps (Wails mobile, experimental). The Go side keeps its data in a local SQLite database. The frontend talks only to Go services bound through Wails. There is no backend API yet.

## Code layout

| Path | Job |
| --- | --- |
| `main.go` | Wiring only: platform folders, config, logger, database and its migrations, services, `app.New`, `Run`. |
| `internal/config` | The typed `Config`: build-time values, the user settings file, and server-mode env vars, validated at startup. |
| `internal/logger` | The JSON slog logger, `From` and `Into` for the context, and the `Err` and `Panic` attributes. |
| `internal/app` | The Wails wiring (options, window, platform folders per build target), `app.Fail` (the one frontend error mapping), `AboutService` (name, version, platform, and the data credits), the shutdown hook, and in server mode gzip for what the server sends (`compress.go`; a bound method whose answer is a secret calls `app.Uncompressed(ctx)`). |
| `internal/common/fault` | The project's error sentinels (`ErrNotFound`, `ErrConflict`, `ErrCanceled`, `ErrTimeout`) and `InvalidError`. |
| `internal/common/secretbox` | Seals small secrets for the database (AES-256-GCM, each tied to its name) under the server's own key, which `LoadOrCreate` keeps in `secret.key`, made on first start and readable only by its owner: in the data folder, unless `secret_key_path` (`UTANABI_SECRET_KEY_PATH`) puts it elsewhere, and then `MoveKey` moves a key made before there. |
| `internal/common/redact` | The `Secret` type, which never prints its value. |
| `internal/common/page` | Lists at scale, without SQL: the `Request` a list's bound method takes (search text, a sort from the list's `Spec` allow-list, a limit with a default and a maximum, an opaque cursor) and the `Page[T]` it returns (items, total, matched, next cursor); `Spec.Parse`, which validates a request and refuses a tampered cursor or one from another sort or search with `fault.Invalid`; `Query.Next` for the next cursor (keyset paging, [decision 0019](docs/decisions/0019-cursor-paging-for-long-lists.md)); and the search helpers, `Pattern` (`%`, `_`, and `\` escaped for `LIKE ? ESCAPE '\'`) and `Terms` (the other kana script, and romaji read as kana). Each slice writes its own SQL; the songs list (`ListPage`) is the example. |
| `internal/common/links` | Which Spotify track or YouTube video a pasted link is to (`SpotifyTrack`, `YouTubeVideo`), as their apps' Share buttons write them: the spotify and youtube slices read links to play with it, and the songs list finds the song a link is of. |
| `internal/common/jtext` | Japanese text normalization (NFC, full-width katakana), the hiragana check for readings, katakana to hiragana, furigana alignment (`Ruby`), modified Hepburn romaji, spelled kana by kana (`Romaji`, `RomajiLine`: toukyou) or with long vowels marked (`RomajiMacrons`, `RomajiLineMacrons`: tōkyō), and text for comparing names across scripts (`Plain`, `FoldRomaji`: Tōkyō, Toukyou, and Tokyo are all tokyo). Back the other way, a romaji word as hiragana (`KanaFromRomaji`: shinjitte is しんじって), and hiragana as katakana (`ToKatakana`). |
| `internal/common/morph` | The morphological analyzer: kagome with the IPA dictionary, loaded on first use. Splits text into tokens with a hiragana reading, a coarse part of speech, and the raw IPA fields. `Attribution` is the IPA dictionary's credit. `ToKanji` (`convert.go`) writes hiragana as Japanese is usually written, like an input method run backwards: the IPA dictionary indexed by reading, with JMdict's common, usually-kana, and variant marks steering the spelling, for lyrics that came in romaji. |
| `internal/dictionary` | Reads `dictionary.db`, the read-only reference database: `Open`, `Lookup` (JMdict words with their spellings and senses), `Entries` (by ID), `Search` (ranked, paged lookup by spelling, reading, or meaning), `Size`, `Tags` (codes in words), `Spellings` (which kanji spellings are common, usually written in kana, or variants), `SensesMatching` (which senses of some entries have English containing a text), `GrammarPoint`, `GrammarPoints`, and `Attribution`. All its SQL is in `sqlite.go`. `grammar.json` is the hand-written grammar list, also built into the app (`Grammar`), so grammar points work without `dictionary.db`. |
| `internal/dictionary/bundled` | The dictionary built into release builds that have no bundle folder for it (Windows, Linux, Android, the server image): with `-tags bundled_dictionary`, after copying `dictionary.db` into the folder (git-ignored), `Data` returns it, and `main` writes it into the data folder on first start, or over one from an older version. |
| `internal/dictionary/dictbuild` | Builds `dictionary.db` from the pinned jmdict-simplified release and `grammar.json`: download with a checked SHA-256, read, and write. Build time only, never in the app. |
| `internal/dictionary/cmd/dictbuild` | The command `task dictionary` runs. |
| `internal/features` | Feature slices, one folder each. |
| `internal/features/songs` | The songs the user is learning: search online lyrics sources (LRCLIB in `lrclib_api.go`) and add a match, or add a song with your own lyrics; list, read, and delete. The library is listed a page at a time (`ListPage` in `list.go`, with `internal/common/page`: searched by title, artist, or a pasted Spotify or YouTube link, filtered by favourites, progress (studying or not started, read from the study tables in SQL), synced lyrics, artist, and date added, sorted by when added, title, artist, when last played, or length, counted, and paged by cursor in `SongPage`, each row with its length when known; [decision 0020](docs/decisions/0020-songs-list-filters-sorts-and-link-search.md)); `List`, the whole library at once, stays only until the Library redesign moves to it. `SetFavourite` marks a song as one of the owner's favourites (`library_songs.favourited_at`), shown as a heart on the song view and each row. `Played` saves when the owner last played or opened a song and the line they were on (`library_songs.played_at`, `played_line`; the song view calls it, throttled, through `lib/lastPlayed.ts`), for the list's Recently played sort and filter, and `Continue` returns the song played last, for the phone Library's Continue card ([decision 0023](docs/decisions/0023-last-played-in-the-songs-slice.md)). Playlists (`playlists.go`, the `Playlists` service; [decision 0025](docs/decisions/0025-playlists-in-the-songs-slice.md)) are each owner's own lists of their songs in an order they choose: made, renamed, filled, reordered (spaced positions, numbered afresh only when a gap runs out), and deleted with Undo (`deleted_at`, let go an hour on); a playlist's songs are `ListPage` with the filter `playlist` and the sort `playlist`. Deleting songs (`Delete`, a selection at once) hides them (`library_songs.deleted_at`, which every owner-scoped query in every slice leaves out) so `Restore`, the toast's Undo, brings them back with all that was the owner's; they go for good an hour on ([decision 0026](docs/decisions/0026-delete-a-song-with-undo-by-hiding-its-library-row.md)). Synced (LRC) lyrics keep each line's start time. Lyrics that came in romaji only (no Japanese in them, and most of their words read as romaji) are written in Japanese as the song is added (`romaji.go`, with `morph.ToKanji`), English and all, and the song is marked `FromRomaji`, so the song view says its kanji may be wrong. Each line is analysed into tokens when saved (through the `Analyzer` port, `morph.go` wraps `internal/common/morph`), and its furigana and romaji are computed from them. The tokens are grouped into words (`words.go`, with particle uses in `particles.go` spoken forms such as ねえ for ない in `spoken.go`, and sound words with their つく or と, ニヤつく and ハッと, in `mimetic.go`), whose meanings come through the `Dictionary` port (`dictionary.go` wraps `internal/dictionary`; `meanings.go` picks the entry and sense). A word the lyrics give a reading of their own (gikun, 羅針盤 read コンパス) gets the reading you set, yours alone, over it (`sung.go`). `explain.go` builds what the song view shows: each word with its meaning, grammar, and conjugation steps, the word-by-word gloss, and `LookupWord` for the word sheet. Word times (`timings.go`), each owner's own: when each word of a line starts, found in the AMLL TTML DB (`amll_api.go`, a CC0 database of songs timed word by word by hand) and lined up with the lyrics' line times, or tapped along with the song; the sweep across the sung line follows them. The song's parts, intro, verses, pre-chorus, chorus, post-chorus, bridge, and outro, are found from its stanzas and repeats (`sections.go`) and saved when it's first read. `tools.go` is the admins' song tools for testing (the `Tools` service, on only with `UTANABI_SONG_TOOLS` on a server): finding songs the timing database has and adding one with the LRCLIB lyrics its times fit, and building one of yours again as if just added (its lines replaced in place, so it keeps its offsets and matched track and video). |
| `internal/features/lookup` | The dictionary lookup in Learn: any word of JMdict, in your songs or not. `Search` finds words by how they're written, read (either kana, or romaji through `page.Terms`), or what they mean, best match first, a page at a time (ranked in `internal/dictionary`'s `Search`, [decision 0034](docs/decisions/0034-dictionary-lookup-ranked-search-without-a-new-index.md)); `Entry` is a word's page, its usual spelling, every spelling, reading, and meaning with codes in words, and the grammar points a particle stands for; `Examples` is the lines of your songs with the word (`line_words.entry_id`), as the grammar guide finds a point's; `Status` says whether `dictionary.db` is installed, with JMdict's credit. |
| `internal/features/recents` | What each owner searched for and opened lately (`recent_searches`, `recent_songs`, the newest 20 of each): the recent searches and songs that the desktop's search palette (Ctrl or Cmd+K) and the phone's search screen offer before anything's typed. `AddSearch` keeps a search normalized as a list's search is; the song view calls `OpenedSong` as it opens a song of your library; `ClearSearches` forgets them. Its own slice, since searching (songs) and opening (the song view) are in different places and neither owns "recent". |
| `internal/features/grammar` | The grammar guide, in Learn: every point of the grammar list built into the app (`Points`, from `dictionary.Grammar`, in its order: particles, conjugations, patterns), and for one point the lines of your songs that use it (`Examples`, a page at a time by song title, keyset with `internal/common/page`): a line whose word carries the point as its own (`line_words.grammar_point_id`, a particle or set phrase) or as a step of its conjugation (`word_inflections`), once per song where a chorus repeats it, in pieces with furigana and the words that carry it marked. Its `sqlite.go` reads the songs slice's tables and writes nothing ([decision 0033](docs/decisions/0033-grammar-guide-slice-reading-the-songs-words.md)). |
| `internal/features/reading` | Your reading settings, one saved setting per owner (`reading_settings`): how the Japanese is written (furigana, kanji only, or kana only), how much English shows (off, lines, or word by word), and romaji, a switch, off by default, with its style (tōkyō or toukyou) kept. `Get` says whether they were ever saved, so the app can carry over what a device kept before; `Set` saves all four. The song view and You › Reading both change them, through one controller, `frontend/src/lib/reading.svelte.ts`. |
| `internal/features/study` | Flashcards: a song's deck of word cards (one card per word meaning, shared by every song it's in) and your progress on each. A right answer grows a card's streak, a wrong one ends it, and a card is learned at `study_streak` right in a row (3 by default). `review.go` is when a learned card comes back for review: a day later, then 3 days, a week, and on, longer with each right answer. `path.go` is a song learned a line at a time, chorus first: each step a line (a short one joined to the next) with a line card of its own and the word cards first met in it. `today.go` is Learn's today across every song: what's due (`Due`, the phone's Learn badge and the sidebar's Today), Learn's summary (`Overview`: your words by status, pinned lines, the songs you're studying, and the words learned each week of the last 8, from `study_days.learned`, which an answer that learns a word card adds to), and today's review (`Review`, the word cards due, longest due first, with their lines' furigana). `phrases.go` is pinned lines: a run of a song's lyrics that you pin to practise, today whole lines pinned from Learn line by line (the server takes part of a line or up to four), widened to whole tokens, with your note, its furigana, its lines' English, and its words' meanings, and your progress on it, scheduled as cards are. Pinning and unpinning happen at once with Undo: `Unpin` hides a pin for an hour and `Repin` brings it back ([decision 0028](docs/decisions/0028-unpin-a-line-with-undo-by-hiding-its-pin.md)). `words.go` is your words, for Learn › Words: every word meaning sung in your library's songs, and every word you've practised whose songs have left it, each new, learning, or learned, with what's due, searched by word, reading, or English meaning (asked of the dictionary, `SensesMatching`), filtered by song and part of speech, sorted, counted, and paged by cursor (`WordPage`), worked out on each read ([decision 0029](docs/decisions/0029-words-list-worked-out-from-the-library.md)); `frontend/src/lib/wordList.svelte.ts` is its controller. `daily.go` is the daily goal and streak: your goal in cards a day (`study_settings`, 30 unless you choose another), the cards answered each day in your device's time zone (`study_days`, counted as each card or pinned line is answered; the app sends the zone with `SetTimeZone` once you're in), and `Today`, the goal, today's cards, and the streak of days that met it ([decision 0030](docs/decisions/0030-daily-goal-and-streak-by-the-devices-day.md)); `frontend/src/lib/studyDay.svelte.ts` holds it for Learn and Settings › Study. |
| `internal/features/spotify` | Following along with Spotify (server mode, with `UTANABI_SPOTIFY_CLIENT_ID`): connecting an owner's Spotify through its sign-in with PKCE (`http.go`, `/auth/spotify/connect` and `/auth/spotify/callback`), keeping their tokens on the server, finding a song's Spotify track by title, artist, and length, in whichever script each is written (`match.go`, with romaji from `morph.go`: 私生活 is Shiseikatsu, and a kanji word is tried in each of its JMdict readings too, so 隙 matches Suki), reading a pasted track link as a song and keeping it as the song's track (`link.go`: `FromLink`, `SetTrack`; for anyone without a connected Spotify, the track's name from Spotify's public oEmbed, so links work for everyone), lining the lyrics up with the track by each owner's own offset, handing the owner's page an access token for Spotify's Web Playback SDK (`BrowserToken`), so the page itself can play, listing the owner's open Spotify devices so they choose where it plays (`Devices`; the bar remembers the choice, and on a phone plays on the phone first), and reading what's playing, playing, pausing, and seeking through the Web API (`spotify_api.go`). The song view's bar follows along, and when you switch to another track in Spotify that's a song in your library, opens it (`PlayingSong`, which matches a song not yet found on Spotify by its title and artist). |
| `internal/features/youtube` | Playing a song's YouTube video in the page with YouTube's embedded player, so the lyrics follow it exactly (server mode): each owner's video for their songs (`youtube_videos`), found by searching the YouTube Data API with the key an admin enters in Settings (checked with Google, then kept sealed in `server_secrets`) or else `UTANABI_YOUTUBE_API_KEY` (`youtube_api.go`; the closest in length to the lyrics within 3 seconds, else the most relevant), or pasted as a YouTube or YouTube Music link (`ParseLink`), and its own lyrics offset. A link pasted into song search is read as a song (`link.go`: `FromLink`, the title and artist out of the video's title and channel, by the Data API or else YouTube's oEmbed), so its lyrics can be found and the song added with the video. The frontend's `YouTubePanel` plays it; the song's More sheet or menu chooses between it and Spotify. |
| `internal/features/translations` | Each line of a song as an English sentence, from a translation model, kept once made (`line_translations`, as the AI's, naming the model). The model is the built-in one, Liquid AI's LFM2-350M-ENJP-MT run by llama.cpp's server, which Settings installs from their makers, pinned and checked by SHA-256, into the data folder, and the app starts on 127.0.0.1 only while translating (`llama_api.go`); a translation service with a key (`services.go`): DeepL (`deepl_api.go`), Anthropic Claude through Anthropic's Go SDK (`anthropic_api.go`), or OpenAI, Google Gemini, Groq, OpenRouter, or PLaMo, each asked with OpenAI-style chat requests at its own address; or a model server of your own that answers OpenAI-style chat requests, such as Ollama or LM Studio, asked a whole song at a time or a line at a time (`openai_api.go`, prompts in `prompts.go`). `remote_api.go` picks the client for a service or server. Off until chosen in Settings, by an admin on a server for everyone; on a server, each account can also choose a service with its own key (`own_translation`), sealed for that account alone and never given back to anyone, admins included. |
| `internal/features/updates` | Update now, in the desktop app: the newest release from GitHub's API (`github_api.go`, public, no token), and when it's newer than this app, its file for this machine downloaded, checked against the release's `.sha256`, and put in place (`install_<os>.go`: the Mac app's bundle swapped for the one in `Utanabi-macos.zip`, the AppImage swapped, or on Windows the installer run silently once the app quits), so a restart opens it. Where the app can't replace itself (Android, a .deb or .rpm install, or a folder it can't write) it opens the release to download instead; the server and iOS have none, nor does a build that isn't a release. Settings' Updates (`UpdatesCard`) shows it, and so does a card in the bottom right (`UpdateNotice`) when one is out, until you update or close it. |
| `internal/identity` | Who a call is for: the signed-in `User` in the request context (`Into`, `From`, and `Admin`, which refuses anyone but an admin), and `Owners`, which every repository asks for the owner of its data (`Accounts()` in server mode, `OnDevice()` on desktop and mobile, where the owner is the device, 0). |
| `internal/features/accounts` | Sign-in for server mode with passkeys (WebAuthn, through go-webauthn): sign-up with an invite or the server's code (and `/auth/invite`, whether an invite link still works, so a used one leads with signing in), sign-in, adding a passkey, and sign-out, as HTTP endpoints under `/auth/` (`http.go`), plus the middleware that requires a session for every bound call and puts the user in the context. `service.go` is the admins' bound service for invites and the Admin page's accounts (`members.go`): listing them, the beta, signing one out everywhere, and suspending and restoring one, never another admin, who's left to `cmd/admin`. A suspended account can't sign in, and its sessions are refused. Sessions are HttpOnly cookies; the database keeps only token hashes, invite hashes, and public keys. |
| `internal/beta` | Features still being made (`inDevelopment`, none right now; pinned lines were the first, and are on for everyone), and who sees them (`Gate`): an account on the beta in server mode, or the device on the desktop and phone apps when `settings.json` has `"beta": true`. A service refuses a beta feature's calls as not found with `gate.Require`, and the app hides it, asking `AboutService.Features`. A feature that's ready comes off the list and is on for everyone. |
| `cmd/admin` | The admin command, run on the server's machine: `go run ./cmd/admin -list`, `-grant <name>`, `-revoke <name>`, the only way to make someone an admin; `-beta <name>` and `-unbeta <name>`, to put someone on the beta or take them off (as the Admin page can); and `-youtube-key` (the key on standard input) and `-youtube-key-clear` for the YouTube Data API key. |
| `scripts/package-macos.sh` | Packages the Mac app for a release: a universal build with `dictionary.db` in its Resources, signed (with `MACOS_SIGN_IDENTITY` and notarized with `MACOS_NOTARY_PROFILE` when set, else ad hoc), zipped into `bin/release` with its SHA-256. The `Release` workflow (`.github/workflows/release.yml`) runs it for every merge to main (called by `Release on merge`) or a pushed tag `v<version>`, with the Windows installer, the Linux AppImage, .deb, and .rpm, the Android APK, the server binaries, and the server image (`build/docker/Dockerfile.release`, to `ghcr.io/jasonpknoll/utanabi`), all with the dictionary built in. |
| `scripts/next-version.sh`, `scripts/set-version.sh` | The next release's version (a patch past the newest tag, or `info.version` when that's higher), and writing a version into `build/config.yml` and the platforms' files, its version lines only. `Release on merge` runs both. |
| `scripts/install.sh` | The curl installer: downloads the latest release's zip, checks its SHA-256, and puts `Utanabi.app` in `/Applications` (or `~/Applications`). |
| `scripts/update-cask.sh` | Writes the Homebrew cask for a published release into a checkout of the tap, `JasonPKnoll/homebrew-utanabi`. The `Release` workflow's last job runs it and pushes the tap, with a deploy key that can write to the tap alone (the `HOMEBREW_TAP_DEPLOY_KEY` secret). |
| `scripts/youtube-key.sh` | `make youtube-key`: signs in to Google with `gcloud`, makes or reuses a Google Cloud project for Utanabi, switches on the YouTube Data API, makes a key for it alone, and hands it to `cmd/admin -youtube-key`, never printing it. |
| `internal/store` | The SQLite database: open, `Migrate`, `WithTx`, `Querier`, and `Translate` for driver errors. |
| `internal/store/migrations` | The schema: numbered `.sql` files, embedded in the binary and applied at startup. |
| `internal/store/storetest` | A fresh database file per test, for integration tests. |
| `frontend/src` | The Svelte UI. `App.svelte` picks the screen from the URL hash (`#/`, `#/add`, `#/song/<id>`, `#/song/<id>/learn`, `#/playlists` (your playlists: the phone Library's Playlists segment, the desktop's All playlists), `#/playlist/<id>` (one playlist's songs, in its order), `#/learn` (Learn: the phone Learn tab's page, the desktop's Learn › Today), `#/review` (today's review), `#/words` (Learn › Words, every word in your songs), `#/grammar` and `#/grammar/<id>` (Learn › Grammar guide, and one of its points), `#/kana` (Learn › Kana chart), `#/pinned` (and `#/pinned/practice`, practising at once), `#/admin`, `#/admin/people/<id>` (one account and an admin's actions on it), `#/dictionary` (Learn's dictionary lookup, `?q=` a search, `/<entry>` a word), `#/admin/shortcut` (how to make the share-sheet shortcut, with screenshots in `src/assets/shortcut`), and `#/search?q=<query>`, a search run on arrival, which before anything's typed shows your recent searches and songs, and as you type your own songs that match over what's found online; the iPhone share-sheet shortcut opens `/?share=<link>`, which becomes that search). |
| `frontend/src/screens` | One Svelte component per screen. A screen built for both interfaces has a layout in `screens/phone/` and one in `screens/desktop/`, over a controller in `src/lib` (`about.svelte.ts` is the first; `library.svelte.ts`, the Library's songs, counts, Continue, and progress, is the Library's; `song.svelte.ts`, the song view's `SongScreen`, is the song's), and `App.svelte` picks one by `layout.interface`. |
| `frontend/src/components` | Svelte components shared by screens, such as `FavouriteButton`, the heart that marks a song as a favourite (over `lib/favourites.svelte.ts`), `SongLyrics`, a song's lyrics for both song view layouts, `WordDetails`, all about a word, which `WordSheet` (the phone's bottom sheet for a tapped word) and the desktop's word pane show, `Firework`, the animated mark that `SongBuilding` shows while a song is built, `WordCard`, the one-card quiz that the quiz and line-by-line learning share |
| `frontend/src/lib` | Shared frontend code, such as `toAppError`, the route parser, lyrics helpers, and `shortcuts.svelte.ts`, the desktop's keyboard shortcut registry (`register`, with Mod for Cmd or Ctrl), which the shortcut sheet (`components/desktop/ShortcutSheet.svelte`, opened with ?) lists. `pagedList.svelte.ts` is the controller for a list read a page at a time (search, sort, filters, counts, `loadMore`; a newer search wins), `songList.ts` makes one of the library (`Songs.ListPage` with its filters), and `virtual.ts` the arithmetic behind `components/kit/VirtualList`, which draws only the rows in view (or, as a grid, a desktop table's rows under its header row); `selection.ts` is selecting a table's rows (click, Shift-click, Cmd or Ctrl-click, the arrow keys); `kit/NoResults` is "No results" with Clear. `deleting.svelte.ts` deletes songs at once with Undo, for both interfaces. `playlists.svelte.ts` is playlists for both interfaces: their list, each change with its toast and Undo, and the desktop's drag of songs onto one. `queue.svelte.ts` is what plays next: the list a song was opened from, paged on with its cursor, and the device's Autoplay switch (record 0031). |
| `frontend/bindings` | Generated by `wails3 generate bindings`. Never edit by hand. |
| `frontend/e2e` | The Playwright smoke test that runs against the server-mode build. |
| `frontend/scripts` | Dev scripts run with Node, never part of the app: `real-timings.ts` rebuilds `src/lib/testdata/real-timings.json`, the hand-timed songs `sweep.real.test.ts` scores the sweep against. |
| `build/` | Per-platform build config and Taskfiles from `wails3 init`. |
| `docs/` | Longer detail: [architecture](docs/architecture.md), [errors](docs/errors.md), [logging](docs/logging.md), [testing](docs/testing.md), [security](docs/security.md), [design](docs/design.md), [data model](docs/data-model.md), [analyzer workarounds](docs/workarounds.md), [the iPhone share sheet](docs/share-sheet.md), [phone and desktop interfaces](docs/ui.md), and [decision records](docs/decisions/README.md). |

Every new package adds a row here.

## Slice template

Each feature is a **slice**: one folder under `internal/features/<slice>/` that owns its area end to end.

```
internal/features/<slice>/
  <slice>.go        # the use case, the ports (interfaces) it needs, and its request and response types
  service.go        # primary adapter: the Wails service whose exported methods the frontend calls
  sqlite.go         # secondary adapter: implements the repository port; the only file that talks to the database
  http.go           # primary adapter, only for a slice that must answer HTTP itself (accounts, for its cookies)
  <source>_api.go   # secondary adapter: a client for a remote API, when the slice needs one
```

- **Dependencies point inward.** The use case file imports no Wails, HTTP client, or database package. Adapters import the use case, never the reverse.
- **Ports live with their consumer.** The use case declares the interfaces it needs, and the adapters implement them.
- **Function first, struct when needed.** A use case with one operation is a plain function that takes its ports as arguments. Use a struct only for state or dependencies shared by several operations. Make the change when the second operation arrives, not before. A Wails service is always a struct, because Wails binds its methods.
- **No slice imports another slice.** Shared code moves to `internal/common/<pkg>`.
- **Cross-cutting concerns get their own package** (auth, identity, feature flags). They reach slices through context or explicit arguments, never through globals.
- **Feature code lives in slices.** No top-level `handlers/`, `services/`, `models/`, or `utils/` folders.

### Adding a slice, step by step

1. Create `internal/features/<slice>/<slice>.go` with the request and response types, the port interface, and the use case function. Validate every input here and return `fault.Invalid(field, reason)` for bad input.
2. Add the slice's tables in a new migration file, `internal/store/migrations/<NNN>_<change>.sql`, numbered one past the highest file there. Never edit a migration that has been merged; change the schema with a new file.
3. Add `sqlite.go` with a struct that implements the port. Take a `store.Querier`, write plain SQL, and pass every error from `database/sql` through `store.Translate`.
4. Add `service.go` with the Wails service struct. Each exported method takes `context.Context` first, calls the use case, and returns `result, app.Fail(ctx, err)`.
5. Register the service in `main.go`: `application.NewService(<slice>.NewService(...))`.
6. Run `task bindings`, then call the generated function from `frontend/src`. Catch errors with `toAppError`.
7. Add a unit test for the use case (mock the port) and an integration test for `sqlite.go`. The integration test applies the real schema with `db.Migrate(t.Context(), store.Migrations())` after `storetest.New(t)`.
8. Add a row to the code layout table above.

A skeleton, with generic names:

```go
// <slice>.go
type Thing struct{ ID int64; Name string }

type ThingRepository interface {
	ThingByID(ctx context.Context, id int64) (Thing, error)
}

func GetThing(ctx context.Context, repo ThingRepository, id int64) (Thing, error) {
	if id <= 0 {
		return Thing{}, fault.Invalid("id", "must be positive")
	}
	return repo.ThingByID(ctx, id)
}

// service.go
type Service struct{ repo ThingRepository }

func NewService(repo ThingRepository) *Service { return &Service{repo: repo} }

func (s *Service) Get(ctx context.Context, id int64) (Thing, error) {
	thing, err := GetThing(ctx, s.repo, id)
	return thing, app.Fail(ctx, err)
}
```

## Project conventions

### The frontend boundary

- **Every exported method on a bound service is callable by the frontend.** Bind only what the UI needs. Treat every argument as untrusted input and validate it in the use case.
- **Service methods hand domain errors unchanged to `app.Fail`.** Every bound method ends with `return result, app.Fail(ctx, err)`. `app.Fail` in `internal/app` is the one function that turns a domain error into the error the frontend sees: a stable code and a safe message. It logs each failure once. Wails sends `err.Error()` to the frontend as the message, so a raw error must never leave a service method. A backstop in `MarshalError` masks any error that skipped `app.Fail` and logs it as a bug.
- **Identity never comes from a method's arguments.** In server mode the accounts middleware signs requests in with a passkey session and puts the user in the request context; `internal/identity` reads it. On desktop and mobile there are no accounts, and everything is the device's. Detail in [docs/security.md](docs/security.md#identity).
- **Every repository query is scoped to its owner.** A slice's `sqlite.go` takes `identity.Owners` and asks `owners.Of(ctx)` for the owner of every read and write: someone else's song or card is not found. In server mode a call with no signed-in user fails as `unauthorized`.
- **Bindings are generated** with `task bindings` (`wails3 generate bindings -clean=true -ts -i`) into `frontend/bindings`, and committed. CI regenerates them and fails on any diff.
- **Events are broadcasts.** In server mode an event from Go reaches every connected browser. Never put one user's data in an event.

### Decisions

- **A change that makes or reverses a design or architecture decision adds a record** in `docs/decisions/`, in the
  MADR format (copy `adr-template.md`): a new slice, dependency, table, outside service, platform, or rule here. It
  says what forced the decision, the options weighed, and what the choice costs. A replaced record is marked
  `superseded`, never rewritten. Read the records before reversing one. The index is `docs/decisions/README.md`.

### Data

- The local database is SQLite, through the pure Go driver `modernc.org/sqlite`. The file lives in the OS app-data folder (on mobile, the app's sandbox storage path; in server mode, `UTANABI_DATA_DIR`).
- Database code stays in the slices' `sqlite.go` files, and for the reference dictionary in `internal/dictionary/sqlite.go` and `internal/dictionary/dictbuild/sqlite.go`. Use plain SQL, scanned into typed structs. No ORM.
- **The schema lives in migrations:** numbered files in `internal/store/migrations` (`001_init.sql`, `002_<change>.sql`, and so on, no gaps). `main.go` runs `db.Migrate` right after `store.Open`. Each pending file runs in its own transaction, and `PRAGMA user_version` records the last one applied. A failed file stops startup with an error that names it. Never edit a merged migration; add a new one.
- **The data model is in [docs/data-model.md](docs/data-model.md):** lines, words, tokens, meanings, grammar, conjugation, and cards, and what is stored versus computed. Read it before adding a table or column. Every new rule gets a case in `internal/store/schema_integration_test.go` proving the database refuses a bad row.
- **Every correction for kagome or JMdict is listed in [docs/workarounds.md](docs/workarounds.md),** with its example and the test that pins it down, and so is every case still read wrong. A fix is a general rule for a pattern, never a special case for one song or word. Add its row and its test case with it.
- **Normalize Japanese text with `jtext.Normalize` before saving it,** so the same word is always the same bytes. Readings are hiragana only (`jtext.IsHiragana`).
- **Translate every driver error at the adapter** with `store.Translate`, into the project's own sentinels. Nothing above the adapter sees a driver error.
- `db.WithTx(ctx, fn)` runs `fn` in one transaction, and rolls back on an error or a panic.
- Every connection gets a busy timeout from config (`db_busy_timeout`, default 5s). Pass a context with a deadline for work that must not run long.
- **Never ship database credentials, API keys, or other secrets in the app.** A user can read anything inside it.

### The reference dictionary

- **`dictionary.db` is a second, read-only SQLite file:** JMdict word meanings and our grammar list. `utanabi.db` refers to it only by IDs that never change: the JMdict entry number and the grammar point ID. It has no migrations; it is rebuilt whole, and the app refuses a file whose `schema_version` in `meta` differs from `dictionary.SchemaVersion`. Bump that constant with every change to `internal/dictionary/dictbuild/schema.sql`.
- **Rebuild it with `task dictionary`** (or `make dictionary`), which writes `data/dictionary.db`, the server-mode default. `task dictionary OUT=<path>` writes elsewhere; for desktop dev, point it at the data folder (on macOS, `~/Library/Application Support/Utanabi/dictionary.db`) or set `dictionary_path`. A released Mac app carries `dictionary.db` in its `Contents/Resources` (`scripts/package-macos.sh`), which the app uses when the data folder has none and `dictionary_path` isn't set. Without the file the app runs, with word meanings unavailable, and logs one info line.
- **To move to a newer JMdict,** change `JMdictRelease`, `JMdictURL`, and `JMdictSHA256` together in `internal/dictionary/dictbuild/source.go`, then rebuild. Never drop the checksum.
- **Grammar point IDs in `internal/dictionary/grammar.json` are never renamed or reused.** Add a row for a new use; `go test ./internal/dictionary/...` checks the list.
- **Credit JMdict wherever the app shows its data.** Its licence (CC BY-SA 4.0) requires it: show `dictionary.Attribution()` on an About or Sources screen on desktop and mobile, and on each page that shows dictionary words in server mode. Never claim copyright over JMdict material. Detail in [docs/data-model.md](docs/data-model.md#licence-and-credit).

### Logging

- Use `log/slog` with a JSON handler. The logger travels in the context: `logger.From(ctx)` and `logger.Into(ctx, l)`.
- No package-level loggers. `main` sets `slog.Default()` once.
- Use the `Context` methods (`InfoContext`, `ErrorContext`).
- **Errors are an attribute** (`logger.Err(err)`), never part of the message. sloglint forbids a raw `"error"` key outside the logger package.
- The call logger carries the call's attributes, and each slice adds its own name.
- **Never log a secret:** carry it as a `Secret`.

Detail in [docs/logging.md](docs/logging.md).

### Config

- Settings come from build-time values (`-ldflags "-X github.com/JasonPKnoll/utanabi/internal/config.version=..."`) and the user settings file `settings.json` in the OS config folder, parsed into one typed `Config` at startup.
- **The version has one source: `info.version` in `build/config.yml`.** The root `Taskfile.yml` reads it into `VERSION`, and every production build (desktop, server, iOS, Android) stamps it in through `VERSION_LDFLAG`. Dev builds and plain `go build` report `dev`.
- **Every merge to main is a release.** The `Release on merge` workflow (`.github/workflows/release-on-merge.yml`) takes the next version (`scripts/next-version.sh`: one patch past the newest `v<version>` tag), writes it into `build/config.yml` and the platforms' files (`scripts/set-version.sh`, which changes only the version lines) in a `Release v<version>` commit on top of main, pushes only that commit's tag (never main), and calls the `Release` workflow to build, test, and publish it. **Main is protected:** a ruleset lets only the repository admin, its owner, change it, so a collaborator can open a pull request but not merge one or push. Don't bump the patch by hand. For a new minor or major version, set `info.version` in the pull request to it (keep the value in double quotes on its own two-space-indented line); that's the version it's released as. Avoid `wails3 task common:update:build-assets` for a version change: it rewrites the Info.plist, Windows manifest, and package files whole, undoing hand edits.
- Invalid config fails startup with an error that names the setting.
- **Online lyrics sources sit behind one switch, `lyrics_sources`:** a list in `settings.json` (`["lrclib", "amll"]`, or `[]` for none), `UTANABI_LYRICS_SOURCES` in server mode (`lrclib,amll`, or `none`), and a build default (`-X github.com/JasonPKnoll/utanabi/internal/config.defaultLyricsSources=none` ships a build with them off). `lrclib` is song search; `amll` is the AMLL TTML DB, where a synced song's word times are looked up. With none on, search refuses to run, the app hides it, and nothing is sent to any lyrics service; your own lyrics still work, and you can still tap along to time them. A new source is added to `config.LyricsSources()` and to `lyricsSources` in `main.go`, and is off unless listed.
- The server-mode build also reads env vars (`WAILS_SERVER_HOST`, `WAILS_SERVER_PORT`, and the `UTANABI_*` ones), listed in `.env.example` with comments. Desktop and mobile builds ignore env vars.
- A new setting adds a field to `settings` and `Config`, a validation with a test, and a line in `.env.example` if server mode reads it.
- **A feature still being made goes behind the beta:** add it to `internal/beta`, `Require` it in its service's bound methods, and show it in the frontend only when `hasFeature` says so (`frontend/src/lib/account.svelte.ts`). The beta is each account's in server mode (`users.beta`, set with `cmd/admin -beta`), and the device's on the desktop and phone apps (`"beta": true` in `settings.json`).

### Secrets

- Credentials and other sensitive values use `redact.Secret`, which never prints its value: formatting, logging, and JSON all show `[REDACTED]`.
- Reading the value takes an explicit `Reveal()` call, used only where the value leaves the process.
- A user's session token, when there is one, lives in the OS keychain, never in a file or the binary.

### Platforms

- **Desktop:** CGO and each OS's webview (WebView2 on Windows, WKWebView on macOS, WebKitGTK on Linux).
- **Server mode:** `-tags server`. Desktop-only code (tray, menus, native dialogs, screens) goes in a file with `//go:build !server`, so the server build compiles. It binds to localhost by default. Use TLS and a reverse proxy in production. `WebSocketOriginPatterns` comes from `UTANABI_ALLOWED_ORIGINS`. Never set `WebSocketAllowAllOrigins`.
- **Mobile:** experimental in Wails. Mobile-only APIs (`application.IOS`, `application.Android`) go in files with `//go:build ios && !server` or `//go:build android && !server`. One window only. Write files only inside the app sandbox.
- Platform code lives in `internal/app/platform_<target>.go`. Each target has exactly one `Platform()`.

## Frontend

- **Framework:** Svelte 5 with TypeScript, built by Vite. Node 26.13.0 (see `frontend/.nvmrc`).
- **Look:** "Night stage", a stage where the sung line stands out and the rest stays dim. It comes in palettes (Utanabi by default, Tokyo Night, Nord, Catppuccin, Solarized, Vivid), each with a dark and a light set; the mode follows the device's setting, dark by default, unless Light or Dark is chosen under Theme (in the phone song's More sheet or in Settings). Palettes live in `frontend/src/themes.css`, and a test checks each one's contrast. Use the colour tokens and the shared `.screen`, `.actions`, and `.button` classes in `frontend/src/app.css`, never new hex values in a component, so both themes keep working. Check UI changes in both themes. Detail in [docs/design.md](docs/design.md).
- **Bindings:** import services and types from `frontend/bindings/...`. They are generated from the Go services. Never edit them. Run `task bindings` after changing a bound method.
- **The UI calls only bound services, never a URL of its own.** ESLint forbids `fetch`, `XMLHttpRequest`, `WebSocket`, and `EventSource` in `frontend/src`. The one exception is `src/lib/auth.ts`, which calls the app's own `/auth/` endpoints, because a session must be a cookie only an HTTP response can set. Separately, `src/lib/webPlayer.svelte.ts` loads Spotify's Web Playback SDK script from `sdk.scdn.co`, the one outside script the page's security policy allows, so the page can play a song itself.
- **Errors:** pass every rejection through `toAppError` (`frontend/src/lib/errors.ts`). Show its `message` and switch on its `code`. Never show the raw `Error.message`.
- **Commands:** `npm run lint` (ESLint and Prettier), `npm run check` (svelte-check types), `npm test` (Vitest), `npm run test:e2e` (Playwright, after `task build:server`). `task lint` and `task test` run them for you.

### Phone and desktop

Utanabi has two interfaces over one app: a **phone interface** for touch, and a **desktop interface** for a mouse,
trackpad, and keyboard. The full rules, the feature map, and how the code is split are in [docs/ui.md](docs/ui.md).
Read it before any UI change.

- **Functionality is 1:1.** Every feature works in both interfaces, through the same bound services, in the matching
  place on the feature map. A change does both, or stays behind the beta until both are done.
- **The UI is distinct.** Each follows its own platform: the phone has a tab bar, sheets, and big targets in thumb
  reach; the desktop has a sidebar, panes, an inspector, menus, hover, and keyboard shortcuts. Never use one's
  patterns in the other: no bottom tab bar, bottom sheet, or full-width stacked buttons on desktop, and nothing
  hover-only or right-click-only on a phone.
- **The look is uniform:** the same tokens, palettes, type faces, icons (Lucide only, never hand-drawn), words, and
  Night stage lyrics in both.
- **Visual style:** spacing on a 4px scale, one type family on a set scale, neutral surfaces with the amber accent
  for one purpose per view, depth from 1px hairlines and shade (no heavy shadows or gradients), and quick easing
  motion. The values are under "Visual style" in docs/ui.md; nothing uses values off the scale.
- **One reading setting, two ways in:** the song's Reading button and You › Reading change the same saved settings.
- **Sharing is for everyone:** any iPhone user adds the share-sheet shortcut with one tap in You › Sharing (a QR code
  on desktop); only making it, once per server, is an admin's job in Server.
- **Reading aids are two choices of three:** Japanese is Furigana, Kanji only, or Kana only; English is Off, Lines,
  or Word by word; each a segmented control, never switches that could contradict each other.
- **Romaji is secondary:** supported, but off by default, never on the song view's own controls, and listed last
  among the reading aids, after Furigana, English, and Words.
- **Built for scale:** every list that can grow (songs, words, people, pins) has search, filters, a sort, and a count,
  loads a page at a time, and searches on the server; design it as if it held 10,000 rows.
- **The beta is each person's choice:** a switch in their own Account settings; an admin can also set it for them.
- **Labels, not riddles:** an icon stands alone only for what everyone knows (play, back, close, search, more);
  anything else has a visible text label, and choices people make often are on the screen, not in a menu.
- **Library, Learn, You, Server.** Library finds, plays, and organizes songs; Learn is for studying (reviews, words,
  pinned lines, resources, and tools); You is your own settings, in groups; Server is admins' setup for everyone.
  Study things never show in Library, and a setting for everyone never sits among your own.
- **Logic shared, layout not:** a screen's state and actions live in a controller in `frontend/src/lib/`, with a
  phone layout in `screens/phone/` and a desktop one in `screens/desktop/`; `App.svelte` picks one from
  `layout.svelte.ts`.
- **Phone:** one primary action per screen, in the bottom third; targets at least 44×44pt (48×48dp on Android); body
  16px with about 1.5 line height; one column; safe areas padded; check at 360px wide first.
- **Desktop, like an app:** chrome isn't selectable but content is; arrow cursor on buttons, the hand only on links;
  the window never freezes (heavy work in Go or a Web Worker, long lists virtualized); screens load when first needed;
  where you are and recent items stay visible; undo rather than confirm for anything reversible.
- **Desktop:** sidebar, toolbar, and panes; body 14 to 15px and controls 32 to 36px; hover states and tooltips; a
  shortcut for every main action (Ctrl on Windows and Linux, Cmd on macOS); context menus; dialogs and a Settings
  window, not sheets; check at 1000px and 1440px.
- **Both:** design the empty, loading, and error states; respond to every action within 100ms; text at least 4.5:1;
  visible focus; reduced motion respected. The e2e tests run each flow in a phone project and a desktop project.

## Error handling

Detail and examples in [docs/errors.md](docs/errors.md).

- **Never ignore an error,** and never assign one to `_` only to silence the compiler.
- **Error strings are segments:** `<pkg>: <message>[ (<detail>)]`, joined by `;` when wrapped.
    - `<pkg>` is the package that creates the segment.
    - `<message>` is the project's own words, with no `:`, `;`, or parentheses.
    - `<detail>` holds text the project didn't write, such as a dependency's message.
    - `main.go` may use plain `action: %w` chains.
- **Wrap only to add a fact.** Drop a wrap that restates the error inside it.
- **`%w` only for the project's own errors.** A dependency's error goes through `%v`, a sentinel, or a typed error, so callers never match another library's types.
- **Match with `errors.Is` and `errors.As`,** never on strings.
- **Log or return, never both.** Only the boundaries log: the frontend error mapping (`app.Fail`), the panic handler, background job runners, and `main`.
- `errors.Join` is only for independent failures, never to attach a cause.
- **Concurrent work that can fail uses `errgroup`.** A bare `go func()` whose error disappears is a bug.
- **Panics are for programmer errors only.** The Wails panic handler logs one, and the call fails as an internal error.

## Go conventions

- Accept interfaces, return concrete types.
- No global mutable state, and no `init()` functions.
- `context.Context` is the first parameter wherever work can block, and it is passed on.
- Clean up with `defer`, right after the resource is acquired.
- Keep packages small and single-purpose. Split files by concern, not by line count.
- Line width is 120 for code and comments (set in `.editorconfig`). Don't pre-wrap to 80.
- No banner comments (`// --- section ---`).
- **Default to no comments.** Write one only for a non-obvious why: a hidden constraint, a subtle invariant, or a workaround. Use plain words and keep it brief; a few lines is fine when that reads better than one crammed line.
- Leave formatting to gofmt and goimports.

## Testing

Detail in [docs/testing.md](docs/testing.md).

- Unit tests sit next to the code (`_test.go`). Run them with `make test`.
- Integration tests use the `integration` build tag and the real database. Run them with `make test-integration`. SQLite runs in process, so there is no container: `storetest.New(t)` gives each test a fresh database file.
- **Every query function in a database file runs in at least one integration test.** An untested query counts as broken.
- **Test against the real database,** not a SQL mock or an in-memory repository. Stub only what can't run for real: a remote service (behind an `httptest` server), a failure the real dependency can't produce on demand, or a clock.
- **Mock at the port.** If a test has to mock a struct, the abstraction is in the wrong place.
- Each test creates its own fixtures. No shared seed data, so tests run in parallel and in any order.
- The server-mode smoke test runs with `make test-e2e`: it builds `bin/utanabi-server` and checks `/health` and the UI in headless Chromium.

## Writing tests

- Use a table-driven test when cases share their setup and checks: `tests := []struct{ name string; ... }`, run with `t.Run(tt.name, ...)`, with `got` and `want` in the failure message.
- Write separate tests when the setup or the checks differ, instead of a table whose rows switch the loop with flags.
- No doc comments on tests. Name each case for its scenario.
- Helpers call `t.Helper()`.
- Call `t.Parallel()` wherever it's safe. Mark an exception with the reason.
- **Don't sleep to synchronize:** wait on a channel, or poll a condition with a deadline.

## Hard rules

No PR may break these. The linter enforces the ones marked (lint).

1. **Dependencies point inward.** A use case imports no Wails, HTTP client, or database package. (lint: depguard `use-case-has-no-adapters`, `database-only-in-database-files`)
2. **No slice imports another slice.** (lint: depguard `no-slice-imports-another-slice`)
3. **Wails's `application` package only in `main.go`, `internal/app`, and slices' `service.go` files.** (lint: depguard `wails-only-at-the-edge`)
4. **No ORM.** Plain SQL in `sqlite.go` files.
5. **One error shape** for the frontend: `app.Error`, built only by `app.Fail`.
6. **Identity never comes from method arguments.**
7. **No secrets in the app.** No API keys, database credentials, or tokens in code, config, or the binary.
8. **Bindings are generated, never edited.** (CI: the bindings job fails on any diff)

## Local dev stack

There are no containers. Everything runs on your machine.

**Prerequisites:** Go (the version in `go.mod`; with `GOTOOLCHAIN=auto` Go downloads it for you), Node 26.13.0 with npm 11, and on Linux `libgtk-4-dev` and `libwebkitgtk-6.0-dev`.

```bash
make tools          # installs wails3 at the version pinned in go.mod (go install tool)
make dev            # wails3 dev: live-reloading desktop app
make test           # Go and frontend unit tests
make test-integration
make lint           # golangci-lint (desktop and server builds), ESLint, Prettier, svelte-check
make test-e2e       # server-mode build plus the headless browser smoke test
make dictionary     # download the pinned JMdict release and build data/dictionary.db
make youtube-key    # make a YouTube Data API key with gcloud and save it, sealed, for song search
```

- **Desktop dev:** `make dev` runs `wails3 dev`. It rebuilds Go on change and runs Vite for the frontend. Settings live in `settings.json` in the OS config folder (on macOS, `~/Library/Application Support/Utanabi/`). Logs go to the OS log folder (on macOS, `~/Library/Logs/Utanabi/utanabi.log`).
- **Server mode:** `task run:server` builds and starts `bin/utanabi-server` on http://localhost:8080. Copy `.env.example` to `.env` and export what you need. `/health` returns 200 when it is up. Logs go to stderr.
- **iOS Simulator:** `task run:ios`. Needs macOS with Xcode. Run `task ios:install:deps` once.
- **Android emulator:** `task run:android`. Needs the Android SDK, NDK, and an emulator. Run `task android:install:deps` once.
- Run `wails3 task --list` to see every task.
