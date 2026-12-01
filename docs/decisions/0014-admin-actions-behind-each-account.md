---
status: accepted
date: 2026-12-01
---

# Put the Admin page's actions on each account's own page

## Context and problem statement

The Admin page listed everyone with their buttons on the list, so a stray tap on a phone could put the wrong person
on the beta, sign them out, or start a suspension.

## Decision drivers

- No action on anyone from the list itself.
- Phone first: big targets, one person at a time.

## Considered options

- The list only leads to each account's page, which holds the actions and says what each does
- Keep the buttons on the list, behind confirmations

## Decision outcome

Chosen option: a page per account (`#/admin/people/<id>`), with its details, the beta, sign out everywhere, and
suspend (with its confirmation) or restore.

### Consequences

- Good: each action is deliberate, and the list is quick to scan.
- Bad: one more tap per action.

### Confirmation

The Admin e2e test checks that the list has no buttons, and acts on the person's page.

## More information

Pull request #84.
