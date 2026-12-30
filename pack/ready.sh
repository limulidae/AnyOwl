#!/bin/sh
# Whether the commit that is checked out may be released: sh pack/ready.sh
# The version is the first one in CHANGELOG.md, where it stands once the owner has asked for a version. It must be the next one after pack/VERSION, which is the newest that is out.
set -eu
bad= was=$(cat pack/VERSION) version=$(sed -n 's/^## //p' CHANGELOG.md | head -1)
no() { echo "NOT  $*"; bad=1; }

if [ "$version" = Unreleased ]; then echo "NOT  the owner has not asked for a version yet: CHANGELOG.md begins with Unreleased"; exit 1
elif ! echo "$version" | grep -qxE '(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)'; then no "CHANGELOG.md begins with \"$version\", and not with a version"
elif [ "$version" = "$was" ]; then no "nothing is new since $was: CHANGELOG.md begins with it"
elif [ "$was" != none ]; then
  next=$(echo "$was" | awk -F. '{ print $1 "." $2 "." $3 + 1 "|" $1 "." $2 + 1 ".0|" $1 + 1 ".0.0" }')
  case "|$next|" in *"|$version|"*) ;; *) no "$version does not follow $was. The next one is one of $next" ;; esac
fi
sh pack/notes.sh "$version" > /dev/null || no "nothing says what is new in $version"
grep -qF "\"version\": \"$version\"" pack/new.json || no "pack/new.json does not say what is new in $version"
if gh api "repos/$GH_REPO/releases/tags/v$version" > /dev/null 2>&1; then no "$version is out already"; fi

# Every test has passed for this commit, or for one before it from which it differs only in texts and in workflows that make no difference to
# what is tested.
texts='pack/VERSION|pack/(ready|wait|which)\.sh|pack/windows/winget/send\.sh|(.*/)?[^/]*\.md|docs/.*|pack/linux/rpm/repodata/.*|\.github/watch\.mjs|\.github/workflows/(again|look|public|release|slow|store-package|tried|versions|watch)\.yml'
for what in test store apple keys; do
  passed=
  for at in $(git rev-list --first-parent --max-count=30 HEAD); do
    if git diff --name-only "$at" HEAD | grep -qvxE "$texts"; then break; fi
    if [ "$(gh api "repos/$GH_REPO/actions/workflows/$what.yml/runs?head_sha=$at&status=success" --jq .total_count)" -gt 0 ]; then passed=1; break; fi
  done
  [ -n "$passed" ] || no "the workflow \"$what\" has not passed"
done

tag=$(git ls-remote "https://github.com/$GH_REPO" "refs/tags/v$version" "refs/tags/v$version^{}" | tail -1 | cut -f1)
if [ -n "$tag" ] && [ -z "$bad" ] && [ "$tag" != "$(sh pack/texts.sh "$version")" ]; then no "the tag v$version stands at another commit: $tag"; fi
[ -z "$bad" ] || exit 1
echo "ok   $version"
