#!/bin/sh
# Prints what CHANGELOG.md says about a version: sh pack/notes.sh 0.1.0
set -eu
notes=$(awk -v v="## $1" '$0 == v { on = 1; next } /^## / { on = 0 } on' CHANGELOG.md)
[ -n "$notes" ] || { echo "CHANGELOG.md says nothing about $1" >&2; exit 1; }
printf '%s\n' "$notes" | sed '/./,$!d'
