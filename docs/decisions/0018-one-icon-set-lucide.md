---
status: accepted
date: 2026-12-02
---

# Draw every icon from Lucide, through @lucide/svelte

## Context and problem statement

The app's icons were 56 inline SVGs drawn by hand in 30 components: the same close and back chevrons pasted into
every sheet and screen, strokes of 2, 2.25, and 2.5, some with rounded joins and some without, and a ✓ typed as text.
`docs/ui.md` asks for one icon set and one stroke in both interfaces, and the phone and desktop split (record 0016)
is about to add many more icons (the tab bar, the sidebar, menus, toolbars).

## Decision drivers

- One look: every icon the same stroke, joins, and proportions, in both interfaces.
- Enough icons for the screens still to come, without drawing each one.
- A small bundle: only the icons the app uses, never the whole set.
- A licence that lets the app ship anywhere, with nothing to show on screen.
- Icons that take `currentColor`, so both themes and every palette keep working.

## Considered options

- Lucide, through its Svelte 5 package `@lucide/svelte`
- Keep drawing them by hand, in one shared `Icon` component
- Another set: Heroicons, Tabler Icons, or Phosphor

## Decision outcome

Chosen option: Lucide through `@lucide/svelte`, because it's a consistent 24px grid with a 2px round stroke (what
most of our icons already used), has thousands of icons, is Svelte 5 native, and is tree-shaken per icon. Each icon is
imported from its own path, such as `import XIcon from "@lucide/svelte/icons/x"`, and named `<Name>Icon` so it never
clashes with a screen or a type. Icons keep their sizes and draw in `currentColor` at Lucide's default 2px stroke,
which is the one stroke app-wide. Lucide hides an icon from screen readers (`aria-hidden="true"`) unless it's given
an `aria-label` or `role`, so a control's own label or text names it; an icon that stands alone for a state (the
pinned and learned marks in Learn) gets `role="img"` and a label. The Firework loader is a drawing, not an icon, and
stays as it is.

The version is pinned exactly, 1.79.0, a release at least a week old as `.npmrc` asks. Lucide is ISC licensed, with
the icons it took from Feather under MIT; neither asks for a credit in the app.

### Consequences

- Good: one look everywhere, and a new icon is one import instead of a drawing.
- Good: the components are shorter (650 lines of SVG markup gone).
- Bad: one more runtime dependency to keep up to date. Lucide renames icons now and then (`circle-alert` is now
  `circle-exclamation-point`, `music` is `eighth-notes`); the old names stay as aliases, and we import the new ones.
- Bad: the production build grew by 2.2 kB gzipped. Measured with `npm run build`: the JavaScript went from
  344.87 kB (109.88 kB gzipped) before to 342.66 kB (112.03 kB gzipped) after, and the CSS from 84.90 kB to
  84.66 kB. Only the 20 icons in use are in the bundle.
- Some shapes changed: the toasts' check, "!" and "i" in a filled circle became Lucide's outlined `circle-check`,
  `circle-exclamation-point`, and `info` in `--success`, `--danger`, and `--link`, since Lucide has no bare "i"; the
  lessons and study buttons in the song's top bar are `footprints` and `gallery-vertical-end`.

### Confirmation

`frontend/src/components/icons.test.ts` fails on any `<svg` in a Svelte file other than the Firework, on an import
from the whole set (`@lucide/svelte` instead of `@lucide/svelte/icons/<name>`), and checks that an icon renders in
`currentColor` with a 2px stroke and `aria-hidden`.

## Pros and cons of the options

### Lucide, through @lucide/svelte

- Good, because the style matches what we had, and the set is large and still growing.
- Good, because per-icon imports keep the bundle to what's used.
- Bad, because it's a dependency, and icon names change between releases.

### Keep drawing them by hand

- Good, because there's no dependency.
- Bad, because every new icon is a drawing, and keeping one style by hand is what failed.

### Another set

- Good, because Tabler and Phosphor are as large, and Phosphor has several weights.
- Bad, because Heroicons is small, and none matches our icons as closely as Lucide, which grew out of Feather, the
  set most of our hand-drawn icons were copied from.

## More information

Issue #98. The rule is in `docs/ui.md` under "Icons". Lucide: https://lucide.dev.
