#!/bin/sh
# Installs dist/AnyOwl-Mac.zip with Homebrew, from a tap that exists only here, on a Mac that may be thrown away: sh test/brew.sh 0.1.0
set -eu
[ -n "${CI:-}" ] || { echo "this is for a computer that may be thrown away"; exit 1; }
version=$1 tap=anyowl/rehearsal owl="$HOME/.local/bin/anyowl"
export HOMEBREW_NO_AUTO_UPDATE=1 HOMEBREW_NO_ENV_HINTS=1 HOMEBREW_NO_INSTALL_CLEANUP=1
ok() { echo "ok   $*"; }
no() { echo "NOT  $*"; exit 1; }

brew tap-new --no-git "$tap" >/dev/null
at="$(brew --repository "$tap")/Casks"
mkdir -p "$at"
sh pack/mac/homebrew/make.sh "$version" dist/AnyOwl-Mac.zip > "$at/anyowl.rb"
brew trust "$tap" 2>/dev/null || true
brew style "$at/anyowl.rb" || no "is not written as Homebrew wants it"
ok "is written as Homebrew wants it"
# The real address has no file yet.
sed -i '' "s#url \".*\"#url \"file://$PWD/dist/AnyOwl-Mac.zip\"#" "$at/anyowl.rb"
grep -q file:// "$at/anyowl.rb" || no "the address was not changed"

brew install "$tap/anyowl"
"$owl" status | grep -q " runs at " || no "does not run after brew install"
"$owl" version | grep -qF "$version" || no "is another version: $("$owl" version)"
[ -d /Applications/AnyOwl.app ] || no "is not among the applications"
ok "one line installs it, and it runs"
codesign --verify --strict "$owl" && codesign -dv "$owl" 2>&1 | grep -E '^(Identifier|Authority|CodeDirectory)' | sed '/^Authority/s/: .*//' && ok "what stays on the computer keeps its signature"
brew reinstall "$tap/anyowl"
"$owl" status | grep -q " runs at " || no "does not run after brew reinstall"
ok "installs again over itself"
brew uninstall anyowl
if [ -e "$owl" ] || [ -e /Applications/AnyOwl.app ] || [ -e "$HOME/Library/LaunchAgents/dev.anyowl.plist" ]; then no "brew uninstall leaves something behind"; fi
[ -d "$HOME/.anyowl" ] || no "brew uninstall deleted what the person chose"
ok "brew uninstall takes it out, and keeps what the person chose"
brew install "$tap/anyowl" >/dev/null
"$owl" uninstall --all
brew uninstall --zap anyowl || no "brew cannot forget it after it was removed on its page"
[ ! -e "$HOME/.anyowl" ] || no "--zap leaves something"
ok "and after it was removed on its own page, brew forgets it too"
brew untap "$tap" >/dev/null
