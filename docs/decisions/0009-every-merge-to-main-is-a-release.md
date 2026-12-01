---
status: accepted
date: 2026-12-01
---

# Every merge to main is a release, and only the owner can change main

## Context and problem statement

Releases were made by hand, and versions were bumped by hand in several files.

## Decision drivers

- Merging is the release: no separate step to forget.
- Collaborators can open pull requests but can't change main.
- Installers stay current: the Mac app, Homebrew, Linux, Windows, Android, and the server image.

## Considered options

- The `Release on merge` workflow: on each merge, the next patch version is computed, written in a tag-only release
  commit, and the `Release` workflow builds and publishes every target
- Manual tags and releases

## Decision outcome

Chosen option: release on every merge. `info.version` in `build/config.yml` is the one version source; a new minor or
major version is set there in the pull request. A ruleset lets only the repository's owner change main. The release's
last job updates the Homebrew tap with a deploy key that can write to the tap alone.

### Consequences

- Good: every merged change reaches the apps, and the Mac app's Update now finds it.
- Bad: every merge must be ready to ship, so CI must pass before merging.

### Confirmation

`.github/workflows/release-on-merge.yml` and `release.yml`, and the main ruleset.

## More information

Recorded after the fact, on 2026-12-01, from the code and its docs as they stood then.
