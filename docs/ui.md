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
- **You** (Settings) is your preferences, in a fixed order of groups: Account, Reading, Appearance, Playback,
  Translation, Study, Sharing, and About and updates. Each group is a page of its own (phone) or a category of the
  Settings window (desktop), never one long scroll.
- **Server** is for admins only: people, invites, song tools, and the server's own setup (the YouTube key, the
  translation service for everyone, the share-sheet shortcut). It's reached from You, and it's never mixed into
  anyone's preferences: a setting that changes things for everyone lives in Server, one that changes things for you
  lives in You.

The song view bridges the two spaces: it shows how far you are with the song and has a "Study this song" action that
opens it in Learn, and pinning a line adds it to Learn. Study things never show in Library (no pinned lines, review
counts, or decks in the song list) beyond a song's own progress, and Learn shows songs only as what you're studying.

### The feature map

| Feature | Phone | Desktop |
| --- | --- | --- |
| Switch space | Tab bar: Library, Learn, You | Sidebar groups: Library, Learn; Settings window |
| Song list, sort, filter | Library tab, list with a sort menu | Library › Songs, a table with sortable columns |
| Favourites, playlists | Library tab, segments at the top | Sidebar items under Library; drag songs onto a playlist |
| Find and add songs | Search field at the top of Library, then a full screen | Toolbar search field (Ctrl or Cmd+K) with a results pane |
| Song view | Full screen, mini player above the tab bar | Main pane, with an inspector pane and a player bar |
| A word's details | Bottom sheet | Inspector pane on the right |
| Reading aids | Labelled toggles under the song's title (Furigana, Romaji, English, Words); the rest in its More menu | Labelled toggles in the song's toolbar, and the View menu |
| Video | Above the player, under the lyrics | In the inspector pane, or its own pane |
| Today's reviews | Learn tab, the first card | Learn › Today, the first panel |
| Words learned and learning | Learn › Words, segments | Learn › Words, a table with filters and a chart |
| Pinned lines | Learn › Pinned | Learn › Pinned |
| Grammar guide, kana chart, dictionary | Learn › Resources and tools | Learn › Resources and tools |
| Settings | You tab, a list of groups, each a page | Settings window (Ctrl or Cmd+,), categories on the left |
| Server (admins) | You › Server | Settings window › Server, or the account menu |

## Shared rules (both interfaces)

- **Tokens only:** colours from the tokens in `app.css` and `themes.css`, never a hex value in a component. Check
  both palettes' dark and light sets.
- **Type:** the system faces, with Hiragino Sans, Noto Sans JP, or Yu Gothic for Japanese (Segoe UI on Windows, SF on
  Apple, Cantarell or the system sans on Linux). Lyrics keep their Night stage sizes in both.
- **Icons:** one set of inline stroke SVGs, the same 2px stroke and rounded joins, with a text label or an
  `aria-label`. No emoji as icons.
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
- **Accessibility:** text at least 4.5:1 against its background, focus always visible, every control a real
  `<button>`, `<a>`, `<input>`, or `<select>` with a name, screen-reader labels for icon-only controls, and reduced
  motion respected (no slides or sweeps, just the end state).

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
- **Platform fit.** Windows: Segoe UI, Fluent's focus rectangle and spacing, Ctrl shortcuts, the system title bar.
  macOS: the menu bar, Cmd shortcuts, the traffic lights. Linux: the system title bar and Ctrl shortcuts.

## How the code is split

- **Logic is shared, layout is not.** A screen's data, state, and actions live in a controller in
  `frontend/src/lib/` (a `.svelte.ts` module), used by both interfaces. Each screen has a phone layout and a desktop
  layout, `screens/phone/<Screen>.svelte` and `screens/desktop/<Screen>.svelte`, built from shared pieces in
  `components/` (a lyric line, a word's card, a song row's data) and their own interface's pieces in
  `components/phone/` and `components/desktop/`.
- **`App.svelte` picks the layout** from `layout.svelte.ts`; a screen never checks the interface itself.
- **Both or neither.** A pull request with a UI change touches both layouts, or says in its description why only one
  changes (a fix to one interface's own pattern). A new feature updates the feature map above.
- **Tests for both.** The e2e tests run each flow in a phone project (390×844, touch) and a desktop project
  (1440×900, mouse), and a flow passes in both.
- **Check both, in both themes,** before a pull request: the phone at 360 and 390px, the desktop at 1000 and 1440px.

Today's screens are still one layout for both, from before these rules. They move to the split screen by screen,
starting with the ones the mockups cover: Library, the song view, Learn, Words, and Settings.
