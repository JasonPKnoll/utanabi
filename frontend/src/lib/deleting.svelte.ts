import { Service as Songs } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import { playlists, songsNamed, type SongRef } from "./playlists.svelte";
import { toast, toastError } from "./toasts.svelte";

// Deleting songs from your library: at once, with a toast that can undo it for about 8 seconds, never a confirm box
// (docs/ui.md, "Undo over confirm"). The server keeps a deleted song, hidden, for a while (internal/features/songs,
// DeleteSongs), so Undo brings it back with everything that was yours of it: your progress, favourite, last played,
// playlists, pinned lines, word times, and the rest. The song view, the phone Library's song sheet, and the desktop's
// right-click menu and Delete key all come here.

// Goes up each time songs are deleted or brought back, so what counts or lists them (the sidebar) reads them again.
export const songChanges = $state({ changed: 0 });

export type SongCalls = {
  remove: (ids: number[]) => Promise<void>;
  restore: (ids: number[]) => Promise<void>;
};

export const songCalls: SongCalls = {
  remove: (ids) => Songs.Delete(ids),
  restore: (ids) => Songs.Restore(ids),
};

function changed() {
  songChanges.changed++;
  // A playlist's count leaves out a deleted song.
  playlists.changed++;
}

// Deletes songs, says so with Undo, and resolves to whether they were deleted; a failure says why, as a toast.
// restored runs after an Undo has brought them back.
export async function deleteSongs(
  songs: readonly SongRef[],
  calls: SongCalls = songCalls,
  restored?: () => void,
): Promise<boolean> {
  const ids = songs.map((s) => s.id);
  if (ids.length === 0) {
    return false;
  }
  try {
    await calls.remove(ids);
  } catch (err) {
    toastError(err);
    return false;
  }
  changed();
  toast.undo(`Deleted ${songsNamed(songs)}`, () => {
    calls
      .restore(ids)
      .then(() => {
        changed();
        restored?.();
      })
      .catch(toastError);
  });
  return true;
}
