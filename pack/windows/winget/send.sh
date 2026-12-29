#!/bin/sh
# Hands dist/winget in at Microsoft's list, as a pull request: sh pack/windows/winget/send.sh 0.1.0
# It writes one commit on the owner's copy of that list, through GitHub's API. The copy may be old: only new files are added, and they do not
# touch what others changed since. Bringing the copy up to date would need a token that may change workflows, and this one may not.
# test/winget.ps1 has let WinGet check these files and install from them before.
set -eu
version=$1 id=limulidae.AnyOwl list=microsoft/winget-pkgs copy=${GITHUB_REPOSITORY_OWNER:-limulidae}/winget-pkgs
branch=anyowl-$version at=manifests/l/limulidae/AnyOwl

was=$(gh api "repos/$list/pulls?state=all&head=${copy%%/*}:$branch" --jq '.[0].html_url // empty')
if [ -n "$was" ]; then echo "It is there already: $was"; exit 0; fi

base=$(gh api "repos/$copy" --jq .default_branch)
read -r from all <<END
$(gh api "repos/$copy/commits/$base" --jq '.sha + " " + .commit.tree.sha')
END
tree=$(for f in "$id.yaml" "$id.installer.yaml" "$id.locale.en-US.yaml"; do
  jq -Rs --arg path "$at/$version/$f" '{path: $path, mode: "100644", type: "blob", content: .}' "dist/winget/$f"
done | jq -s --arg base "$all" '{base_tree: $base, tree: .}' | gh api "repos/$copy/git/trees" --input - --jq .sha)

new="New version"
if gh api "repos/$list/contents/$at" > /dev/null 2>&1; then :; else new="New package"; fi
title="$new: $id version $version"
commit=$(jq -n --arg m "$title" --arg t "$tree" --arg p "$from" '{message: $m, tree: $t, parents: [$p]}' | gh api "repos/$copy/git/commits" --input - --jq .sha)

# A try that stopped halfway may have left the branch.
gh api "repos/$copy/git/refs" -f ref="refs/heads/$branch" -f sha="$commit" --jq .ref 2>/dev/null ||
  gh api -X PATCH "repos/$copy/git/refs/heads/$branch" -f sha="$commit" -F force=true --jq .ref
body="Made by the release workflow of https://github.com/limulidae/AnyOwl. Before that, on Windows, \`winget validate --manifest\` found nothing wrong with these files, and \`winget install --manifest\` installed from them."
gh api "repos/$list/pulls" -f title="$title" -f head="${copy%%/*}:$branch" -f base=master -f body="$body" --jq '"It waits for Microsoft: " + .html_url'
