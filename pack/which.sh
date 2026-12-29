#!/bin/sh
# What a run of the workflow "release" is, from what was typed there: a rehearsal of main, or a release of what was made ready.
set -eu
out=${GITHUB_OUTPUT:-/dev/stdout} said=${GITHUB_STEP_SUMMARY:-/dev/stdout}
version=$(printf %s "$TYPED" | tr -d ' ' | sed 's/^[vV]//')
if [ -z "$version" ]; then
  if [ "$SIGNED" = true ]; then signed=yes; else signed=; fi
  printf 'version=0.0.0-rehearsal\nat=%s\nreal=\nsigned=%s\n' "$(git rev-parse HEAD)" "$signed" >> "$out"
  echo "A rehearsal. Nothing is published." >> "$said"
  exit 0
fi
no() { echo "::error::$*"; echo "$*" >> "$said"; exit 1; }
printf %s "$version" | grep -qxE '[0-9]+\.[0-9]+\.[0-9]+' || no "This is not a version. Type it like 0.1.0."
[ "$BY" = "$OWNER" ] || no "Only the owner of AnyOwl releases a version."
[ "${GITHUB_REF:-refs/heads/main}" = refs/heads/main ] || no "Start a release from the branch main."
git rev-parse -q --verify "origin/release-$version" > /dev/null || no "Nothing was made ready for $version: there is no branch release-$version."
git checkout -q --detach "origin/release-$version"
sh pack/ready.sh "$version" || no "$version is not ready. The lines with NOT say why."
printf 'version=%s\nat=%s\nreal=yes\nsigned=yes\n' "$version" "$(git rev-parse HEAD)" >> "$out"
if [ "$PUBLISH" = on ]; then echo "The release of $version." >> "$said"; else echo "$version is made and signed, and not published: the variable PUBLISH is not \"on\"." >> "$said"; fi
