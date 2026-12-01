---
status: accepted
date: 2026-12-01
---

# Keep JMdict and the grammar list in a separate, read-only dictionary.db

## Context and problem statement

Word meanings come from JMdict, a large public dictionary that changes on its own schedule. The user's data must not
grow with it, or need a migration each time it's updated.

## Decision drivers

- Rebuild the dictionary whole, from a pinned and checked release.
- Keep the user's database small, and refer to dictionary entries by IDs that never change.
- The app still works without the dictionary.

## Considered options

- A second SQLite file, `dictionary.db`, built by `task dictionary` and opened read-only
- JMdict tables inside `utanabi.db`, filled by a migration

## Decision outcome

Chosen option: a separate `dictionary.db`. `utanabi.db` refers to it only by JMdict entry numbers and grammar point IDs.
The app refuses a file whose schema version differs from `dictionary.SchemaVersion`, and runs without meanings when
the file is missing.

### Consequences

- Good: a JMdict update is a rebuild, with no migration, and release builds can carry the file.
- Bad: two files to ship, and JMdict's licence (CC BY-SA 4.0) asks for credit wherever its meanings show.

### Confirmation

The `JMdictSHA256` check in `internal/dictionary/dictbuild/source.go`, and the version check at startup.

## More information

Recorded after the fact, on 2026-12-01, from the code and its docs as they stood then. See "The reference dictionary" in AGENTS.md and `docs/data-model.md`.
