#!/bin/sh
# Whether the tagged commit may become a release. sh pack/ready.sh v0.1.0
# A release needs a version that the owner of AnyOwl has decided and written into pack/VERSION. Nothing here decides one.
set -eu
tag=$1 version=$(cat pack/VERSION) bad=
no() { echo "NOT  $*"; bad=1; }

echo "$version" | grep -qxE '[0-9]+\.[0-9]+\.[0-9]+' || no "VERSION says \"$version\": no version has been decided"
[ "$tag" = "v$version" ] || no "the tag is $tag, and VERSION says $version"
git merge-base --is-ancestor HEAD origin/main || no "this commit is not on main"
if grep -n "first version is not out yet" README.md INSTALL.md docs/*.md; then no "the texts still say that there is no release"; fi
at=$(git rev-parse HEAD)
for what in test store apple keys; do
  n=$(gh api "repos/$GH_REPO/actions/workflows/$what.yml/runs?head_sha=$at&status=success" --jq .total_count)
  [ "$n" -gt 0 ] || no "the workflow \"$what\" has not passed for this commit"
done
[ -z "$bad" ] || exit 1
echo "ok   $version"
