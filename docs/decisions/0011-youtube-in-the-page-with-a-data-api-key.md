---
status: accepted
date: 2026-12-01
---

# Play a song's YouTube video in the page, found with the YouTube Data API

## Context and problem statement

Spotify can play in the page only for connected Premium accounts, five at most. Songs need a player that works for
everyone, and that the lyrics can follow exactly.

## Decision drivers

- Plays for everyone, with no account.
- The lyrics follow the video's own clock.
- Searching YouTube must be allowed by its terms.

## Considered options

- YouTube's embedded player in the page, with videos found through the YouTube Data API using a key an admin gives
  the server
- Scrape YouTube's search results
- Third-party front ends such as Invidious

## Decision outcome

Chosen option: the embedded player and the Data API. The key is entered in Settings by an admin, checked with
Google, and kept sealed in `server_secrets` (or set as `UTANABI_YOUTUBE_API_KEY`); `make youtube-key` makes one
with gcloud. A search takes the video closest in length to the lyrics, within 3 seconds, or else the most relevant.
Without a key, a pasted YouTube or YouTube Music link still works.

### Consequences

- Good: plays for everyone, and each owner can pick their own video and offset.
- Bad: no search without a key, and the free quota covers about a hundred searches a day.

### Confirmation

The youtube slice's tests, and `YouTubePanel` in the frontend.

## More information

Recorded after the fact, on 2026-12-01, from the code and its docs as they stood then.
