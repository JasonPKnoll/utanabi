# Design

Utanabi's look is **Night stage**: the feel of singing along on a dark stage. The line being sung is big and bright. The rest of the song stays dim, so the eye always knows where it is. One warm amber accent marks what you can act on.

The app has a phone interface and a desktop interface, designed separately over the same features and this same look. Their rules are in [ui.md](ui.md).

## Theme: palette and mode

The look is two choices, both in the Theme control (`frontend/src/components/ThemePicker.svelte`), which sits in the phone song's More sheet and in Settings:

- **Palette:** Utanabi (the default, Night stage), Tokyo Night (Night, with Day for light), Nord (Polar Night, with Snow Storm for light), Catppuccin (Mocha, with Latte for light), Solarized, and Vivid (hot pink and cyan). Each is a swatch showing its own dark and light colours. Every palette has both a dark and a light set, keeping the same idea: the sung line is the strongest text, and the rest of the song is softer.
- **Mode:** Auto, Light, or Dark, as a segmented control. Auto follows the device's setting (`prefers-color-scheme`); dark is the default when a device has no preference.

Both are radio buttons, so they work with a tap and a keyboard. `frontend/src/lib/theme.ts` sets `data-palette` and `data-theme` on `<html>`, and the browser's bar colour (`theme-color`) follows the page. The choices are remembered on the device in `localStorage`; Utanabi and Auto stand in when storage is blocked.

## Colours

Each palette lives in `frontend/src/themes.css` as one block of dark values (`--d-bg`, `--d-fg`, and so on) and light values (`--l-*`), selected by `[data-palette="…"]`; Utanabi also sits on `:root`. `frontend/src/app.css` maps them onto the tokens components use (`--bg: var(--d-bg)`), switching to the `--l-*` values for light mode. Components use the tokens, never their own hex values, so every screen gets every palette in both modes for free.

**Adding a palette:** add its block to `themes.css` with all 30 values, and its name to `palettes` in `theme.ts`. `theme.test.ts` fails until every palette has every value and every text colour keeps 4.5:1 contrast on the surfaces it's drawn on, in both modes.

| Token | Dark | Light | Use |
| --- | --- | --- | --- |
| `--bg` | `#0f1420` | `#f5f6f9` | The page. |
| `--surface` | `#18202f` | `#ffffff` | Cards, fields, and secondary buttons. |
| `--surface-strong` | `#273044` | `#e6e9f0` | Tiles, and hover on surfaces. |
| `--border` | `#273044` | `#d5dae3` | Borders. |
| `--fg` | `#f2f4f8` | `#121826` | Body text and the current lyric line. |
| `--muted` | `#a3acbe` | `#4a5468` | Labels and secondary text. |
| `--dim` | `#8a93a6` | `#5c6678` | Lyric lines that aren't being sung. |
| `--accent` | `#f5b544` | `#f5b544` | The main action's background. Text on it uses `--on-accent`. |
| `--on-accent` | `#0f1420` | `#0f1420` | Text on the accent. |
| `--link` | `#f5b544` | `#8a5100` | Amber text: links, list tiles, and the focus ring. On light, the accent is too pale to read as text, so this is a deeper amber. |
| `--danger` | `#ff8a80` | `#b42318` | Errors and the delete action. |

Every text colour has at least 4.5:1 contrast on the surfaces it sits on, in both themes, and the focus ring at least 3:1. A new colour needs a value for both themes that passes the same checks. Check every UI change in both themes.

## Type

- The system font stack, with Hiragino Sans, Noto Sans JP, or Yu Gothic for Japanese. No web fonts yet: fonts must be bundled, never loaded from a CDN, and the system fonts already cover Japanese well.
- Body text and form fields are at least 16px.
- Lyrics: other lines at about 18px, the current line at about 26px and bold. Leave line height for furigana.
- Furigana (`<rt>`) is half the size of its line, never under 10px, in the line's own colour (`--muted` on the current line). Romaji sits under its line at 16px in `--dim` (`--muted` on the current line).

## Tokens

The visual style's scales live in `frontend/src/app.css` (rules in "Visual style" in [ui.md](ui.md)); use them, never
values off them. `tokens.test.ts` checks them.

| Tokens | Values | Use |
| --- | --- | --- |
| `--space-1` to `--space-8` | 4, 8, 12, 16, 24, 32, 48, 64px | Every gap, margin, and padding. |
| `--text-display`, `--text-title`, `--text-body`, `--text-small`, `--text-label` | Phone 32, 20, 16, 14, 13px; desktop 24, 17, 14, 13, 12px | A screen's title, a card's title, text and controls, secondary text, and upper-case group labels. |
| `--leading-*`, `--tracking-display`, `--tracking-label` | 1.1 to 1.5; -0.02em; 0.06em | Line height and letter spacing to go with them. |
| `--radius-control`, `--radius-card`, `--radius-sheet`, `--radius-pill` | Phone 12, 16, 20px; desktop 8, 12px; 999px | One radius for each kind of thing. |
| `--hairline`, `--hairline-strong` | The text colour at 10% and 18% | 1px lines between things, in every palette and mode. |
| `--duration-quick`, `--duration-panel`, `--ease-out` | 120ms, 200ms, easing out; 0ms with reduced motion | Hover and press; panels and sheets. |

The desktop values apply under `:root[data-interface="desktop"]`, which the layout switch sets.

## Reading aids

Your reading settings are one saved setting, kept per account (`internal/features/reading`, record 0027) and held for every screen by one controller, `frontend/src/lib/reading.svelte.ts`. Two ways in show the same control, `frontend/src/components/ReadingChoices.svelte`, and a change in either is a change to both: the song view (on the phone, the player's Reading button, which says what's on and opens the Reading sheet; on the desktop, the Japanese and English choices in its toolbar, and Romaji and its style in its View menu) and Settings › Reading (You › Reading on the phone). In order:

- **Japanese**, how it's written, one choice of three in a segmented control (radio buttons, so exactly one is always chosen, and the arrow keys move between them): "Furigana" (readings over the kanji, the default), "Kanji only" (as written), or "Kana only" (kanji written in hiragana), with a one-line hint for the one chosen.
- **English**, how much shows, another choice of three: "Off" (the default, so the lyrics get the whole screen), "Lines" (each line as a sentence, machine translated), or "Word by word" (each word's English under it, the interlinear gloss below). Word by word shows no line sentences, so it never starts a translation.
- **Romaji** last, as the aid furthest from the Japanese: a switch, off by default and for every new account, saying why ("Off by default: reading the kana yourself is how it sticks."). Once it's on, its style shows under it: "Tōkyō" (long vowels marked with macrons, as modified Hepburn writes them, the default) or "Toukyou" (spelled kana by kana, so it maps one to one onto the kana). Each label is its own example, and the style is kept while romaji is off. The server sends both spellings (`romaji` and `romajiMacrons` on a line and a word), so switching is instant, and the word sheet, the sung-reading note, and Learn follow the same style.

In Settings a sample line, 夜の空に星が光る, sits above them, written as the choices write it. The settings load once you're in; the device keeps a copy (`utanabi.reading`), so a song opens with them at once. The song view's pieces read them as switches (`aidsOf`, into `ReadingAids` in `frontend/src/lib/readingAids.ts`). What a device remembered before they were saved on the server is carried over once (`fromAids`).

"Kana" writes every word in its reading (`frontend/src/lib/kana.ts`): kanji become hiragana, and katakana and your sung readings stay as they are, so 夜の空 reads よるのそら. A line of kana is hard to read run together, so it's spaced the way books for children space it, a gap before each word with a meaning of its own, with particles and endings kept on the word before (きみの こえが きこえる). On the current line each word is a 44px button anyway, so the gaps there are wider. It applies to the song view only: the quiz and line-by-line learning keep their kanji, since they ask for readings.

"Lines" puts each line's translation under it, in `--dim` like romaji (`--muted` on the current line), with the literal one too on the current line when the model gave one ("Literally: …"). The first time a song is read with it on, the song is translated and kept, and a footnote says so ("Translating with LFM2-350M-ENJP-MT…"); after that the footnote names the model, says it's a machine translation that can be wrong, and offers "Translate again". What's in the way shows over the lyrics, where it's seen the moment Lines is chosen: "Translating this song with …", a failure with "Try again", or, with no model chosen, "Set up translation" to Settings (for whoever can choose one; an admin, on a server). The Reading sheet says the same under its English choice.

"Word by word" turns each line into an interlinear gloss (`frontend/src/components/Interlinear.svelte`), so it's always clear which English belongs to which Japanese word and which line:

- **Each word is a unit:** its Japanese, with furigana, over its own English (`Word.short`: "sky", "'s", "(subject)"). With Romaji on, the word's own romaji (`Word.romaji`, by the line's rules, so は as a particle is "wa") sits between them, small and in `--dim`, and the line's romaji row is left out, since the words carry it. Units wrap like words in a sentence, centred, and line up on the baseline of their Japanese, so a word with furigana sits level with one without, and so does its English. (Safari grows a line for its ruby however much line height there is, so lining up by the top doesn't hold.)
- **The English is set apart from the Japanese:** 14px, weight 500, in the system Latin face and `--muted`. A particle's or grammar word's English is its role, in `--link` amber italics, so grammar never blurs into meaning.
- **Each line is its own soft card** (`--surface` at about half strength, no outline) with space between cards. The current line's card is full `--surface` with a thin `--link` ring, and its words are the 44px buttons that open the word sheet, underlined in dotted amber.
- Punctuation sits close to its neighbours with no English under it.
- English, numbers, and other text with no Japanese in it (an English chorus, "Monday") stay as they're sung: one plain run of text that wraps, with nothing under it and nothing to tap.

A word's English is never just the word again. Without a meaning, a conjugated word shows its dictionary form (探す under 探して), and a word already in that form shows nothing under it. Particles always show their role.

## Tapping a word

A tap on a line makes it the current line, as before. In the current line each word is its own button, at least 44px each way, marked with a dotted amber underline (`--link`) so it reads as tappable without hover. Punctuation between words is plain text. So the two taps never clash: the first tap picks the line, and a tap on a word in the current line opens the word sheet. Every word button works with a keyboard too.

The word sheet (`frontend/src/components/WordSheet.svelte`) is a bottom sheet, after mockup A, "Ink reader", built on the shared `Sheet` component (`frontend/src/components/Sheet.svelte`). What it shows is `frontend/src/components/WordDetails.svelte`, which the desktop shows in its word pane instead (below). It is a native `<dialog>` opened with `showModal()`, so focus moves into it, stays there, and goes back to the word when it closes. The sheet itself takes the focus, not its Close button: Safari rings a button focused that way even after a tap, which drew a big circle around Close. The first Tab reaches the header's buttons, in the order they're shown: Edit, when the word has one, then Close. Escape, the Close button, and a tap on the dimmed backdrop close it. It is padded for the safe areas and scrolls inside itself, up to 85% of the screen. Every sheet starts with a `<header>`, its title and Close, which `Sheet` keeps at the top while the sheet scrolls, edge to edge in `--surface`, with a hairline under it once something has scrolled beneath (where the browser has scroll-driven animations), so Close is always in reach.

It shows, top to bottom: the word large with its furigana; its dictionary form, reading, and romaji; a sentence about its conjugation ("探す, in the 〜ている form"); for a particle or set phrase, its grammar title, meaning, and explanation, cut into short rules with each rule's examples set apart under it as Japanese over English (`frontend/src/lib/explanation.ts`), so it never reads as one block; for a content word, the meaning used in this song first, in a card outlined in `--link`, then the other meanings with their parts of speech in words; each conjugation step with its title and meaning; for a content word or set phrase, how it's sung; and, when meanings show, the one-line JMdict footnote. When `dictionary.db` isn't installed, the meanings part says "Meanings aren't installed" instead of failing.

**Sung differently** (`frontend/src/components/SungReading.svelte`). Lyrics sometimes give a word a reading of their own, printed as furigana in the official lyrics: gikun (義訓), such as 羅針盤 read コンパス. Plain-text lyrics lose that furigana. The word sheet's header has an Edit button (a pencil, beside Close) for a word with a meaning of its own; it turns the sheet to an edit view, with Back in place of the pencil, that opens straight onto a field for the sung reading, typed in kana or in romaji that turns into kana as it's typed (`frontend/src/lib/sung.ts`), with a カタカナ / ひらがな choice that starts on katakana. Once set, the edit view shows it under "Sung as" with its romaji, Change, and Remove; the word itself shows "Sung as コンパス · konpasu" in amber under its dictionary form, and the word's furigana and romaji in the song follow it. Cancel with nothing set goes back to the word. It's saved for you alone (`Songs.SetSungReading`).

The sheet opens with its meanings already there. When a song opens, the app fetches the meanings of all its words in one call (`Songs.LookupEntries`) and keeps them in memory while it runs (`frontend/src/lib/meaningsCache.ts`), so a tap needs no call to Go. A word the song's call didn't cover, such as one with no dictionary entry, is looked up the first time it's tapped, then kept too. A tap while that first call is still under way waits for it rather than asking again.

## Screens

Each screen keeps its chrome slim so the lyrics and the library get the room.

- **Top bar:** every screen starts with a sticky, blurred `.topbar`, 56px tall: Back on the left, the title (and, on a song, its artist) in small type, and at most one action on the right.
- **Library** (`#/`, `#/favourites`, `#/recent`; `screens/phone/Library.svelte` and `screens/desktop/Library.svelte` over `lib/library.svelte.ts`): on the phone, a large "Library" title with how many songs and favourites, a round + that opens search (adding a song by title, artist, or a pasted link is the way that takes least; your own lyrics are search's fallback, at its foot, and the +'s only when online search is off), segments (Songs, Favourites, Playlists), the list's name and its sort (a sheet: Recently played, Recently added, Title, Artist), and the songs as rows with a letter tile, the artist and length, and a heart. The search field sits at the bottom, just above the tab bar and its mini player, in thumb reach, and opens the search screen. The way back to the song you played last is the mini player's, not a card of the Library's own: with nothing playing, it shows that song with the line you were on and opens it there (`resumeLast` in `lib/nowPlaying.svelte.ts`, from `Songs.Continue`), and the desktop's player bar does the same; anything that plays takes its place, and signing out clears it. So every segment's layout is the same, with nothing above the list to come and go. With no songs yet it's one "Find a song to add" button; with search switched off, that button is for your own lyrics. Without the tab bar (signing up from an invite) the wordmark and a Settings gear sit at the top. On the desktop it fills the window beside the sidebar: a toolbar (the place, its count, a filter field, Details, and Add a song, which opens the search palette; the empty library's button is Find a song), filter chips (Favourites, Studying, Not started, Synced lyrics, Played, Artist, Added) with how many match, Clear, and a Sort menu, the songs as a table (Title, Artist, Length, Studied, Last played; a header sorts by its column) drawn only where it's in view, and a details pane for the selected song with Play and Study this song, shown by itself in a wide window. Study things never show here: pinned lines are in Learn.
- **Search** (`#/search`): the search field is the top bar, focused on arrival. iOS raises the keyboard only for a focus during a tap, so the Library's search field focuses a hidden stand-in field as it's tapped (`frontend/src/lib/keyboard.ts`), and the keyboard moves on to the search field when it takes focus. Results come as you type: a search starts once typing pauses for 400ms (`frontend/src/lib/liveSearch.ts`), for two characters or more, or one that isn't a Latin letter, since a single kanji can be a title; a shorter query clears the results. A newer search cancels the one under way, and an older answer never replaces a newer one. Enter, or the arrow, searches at once. Results are rows with a "Synced" chip and a round "+" to add, or a check when the song is already in the library. Before a search a hint says what it takes: a title or artist, or a YouTube or Spotify link. **A pasted link** (`frontend/src/lib/links.ts`) is looked up instead of searched as text: a YouTube or YouTube Music video by its title and channel (`youtube.Service.FromLink`, which reads the song and artist out of titles such as YOASOBI「夜に駆ける」Official Music Video), a Spotify track with your connected Spotify, or by its name alone from Spotify's public oEmbed for anyone without one, since Spotify lets a development-mode app connect only a few people (`spotify.Service.FromLink`). A note says what it found ("From YouTube: 夜に駆ける by YOASOBI"), the lyrics are searched for by title and artist (then title alone), those as long as the video or track (within 3 seconds) come first with a "Same length" chip, and the song added from them gets the link as its video or track. When lyrics as long as the video or track are found (`bestFit`: the synced ones first, never an instrumental, karaoke, or off-vocal version), they're added straight away, with no list to choose from, or opened when they're in the library already; otherwise you choose. A Spotify link always has its length; a YouTube one has it when the server has a YouTube key. "Add your own lyrics" is always at the end, as "Can't find it?" after a search.
- **Song** (`#/song/<id>`, or `#/song/<id>/line/<position>` to open it at a line): the lyrics, and around them as little as can be. On the phone (`components/phone/`): a top bar with back, the title and artist, the heart, Study, and More (`SongMoreSheet`: Add to playlist, Play along with, Word timing, Theme, the lyrics' source, Delete song, with Undo); and at the bottom the player (`SongPlayer`), kept short so the lyrics have the room. First a seek bar: a 4px track in `--accent` with a 16px thumb, answering a thumb across a full tap target's height, dragged or tapped anywhere along to move the song there (arrow keys, Home and End too; off without a player), with the time either side; its value names the line you're on. Then one row of 44px icon buttons in three groups, so play sits in the middle (Reading and Pin line on the left, the transport in the centre, Video on the right): the Reading button (Lucide's `languages`, 文A, named for what's on, such as "Reading: Kana only, Word by word", opening `ReadingSheet`), previous line, play or pause (the view's one accent button, the player's own: Spotify or the song's video, off without one), next line, Pin line (an icon, pressed and filled once the line is pinned; the line you're on, pinned to practise in Learn through `lib/songPins.svelte.ts`, as Learn line by line pins, at once with Undo in a toast, "Line pinned to Learn"; pressed again it unpins, with Undo that pins it back as it was), and Video, which hides or shows the panel above the player (the video, or Spotify's bar, without a play button of its own, `transport={false}`), still there when hidden, so a video keeps playing. The video's status row is quiet (`quiet`): it shows only when it has something to say (no video yet, an error, lyrics without times), and its Lyrics timing and Choose the video are rows in More. Lines scroll to the middle of the room between the top bar and the player. On the desktop (`screens/desktop/Song.svelte`, after the mockup): the sidebar as a rail; a toolbar with a breadcrumb (Songs / the title, and the artist), the heart, the Japanese and English choices (segmented controls, in a word each: Furigana, Kanji, Kana; Off, Lines, Words) and, with a YouTube video, Video (Large, Small, Off, remembered on the device), then Study this song, View (a menu: Romaji and its style, never on the song's own controls, the video's size, and Reading settings…), and More (Add to playlist…, Learn line by line, Play along with, Word timing… in a dialog, the lyrics' source, Delete song); in a narrower window the choices take a second row. With the video large it fills the left of the window, 16:9, with its row under it (what's happening, Lyrics timing, Choose the video) and the word pane under that, and the lyrics on the right; otherwise the lyrics fill the window in a column about 720px wide, and the player (the video small, its row, or Spotify's bar) and the word pane sit in a pane 360px wide on the right. Off hides the video and keeps it playing. One grid either way, so the player is never rebuilt as the size changes. The word pane is the word sheet's content as a card: a click on a word of the sung line shows it there and marks it with an amber ring, and ← and → step from word to word, on into the lines either side; before one is picked it says how. Along the bottom, the song's own player bar (`components/desktop/SongTransport.svelte`): the song and "YouTube · Line 12 of 38", previous line, play or pause (the one accent button), next line over how far through, Pin line (P, the same as the phone's, with Undo), and the keys, in a wide window. A line's right-click menu has Pin line or Unpin line and Copy line. Lines scroll to the middle of the lyrics pane. The phone and desktop layouts share their state, `lib/song.svelte.ts`'s `SongScreen`, and the lyrics, `components/SongLyrics.svelte`.
- **Settings** (`#/settings`): what you change, first, so it's never below the fold: Reading (`frontend/src/components/ReadingChoices.svelte`, the same settings and component as a phone song's Reading sheet, with a sample line), the theme, translation (`frontend/src/components/TranslationSettings.svelte`: Off, Built-in, or Server, with the built-in model's install and its progress, or a model server's address, model, how to ask it, and key), and, when signed in, the account. Last, an "About Utanabi" row.
- **Settings, Spotify:** when the server has Spotify set up, a Spotify card: "Connect Spotify", which goes through Spotify's own sign-in and back, or "Connected as <name>" with Disconnect. When a connection doesn't go through, the server sends you back with the reason (`?spotify=not-allowed` or `?spotify=failed`, taken off the address once read), and the card says what to do: Spotify turns away any account the server's Spotify app hasn't added while the app is in development mode, so it asks you to have the owner add your account, and tells an admin where on Spotify's developer dashboard to add it (User Management).
- **The Spotify bar** (`frontend/src/components/SpotifyBar.svelte`): once Spotify is connected, a song has a bar at the bottom, in thumb reach: a round amber Play / Pause button (on the phone, the player's own play button instead) and a line saying what's happening ("Playing on iPhone, the lyrics follow"). Play starts the song on your Spotify from the line you're on, and the lyrics follow it: the app asks Spotify how far in it is every 2 seconds while it plays (5 otherwise, and not at all while the page is hidden) and counts on in between (`frontend/src/lib/follow.ts`), taking each answer as of halfway through its round trip, and steering towards it by running up to half again as fast or slow, never stepping back, unless it's more than 1.5 s off, moving the sung line and scrolling it to the middle. A tap on a line jumps the song there: the lyrics move to that line at once but wait at its start, asking Spotify every half second, until Spotify says it's there, then count on from where it is, so they never run ahead of the song or jump back and forth. Played from Spotify itself, the song is recognised too. Switch to another track in Spotify while a song is open, and when it's a song in your library, the app opens that song, and its lyrics follow from there; a track not in your library leaves the song as it is, and so does opening a song while another plays, until you switch. The page is a Spotify player too (Spotify's Web Playback SDK, shown among your devices as Utanabi), so with nothing playing anywhere, Play plays the song right here, and the bar says "Playing here". When the page can't play (a browser without the protected audio Spotify needs, no Premium, or a connection made before the streaming permission, when the page doesn't try, and the bar and Settings suggest reconnecting), Play uses your Spotify app, and so does a play the page's player fails to start; with no Spotify open anywhere, it asks you to open it in a sheet of the app's own, whose button is the track's open.spotify.com link (no "Open in Spotify?" prompt), and coming back to the page starts the song. Lyrics without times can still be played, but don't follow. A stopwatch button opens **Lyrics timing**, to shift a song's lines with a slider (5 seconds either way, in tenths, with − and + for single tenths; the lines move as you slide, and it saves when you let go), or by tapping Now as the next line starts, for lyrics timed for another version of the song; the bar suggests it when their length is off the track's. When the lyrics are timed for another length than the track, the sheet also looks for lyrics timed for the track (`frontend/src/components/LyricsForTrack.svelte`: synced, within 1.5 s of its length) and offers to add them: hand-timed lyrics differ line by line, so another version's never line up with one offset (Shinunoga E-Wa's 3:11 lines sit 0.4 to 1.8 s off the 3:06 ones).
- **The YouTube panel** (`frontend/src/components/YouTubePanel.svelte`): in server mode a song can play along with its YouTube video instead, chosen under **Play along with** in the song's More sheet or menu (Spotify or YouTube, remembered on the device; whichever is there when only one is). On the phone the video sits at the bottom, 200px tall (YouTube asks for at least 200 by 200; on the desktop it's large or small, above), with the same row under it: the amber Play / Pause, what's happening, the stopwatch for Lyrics timing, and a link button to choose the video, by pasting a YouTube or YouTube Music link, or finding it again when the server can search. The lyrics follow the video exactly: the page reads the player every frame, steering the clock between its readings as for Spotify. Play starts from the line you're on; a tap on a line jumps the video there.
- **The sweep:** while the lyrics follow Spotify or YouTube, the sung line fills from left to right as it's sung, from `--fg` to the highlight colour, `--link`, with a soft edge (the global `.sweep` class in `app.css`, drawn every frame). A line with word times, found in the AMLL TTML DB or tapped by you, sweeps each word from when it starts to when the next does; words between two timed ones share that time by their beats, and the last word gets at least its beats at the song's pace, never past the next line's start (`pieceStarts`, `timedSweep`). Without word times, lyrics only give a time per line, so each word gets a share of its line's time by its beats, the kana of its reading (`frontend/src/lib/sweep.ts`): 羅針盤 is らしんばん, five beats. A line ends a breath before the next starts (12% of the gap, at most 0.7 s), unless its gap is past what its beats take at the song's own pace 1.3 times over (at least 1.5 s), when the rest is taken to be a pause or an instrumental and the sweep ends there. Its last note takes a beat more, since singers hold it. The pace is measured once per song (`songPace`): the middle time per beat of its lines from each start to the next, kept between 100 and 600 ms (400 when there aren't enough lines to tell). These settings are tuned on real word timings, Japanese songs timed by hand, and `sweep.real.test.ts` scores them on songs they weren't tuned on, given each line's exact start: each character starts about 0.32 s from when it's sung on average, against 0.58 s for an even split to the next line. With LRCLIB's own line times and the app's readings, on 108 hand-timed songs, it's about 0.47 s, and 0.8 s or more for the worst tenth of words: within a line it can't know a held note or a rushed phrase, which is what word times are for. Furigana keep their own colour. With English on, the sung line's English sweeps too, as one run across however many rows it wraps to, by how far through the whole line the singing is, each piece counting for its beats (`lineProgress`), since its words don't line up one for one with the Japanese. What's still to be sung keeps the English's own `--muted`, so it never outshines the lyrics.
- **Up next and autoplay** (`frontend/src/lib/queue.svelte.ts`, record 0031): a song opened from a list (a Library row, the desktop table's Enter, double-click, or details pane Play, a playlist's row or its Play) keeps that list as what plays next, as it was sorted, searched, and filtered, and reads its next page with the same request and cursor only when it nears the end of what the list had read. On the phone, one short line over the seek bar says "Up next" and the title (`--muted` label, the title in 600, ellipsed) with a Skip pill, 32px drawn and a full tap target to a thumb; Previous song, Next song, and the Autoplay switch are the first group of the More sheet, under "Playing from Favourites" (or the list's name). On the desktop, the song's player bar has Previous song, "Up next" over the title (or "Nothing after this"), and Next song before Pin line, with Shift+P and Shift+N, in place of the keys hint. When a song ends (YouTube's player says ended; Spotify, near the track's end, stops or moves on, `trackEnded` in `lib/follow.ts`) and Autoplay is on, the next song opens and plays from the top, read ahead while the one before played so it shows at once, never a skeleton; Spotify's own next track isn't followed then. A browser that won't start a new video by itself (an iPhone's) gets 4 seconds, then the line says "Tap Play to start this song" (the desktop's bar, "Press Play to start"). A song opened any other way has no list, and nothing plays after it. Autoplay is on by default, remembered on the device, and switched in the song view (the phone's More sheet, the desktop's View menu) and in Settings › Playback.
- **Tapping along:** Tap along, in Word timing (the phone's More sheet, the desktop's More › Word timing…), puts a panel over the player at the bottom of the screen (on the desktop, at the foot of the lyrics): a note naming the line and how many of its words are timed, Done, and a wide Tap button (72px tall) within thumb reach. A tap lands on press (`pointerdown`), not release, so it's as close to the word as a finger can be; a keyboard press of the button counts too. Each tap times the next sung word of the line being sung (`frontend/src/lib/taps.ts`), the sweep follows the taps at once, and a line is saved when all its words are tapped or the song moves on. Tapping a line again starts it over, so fixing one line is playing it and tapping it again.
- **Back to the song** (`frontend/src/components/ReturnBar.svelte`, with `frontend/src/lib/nowPlaying.svelte.ts`): leave a song while its lyrics follow Spotify or YouTube, and every other screen shows a slim bar at the bottom, in thumb reach: an amber tile (three bars rising and falling while it plays, still with reduced motion), the song's title, "Playing on Spotify" or "Paused", a chevron, and × to hide it. A tap opens the song at the line you were on (`#/song/<id>/line/<position>`), where the Spotify bar picks the song up again. While Spotify is connected, the bar asks what's playing every 15 seconds, on each move to another screen, and when the page comes back into view: it says Paused when Spotify is paused, shows a song of yours you started in the Spotify app, and goes when nothing of yours plays. YouTube's player lives in the song view, so its video stops when you leave and the bar says Paused. Its height is `--return-bar` on the page, which `.screen`, `.actions`, and the Library's dock make room for, so it never covers a screen's own bottom bar.
- **Toasts** (`frontend/src/components/Toaster.svelte`): what happened after you did something, just under the top bar, over everything, so they never cover Back or the bar's buttons: a `--surface-strong` card, 52px tall at least, with a round icon (a circled check in `--success`, a circled "!" in `--danger`, with a `--danger` edge, a circled "i" in `--link`), the message, an optional action link (such as "See all" after pinning a line), and a 44px Dismiss. They drop in, still with reduced motion. Where errors show and how long toasts stay is in [errors](errors.md#where-a-message-shows-in-place-or-as-a-toast).
- **The update card** (`frontend/src/components/UpdateNotice.svelte`), in the desktop and Android apps only: when a newer Utanabi is out, Settings' Updates card in the bottom right, over the page (above the return bar when there is one), at most 340px wide, with a 44px close button in its corner. It stays until you update or close it; a closed one stays closed until the next version, and once an update is installing or ready to restart it can't be closed, so Restart isn't lost. The app asks when it opens and every hour after.
- **About** (`#/about`, from Settings): the app's name, version, and platform, then the sources in full. Back goes to Settings.

## Credits

The full credits live on the About screen, reached from Settings. It lists every source the app's data asks to credit, from `AboutService.Info`: LRCLIB, JMdict (EDRDG, CC BY-SA 4.0), and the IPA dictionary with its no-warranty notice.

Every other place credits JMdict in one quiet `.footnote` line, "Definitions from JMdict · Sources", linking to About. It shows under the lyrics while "Word by word" is on and the song has dictionary meanings, at the foot of Learn's "Read the line" when it lists new words, and in the Pinned screen's meanings, since the licence asks for a credit on every page that shows dictionary words in server mode. A sheet doesn't repeat it: the page it opens on already credits it. Search ends with a matching footnote for LRCLIB. Never put a credit paragraph on a working screen; link to About instead. The one exception is the dictionary's own pages, which are JMdict itself: they end with its full credit, small and muted.

## Shared pieces

**The kit** (`frontend/src/components/kit/`), on the tokens, for every new screen: `Button` (primary, secondary,
quiet, danger; a link with `href`), `Card` (a surface with a hairline; `flush` for rows), `ListRow` (label, hint,
value, a trailing control, a chevron when it opens something), `Switch` (on or off at once), `Segmented` (one choice
of a few, a radio group with arrow keys), `EmptyState` (what it's for and one action), and `Skeleton` (stand-in rows
after 300ms). Each sizes itself for the interface: thumb-sized on the phone, denser under
`data-interface="desktop"`. `kit.test.ts` renders each one and checks its markup and roles.

The floating pieces: `Sheet` (the phone's bottom sheet, with a grab handle, a title, and Close; phone only),
`Dialog` (the desktop's centred dialog, with Cancel beside the action; Enter runs it, though never while an input
method is composing, and Escape cancels; focus starts on Cancel when the action removes something and goes back to
what had it), and `toast.undo(text, undo)` (a toast with Undo that stays about 8 seconds). Prefer Undo to a dialog
for anything that can be undone.

The desktop's menus and hints, on [Bits UI](decisions/0017-bits-ui-for-desktop-menus-and-tooltips.md) (headless,
so the look is ours): `Menu` (a button that opens a list of actions under it), `ContextMenu` (the same list at the
pointer, on a right-click inside its children, or the keyboard's menu key), `Popover` (a small panel beside its
button, for a few controls), and `Tooltip` (what a control does and its shortcut, "Play  Space", after the pointer
rests on it half a second or as soon as the keyboard focuses it). A menu's entries are `{ label, onselect, shortcut?,
danger?, disabled? }` or `{ separator: true }` (`kit/menu.ts`); the shortcut is only shown, and the screen binds the
key. Bits UI gives the keyboard: the arrow keys, Home and End, Enter, Escape, and typeahead, with focus back on the
button after. Each floats on one surface (`kit/floating.css`): `--surface`, a 1px `--hairline-strong` border,
`--radius-control`, one soft shadow, `--text-small`, items 28px tall with the highlighted one tinted with the accent,
appearing in `--duration-quick` (at once with reduced motion). A button trigger is a kit `Button`; `trigger` swaps in
an element of your own, spreading the props it's given. Desktop only: the phone uses a `Sheet`, and never relies on
right-click or hover, so every action in a context menu is a button or a menu item elsewhere too. Screens import
these, never `bits-ui` itself.

All in `frontend/src/app.css`:

- `.screen`: one column, centered and capped at 640px on wide screens, padded for the safe areas.
- `.topbar`, `.topbar-title`: the sticky top bar every screen starts with.
- `.page-title`: a large screen title, such as "Library".
- `.actions`: the bar at the bottom of a screen, within thumb reach. It sticks to the bottom while the page scrolls.
- `.sheet`: the bottom sheet's `<dialog>`, used through `components/Sheet.svelte`.
- `.chip`, `.chip.accent`: a small label, such as "Synced".
- `.footnote`: a one-line credit in small muted type, centred.
- `.button`, `.button.primary`, `.button.danger`: buttons and button-styled links, at least 52px tall.
- `--focus-ring`, `--focus-offset`: the focus ring, 2px of `--link` 2px out, drawn on `:focus-visible` everywhere. A
  control that rings something else (a label round a hidden radio, a search field's box) uses the same tokens, so
  there's one ring, never two; a row in a list draws it inside with `calc(-1 * var(--focus-offset))`.
- `.chrome`, `.selectable`: on desktop, chrome (controls, labels, navigation, toolbars) can't be selected and keeps the
  arrow cursor; mark other chrome `.chrome`, and content inside a control that people may copy (a lyric line or word
  that's a button) `.selectable`. See "Text and cursors like an app" in [ui](ui.md#desktop-rules).
- The desktop's shortcut sheet (`components/desktop/ShortcutSheet.svelte`), opened with ?, lists every shortcut in
  the registry (`lib/shortcuts.svelte.ts`); [ui](ui.md#how-the-code-is-split) says how to add one.
- `.icon-button`: a 44px round button for an icon, such as Back. It always has an `aria-label`.
- `.alert`, `.muted`: an error message, and secondary text.
- `.error`: a field's error message, shown under the field.
- `.empty`, `.empty-title`: an empty state, a card with a bold title and a line of help.
- `.visually-hidden`: text for screen readers only, such as a label the layout shows another way.

Use these instead of styling the same thing again in a component.

## Loading

Two kinds, for two kinds of wait:

- **Skeletons, for content whose shape is known.** While the library, a song, the study word list, or About loads, the screen draws stand-in content (`frontend/src/lib/placeholders.ts`) through its own markup, the same row snippet, line template, and `Interlinear` component the real content uses, with the text drawn as shimmering bars (`.ph` in `frontend/src/app.css`, one bar per line of text, furigana included). So a skeleton always has the real layout's shape: its fonts, line heights, and the reading aids that are on (furigana, romaji, the word cards). A change to a screen's layout changes its skeleton with it; never hand-size a skeleton. Only the amounts of text are made up, and they're fixed. A skeleton appears only once a load has taken 300ms (`.skeleton-wait`), so a quick load shows nothing; it's inert and hidden from screen readers, which get a visually hidden status ("Loading your songs") instead. With reduced motion on, it doesn't shimmer.
- **A list seen before shows at once.** Going back to the Library, or between its segments and sidebar places, shows the rows it showed last while it reads them again (`lib/library.svelte.ts`, with `PagedList.show`), and the places a tap away are read as the Library loads, so only the very first open can show a skeleton. Learn does the same with its summary (`lib/learn.svelte.ts`). What's kept is per account, only for the list as it started (no search, filter, or other sort), and only while the page is open.
- **The firework, for work being done.** Building a song has no shape to preview, so it gets the animated mark (below). Opening a song starts with the lyric skeleton; when the open runs past 1.25 seconds, which happens when an older song is built the first time it's opened, the firework fades in over it with "Building this song…".

## The name: 歌那火

The app's name is written 歌那火 with furigana, うた・な・び (`frontend/src/components/Wordmark.svelte`, on the Library without the tab bar, the sign-in screen, and About): 歌, song; 那, there for its sound; and 火, fire, read bi as in 花火, hanabi, fireworks. Song fireworks, like the mark. 歌 is in `--link`, 那 in `--fg`, and 火 in `--spark` with a soft glow. Screen readers hear "Utanabi".

## The mark: the visualizer peony

Utanabi's icon is a firework whose rays are a sound spectrum, around a small spinning record: amber, strong amber, and a pink spark, slightly rough as if drawn by hand. The concepts are on the canvas "Utanabi icon concepts" on claude.ai (Firework C).

- **The loader** (`frontend/src/components/Firework.svelte`, with its rays in `frontend/src/lib/firework.ts`): 44 thin rays, each jumping on its own rhythm, the flower turning slowly and kicking at 120 bpm, glitter twinkling past the tips, and an SVG filter that wobbles every line. It has no background of its own: it's drawn straight on the screen in the mode's colours (`--link`, `--link-strong`, and `--spark` for the rays, `--fg` among the glitter, and the record in `--surface-strong`), so it works on a light or dark screen in every palette. With reduced motion on, it holds still and the wobble is left out.
- **Building a song** (`frontend/src/components/SongBuilding.svelte`): while Save song or a search result's Add runs, the screen shows the loader and "Building <title>". It shows at once and stays up for at least 1.2 seconds, one full bloom (`frontend/src/lib/hold.ts`), so a fast save shows the firework for a moment instead of a flicker. Opening a song shows a smaller one over its skeleton when the open runs long (see "Loading").
- **`--spark`** is the pink of the mark, one per palette. It's a graphics colour, never text: `theme.test.ts` checks it, `--link`, and `--link-strong` at 3:1 on `--bg` and `--surface`, in both modes.
- **The app icon** is `build/appicon.svg`: 24 rays alternating long and short, so it reads as a spectrum when small. `build/appicon.png` and the Android launcher icons are rendered from it, and `wails3 task common:generate:icons` makes the macOS `.icns` and Windows `.ico` from the PNG. The Icon Composer layer for macOS 26 is `build/appicon.icon/Assets/peony.svg`; building its `Assets.car` needs Xcode's `actool`, so `build/darwin/Assets.car` is left out until it's made on a Mac with Xcode, and macOS uses the `.icns` meanwhile.
- **The favicon** is `frontend/public/favicon.svg` (12 thick rays) with PNGs at 32 and 16 pixels; the 16 comes from `build/favicon-16.svg`, which has only 8 rays. `apple-touch-icon.png` is the app icon at 180.

## Mockups

The design came from the mockup canvas "Utanabi mobile mockups" on claude.ai (row B, "Night stage"). The canvas also has other styles worth borrowing from later, such as colour-coded grammar and a word-by-word gloss.

## Study

A song's flashcards, opened from the cards button in the song's top bar. Each card is one word with the meaning it has in the song. You look them over first, then take the quiz.

### Learn and today's review

Learn (`#/learn`) is the space for studying, its state in `lib/learn.svelte.ts` (from `Study.Overview`) and the
streak line in `lib/studyDay.svelte.ts`.

- **On the phone** (`screens/phone/Learn.svelte`, the Learn tab): the large "Learn" title with the streak line beside
  it; a Your words card, a bar in `--success` (learned), `--accent` (learning), and `--surface-strong` (new) over the
  three counts; Songs you're studying, the three studied most lately, each with "41 of 96 words" and a thin bar in
  `--success`, opening its study screen (how many there are in all beside the heading, when that's more); a tile for
  each resource and tool that exists (Pinned lines, with how many are due; the grammar guide, kana chart, and
  dictionary join as they're made, never as dead tiles; the Grammar guide, Kana chart, and Dictionary follow it, two
  to a row); and at the foot, in thumb reach, the one accent button,
  "Start today's review · 32 cards". With nothing due it's a quiet "Nothing to review now" instead. The tab's badge
  counts the same cards (`Study.Due`), hidden while you're on Learn.
- **On the desktop** (`screens/desktop/Learn.svelte`, Learn › Today, the sidebar's Today, Ctrl or Cmd+2): a toolbar
  with "Today", the date, and the streak line on the right; then a grid of cards, three columns (two in a narrow
  window), at most 1200px wide: Today's review across two columns (the words due and the pinned lines due as large
  numbers, Start review, the one accent button, which Enter presses while the focus isn't on another control, and
  where they're from: "From 夜明けのメロディ (14), 雨上がりの街 (10), and your pinned lines."), Your words (the same bar, and
  the counts as a list), Songs you're studying across two (a table: the song, opening its study screen, words learned
  with a small bar, and Next: "14 due now" or "Review in 3 days"), Learned per week (a column for each of the last 8
  weeks, this week's in `--success`, the rest `--surface-strong`, described for screen readers, over "34 this week,
  your best yet"), and along the foot a card for each resource and tool. The review opens under a breadcrumb, Today /
  Review. The sidebar's Today counts what's due, word cards and pinned lines together.
- **Today's review** is everything due: the word cards due across your songs (being learned, or learned and come due
  for review; never new words), then the pinned lines due. Start goes to `#/review` (`screens/Review.svelte`), which
  asks the word cards on the quiz's own card (`WordCard`), each with "From <song>" over it and its line's furigana, in
  sessions of ten with three in play, the longest due first. A card leaves once it's learned again or reviewed right.
  Between sessions, "Another session"; when the words are done, "Practise 3 lines" opens `#/pinned/practice`, the
  Pinned lines practice started on arrival. With no word due, Start goes straight there. Record 0032.
- **Loading:** a skeleton of the cards after 300ms on the first open only; opening Learn again shows what it showed
  last at once while it's read afresh. A failure with nothing to show says so, with Try again.

### Learn › Words

`#/words`, every word in your songs (`Study.WordPage`), its state in `lib/wordList.svelte.ts`. Reached from the Your
words card's See all (on both), and on the desktop from the sidebar's Words (Ctrl or Cmd+3).

- **Segments, All, Learning, Learned, New,** each with its count (`kit/Segmented` with a detail: two short lines on the
  phone, inline on the desktop). The counts follow the search, song, and part of speech, never the segment. A segment
  with nothing in it says so in its own words ("No words learned yet"); a search or filter that matches nothing is
  "No results" with Clear.
- **Search** over words, readings (in either kana script or romaji), and English meanings, on the server; **chips**
  for the song (a search over your library, so it holds 10,000 songs: a sheet on the phone, a popover on the desktop,
  `components/SongPicker.svelte`), the part of speech, and the sort (Due first, or Reading). On the phone the chips
  keep their widths and the row scrolls sideways in its own box when it's wider than the screen.
- **Each word** shows its reading over it, its meaning in your songs, its step toward learned as dots
  (`components/WordStep.svelte`: one per right answer in a row it takes, `--accent` while learning, `--success`
  once learned, named "2 of 3 in a row" for screen readers; the desktop adds "2/3"), and its next review ("Due now",
  bold, "In 3 days", or "New").
- **Practise the ones due now** is the one accent button: the phone's at the foot, over a hairline, in thumb reach; the
  desktop's in the toolbar (Enter). It's today's review (`#/review`), not a review of the filtered words, so it counts
  every word due across your songs whatever's filtered, and says "Practise all 48 due now" while a search, song, or
  part of speech narrows the list. With none due it's a quiet "Nothing due now".
- **A word's details:** on the phone a tap opens the word sheet (`WordSheet`) with "In your songs" for its meaning and
  a Your progress list under it (step, next review, answers, part of speech); on the desktop the selected row (a click,
  or ↑ and ↓) shows the same in a details pane on the right, as the Library's does, shown by itself where there's room
  and toggled by Details.
- **Scale:** read 50 at a time by cursor; the phone's list scrolls with the page (`VirtualList` with `page`), so the
  filters scroll away and the rows get the room, and the desktop's table scrolls in its own box, both drawing only the
  rows in view. The list as it opens (All, due first, nothing searched) shows at once when it opens again, and a
  segment, filter, or sort change keeps the rows shown, dimmed, until the new ones come, never a skeleton.

### Learn › Grammar guide

`#/grammar`, every grammar point in the list built into the app (`internal/dictionary/grammar.json`, through
`Grammar.Points`), its state in `lib/grammar.svelte.ts`; `#/grammar/<id>` is one point. Reached from the Learn tab's
tile and Today's card, the desktop sidebar's Grammar guide (Ctrl or Cmd+5), and a grammar point's title in the word
sheet or pane (`WordDetails`), which opens its page.

- **The list** is the points in their groups, Particles, Conjugations, and Patterns, each headed in small capitals
  with how many; a row is the pattern in Japanese, bold, then its title, and on the phone its meaning under them in
  one muted line. It's about a hundred points that grow only by hand, so it's read once and searched in the page: by
  title, meaning, or ID in English, or by its pattern in either kana script or romaji ("ga" finds が, "teiru" finds
  〜ている). A search that matches nothing is "No results" with Clear. The search stays while you go to a point and
  back.
- **A point** (`components/GrammarPointDetails.svelte`, on the phone's page and in the desktop's pane): the pattern
  large, its kind in small capitals, what it means in bold, How it's used (`components/GrammarExplanation.svelte`, the
  explanation in steps with its examples set apart, as the word sheet shows it), How it's formed for a conjugation,
  its Standard form (teru's is teiru) or Other forms as links, and In your songs.
- **In your songs** is the lines of your songs that use the point (`Grammar.Examples`), by song title, once each where
  a chorus repeats it, read 30 at a time with Show more lines, and counted ("48 lines"). Each line is written as your
  Reading says (furigana, kanji only, or kana only), the words that carry the point underlined in `--link`, with the
  song and artist under it, and opens the song at that line. With none, it says so; while they're read the first
  time, a skeleton of three lines after 300ms; a point opened again shows its lines at once while they're read afresh.
- **The phone** has the list under a back to Learn, and each point on its own page under a back to the guide, its
  title in the top bar. **The desktop** has a toolbar (Grammar guide, how many points, the filter field with Ctrl or
  Cmd+F), the list in a pane on the left with the point selected marked as current, and the point beside it, at most
  720px wide; ↑ and ↓ move through the list as it's shown, changing the address in place so Back leaves the guide.
  With none selected, it asks you to choose one.

### Learn › Kana chart

`#/kana`, hiragana and katakana with their readings, from a table in the page (`lib/kanaChart.svelte.ts`; it never
changes, so there's nothing to load). Reached from the Learn tab's tile and Today's card, and the desktop sidebar's
Kana chart (Ctrl or Cmd+6).

- **Hiragana or Katakana,** a segmented control, remembered on the device (hiragana until you choose); katakana is the
  hiragana 0x60 code points on, so there's one table.
- **Three charts,** each headed in small capitals with a line about it: Basic sounds (gojūon, the 46, in rows of a, i,
  u, e, o, with gaps where a row has none), Dakuten and handakuten (the 25 voiced and p sounds), and Combinations
  (yōon, the 33 with a small ゃ, ゅ, or ょ). Each kana is a button (`components/KanaGrid.svelte`) with its reading
  under it, in modified Hepburn as the app's romaji writes it: shi, chi, tsu, fu, ji and zu for ぢ and づ too, and を
  said o.
- **A kana large** (`components/KanaDetails.svelte`): the script chosen large, the other beside it smaller, "Said
  tsu", and a note where the reading needs one (を, ぢ, づ, ん, and は and へ as particles). On the phone a tap opens it
  in a sheet; on the desktop a click shows it in the pane on the right, the kana marked.
- **The phone** has the switch under the top bar, kept in view as the charts scroll, and five kana to a row, each at
  least 60px tall. **The desktop** has the switch in the toolbar (H and K), and the basic sounds beside the other two
  charts where there's room, one column in a narrow window.

### Learn › Dictionary

`#/dictionary`, any word of JMdict, in your songs or not (`internal/features/lookup`), its state in
`lib/dictionary.svelte.ts`; `#/dictionary?q=<query>` runs a search on arrival and `#/dictionary/<entry>` is one word.
Reached from the Learn tab's tile and Today's card, the desktop's Ctrl or Cmd+D (from anywhere, with the cursor in its
search), the search palette's "Look up “<query>” in the dictionary", and the same row on the search screen. It has no
place in the sidebar, whose Learn group is full; on the desktop the sidebar marks Today, and a breadcrumb, Learn /
Dictionary, says where you are.

- **The search** finds a word by how it's written (空), how it's read, in either kana or in romaji (そら, ソラ, sora), or
  what it means in English (sky), on the server, best match first: the word itself, then words that start with it, then
  meanings, each with common words first (decision 0034). Results come 50 at a time as you scroll, counted ("74
  words"). A row is the word as it's usually written, bold, its reading when that's different, and its first meaning
  in one muted line. Before anything's typed it says what you can search by; nothing found is "No results" with Clear.
  The search and its results stay while you go to a word and back, and show at once when the dictionary opens again.
- **A word** (`components/DictionaryEntry.svelte`) is drawn as the word sheet draws a word of a song (`WordDetails`):
  the word large with its furigana, its reading and romaji, the grammar points it stands for when it's a particle or
  another function word (に is Place of being, Point in time, and the rest), each a link to the guide, every meaning
  with its parts of speech in words, and Spellings and readings when it has more than one (each with Common or its
  note, such as "rarely used kanji form"; search-only spellings are left out). Then In your songs, the lines of your
  songs that use it, as the grammar guide shows a point's (`components/SongLines.svelte`), the word underlined. A word
  seen before shows at once while it's read afresh.
- **Credit:** the dictionary's pages are JMdict itself, so they end with its full credit (`dictionary.Attribution`,
  from `Lookup.Status` and each word) and a link to About's Sources, small and muted, at the very foot.
- **Without `dictionary.db`** the page says "The dictionary isn't installed", that looking up words needs it, and that
  everything else works without it; there's no search field.
- **The phone** has the search under a back to Learn, the dictionary's size under the title, and each word on its own
  page under a back to the results. **The desktop** has a toolbar (the breadcrumb, the dictionary's size, and the
  search field with its Ctrl or Cmd+D), the results in a pane on the left with the word selected marked as current,
  and the word beside it, at most 720px wide; ↓ from the field goes to the first word, and ↑ and ↓ move through the
  list, changing the address in place.

### The word list

`frontend/src/screens/Study.svelte`, `#/song/<id>/study`. Looking changes no progress; only the quiz does.

- **The list** shows every card in the order it's first sung: the word, its reading under it (when it has kanji), the song's meaning, and its streak as dots. A segmented control picks "To learn" (cards not learned yet, the default) or "All" (the default once every card is learned). The helpers are in `frontend/src/lib/studyList.ts`.
- **One card at a time** (`#/song/<id>/study/<cardId>`), opened by tapping a row or "Flip through": the reading in amber over the word, large, then the song's meaning, the word's other meanings, the line it's sung in with the word underlined, and its progress ("Not quizzed yet", "1 of 3 in a row", "Learned"). Previous and Next sit in the bottom bar, and a sideways swipe or the arrow keys do the same. Stepping replaces the card in the history, so Back returns to the list, which scrolls to the last card seen. On the last card, Next becomes "Quiz me".
- **"Quiz me"** sits in the bottom bar of the list.

### The quiz

`frontend/src/screens/Quiz.svelte`, `#/song/<id>/quiz`. It asks the way WaniKani asks:

- **The front** is the word in its dictionary form, large, over the line it's first sung in with the word underlined in dotted amber.
- **Reading, then meaning.** The reading is typed in kana: WanaKana's kana input turns romaji into hiragana as it's typed (`naoru` becomes なおる), and kana from a Japanese keyboard goes straight in. A word written only in kana has no reading to ask. The meaning is typed in English, and any of the word's meanings counts, ignoring case, punctuation, notes in parentheses, a leading "to", "be", "a", "an", or "the", and a small typo (`frontend/src/lib/answers.ts`).
- **Right goes straight on; wrong waits.** A wrong answer turns the field red and shows the right one, with "I was right" for a typo or synonym the check missed. Enter goes on either way.
- **The back** shows the reading, the song's meaning, and the card's streak as dots ("1 of 3 in a row"). A card is right only when every question on it is. Enter, or Next card, saves the answer (`Study.Answer`).
- **Sessions of ten, three in play** (`frontend/src/lib/studyQueue.ts`), so there's never too much at once. A session takes ten of the cards not learned yet, the ones already tried first, then the rest shuffled, and keeps only three of them in play: a right card goes to the back of the three, a wrong one comes back after the others, and only when one is learned (right three times in a row) does the next come in. Above the card, "This session: 2 of 10 learned" and "5 to come". When the ten are learned, "Session done" offers a break or "Another session".
- **A little spaced repetition.** A learned card comes back for review a day later, then after 3 days, a week, 2 weeks, a month, and 3 months. A session takes the cards due for review first, then the ones already tried, then new ones. One right answer is a review ("Right · reviewed, it comes back later") and it leaves; a wrong one sends it back to learning ("Wrong · back to learning"), in play until it's right three times in a row again. The word list says when each is due ("Learned · review in 3 days"). When everything is learned and nothing is due, the quiz says when the next review comes up, and "Review all again" goes round them anyway, ten at a time.
- **Furigana, if you want it.** A ふりがな switch at the card's top right, off at first and remembered on the device (`frontend/src/lib/quizFurigana.ts`), puts furigana over the line the word is sung in, from the song's own lines, so your sung readings show too. Over the word itself it waits until its reading has been answered, so it never gives the answer away.
- **One answer field for the whole session,** kept focused even while an answer shows, so a phone's keyboard stays up from card to card.

The top bar counts learned cards ("12/39"), with a bar in `--success` under it. Right is `--success` and wrong is `--danger`, in every palette. The card itself is `frontend/src/components/WordCard.svelte`, which the quiz and line-by-line learning share.

### Line by line

`frontend/src/screens/Learn.svelte`, `#/song/<id>/learn`, opened from the stairs button in the song's top bar or "Learn it line by line" at the top of the word list. A song learned in bites, chorus first, since it's sung the most.

- **The parts.** Each part with lines of its own is a heading in amber ("Chorus", "Verse 1") with its progress ("3 of 6 lines"), over its steps: a line each, or a short line with the next. A learned step is dimmed with a ✓; one tried shows its streak ("1/3"). A chorus sung again has nothing new and isn't listed. The bottom bar has Start, Continue (the first step not learned), or "Go over it again".
- **A step** has three stages, named in the top bar ("Chorus · line 2 of 6"):
  1. **Read the line:** the line word by word, as in the song view, with furigana, each word's English under it, and its romaji; then the words first met in it, with their readings and meanings. A tapped word opens the word sheet. "Quiz the words" goes on, or "Test the line" when there are none to learn.
  2. **The words:** each one not yet learned, on the quiz's card, three in play at a time as in the quiz ("New words · 1 of 4 right"). A wrong word comes back; a right one is done for this visit, and its streak grows on the next.
  3. **The line:** the Japanese with furigana, and "Show the meaning", which shows its romaji and word-by-word gloss. "Not yet" and "I knew it" save the answer on the line's card.
- **Done** shows the streak as dots and the part's progress, with "All parts" and "Next line" (the next step not learned) in the bottom bar.

The song view heads each part with its label in small amber capitals ("Chorus", "Verse 2", "Chorus · again").

### Pinned lines

Lines you choose to focus on, from any song: pinned from Learn line by line, kept on the Pinned lines screen (`#/pinned`, in Learn: a tile on the Learn tab on the phone, the sidebar's Learn group on the desktop), and practised there. On for everyone; it was the beta's first feature. An account on the beta has a Beta chip by its name in Settings, and a Beta section listing what it turns on, when anything is still being made.

- **Pinning** is in the song view (Pin line in its player, on the desktop P and a line's right-click menu too) and in Learn line by line: while you're on a line, the top bar's right corner has a pin (`aria-pressed`), filled in amber once the line is pinned, the same place through every stage of it. A tap pins the line whole (both lines, for a short one learned with the next), or unpins it, at once, with a toast that replaces the last one and offers Undo ("Line pinned to Learn", or "Unpinned"): Undo of a pin unpins it, and Undo of an unpin brings it back with its note and progress, since the server keeps an unpinned line an hour for that (`Repin`, record 0028). Unpin on the Pinned lines screen has the same Undo. In the list of parts, a pinned line has a small amber pin. The helpers are in `frontend/src/lib/pins.ts`; the server keeps a pin as a run of characters, so it could hold part of a line later.
- **The list** (`frontend/src/screens/Pinned.svelte`, `#/pinned`): under a back to Learn on the phone, and a breadcrumb, Learn / Pinned lines, on the desktop (Learn / Pinned lines / Practice while practising), every pinned line, newest first, under its song's title (a link to the song), with furigana, your note or else the line's English, and its streak as dots. A tap opens a sheet with its meanings (your note, the line's English, and its words with the meanings they have in the song), the note to edit, "Open it in <song>" (at its line), and Unpin.
- **Practice.** The bottom bar's "Practise 5 lines" (or "Go over them again" when none is due) runs a session the way the line card does: the line with furigana and "Show the meaning", then "Not yet" or "I knew it". Sessions, streaks, and reviews work as in the quiz (`frontend/src/lib/studyQueue.ts`): ten at a time, three in play, learned at three right in a row, and back for review a day later, then longer.

## Sign-in

On a server with accounts (`frontend/src/screens/SignIn.svelte`), nothing shows until someone signs in. The screen is one column, centred: the 歌那火 wordmark, a heading, and a line saying it's a passkey (Face ID, a fingerprint, or the device's PIN) with no password. Then two cards:

- **Make your account:** a line on what happens (pick a username, enter the sign-up code, and the device saves a passkey: no password and no QR code), "Choose a username", "Sign-up code", and "Continue", which checks both. Then "One more step" and **Save passkey**, a tap of its own, which opens the device's passkey sheet straight away: Safari refuses a passkey that isn't asked for straight from a tap. The passkey is made on this device first (the `client-device` hint), so on an iPhone it's one Face ID. "Change username" goes back.
- **Sign in:** a "Username" field whose autofill offers the site's saved passkeys (`autocomplete="username webauthn"`), and "Sign in with a passkey". On a browser that has signed in before, a sign-in waits in the background for a passkey picked from that autofill (WebAuthn's conditional mediation). A first visit never starts one, because Safari won't save a new passkey while one is waiting. The button also offers a passkey from another device, by QR code.

A browser that has never signed in leads with making an account ("Welcome to Utanabi"); one that has (remembered in `localStorage`) leads with signing in ("Sign in to Utanabi"). When the server takes no new accounts, the account card is a line saying so. Field errors show under their field; anything else shows as an alert above the cards.

An **invite link** (`#/join/<code>`) opens this screen leading with making an account, with the invite code filled in: the newcomer picks a username, taps Continue, then Save passkey.

Settings gains an **Account** section when signed in: "Signed in as hana", a note to add a passkey on each device used, "Add a passkey on this device", and "Sign out", which goes back to the sign-in screen at the library's address. A call that finds the session has ended (`unauthorized`) goes back to the sign-in screen too. The desktop and phone apps have no accounts and never show any of this.

## Invites

For admins (`frontend/src/screens/Invites.svelte`, `#/invites`, from "Manage invites" in the Account section of Settings, beside an Admin chip; Back goes to Settings). "Make an invite link" makes an invite and shows its link, once, with **Share** (the phone's share sheet, where there is one) and **Copy link**, and a note that it works once. Under it, "All invites" lists each one: when it was made and by whom, and whether it's unused (until when), ran out, or was used by whom. An unused one has **Revoke**. Anyone else who opens the screen is told only an admin can manage invites.
