// The layout the window has room for, by its width, never by platform: compact is the phone's, one screen at a
// time with back buttons and bottom sheets; expanded is the desktop's, a sidebar beside the screen, and sheets that
// open as a pane beside it. A narrow Mac window gets compact, a wide iPad or browser gets expanded. It's also on the
// page as data-layout on <html>, for CSS.

// How wide a window has to be for the expanded layout: room for the sidebar, the lyrics, and a pane.
export const expandedWidth = 1000;

// panes is how many sheets are open as a side pane, so the screen makes room for them.
export const layout: { expanded: boolean; panes: number } = $state({ expanded: false, panes: 0 });

type MediaWindow = Pick<Window, "matchMedia">;

// Keeps the layout up with the window, and returns the way to stop.
export function watchLayout(win: MediaWindow = window, root: HTMLElement = document.documentElement): () => void {
  const query = win.matchMedia(`(min-width: ${expandedWidth}px)`);
  const set = () => {
    layout.expanded = query.matches;
    root.dataset.layout = query.matches ? "expanded" : "compact";
  };
  set();
  query.addEventListener("change", set);
  return () => query.removeEventListener("change", set);
}
