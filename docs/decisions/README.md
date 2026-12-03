# Decision records

Utanabi's design and architecture decisions, one file each, in the MADR format
(Markdown Architectural Decision Records, https://adr.github.io/madr/): what forced the decision, the options weighed,
what was chosen and why, and what it costs.

## Writing one

- Copy `adr-template.md` to the next number, `NNNN-a-short-slug.md`, and fill it in. Leave out a section that has
  nothing to say.
- Write one in the pull request that makes or reverses a design or architecture decision: a new slice, dependency,
  table, outside service, platform, or rule in AGENTS.md. A bug fix or a small feature doesn't need one.
- A decision still being discussed is `proposed`. Once it's built, it's `accepted`. One that's replaced is
  `superseded by NNNN`, and the new record says which it replaces. Old records are kept, not edited to say otherwise.
- Add a row below.

Records 0002 to 0009 and 0011 were written after the fact, from the code and docs as they stood on 2026-12-01.

| Record | Decision | Status |
| --- | --- | --- |
| [0001](0001-record-decisions-with-madr.md) | Record design and architecture decisions with MADR | accepted |
| [0002](0002-one-wails-codebase-for-every-platform.md) | One Go and Svelte codebase for desktop, server, and phone, with Wails v3 | accepted |
| [0003](0003-feature-slices-with-ports.md) | Feature slices with ports, and no slice importing another | accepted |
| [0004](0004-sqlite-with-plain-sql-and-migrations.md) | SQLite with plain SQL, numbered migrations, and no ORM | accepted |
| [0005](0005-separate-read-only-reference-dictionary.md) | Keep JMdict and the grammar list in a separate, read-only dictionary.db | accepted |
| [0006](0006-passkey-accounts-on-a-server.md) | Sign in with passkeys only, with sessions in HttpOnly cookies | accepted |
| [0007](0007-admin-rights-only-from-the-server-machine.md) | Admin rights are granted only with the admin command on the server's machine | accepted |
| [0008](0008-translation-keys-sealed-per-account.md) | Seal translation keys on the server, and never show an account's own key to anyone | accepted |
| [0009](0009-every-merge-to-main-is-a-release.md) | Every merge to main is a release, and only the owner can change main | accepted |
| [0010](0010-spotify-links-without-a-connected-spotify.md) | Read Spotify links for everyone, with Spotify's public oEmbed when no account is connected | accepted |
| [0011](0011-youtube-in-the-page-with-a-data-api-key.md) | Play a song's YouTube video in the page, found with the YouTube Data API | accepted |
| [0012](0012-share-sheet-through-an-icloud-shortcut.md) | Join the iPhone share sheet through a signed shortcut that opens /?share=<link> | accepted |
| [0013](0013-romaji-lyrics-written-in-japanese-locally.md) | Write romaji-only lyrics in Japanese with a local converter built from the IPA dictionary | accepted |
| [0014](0014-admin-actions-behind-each-account.md) | Put the Admin page's actions on each account's own page | accepted |
| [0015](0015-rank-english-glosses-from-translated-sentences.md) | Choose a word's short English label from how it's translated in example sentences | proposed |
| [0016](0016-separate-phone-and-desktop-interfaces.md) | Design the phone and desktop interfaces separately, over one feature set | accepted |
| [0017](0017-bits-ui-for-desktop-menus-and-tooltips.md) | Build the desktop's menus, popovers, and tooltips on Bits UI, a headless library | accepted |
| [0018](0018-one-icon-set-lucide.md) | Draw every icon from Lucide, through @lucide/svelte | accepted |
| [0019](0019-cursor-paging-for-long-lists.md) | Page long lists by cursor (keyset), with search and counts on the server | accepted |
| [0020](0020-songs-list-filters-sorts-and-link-search.md) | Filter, sort, and search the songs list by link on the server, with the filters bound into the cursor | accepted |
| [0021](0021-recent-searches-and-songs-on-the-server.md) | Keep recent searches and songs per account on the server, in a slice of their own | accepted |
| [0022](0022-favourites-on-the-library-row.md) | Keep a favourite as a time on the owner's library row, in the songs slice | accepted |
| [0023](0023-last-played-in-the-songs-slice.md) | Keep when each song was last played, and its line, on the library row in the songs slice, apart from recents | accepted |
| [0024](0024-desktop-tables-as-aria-grids.md) | Draw desktop tables as an ARIA grid over the virtual list, with their keys in the shortcut registry | accepted |
| [0025](0025-playlists-in-the-songs-slice.md) | Keep playlists in the songs slice, ordered by spaced positions, and deleted with a time for Undo | accepted |
| [0026](0026-delete-a-song-with-undo-by-hiding-its-library-row.md) | Delete a song with Undo by hiding its library row for an hour | accepted |
| [0027](0027-reading-settings-on-the-server.md) | Keep the reading settings per account on the server, as two choices of three and a romaji switch | accepted |
| [0028](0028-unpin-a-line-with-undo-by-hiding-its-pin.md) | Unpin a line with Undo by hiding its pin for an hour | accepted |
| [0029](0029-words-list-worked-out-from-the-library.md) | Work out the words list from the library on each read, one row per word meaning | accepted |
| [0030](0030-daily-goal-and-streak-by-the-devices-day.md) | Count cards a day in the owner's own time zone, sent by their device, for a daily goal and a streak | accepted |
| [0031](0031-play-next-from-the-list-a-song-was-opened-from.md) | Play next from the list a song was opened from, with autoplay kept on the device | accepted |
| [0032](0032-todays-review-across-songs.md) | Today's review: the word cards due across your songs, then the pinned lines due; words learned counted by day | accepted |
| [0033](0033-grammar-guide-slice-reading-the-songs-words.md) | A grammar slice for the grammar guide, reading the songs slice's words for its examples | accepted |
| [0034](0034-dictionary-lookup-ranked-search-without-a-new-index.md) | A lookup slice for the dictionary, ranking JMdict in plain SQL over dictionary.db as it is | accepted |
