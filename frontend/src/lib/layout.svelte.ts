// Two things about the window, both on the page for CSS too:
//
// interface is which of the app's two interfaces shows (docs/ui.md): "desktop" with a mouse or trackpad (a fine
// pointer), "phone" with a touch screen, at any width. Screens built for both are picked by it in App.svelte, and
// it's data-interface on <html>, where the desktop's denser type and corners (app.css) hang.
//
// expanded is whether the window is wide enough for a sidebar beside the screen, by width alone: a narrow Mac window
// is compact, a wide iPad or browser expanded. It's data-layout on <html>. Screens not yet split into a phone and a
// desktop layout still use it.

// How wide a window has to be for the expanded layout: room for the sidebar, the lyrics, and a pane.
export const expandedWidth = 1000;

export type Interface = "phone" | "desktop";

// panes is how many sheets are open as a side pane, so the screen makes room for them.
export const layout: { expanded: boolean; panes: number; interface: Interface } = $state({
  expanded: false,
  panes: 0,
  interface: "phone",
});

type MediaWindow = Pick<Window, "matchMedia">;

// Keeps the layout up with the window and its pointer, and returns the way to stop.
export function watchLayout(win: MediaWindow = window, root: HTMLElement = document.documentElement): () => void {
  const wide = win.matchMedia(`(min-width: ${expandedWidth}px)`);
  const fine = win.matchMedia("(pointer: fine)");
  const set = () => {
    layout.expanded = wide.matches;
    layout.interface = fine.matches ? "desktop" : "phone";
    root.dataset.layout = wide.matches ? "expanded" : "compact";
    root.dataset.interface = layout.interface;
  };
  set();
  wide.addEventListener("change", set);
  fine.addEventListener("change", set);
  return () => {
    wide.removeEventListener("change", set);
    fine.removeEventListener("change", set);
  };
}
