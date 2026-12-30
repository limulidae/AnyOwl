#!/bin/sh
# Installs AnyOwl on Linux or a Mac, only for your user account. It does not need an administrator.
#   curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh
# It puts one file into ~/.local/bin, starts it whenever you sign in, and opens the AnyOwl page. `anyowl uninstall` removes it.
set -eu

main() {
  from=${ANYOWL_FROM:-https://github.com/limulidae/AnyOwl/releases/latest/download}
  to=${ANYOWL_BIN:-$HOME/.local/bin}
  say() { printf '%s\n' "$*" >&2; }
  fail() { say "AnyOwl: $*"; exit 1; }

  case $(uname -s) in
    Linux) os=linux ;;
    Darwin) os=darwin ;;
    *) fail "this script is for Linux and Mac. For Windows, use install.ps1" ;;
  esac
  case $(uname -m) in
    x86_64 | amd64) arch=amd64 ;;
    aarch64 | arm64) arch=arm64 ;;
    *) fail "there is no version for $(uname -m)" ;;
  esac
  if [ "$(id -u)" = 0 ] && [ "${SUDO_USER:-root}" != root ]; then
    fail "run this line without sudo. AnyOwl is installed only for your own account, and needs no administrator."
  fi
  if [ $os = linux ] && [ -x /usr/bin/anyowl ]; then
    say "AnyOwl is already here, and gets its updates together with your system. Nothing was downloaded."
    /usr/bin/anyowl install
    rm -f "$HOME/.local/bin/anyowl" # What this script put here before the system had it.
    [ -n "${ANYOWL_NO_BROWSER:-}" ] || /usr/bin/anyowl open
    return
  fi
  # A program made with today's Go does not start on an older one.
  if [ $os = darwin ] && [ "$(sw_vers -productVersion | cut -d. -f1)" -lt 13 ]; then fail "this Mac has macOS $(sw_vers -productVersion). AnyOwl needs macOS 13 or newer."; fi
  # In a terminal under Rosetta, uname reports the wrong processor.
  if [ $os = darwin ] && [ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" = 1 ]; then arch=arm64; fi

  file=anyowl-$os-$arch.tar.gz
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  # newer tells whether what is here is newer than what comes. One from the code is, unless a later day published the other.
  newer() {
    case $1 in
      code-*)
        made=
        case $from in https://*) if command -v curl >/dev/null; then made=$(curl -fsSLI --proto '=https' "$from/SHA256SUMS" 2>/dev/null | tr -d '\r' | awk 'tolower($1) == "last-modified:" { m = index("JanFebMarAprMayJunJulAugSepOctNovDec", $4); printf "%04d%02d%02d", $5, (m + 2) / 3, $3 }'); fi ;; esac
        day=$(printf %s "$1" | cut -c6-15 | tr -d -)
        [ -z "$made" ] || [ "$day" -ge "$made" ] ;;
      *) printf '%s %s\n' "${1%%-*}" "$2" | awk '{ split($1, a, "."); split($2, b, "."); for (i = 1; i <= 3; i++) if (a[i] + 0 != b[i] + 0) exit !(a[i] + 0 > b[i] + 0); exit 1 }' ;;
    esac
  }
  get() {
    case $from in
      https://*) if command -v curl >/dev/null; then curl -fsSL --proto '=https' "$from/$1" -o "$tmp/$1"; else wget -q "$from/$1" -O "$tmp/$1"; fi ;;
      *) cp "$from/$1" "$tmp/$1" ;;
    esac || fail "could not download $1 from $from"
  }
  get "$file"
  get SHA256SUMS
  want=$(grep " \*\{0,1\}$file\$" "$tmp/SHA256SUMS" | cut -d' ' -f1)
  have=$( (sha256sum "$tmp/$file" 2>/dev/null || shasum -a 256 "$tmp/$file") | cut -d' ' -f1)
  [ -n "$want" ] && [ "$want" = "$have" ] || fail "the downloaded file does not match the published checksum. Nothing was installed."

  tar -xzf "$tmp/$file" -C "$tmp" anyowl
  if [ $os = darwin ] && tar -xzf "$tmp/$file" -C "$tmp" AnyOwl.app 2>/dev/null; then export ANYOWL_APP="$tmp/AnyOwl.app"; fi
  # A newer AnyOwl, from the code or with a higher number, is not replaced without a word.
  was=$("$to/anyowl" version 2>/dev/null | sed -n 's/^anyowl //p') || was=
  comes=$("$tmp/anyowl" version 2>/dev/null | sed -n 's/^anyowl //p') || comes=
  if [ -n "$was" ] && [ -n "$comes" ] && newer "$was" "$comes"; then
    say "The AnyOwl on this computer is newer: $was."
    say "This would put AnyOwl $comes in its place."
    answer=
    if [ -z "${CI:-}" ] && { [ -t 1 ] || [ -t 2 ]; } && { printf 'Replace it with the older one? [y/N] ' > /dev/tty; } 2>/dev/null; then read -r answer < /dev/tty || answer=; fi
    case $answer in
      y | Y | yes | Yes | YES) ;;
      *) say "Nothing was changed. AnyOwl $was stays."; return ;;
    esac
  fi

  mkdir -p "$to"
  # Replace the file in one step, so that a running AnyOwl is not overwritten.
  mv "$tmp/anyowl" "$to/.anyowl.new" && chmod 755 "$to/.anyowl.new" && mv "$to/.anyowl.new" "$to/anyowl"
  "$to/anyowl" install

  [ -n "${ANYOWL_NO_BROWSER:-}" ] || "$to/anyowl" open
}

main
