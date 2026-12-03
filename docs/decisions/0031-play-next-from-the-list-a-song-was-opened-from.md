---
status: accepted
date: 2026-12-03
---

# Play next from the list a song was opened from, with autoplay kept on the device

## Context and problem statement

When a song ends, people expect the next one to play (#172). The song view is one song (`#/song/<id>`, keyed by its
ID in `App.svelte`, with its own YouTube player or Spotify bar), and there's no playlist of what plays next. The
Library's lists (all songs as sorted and searched, Favourites, Recently played, a playlist) can hold 10,000 rows and
are read a page at a time with a keyset cursor (decision 0019). We had to decide what "next" is, where it's kept,
what happens for a song opened some other way, where the autoplay switch is kept, and what to do on an iPhone, where a
new video can't start with sound by itself.

## Decision drivers

- Next is what people saw next: the list as they sorted, searched, and filtered it.
- Built for scale: never load a whole list's IDs to find the next one.
- No new table, migration, or bound method unless it pays for itself.
- No skeleton between songs, and no surprise: a song opened from search or a link shouldn't start a queue nobody chose.
- The phone's player row is full; the iPhone won't autoplay a new iframe with sound.

## Considered options

- A queue in the frontend (`lib/queue.svelte.ts`), made from the list a song is opened from: its request (search,
  sort, filters) and the rows it had read, paging on with the list's own cursor through `Songs.ListPage`.
- A queue on the server, saved per account, with its own table and bound methods.
- For a song opened without a list: nothing next, or the Library's default order.
- The autoplay switch: per account on the server (beside the reading settings, decision 0027), or on the device.
- On the iPhone: one YouTube player kept across songs (`loadVideoById`), or the next song opening and waiting for one
  tap on Play.

## Decision outcome

Chosen: a frontend queue built from the list a song is opened from, paging with that list's request and cursor; no
queue (and nothing next) for a song opened any other way; autoplay on by default and remembered on the device, like
the player and the video's size; and on a browser that won't start the next video by itself, the next song opens with
"Tap Play to start this song" (the desktop's player bar says "Press Play to start"), one tap away.

A song opened from search, a link, a pinned line, or Continue has no list, and guessing one (the Library's default
order) would start songs nobody chose. Keeping the queue in the page means a reload forgets it, which is fine for
"what plays next"; nothing about it needs to reach another device. Autoplay is a playback preference that differs by
device (a laptop at a desk, a phone in a pocket), so it sits with the other playback choices on the device rather
than in the reading settings. Keeping one YouTube player across songs would mean taking the player out of the song
view, which is keyed by song, and every screen that reads it; the one-tap wait gets the iPhone working without that.

### Consequences

- Good: next is exactly the next row people saw, at any list size, with no new table or bound method.
- Good: the next song is read ahead (`Songs.Get`) while one plays, so moving on shows it at once, with no skeleton.
- Bad: a reload or a song opened from elsewhere ends the queue; a list's order that changes while you listen (Recently
  played) isn't followed, the queue keeps the order it was opened in.
- Bad: autoplay set on a laptop isn't set on the phone.
- Bad: on an iPhone the next song waits for a tap, unless a later change keeps one player across songs.

### Confirmation

`lib/queue.test.ts` (start, keep or end the queue as songs open, paging with the cursor, reading ahead, autoplay
stored), `lib/follow.test.ts`'s `trackEnded` (when a Spotify track has ended), the player components' tests, and the
e2e flow "at the end of a song, the next one in the list it was opened from opens and plays", in both interfaces, with
a stand-in for YouTube's player.

## More information

Issue #172. Code: `frontend/src/lib/queue.svelte.ts`, `lib/song.svelte.ts`, `components/YouTubePanel.svelte`,
`components/SpotifyBar.svelte`, `components/phone/SongPlayer.svelte`, `components/phone/SongMoreSheet.svelte`,
`components/desktop/SongTransport.svelte`. Builds on decision 0019 (cursor paging).
