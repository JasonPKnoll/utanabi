---
status: accepted
date: 2026-12-01
---

# Feature slices with ports, and no slice importing another

## Context and problem statement

The backend needs a shape that stays easy to change as features are added, with a clear place for each piece of code.

## Decision drivers

- Each feature owns its code end to end.
- The logic is testable without Wails, HTTP, or SQL.
- No shared "services" or "models" folders that everything depends on.

## Considered options

- Vertical slices under `internal/features/<slice>/`, each a use case with its ports and its adapters
- Layers across the app (handlers, services, models)

## Decision outcome

Chosen option: slices with ports. A slice's use case declares the interfaces it needs; `service.go`, `sqlite.go`, and
`<source>_api.go` are its adapters. Dependencies point inward, and a slice never imports another; shared code moves to
`internal/common`.

### Consequences

- Good: a slice can be read and tested on its own, and its tests mock only at its ports.
- Bad: two slices sometimes repeat a little code, such as the songs and spotify slices each wrapping the analyzer.

### Confirmation

depguard in `.golangci.yml`: `use-case-has-no-adapters`, `database-only-in-database-files`,
`no-slice-imports-another-slice`, and `wails-only-at-the-edge`.

## More information

Recorded after the fact, on 2026-12-01, from the code and its docs as they stood then. See the slice template in AGENTS.md.
