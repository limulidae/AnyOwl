#!/bin/sh
# Makes the commit of a release on top of the one that is checked out, and prints it: sh pack/texts.sh 0.1.0
# It changes only texts: the number in pack/VERSION, the buttons of the front page, and the lines that say that nothing is out yet.
# The same start gives the same commit, so that a second try finds what the first one left.
set -eu
echo "$1" > pack/VERSION
sed '/^> The first version is not out yet/,/^$/d' INSTALL.md > INSTALL.new && mv INSTALL.new INSTALL.md
node docs/images/buttons.mjs
if grep -n "not out yet" README.md INSTALL.md docs/*.md >&2; then echo "the texts still say that nothing is out" >&2; exit 1; fi
git add pack/VERSION README.md INSTALL.md docs/images
at=$(git log -1 --format=%cI)
GIT_AUTHOR_DATE=$at GIT_COMMITTER_DATE=$at git -c user.name=github-actions -c "user.email=41898282+github-actions[bot]@users.noreply.github.com" -c commit.gpgsign=false commit -q -m "AnyOwl $1"
git rev-parse HEAD
