# Phone and desktop interfaces

Utanabi has two interfaces over one app: a **phone interface** for touch screens, and a **desktop interface** for a
mouse, trackpad, and keyboard. They do the same things, look like the same app, and are designed separately. The
desktop interface is not the phone interface stretched, and the phone interface is not the desktop one squeezed.

The mockups are on the design canvas "Utanabi phone and desktop redesign"
(https://claude.ai/artifact/9AfDWfMn3eDDPrQ4Fy42Lr). The decision is record
[0016](decisions/0016-separate-phone-and-desktop-interfaces.md).

## The three rules

1. **Functionality is 1:1.** Every feature works in both interfaces, reaches the same data through the same bound
   services, and is found in the matching place (the feature map below). A pull request that adds or changes a
   feature does it in both interfaces, or puts it behind the beta until both are done. Nothing is phone-only or
   desktop-only, except what the platform itself decides (the iPhone share sheet, a desktop app's Update now).
2. **The UI is distinct.** Each interface follows its own platform's conventions: the phone has a tab bar, sheets,
   and big targets in thumb reach; the desktop has a sidebar, panes, menus, hover, and keyboard shortcuts. Never ship
   one interface's pattern in the other (no bottom tab bar or bottom sheet on desktop; no hover-only control or
   right-click on a phone).
3. **The look is uniform.** Both use the same colour tokens and palettes (`themes.css`), the same type faces, the
   same icon set and stroke, the same words for the same things, and the same lyric styling (Night stage: the sung
   line bright, the rest dim). Someone switching from their phone to their laptop knows they're in the same app.

## Which interface shows

- **Phone interface:** a touch screen (`pointer: coarse`), at any width. On a tablet it gets more room (two columns
  where a screen has a list and a detail) but keeps its tab bar, sheets, and targets.
- **Desktop interface:** a mouse or trackpad (`pointer: fine`) and a window at least 1000px wide. A narrower desktop
  window keeps the desktop interface, compacted: the sidebar becomes a rail of icons, and panes stack, but there's
  still no tab bar or bottom sheet.
- The choice lives in one place, `frontend/src/lib/layout.svelte.ts`, which every screen asks. Never choose an
  interface with a media query inside a component.

## Where things live: Library, Learn, You

The app has two spaces, plus your settings. They're joined by the song view, but each keeps to its own job.

- **Library** is for finding, playing, and organizing songs: all songs, favourites, playlists, recently played,
  search and add (a lyrics source, a YouTube or Spotify link, your own lyrics), and sorting and filtering. The song
  view (lyrics following a player, with reading aids) opens from here.
- **Learn** is for studying: today's reviews and new cards, each song's study path (line by line, cards, quiz), your
  words (learning, learned, new), pinned lines, and the learning resources and tools (the grammar guide, a kana chart,
  a dictionary lookup).
- **You** (Settings) is your preferences. On the phone it's one page: a search field and your account card (with the
  app's version) at the top, then the settings people change often, inline with the current value on each row
  (Appearance, Reading, Playback, Study, and Sharing), then rows that open a page for the heavier groups (Account,
  Translation, and About and updates). On desktop it's the Settings window: a search field over the categories, in
  the same order. A value opens a small menu, not a page of its own.
- **Account** holds who you are and how you get in, in this order: Profile (display name; the username can't
  change), Sign-in and security (passkeys, and each signed-in device with its own Sign out), Beta, Your data
  (export), and Sign out. The beta is each person's own choice: a switch they can turn on or off at any time. An
  admin can set it for someone too, from that person's page in Server.
- **Server** is for admins only: people, invites, song tools, and the server's own setup (the YouTube key, the
  translation service for everyone, and making the share-sheet shortcut once). It's reached from You, and it's never
  mixed into anyone's preferences: a setting that changes things for everyone lives in Server, one that changes
  things for you lives in You. A person's actions (the beta, signing out everywhere, suspending) sit on that person's
  own page or pane, never on the list of people.
- **Sharing is for everyone.** Once the server has the share-sheet shortcut, anyone adds it to their iPhone with one
  tap in You › Sharing; on desktop, Settings › Sharing shows a QR code to scan with the iPhone. Only making the
  shortcut, once per server, is an admin's job, since Apple signs only shortcuts shared through iCloud.

**Reading aids serve learning to read.** They're two choices of three, since only one of each can be on: how the
Japanese is written (Furigana, Kanji only, or Kana only) and how much English shows (Off, Lines, or Word by word),
each a segmented control, never separate switches that could contradict each other. Romaji is supported
but secondary, since it lets people skip reading the kana they're learning: it's off by default, never on the song
view's own controls, listed last wherever reading aids are, and says why it's off. There is one set of reading settings, with
two ways in: the song's Reading button and You › Reading show the same switches, and a change in either is a change
to both. They're saved per account (`internal/features/reading`), held by one controller (`lib/reading.svelte.ts`),
and drawn by one component (`components/ReadingChoices.svelte`) in both places.

The song view bridges the two spaces: it shows how far you are with the song and has a "Study this song" action that
opens it in Learn, and pinning a line adds it to Learn. Study things never show in Library (no pinned lines, review
counts, or decks in the song list) beyond a song's own progress, and Learn shows songs only as what you're studying.

### The feature map

| Feature | Phone | Desktop |
| --- | --- | --- |
| Switch space | Tab bar: Library, Learn, You | Sidebar groups: Library, Learn; Settings window |
| Song list, sort, filter | Library tab: the title with its counts, a list with a sort menu (a sheet), and + to add your own lyrics | Library › Songs: a table sorted by its column headers (or the Sort menu), a filter field (Ctrl or Cmd+F), filter chips with how many match and Clear, a details pane with Play and Study this song, and a right-click menu; Shift-click or Cmd or Ctrl-click selects several, to favourite at once (F) |
| Favourites | Library tab, the Favourites segment; a heart on each row and on the song view | Library › Favourites in the sidebar, with its count; a heart on each row and on the song view (F) |
| Playlists | Library tab, the Playlists segment: New playlist and your playlists, each opening its own screen with Play in thumb reach, ⋯ to rename or delete it (with Undo), and each song's ⋯ to move it up or down, take it out (with Undo), or add it to another. Add to playlist from a song's ⋯ in the Library and from the song view's More, as a sheet | The sidebar's Playlists group: All playlists (a page with a filter, a sort, and New playlist), the first few by name with their counts, and New playlist…; right-click one to rename or delete it (with Undo). Drag songs from the table onto one, or right-click › Add to playlist… (a dialog, also in the details pane and on the song view). A playlist is the songs table in its own order: drag rows or Alt+↑/↓ to move them, right-click › Remove from playlist |
| Delete a song | At once, with Undo in a toast: the song view's More sheet, and a song's ⋯ sheet in the Library and in a playlist | At once, with Undo in a toast: the song view's More menu, right-click › Delete song, the details pane, and Delete or Backspace on the selection (in a playlist, those keys take the selection out of it instead) |
| Recently played, Continue | With nothing playing, the mini player above the tab bar offers the song you played last, with the line you were on ("line 49 of 53"), and opens it there; Recently played is the list's sort | With nothing playing, the player bar offers the song you played last the same way; Library › Recently played in the sidebar, with a Last played column in the table |
| Up next and autoplay | A song opened from a list (the Library as sorted, Favourites, Recently played, a playlist) has that list as what plays next. Up next, one line over the song player's seek bar, with Skip; Previous song and Next song, and the Autoplay switch, in the song's More sheet (the player's row is full, and a swipe or long-press would be hidden and fight the seek bar). At a song's end, with Autoplay on, the next one opens and plays; where the browser won't start it by itself (an iPhone), it says "Tap Play to start this song". Autoplay is also in You › Playback | The song's player bar: Previous song, Up next with the title, and Next song (Shift+P and Shift+N), the same autoplay at a song's end ("Press Play to start" when it can't start by itself); Autoplay the next song in the toolbar's View menu and Settings › Playback |
| Find and add songs | Search field at the bottom of Library, just above the tab bar, and the + by the title, both opening the search screen: recent searches and songs, then your songs that match and what's found online, by title, artist, or a pasted link; Add your own lyrics only at its foot, for a song that can't be found (the + goes straight to it only when online search is off) | The search palette (Ctrl or Cmd+K, the sidebar's search, or the Library toolbar's Add a song): recent searches and songs, then your songs that match, Search online, and last, Add your own lyrics, for a song that can't be found |
| Song view | Full screen. The top bar: back, the title and artist, the heart, Study (the song's study screen), and More (a sheet: Previous song, Next song, and Autoplay, then Add to playlist, Play along with, Word timing, Theme, where the lyrics came from, and Delete song). The player at the bottom, in thumb reach, kept short so the lyrics have the room: a seek bar a thumb drags (or taps) along, with the time either side, then one row of icon buttons in three groups, so play sits in the middle: Reading (文A, named for what's on, opening the Reading sheet) and Pin line on the left; previous line, play (the one accent button), and next line in the centre; and Video on the right, which shows or hides the video or Spotify's bar above. The video's row under it shows only when it has something to say; Lyrics timing and Choose the video are in More. Leaving it, the mini player above the tab bar | The sidebar as a rail. A toolbar: Songs / the title and artist (a breadcrumb), the heart (F), the Japanese and English choices and Video (Large, Small, Off; V), Study this song, View (Romaji and its style, the video's size, Autoplay the next song, Reading settings…), and More (Add to playlist…, Learn line by line, Play along with, Word timing…, where the lyrics came from, Delete song). The lyrics, with the video large on the left beside them, or the player in a pane on the right. The song's own player bar across the bottom: the song and Line 12 of 38 · YouTube, previous line, play (the one accent button), next line, and how far through, then for a song opened from a list, Previous song, Up next, and Next song. Theme is in Settings |
| A word's details | Bottom sheet | The word pane: under the video when it's large, else in the pane on the right; a click on a word of the sung line, or ← and →, shows one |
| Reading aids | A Reading button (文A) in the player area, named for what's on, opens a sheet: Japanese (Furigana, Kanji only, Kana only), English (Off, Lines, Word by word), then Romaji, a switch | The same two choices of three as segmented controls in the song's toolbar (Japanese: Furigana, Kanji, Kana; English: Off, Lines, Words); Romaji and its style in the toolbar's View menu and Settings › Reading, which has all of them |
| Video | Above the player, under the lyrics; the player's Video button hides or shows it, and it keeps playing hidden | Large, on the left of the song view beside the lyrics, with the selected word under it; Small, in the pane on the right; Off, hidden and still playing. Video: Large, Small, or Off in the toolbar and the View menu, and V, remembered on the device |
| Today's reviews | Learn tab: Start today's review at the foot, in thumb reach, with how many cards are due (the word cards due across your songs, then the pinned lines due); the tab's badge counts them | Learn › Today (Ctrl or Cmd+2), the first card: words due, pinned lines due, where they're from, and Start review (Enter); the sidebar's Today counts them |
| Words learned and learning | Learn tab, the Your words card (a bar and counts: learned, learning, new) and its See all; Learn › Words (`#/words`): segments (All, Learning, Learned, New) with counts, a search over words, readings, and meanings, chips for the song, part of speech, and sort (each a sheet), each row with its step toward learned as dots and its next review, a tap opening the word sheet with your progress, and Practise the ones due now (today's review) in thumb reach | Learn › Today, the Your words card (See all), and Learned per week, a chart of the last 8 weeks; Learn › Words in the sidebar (Ctrl or Cmd+3): a toolbar with a filter field (Ctrl or Cmd+F), Details, and Practise (Enter); the same segments, Song and Part of speech chips, how many match with Clear, and the sort; a table (Word, Meaning, Part of speech, Step, Next review) with a details pane for the word selected (↑ and ↓) |
| Daily goal and streak | Learn tab, under the title: 12-day streak · 18 of 30 today; the goal in You › Study, Daily goal (10, 20, 30, 50, or 100 cards) | Learn › Today, under its heading, the same line; the goal in Settings › Study |
| Pin a line | The song player's Pin line, for the line you're on, and Learn line by line's pin: at once, with Undo in a toast; tapped again (pressed), it unpins, with Undo that pins it back | The song's player bar's Pin line (P), a line's right-click › Pin line or Unpin line, and Learn line by line's pin: at once, with Undo either way |
| Songs you're studying | Learn tab, a card of the three studied most lately, each with its words learned, opening its study screen | Learn › Today, a table of the five studied most lately: Song (opening its study screen), Words learned, and Next (due now, or when its next review is) |
| Pinned lines | Learn › Pinned lines, a tile on the Learn tab; back goes to Learn; a line's sheet has Unpin, with Undo | Learn › Pinned lines in the sidebar (Ctrl or Cmd+4), under a breadcrumb, Learn / Pinned lines; Unpin with Undo |
| Grammar guide | Learn tab, the Grammar guide tile: `#/grammar`, under a back to Learn, a search (a pattern in kana or romaji, or what it means) over every point in its group (Particles, Conjugations, Patterns) with how many, each opening its own page under a back to the guide: the pattern, what it means, how it's used with its examples, how it's formed, its standard or other forms, and In your songs, the lines that use it (furigana as your Reading says, the words that carry it underlined), each opening the song at that line, with Show more lines. A word's sheet links each grammar point it shows to its page | Learn › Grammar guide in the sidebar (Ctrl or Cmd+5) and a card on Learn › Today: a toolbar with a filter field (Ctrl or Cmd+F), the points in their groups in a list on the left (↑ and ↓ move through it), and the point selected beside it, as on the phone. The word pane links each grammar point to its page |
| Kana chart | Learn tab, the Kana chart tile: `#/kana`, under a back to Learn, Hiragana or Katakana (a segmented control, kept in view as the page scrolls, remembered on the device) over the basic sounds, those with dakuten and handakuten, and the combinations, each kana over its reading; a tap shows it large in a sheet, in both scripts | Learn › Kana chart in the sidebar (Ctrl or Cmd+6) and a card on Learn › Today: Hiragana or Katakana in the toolbar (H and K), the charts side by side where there's room, and the kana clicked shown large in a pane on the right, in both scripts |
| Dictionary | Learn tab, the Dictionary tile, and the search screen's "Look up “…” in the dictionary": `#/dictionary`, under a back to Learn, a search by how a word is written, read (kana or romaji), or what it means, best match first, a page at a time as you scroll, with how many match; each word opens its own page under a back to the results, drawn as the word sheet draws a word (`WordDetails`: its grammar points as links to the guide, every meaning, its spellings and readings), then In your songs, the lines that use it. Without the dictionary installed, it says so | Learn › Today, the Dictionary card, Ctrl or Cmd+D from anywhere, and the search palette's "Look up “…” in the dictionary" (it has no sidebar place, the Learn group being full; Today stays marked, under a breadcrumb, Learn / Dictionary): the search field in the toolbar, the words found in a pane on the left (↓ from the field, then ↑ and ↓), and the word selected beside it, as on the phone |
| Settings | You tab: one page, quick settings inline, heavier groups open a page; search at the top | Settings window (Ctrl or Cmd+,): search over the categories on the left |
| Share-sheet shortcut | You › Sharing: one tap, Add to my share sheet | Settings › Sharing: a QR code to scan with the iPhone |
| Server (admins) | You › Server: people, then each person's page; setup for everyone | Settings window › Server: People, Invites, Setup, Song tools; a person's details pane |
| Account | You › Account: profile, passkeys, signed-in devices, beta, your data, sign out | Settings › Account: the same, with passkeys and devices as tables |
| Beta | You › Account › Try features early, a switch anyone can turn on or off | Settings › Account › Beta |

## Shared rules (both interfaces)

- **Tokens only:** colours from the tokens in `app.css` and `themes.css`, never a hex value in a component. Check
  both palettes' dark and light sets.
- **Type:** the system faces, with Hiragino Sans, Noto Sans JP, or Yu Gothic for Japanese (Segoe UI on Windows, SF on
  Apple, Cantarell or the system sans on Linux). Lyrics keep their Night stage sizes in both.
- **Icons:** Lucide only (`@lucide/svelte`, record 0018), each imported from its own path
  (`import XIcon from "@lucide/svelte/icons/x"`), in `currentColor` at Lucide's 2px stroke with rounded joins, never
  hand-drawn. Its control has a text label or an `aria-label`, and the icon stays `aria-hidden`; an icon that stands
  alone for a state gets `role="img"` and its own label. No emoji or text glyphs as icons.
- **Labels, not riddles:** an icon stands alone only for what everyone knows (play, pause, back, close, search, more).
  Anything else has a visible text label, such as Furigana, Romaji, or English rather than "Aa". A choice people make
  often is on the screen, not hidden in a menu; the menu holds the rare ones.
- **Words:** the same name for the same thing everywhere (a "song", a "playlist", "pinned lines", "words"), in plain
  English, and the same name in both interfaces.
- **States:** every list and screen designs its empty state (what it's for and the one action that fills it), its
  loading state (a skeleton of the real layout after 300ms; nothing before), and its error state (what went wrong in
  plain words, and how to try again), in both interfaces.
- **Feedback:** every action shows a response within 100ms: a pressed state, a toggled control, or an optimistic
  update that rolls back with a toast on failure. A wait past a second shows progress.
- **Built for scale:** design every list as if it held 10,000 rows, because songs, words, people, and pins can.
  Each has a search field, filters for what people sort it by (status, song, role, date), a sort, and a count of
  what matches. Lists load a page at a time (50 to 100 rows) and load more as you scroll, or page on desktop; search,
  filters, and counts run on the server, never by loading everything into the page. An empty result says what
  matched nothing and offers Clear. Desktop tables can select several rows for one action. The pattern, with the
  songs list as the worked example ([decision 0019](decisions/0019-cursor-paging-for-long-lists.md)):
  - **Go:** `internal/common/page`'s `Request` and `Page[T]`. A slice declares a `page.Spec` (its sorts, the first
    the default, and its limits), `Parse`s the request in its use case, and writes its own SQL in `sqlite.go`: the
    total and matched counts, `LIKE ? ESCAPE '\'` on each of `page.Terms` (with `page.Pattern`), an `ORDER BY` ending
    in the row's ID, and a row-value condition after `q.After`, reading one row more than the limit to know whether
    there's a `q.Next`. `songs.Service.ListPage` and `songs.SQLite.SongPage` show it all, with filters as a second
    argument bound into the cursor (`Spec.Parse`'s scope), sorts on several keys, and search by a pasted link
    ([decision 0020](decisions/0020-songs-list-filters-sorts-and-link-search.md)).
  - **Controller:** `lib/pagedList.svelte.ts`'s `PagedList` holds the search, sort, filters, rows, counts, loading,
    and failure, for both layouts. `search` waits for a pause in typing; a newer search, sort, or filter cancels the
    older one and drops its late answer; `loadMore` asked twice asks once; `clear` resets the search and filters.
  - **Components:** `kit/VirtualList` draws only the rows in view (a fixed or estimated row height), in a box of its
    own or, with `page`, scrolling with the page (the phone's Words list), calls `loadMore` near the end, and shows
    the kit `Skeleton` while more come; `kit/NoResults` is "No results" with Clear; the
    list's own `EmptyState` is for a list with nothing in it at all (`PagedList.empty`).
- **Undo over confirm:** an action that can be undone (deleting a song, unpinning a line, removing a song from a
  playlist) happens at once, with a toast that offers Undo for about 8 seconds. Only an action that can't be undone,
  or that affects someone else (suspending an account, removing a passkey), asks first, naming what will happen.
  Forms validate as you leave each field, and defaults are the choice most people want.
- **Colour in proportion:** about 60% background, 30% surfaces and text, and 10% accent; the accent is the exception
  that draws the eye, never the wallpaper.
- **Accessibility, to WCAG 2.2 AA:** text at least 4.5:1 against its background, focus always visible and never hidden
  under a sticky bar, pointer targets at least 24×24px, a way to do anything that's done by dragging without dragging, every control a real
  `<button>`, `<a>`, `<input>`, or `<select>` with a name, screen-reader labels for icon-only controls, and reduced
  motion respected (no slides or sweeps, just the end state).

## Visual style

The look should feel calm and quick to scan: generous space, crisp type, restrained colour, and depth from shade and
hairlines, not decoration. These values are the target for the screens as they move to the split; they become tokens
in `app.css` (`--space-*`, `--text-*`, `--hairline`), and nothing uses values off the scale.

- **Spacing on a 4px scale:** 4, 8, 12, 16, 24, 32, 48, 64. Phone screens have a 20px side margin and 16 to 24px
  between groups; desktop panes have 24px gutters and content no wider than about 1200px. When in doubt, more space.
- **Grids and cards:** related things sit in cards on a grid, one idea per card (the Learn screen is a bento of
  review, words, songs, and tools), not one long column of text. Cards in a row share a height and line up.
- **Type, one family:** the system sans with its Japanese faces; no second display face. Tight, heavy headings
  over calm body text, and tabular figures for counts and times:

  | Style | Phone | Desktop | Use |
  | --- | --- | --- | --- |
  | Display | 32px, 750, -0.02em, 1.1 | 24px, 700, -0.01em, 1.2 | A screen's title |
  | Title | 20px, 700, 1.25 | 17px, 650, 1.3 | A card's or section's title |
  | Body | 16px, 400, 1.5 | 14 to 15px, 400, 1.5 | Text and controls |
  | Small | 14px, 1.45 | 13px, 1.45 | Secondary text |
  | Label | 13px, 650, 0.06em, upper case | 12px, 650, 0.06em, upper case | Group labels |

  Lyrics keep their own Night stage sizes, larger than any of these.
- **Colour, neutral first:** the background and its surfaces do nearly all the work. The amber accent marks only
  the primary action, the active place in navigation, progress, focus, and the sung line; one accent button per
  view. Green means learned and pink means a favourite, nowhere else. No gradients.
- **Depth from shade and hairlines:** sections part with a 1px hairline (`--hairline`, the text colour at about 10%
  opacity) or one step of background shade (background, then surface, then surface-strong), never thick rules or
  heavy shadows. Only things that float over the page (sheets, menus, dialogs) get one soft shadow.
- **Corners:** 8px for desktop controls, 12px for desktop cards and phone controls, 16 to 20px for phone cards and
  sheets, and fully round for pills and avatars. One radius per kind of thing.
- **Motion that answers:** hover and press respond in about 120ms, panels and sheets move in about 200ms, both
  easing out. Skeletons show the real layout. Focus rings are crisp (2px, the accent, offset 2px). With reduced
  motion, things appear in their end state.
- **Light and dark:** dark is a deep blue-charcoal page with surfaces a step lighter; light is an off-white page with
  white cards, where hairlines do more of the separating than fills. Both use the same accent and the same layout.
- **Few top-level places:** three tabs on the phone, and no more than five sections a group in the desktop sidebar.

## Phone rules

- **One job per screen.** Each screen has one primary action, styled as the one accent button, with a clear order of
  importance below it. Secondary actions go in a menu or a sheet.
- **Thumb reach.** The tab bar, the player, and each screen's primary action sit in the bottom third. The top holds
  the title, back, and at most two icon buttons.
- **Targets** are at least 44×44pt (iOS) and 48×48dp (Android), with at least 8px between them.
- **Text:** body 16px with a line height of about 1.5; nothing a person reads is under 13px; form fields 16px, so iOS
  doesn't zoom.
- **Navigation:** a bottom tab bar of three tabs (Library, Learn, You). A screen deeper than a tab has a back button
  top left; iOS's edge swipe and Android's back button do the same.
- **Details in sheets:** a word, the reading aids, the video choice, and confirmations come up as bottom sheets with a
  grab handle and a close button. A sheet never holds another sheet.
- **One column.** No sideways scrolling of the page. A wide table becomes a list, or scrolls in its own box.
- **Safe areas:** pad with `env(safe-area-inset-*)`; nothing under the notch or the home bar.
- **Platform fit:** iOS and Android conventions where they differ (a switch's look, the back gesture, the share
  sheet). Haptics (`navigator.vibrate`) only where Android supports them, for a correct or wrong answer.
- **Check at 360px wide** first, then 390px and a tablet.

## Desktop rules

- **Sidebar, toolbar, panes.** A left sidebar for the spaces and their sections, a toolbar at the top of the main pane
  for its view's actions and search, and an inspector pane on the right for details. Lists and details sit side by
  side, not one replacing the other.
- **Use the room.** A big window gives the content more space, not more margins: a playing video is large, beside
  the lyrics, not a thumbnail in a corner; tables show more columns; panes sit side by side.
- **Density.** Body text 14 to 15px, controls 32 to 36px tall, rows 36 to 44px. Use the width: tables with columns,
  two or three panes, a readable lyric column (about 720px) with the rest for detail.
- **Pointer.** Hover states on everything clickable, tooltips on icon buttons (with their shortcut), the pointer
  cursor only on links. Hover may reveal a row's quick actions, but each one is also in the row's context menu and a
  keyboard shortcut.
- **Keyboard first.** Every main action has a shortcut on Ctrl (Windows, Linux) or Cmd (macOS): Ctrl or Cmd+K to
  search, Space to play or pause, the arrow keys to move between lines and rows, Enter to open, Ctrl or Cmd+, for
  Settings, Ctrl or Cmd+F to filter the list. Tab order follows reading order, and focus is always visible. A
  shortcut sheet (?) lists them all.
- **Menus.** Right-click a song, a line, or a word for its context menu, with the same actions as its buttons. The
  desktop app's menu bar (File, Edit, View, Song, Learn, Window, Help) carries the main actions and their shortcuts.
- **Dialogs, not sheets.** Confirmations and short forms are centred dialogs with Cancel and the action, Enter and
  Escape working. Settings is a window (or a large dialog in the browser) with categories on the left.
- **Drag and drop** where people expect it (songs onto a playlist, reordering a playlist), each with a menu or
  keyboard way too.
- **Windows.** The app window remembers its size and position, panes are resizable and remember their widths, and
  the layout holds from 1000px wide up to a large monitor, never stretching text lines past about 80 characters.
- **Text and cursors like an app.** The app's chrome (sidebar, toolbars, buttons, labels, tabs) can't be selected by
  accident (`user-select: none`); content people may copy (lyrics, words, meanings, titles) can. Buttons and chrome
  keep the arrow cursor; only links get the pointing hand. Text fields get the I-beam. A few global rules in `app.css`
  do this under `data-interface="desktop"`, so a component needn't: controls, labels, `nav`, `.topbar`, `.toolbar`,
  `.actions`, `.chip`, and anything marked `.chrome` aren't selectable and show the arrow; links show the hand; text
  fields show the I-beam. Content inside a control that people may copy, such as a lyric line or word that's a
  button, takes `.selectable`. Never set `cursor: pointer` on a button.
- **Never freeze.** The window, scrolling, and the player stay smooth whatever is loading: heavy work runs in the Go
  services (bound calls are asynchronous) or a Web Worker, never in a long loop on the page. Long lists render only
  what's on screen. A wait over about 300ms shows a skeleton; one over a second shows progress, and can be cancelled
  where it can take long (adding a song, translating, installing the model).
- **Fast to open.** The window and its shell show at once; screens, the dictionary, and the translation model load
  when first needed, not at startup.
- **Progressive disclosure.** The likely workflow is on screen; the rest is a step away, not gone: the sidebar
  collapses to a rail, the inspector hides, and rarer options sit under More or in a collapsed section.
- **Recognition over recall.** Where you are is always shown (the sidebar's current item, a breadcrumb, the player
  bar's song), and recent things are offered: recent songs and searches in the search palette (Ctrl or Cmd+K), the
  last place in each song.
- **Platform fit.** Windows: Segoe UI, Fluent's focus rectangle and spacing, Ctrl shortcuts, the system title bar.
  macOS: the menu bar, Cmd shortcuts, the traffic lights. Linux: the system title bar and Ctrl shortcuts.

## How the code is split

- **Logic is shared, layout is not.** A screen's data, state, and actions live in a controller in
  `frontend/src/lib/` (a `.svelte.ts` module), used by both interfaces. Each screen has a phone layout and a desktop
  layout, `screens/phone/<Screen>.svelte` and `screens/desktop/<Screen>.svelte`, built from shared pieces in
  `components/` (a lyric line, a word's card, a song row's data) and their own interface's pieces in
  `components/phone/` and `components/desktop/`.
- **`App.svelte` picks the layout** from `layout.svelte.ts`; a screen never checks the interface itself.
- **The phone's tab bar** (`components/phone/TabBar.svelte`, with the mini player above it) shows on every screen
  but the song and its lessons; `lib/tabs.svelte.ts` says which tab each route is under, and `tabBar.shown` lets a
  screen under a tab drop its own links to the other spaces. Its height is `--tab-bar` on the page, and screens keep
  clear of the app's bottom bars with `--bottom-bar` (as `.screen` and `.actions` in `app.css` do).
- **Both or neither.** A pull request with a UI change touches both layouts, or says in its description why only one
  changes (a fix to one interface's own pattern). A new feature updates the feature map above.
- **Keyboard shortcuts** live in one registry, `frontend/src/lib/shortcuts.svelte.ts`, which App.svelte listens to on
  the desktop only. To add one, call `register(id, keys, label, group, handler)` in an `$effect` of the screen or
  component it belongs to and return what it gives back, so the shortcut goes when the screen does:
  `$effect(() => register("play", "Space", "Play or pause", "Song", toggle))`. keys are modifiers then the key,
  joined by +, such as `Mod+K`, `Shift+Mod+P`, or `?`; Mod is Cmd on macOS and Ctrl on Windows and Linux. The
  registry ignores a key while an input method is composing, and a bare key (no Mod, Ctrl, or Alt) while typing in a
  field. The shortcut sheet (`components/desktop/ShortcutSheet.svelte`, opened with ?) lists every registered
  shortcut by group, shown as ⌘K on a Mac and Ctrl+K elsewhere (`formatKeys`), so a new shortcut appears there by
  itself. Today's: ? for the sheet, Ctrl or Cmd+K for the search palette, Ctrl or Cmd+, for Settings, Ctrl or Cmd+1,
  +2, +3, +4, +5, and +6 for the sidebar's Songs, Today, Words, Pinned lines, Grammar guide, and Kana chart (`lib/sidebar.ts`'s `placeKeys`, which the
  sidebar's tooltips show), Enter on Learn › Today to start today's review, on Learn › Words Ctrl or Cmd+F for the
  filter, ↑, ↓, Home, and End to select a word, Escape for none, and Enter to practise the words due now,
  on Learn › Grammar guide Ctrl or Cmd+F for the filter and ↑ and ↓ for the point before or after, on Learn › Kana
  chart H and K for hiragana and katakana, Ctrl or Cmd+D anywhere for the dictionary with the cursor in its search
  (`lib/dictionary.svelte.ts`'s `lookupKeys`; the dictionary has no sidebar place), and on it ↓ from the field and ↑
  and ↓ for the word before or after,
  and on the song view F to add it to or remove it from your favourites, Space to play or pause, ↑ and ↓ for the
  previous and next line, ← and → for the previous and next word (shown in the word pane), V for the video's size
  (Large, Small, Off), P to pin or unpin the line you're on, and, for a song opened from a list, Shift+N and Shift+P
  for the next and previous song in it. The Library's table has the arrow keys (with
  Shift to select more), Home and End, Enter to play, F to favourite what's selected, Ctrl or Cmd+A for every song
  shown, Escape to select none, Delete or Backspace to delete what's selected (with Undo), and Ctrl or Cmd+F for its filter, and in a playlist Alt+↑
  and Alt+↓ to move the selection and Delete or Backspace to take it out; All playlists has Ctrl or
  Cmd+F for its filter and Shift+Ctrl or Cmd+N for New playlist; a handler returns false to pass a key on, so Enter
  and the arrows stay a button's or a menu's wherever the table doesn't have the focus.
- **The search palette** (`components/desktop/SearchPalette.svelte`, over `lib/palette.svelte.ts`) is the desktop's way
  to find and add songs from anywhere: Ctrl or Cmd+K or the sidebar's search opens it, a native modal `<dialog>` with
  a combobox field over one listbox. Before you type it offers your recent searches (with Clear) and the songs you
  opened lately (`lib/recents.svelte.ts`, kept per account by `internal/features/recents`); as you type, your songs
  that match (the songs slice's `ListPage`), Look up what you typed in the dictionary (`#/dictionary?q=`), Search
  online for what you typed (the search screen, `#/search?q=`, since an online search is slow and costs a call to the
  lyrics source), and last Add your own lyrics, the fallback for a song that can't be found. The arrow keys move, Enter opens,
  Escape closes, and focus goes back where it was. The phone has no palette: its Library's search field opens the
  search screen, which offers the same.
- **Playlists** (`lib/playlists.svelte.ts`, over the songs slice's `Playlists` service) hold the list of playlists, the
  changes to one with their toasts and Undo, and the desktop's drag of songs (the page's own, `startSongDrag`, which
  only the sidebar's playlists and a playlist's own rows take). A playlist's songs are the Library's `LibraryScreen`
  with a playlist (`step`, `moveTo`, `takeOut`); `components/AddToPlaylist.svelte` is the picker (a sheet on the
  phone, a dialog on the desktop) and `components/PlaylistName.svelte` asks for a name.
- **The desktop shell:** `components/Sidebar.svelte` has the groups (Library: Songs, Favourites, Recently played; Playlists: All playlists, the first few, and New playlist…; Learn: Today, with how much is due, Words, Pinned lines, Grammar guide, Kana chart (five, the most a group has: the dictionary is reached from Today, Ctrl or Cmd+D, and the palette), and a
  song's study screens while you're on one), each with its count, the current place marked with `aria-current` and
  the accent, and Settings and the account at the foot; it's a rail of icons with tooltips below 1000px wide and on a
  song and its lessons. `components/desktop/PlayerBar.svelte` runs across the bottom of every screen but the song
  view while a song plays or is paused, from `lib/nowPlaying.svelte.ts`, which also asks Spotify what's playing
  (`watchSpotify`) and plays or pauses it (`togglePlay`) for the player bar and the phone's mini player and ReturnBar.
- **Tests for both.** The e2e tests run each flow in a phone project (390×844, touch) and a desktop project
  (1440×900, mouse), and a flow passes in both.
- **Check both, in both themes,** before a pull request: the phone at 360 and 390px, the desktop at 1000 and 1440px.

Most of today's screens are still one layout for both, from before these rules. They move to the split screen by
screen, in the order of the redesign roadmap (#145); About is the first, and the example to follow, then the Library
(`lib/library.svelte.ts`, `screens/phone/Library.svelte`, `screens/desktop/Library.svelte`) and the song view
(`lib/song.svelte.ts`'s `SongScreen`, `screens/phone/Song.svelte`, `screens/desktop/Song.svelte`, with the lyrics
themselves in `components/SongLyrics.svelte` and a word's details in `components/WordDetails.svelte`, which the
phone's word sheet and the desktop's word pane both show).
