---
status: accepted
date: 2026-12-01
---

# SQLite with plain SQL, numbered migrations, and no ORM

## Context and problem statement

Every build keeps its data locally, and the server holds a few accounts' libraries. The data needs rules that hold
whatever code writes it.

## Decision drivers

- No database server to run, on a phone or on a small server.
- Pure Go, so the server, the phones, and cross-compiled builds need no C toolchain for it.
- The schema's rules live in the database itself.

## Considered options

- SQLite through `modernc.org/sqlite`, with plain SQL in each slice's `sqlite.go`
- SQLite with an ORM
- PostgreSQL for the server

## Decision outcome

Chosen option: SQLite with plain SQL. The schema is numbered `.sql` migrations embedded in the binary and applied at
startup; `PRAGMA user_version` records the last one. Merged migrations are never edited. CHECK constraints and foreign
keys hold the rules, and every rule has a test that proves the database refuses a bad row.

### Consequences

- Good: one file per install, easy to back up and copy, and the same code on every platform.
- Bad: one writer at a time, which is fine for a few people but not for a big service.

### Confirmation

`internal/store/schema_integration_test.go`, and an integration test for every query in a `sqlite.go`.

## More information

Recorded after the fact, on 2026-12-01, from the code and its docs as they stood then. See `docs/data-model.md`.
