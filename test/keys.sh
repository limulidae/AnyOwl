#!/bin/sh
# Looks for keys and passwords in the whole history and in what is staged: sh test/keys.sh
# It uses gitleaks in one fixed version, which Go checks against its public list of checksums. First it must find a key that was made up
# for this and stays in a temporary folder, so that a check that sees nothing cannot pass.
set -eu
look() { go run github.com/zricethezav/gitleaks/v8@v8.30.1 "$@" --config .github/gitleaks.toml --redact --no-banner --log-level warn; }
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
made_up=$(LC_ALL=C tr -dc A-Za-z0-9 < /dev/urandom | head -c 36 || true)
echo "token = \"ghp_$made_up\"" > "$tmp/new.txt"
if look dir "$tmp" >/dev/null 2>&1; then echo "NOT  it does not find a key that is there"; exit 1; fi
echo "ok   it finds a key that was made up"
look git . --log-opts=--all
echo "ok   no key in $(git rev-list --all --count) commits"
look git . --staged
echo "ok   no key in what is staged"
