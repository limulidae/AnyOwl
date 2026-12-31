#!/bin/sh
# Installs AnyOwl with Homebrew on Linux, from a tap that exists only here, on a computer that may be thrown away, brings it up to date the
# same way, and removes it: sh test/brew-linux.sh
set -eu
[ -n "${CI:-}" ] || { echo "this is for a computer that may be thrown away"; exit 1; }
tap=anyowl/rehearsal
export HOMEBREW_NO_AUTO_UPDATE=1 HOMEBREW_NO_ENV_HINTS=1 HOMEBREW_NO_INSTALL_CLEANUP=1 ANYOWL_NO_BROWSER=1
command -v brew >/dev/null || PATH="/home/linuxbrew/.linuxbrew/bin:$PATH"
ok() { echo "ok   $*"; }
no() { echo "NOT  $*"; exit 1; }
until_() { what=$1 n=60; shift; while ! "$@" >/dev/null 2>&1; do n=$((n - 1)); [ $n -gt 0 ] || no "$what"; sleep 1; done; }
runs() { anyowl status | grep -q "$1 runs at "; }

case $(uname -m) in x86_64) cpu=amd64 ;; aarch64) cpu=arm64 ;; *) no "no AnyOwl for $(uname -m)" ;; esac
brew tap-new --no-git "$tap" >/dev/null
at="$(brew --repository "$tap")/Formula"
mkdir -p "$at"
# The real addresses have no files yet. Both are pointed at the one for this computer, which is the one that is installed.
put() {
  TARGETS="linux/amd64 linux/arm64" sh pack/build.sh "$1" >/dev/null
  sh pack/linux/homebrew/make.sh "$1" dist/anyowl-linux-amd64.tar.gz dist/anyowl-linux-arm64.tar.gz > "$at/anyowl.rb"
  sed -i "s#url \".*anyowl-linux-.*\"#url \"file://$PWD/dist/anyowl-linux-$cpu.tar.gz\"#" "$at/anyowl.rb"
  grep -q file:// "$at/anyowl.rb" || no "the address was not changed"
}
put 0.0.1
brew trust "$tap" 2>/dev/null || true
brew style "$at/anyowl.rb" || no "is not written as Homebrew wants it"
ok "is written as Homebrew wants it"

brew install --formula "$tap/anyowl"
anyowl version | grep -qF "anyowl 0.0.1" || no "is another version: $(anyowl version)"
anyowl >/dev/null
until_ "does not run after it was opened" runs 0.0.1
grep -q "opt/anyowl/bin/anyowl" "$HOME/.config/systemd/user/anyowl.service" || no "what starts it at sign-in does not name the place that stays"
ok "one line installs it, it runs, and it starts at sign-in"

put 0.0.2
brew upgrade --formula anyowl
anyowl restart
until_ "the new version does not run" runs 0.0.2
anyowl version | grep -qF "anyowl 0.0.2" || no "is another version after the update: $(anyowl version)"
grep -q "opt/anyowl/bin/anyowl" "$HOME/.config/systemd/user/anyowl.service" || no "the update broke what starts it at sign-in"
ok "comes up to date with Homebrew, and goes on as the new version"

anyowl uninstall
brew list --formula anyowl >/dev/null 2>&1 && no "Homebrew still has it on its list after it was removed"
[ -d "$HOME/.anyowl" ] || no "removing it deleted what the person chose"
ok "removing it takes it off Homebrew's list too, and keeps what the person chose"
brew untap "$tap" >/dev/null
rm -rf dist
