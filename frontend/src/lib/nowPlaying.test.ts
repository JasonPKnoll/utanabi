import { beforeEach, describe, expect, it } from "vitest";

import { dismiss, fromSongView, fromSpotify, leftSongView, nowPlaying, shown } from "./nowPlaying.svelte";

const song = { songId: 3, title: "星の歌", artist: "Demo", player: "spotify" as const, line: 4 };
const library = (id: number) => (id === 8 ? { title: "Other", artist: "Someone" } : undefined);

beforeEach(() => {
  nowPlaying.song = null;
  nowPlaying.dismissed = 0;
});

describe("the song view", () => {
  it("keeps the song while its lyrics follow a player, and lets it go when they stop", () => {
    fromSongView(song, true);
    expect(shown()).toEqual({ ...song, playing: true });
    fromSongView({ ...song, songId: 9 }, false);
    expect(shown()?.songId).toBe(3);
    fromSongView(song, false);
    expect(shown()).toBeNull();
  });

  it("marks a YouTube song stopped on leaving, and leaves Spotify playing", () => {
    fromSongView({ ...song, player: "youtube" }, true);
    leftSongView();
    expect(shown()?.playing).toBe(false);
    fromSongView(song, true);
    leftSongView();
    expect(shown()?.playing).toBe(true);
  });
});

describe("Spotify", () => {
  it("says whether the song shown still plays", () => {
    fromSongView(song, true);
    fromSpotify(3, false, library);
    expect(shown()).toEqual({ ...song, playing: false });
  });

  it("shows another song of yours that's playing, and nothing once nothing of yours plays", () => {
    fromSongView(song, true);
    fromSpotify(8, true, library);
    expect(shown()).toEqual({ songId: 8, title: "Other", artist: "Someone", player: "spotify", playing: true });
    fromSpotify(0, false, library);
    expect(shown()).toBeNull();
  });

  it("doesn't put up a bar for a paused song you didn't start here, or one not in your library", () => {
    fromSpotify(8, false, library);
    expect(shown()).toBeNull();
    fromSpotify(12, true, library);
    expect(shown()).toBeNull();
  });

  it("leaves a YouTube song alone", () => {
    fromSongView({ ...song, player: "youtube" }, true);
    fromSpotify(0, false, library);
    expect(shown()?.player).toBe("youtube");
  });
});

describe("dismiss", () => {
  it("hides the song until another plays", () => {
    fromSongView(song, true);
    dismiss();
    expect(shown()).toBeNull();
    fromSpotify(3, true, library);
    expect(shown()).toBeNull();
    fromSpotify(8, true, library);
    expect(shown()?.songId).toBe(8);
  });

  it("comes back when you go back into the song and play it", () => {
    fromSongView(song, true);
    dismiss();
    fromSongView(song, true);
    expect(shown()?.songId).toBe(3);
  });
});
