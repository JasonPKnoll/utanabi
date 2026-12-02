import { Service as Songs } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import { toastError } from "./toasts.svelte";

// A song marked as a favourite with a heart, each person's own (internal/features/songs, SetFavourite): on the song
// view, in the Library's rows, and in the Favourites segment (phone) or sidebar item (desktop).

// Goes up each time a heart changes, so what counts favourites (the sidebar, the phone Library's header) counts again.
export const favourites = $state({ changed: 0 });

// The heart's words, for its label and tooltip: what pressing it does.
export function favouriteLabel(on: boolean): string {
  return on ? "Remove from favourites" : "Add to favourites";
}

// Marks the song as a favourite or not, at once: show runs first with the new state, so the heart answers within a
// frame, and runs again with the old one, with the error as a toast, if the server says no. Resolves to the state
// the song is left in.
export async function setFavourite(
  id: number,
  on: boolean,
  show: (on: boolean) => void,
  call: (id: number, on: boolean) => Promise<void> = (i, o) => Songs.SetFavourite(i, o),
): Promise<boolean> {
  show(on);
  try {
    await call(id, on);
    favourites.changed++;
    return on;
  } catch (err) {
    show(!on);
    toastError(err);
    return !on;
  }
}
