#!/bin/sh
# Whether the commit that is checked out may become a release: sh pack/ready.sh 0.1.0
# A release needs a version that the owner of AnyOwl has decided and written into pack/VERSION. Nothing here decides one.
# What was made ready stands on the branch "release-<version>": the newest commit of main, where every test has passed, and texts. The
# release itself puts it onto main, so that the front page never offers a file that is not there.
set -eu
typed=$1 version=$(cat pack/VERSION) bad=
no() { echo "NOT  $*"; bad=1; }

echo "$version" | grep -qxE '[0-9]+\.[0-9]+\.[0-9]+' || no "VERSION says \"$version\": no version has been decided"
[ "$typed" = "$version" ] || no "$typed was asked for, and VERSION says $version"
if gh api "repos/$GH_REPO/releases/tags/v$typed" > /dev/null 2>&1; then no "$typed is out already"; fi
tag=$(git ls-remote origin "refs/tags/v$typed" "refs/tags/v$typed^{}" | tail -1 | cut -f1)
[ -z "$tag" ] || [ "$tag" = "$(git rev-parse HEAD)" ] || no "the tag v$typed stands at another commit: $tag"
if grep -n "first version is not out yet\|ith the first version" README.md INSTALL.md docs/*.md; then no "the texts still say that there is no release"; fi
sh pack/notes.sh "$version" > /dev/null || no "nothing says what is in this version"
node docs/images/buttons.mjs && git diff --quiet README.md docs || no "the buttons of the front page are not those of this version"

at=$(git rev-parse origin/main)
git merge-base --is-ancestor "$at" HEAD || no "main has moved on since this was made ready"
more=$(git diff --name-only "$at" HEAD | grep -vxE 'pack/VERSION|[A-Z]+\.md|docs/.*\.(md|svg)' || :)
[ -z "$more" ] || no "it differs from main in more than texts:" $more
for what in test store apple keys; do
  n=$(gh api "repos/$GH_REPO/actions/workflows/$what.yml/runs?head_sha=$at&status=success" --jq .total_count)
  [ "$n" -gt 0 ] || no "the workflow \"$what\" has not passed for $at"
done
[ -z "$bad" ] || exit 1
echo "ok   $version"
