#!/bin/sh
# Prints the version the next release gets: one patch past the newest v<version> tag (0.1.0 becomes 0.1.1), or the
# version in build/config.yml when that's already past the tag, which is how a release gets a new minor or major
# version: bump info.version in the pull request, and that's the version it's released as.
set -eu

current=$(sed -n 's/^  version: "\([^"]*\)".*/\1/p' build/config.yml | head -n 1)
latest=$(git tag -l 'v[0-9]*.[0-9]*.[0-9]*' | sed 's/^v//' | sort -t. -k1,1n -k2,2n -k3,3n | tail -n 1)

if [ -z "$latest" ]; then
  echo "$current"
  exit 0
fi

# The higher of the two, by number, part by part.
higher=$(printf '%s\n%s\n' "$current" "$latest" | sort -t. -k1,1n -k2,2n -k3,3n | tail -n 1)
if [ "$higher" = "$current" ] && [ "$current" != "$latest" ]; then
  echo "$current"
  exit 0
fi

major=$(echo "$latest" | cut -d. -f1)
minor=$(echo "$latest" | cut -d. -f2)
patch=$(echo "$latest" | cut -d. -f3)
echo "$major.$minor.$((patch + 1))"
