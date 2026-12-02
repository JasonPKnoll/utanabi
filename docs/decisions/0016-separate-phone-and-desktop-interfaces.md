---
status: accepted
date: 2026-12-02
---

# Design the phone and desktop interfaces separately, over one feature set

## Context and problem statement

Every screen was built phone first and widened for bigger screens. On a computer, especially the Windows app, that
left a stretched phone: bottom sheets, full-width buttons, few shortcuts, no hover, menus, or panes. Within the app,
songs and study were mixed too: pinned lines sat beside the song list, and Settings was one long scroll of your own
preferences next to settings that changed things for everyone.

## Decision drivers

- Most people use a phone, and the phone interface must stay excellent.
- A computer has a pointer, a keyboard, and room, and people expect a real desktop app there.
- One feature set: nobody should lose a feature by switching devices.
- One look: the same app on either device.
- AI agents write most of the UI, so the rules must be explicit.

## Considered options

- Two interfaces, designed separately, over shared logic, one feature set, and one look
- One responsive layout, widened with media queries (what we had)
- Separate apps for phone and desktop

## Decision outcome

Chosen option: two interfaces over shared logic, because it gives each device its own conventions without losing a
feature or the look. The rules are in `docs/ui.md` and AGENTS.md: functionality 1:1, UI distinct, look uniform. The
app is organized as Library (songs), Learn (study), You (your settings, in groups), and Server (admins' setup for
everyone).

### Consequences

- Good: the desktop app can be a real desktop app, with panes, menus, and shortcuts, and the phone keeps its tab bar,
  sheets, and thumb reach.
- Good: songs and study each have one home, and settings split into yours and everyone's.
- Bad: two layouts per screen to build and keep in step, and e2e tests run every flow twice.
- Bad: today's screens move over one by one, so for a while some screens are split and some aren't.

### Confirmation

The feature map in `docs/ui.md` is updated with each feature. The e2e tests run in a phone project and a desktop
project. Reviewers check that a UI change touches both layouts.

## Pros and cons of the options

### Two interfaces over shared logic

- Good, because each follows its platform's conventions.
- Bad, because it's more UI code.

### One responsive layout

- Good, because there's one layout to write.
- Bad, because a desktop ends up as a wide phone, as it did.

### Separate apps

- Good, because each could be anything.
- Bad, because features and the look drift apart, and the logic is written twice.

## More information

The mockups are on the design canvas "Utanabi phone and desktop redesign"
(https://claude.ai/artifact/9AfDWfMn3eDDPrQ4Fy42Lr).
