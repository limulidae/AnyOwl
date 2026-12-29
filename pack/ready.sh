#!/bin/sh
# Whether the tagged commit may become a release. sh pack/ready.sh v0.1.0
# A release needs a version that the owner of AnyOwl has decided and written into pack/VERSION. Nothing here decides one.
# The commit that brings the version changes only texts, and stands on the newest commit of main, where every test has passed. The release
# itself puts it onto main, so that the front page never offers a file that is not there.
set -eu
tag=$1 version=$(cat pack/VERSION) bad=
no() { echo "NOT  $*"; bad=1; }

echo "$version" | grep -qxE '[0-9]+\.[0-9]+\.[0-9]+' || no "VERSION says \"$version\": no version has been decided"
[ "$tag" = "v$version" ] || no "the tag is $tag, and VERSION says $version"
if grep -n "first version is not out yet\|ith the first version" README.md INSTALL.md docs/*.md; then no "the texts still say that there is no release"; fi
sh pack/notes.sh "$version" > /dev/null || no "nothing says what is in this version"
node docs/images/buttons.mjs && git diff --quiet README.md docs || no "the buttons of the front page are not those of this version"

at=$(git rev-parse HEAD^)
[ "$at" = "$(git rev-parse origin/main)" ] || [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || no "this commit does not stand on the newest one of main"
more=$(git diff --name-only HEAD^ HEAD | grep -vxE 'pack/VERSION|[A-Z]+\.md|docs/.*\.(md|svg)' || :)
[ -z "$more" ] || no "this commit changes more than texts:" $more
for what in test store apple keys; do
  n=$(gh api "repos/$GH_REPO/actions/workflows/$what.yml/runs?head_sha=$at&status=success" --jq .total_count)
  [ "$n" -gt 0 ] || no "the workflow \"$what\" has not passed for $at"
done
[ -z "$bad" ] || exit 1
echo "ok   $version"
