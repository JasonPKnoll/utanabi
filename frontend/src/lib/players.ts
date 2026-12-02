// Which player a song's lyrics follow: Spotify, playing on your Spotify or in the page, or YouTube, a song's video
// playing in the page. The choice is remembered on this device; one that isn't there to use falls back to the other.

export type Player = "spotify" | "youtube";

const storageKey = "utanabi.player";

type Store = Pick<Storage, "getItem" | "setItem">;

export function loadPlayer(store: () => Store = () => window.localStorage): Player {
  try {
    return store().getItem(storageKey) === "youtube" ? "youtube" : "spotify";
  } catch {
    return "spotify";
  }
}

// Remembers the choice on this device. It returns false when storage refuses, and the choice then lasts only until
// the screen closes.
export function savePlayer(player: Player, store: () => Store = () => window.localStorage): boolean {
  try {
    store().setItem(storageKey, player);
    return true;
  } catch {
    return false;
  }
}

// The player to use: the one chosen when it's there, else whichever is, else none.
export function playerFor(chosen: Player, available: readonly Player[]): Player | null {
  if (available.includes(chosen)) {
    return chosen;
  }
  return available[0] ?? null;
}

// How big the desktop's song view shows a song's video: large, beside the lyrics, small, in the pane on the right, or
// off, hidden but still playing. Remembered on this device, large until you choose.
export type VideoSize = "large" | "small" | "off";

export const videoSizes: { value: VideoSize; label: string }[] = [
  { value: "large", label: "Large" },
  { value: "small", label: "Small" },
  { value: "off", label: "Off" },
];

const videoKey = "utanabi.video";

export function loadVideoSize(store: () => Store = () => window.localStorage): VideoSize {
  try {
    const kept = store().getItem(videoKey);
    return kept === "small" || kept === "off" ? kept : "large";
  } catch {
    return "large";
  }
}

export function saveVideoSize(size: VideoSize, store: () => Store = () => window.localStorage): boolean {
  try {
    store().setItem(videoKey, size);
    return true;
  } catch {
    return false;
  }
}

// The size after this one, for the V key: large, small, off, and round again.
export function nextVideoSize(size: VideoSize): VideoSize {
  const at = videoSizes.findIndex((v) => v.value === size);
  return videoSizes[(at + 1) % videoSizes.length]?.value ?? "large";
}
