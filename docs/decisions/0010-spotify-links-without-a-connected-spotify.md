---
status: accepted
date: 2026-12-01
---

# Read Spotify links for everyone, with Spotify's public oEmbed when no account is connected

## Context and problem statement

Adding a song from a Spotify link needed a connected Spotify. Spotify lets an app in development mode connect only
five people, each with Premium, and extended quota is only for organizations.

## Decision drivers

- Links should work for every account.
- No scraping, and no spoofed requests.

## Considered options

- Spotify's public oEmbed (`open.spotify.com/oembed`) for the track's name, when no account is connected
- Require a connected Spotify
- Read Spotify's web page

## Decision outcome

Chosen option: oEmbed. It needs no sign-in and gives the track's title. Its lyrics are searched for by that title,
and the song keeps the track. With a connected account, the Web API still gives the artist and the length.

### Consequences

- Good: anyone can add a song by its Spotify link.
- Bad: without the artist and length, the best-fitting lyrics can't be picked without asking, and playback in the
  page still needs a connected Spotify.

### Confirmation

The spotify slice's link tests.

## More information

Pull request #80. Playing on Spotify stays limited to connected accounts, so record 0011 adds YouTube in the page.
