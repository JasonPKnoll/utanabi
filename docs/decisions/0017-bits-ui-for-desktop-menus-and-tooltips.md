---
status: accepted
date: 2026-12-02
---

# Build the desktop's menus, popovers, and tooltips on Bits UI, a headless library

## Context and problem statement

The desktop interface needs dropdown menus, right-click context menus, popovers, and tooltips with their shortcuts
([ui.md](../ui.md), "Desktop rules"). Each is easy to draw and hard to get right: arrow keys, Home and End, typeahead,
Escape, focus moving into the menu and back to its button, a submenu's pointer path, placement that flips at the
window's edge, a delay before a tooltip that hover and keyboard focus both honour, and the ARIA roles that tell a
screen reader what each is. The kit (`frontend/src/components/kit/`) has none of these yet.

## Decision drivers

- Keyboard first and WCAG 2.2 AA on the desktop: every item reachable without a mouse, focus always visible.
- Our look, from our tokens, in every palette and both modes: no theme of someone else's to undo.
- Svelte 5 with runes, MIT or similar licence, and maintained.
- Small and bundled with the app: nothing loaded at run time, nothing sent anywhere.
- Little code of our own to keep correct as menus grow (submenus, checkbox and radio items).

## Considered options

- Bits UI, headless components for Svelte 5
- Melt UI, headless builders for Svelte
- Hand-rolled components in the kit
- A styled component library (such as Skeleton or Flowbite Svelte)

## Decision outcome

Chosen option: "Bits UI", because it gives the hard part (keyboard, focus, placement, and ARIA, built on Floating UI)
for Svelte 5 with runes, renders no styles of its own, and is MIT. The kit wraps it in four components, `Menu`,
`ContextMenu`, `Popover`, and `Tooltip`, styled with our tokens in `kit/floating.css`, so screens never import
`bits-ui` directly and could move off it by changing the kit alone.

### Consequences

- Good: arrow keys, Home and End, Enter, Escape, typeahead, focus return, collision-aware placement, and the menu,
  dialog, and tooltip roles come from a library
  used widely and tested there.
- Good: headless, so every surface uses our tokens and nothing has to be overridden.
- Bad: a new runtime dependency and its own (Floating UI, runed, svelte-toolbelt, tabbable), and its upgrades
  to follow; a major version may change its API.
- Bad: Bits UI renders the floating elements itself, in a portal on `<body>`, so their styles are global classes
  (`.k-float`, `.k-menu-item`) rather than scoped to a component, and it positions them with inline styles, which the
  server's `style-src 'self' 'unsafe-inline'` already allows.
- Bad: its content renders only in the browser, so a server render in Vitest sees the triggers and, through a fixture
  that renders a menu in place, the items; opening, the keyboard, and placement are checked in a browser.

### Confirmation

`kit.test.ts` renders each trigger and a menu's items and checks their roles and markup. Each kit component's
comment says it's desktop only, and a screen imports the kit, not `bits-ui`, which review checks.

## Pros and cons of the options

### Bits UI

- Good, because it's built for Svelte 5's runes and snippets, so its components compose with ours.
- Good, because it covers dropdown and context menus, popovers, and tooltips with one model, and has submenus,
  checkbox and radio items for later.
- Good, because it's MIT, headless, and actively maintained.
- Bad, because it brings a handful of small dependencies.

### Melt UI

- Good, because it's headless and MIT, from the same authors, and lower level.
- Bad, because it gives builders rather than components, so each kit component would wire more of it by hand, for
  the same behaviour Bits UI already packages.

### Hand-rolled components in the kit

- Good, because there's no dependency at all.
- Bad, because typeahead, focus management, submenus, collision-aware placement, and the tooltip's grace period are
  each a source of accessibility bugs we would own and test ourselves, on every platform's webview.

### A styled component library

- Good, because it's quickest to a first menu.
- Bad, because its look fights Night stage and our tokens, and we'd override more than we'd keep.

## More information

Issue #97. The kit and its rules: [design.md](../design.md), "Shared pieces"; the desktop rules: [ui.md](../ui.md).
Bits UI: https://bits-ui.com (MIT).
