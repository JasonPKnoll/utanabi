---
status: accepted
date: 2026-12-01
---

# Record design and architecture decisions with MADR

## Context and problem statement

Utanabi's decisions were spread over AGENTS.md, the docs, commit messages, and pull requests. AGENTS.md says what the
rules are, but rarely why, or what else was weighed. A later change that undoes a decision needs to know both.

## Decision drivers

- Find the reason for a rule without reading the git history.
- Cheap to write, so it actually gets done.
- Plain Markdown in the repo, reviewed in the same pull request as the change.

## Considered options

- MADR (Markdown Architectural Decision Records), one file per decision in `docs/decisions/`
- Keep the reasons in AGENTS.md and the docs
- An external wiki or tracker

## Decision outcome

Chosen option: MADR, because it keeps each decision, the options weighed, and the consequences together in the repo,
in a format people already know.

### Consequences

- Good: the reasons for a rule are one link away, and a reversal is its own record that supersedes the old one.
- Bad: one more file in a pull request that makes a real decision.

### Confirmation

AGENTS.md asks for a record with any change that makes or reverses a design or architecture decision, and its code
layout table lists `docs/decisions`. Reviewers check for it.

## More information

The template is `adr-template.md`, adapted from MADR 4 (https://adr.github.io/madr/). The index is `README.md`.
