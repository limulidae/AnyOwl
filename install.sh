#!/bin/sh
# Installs ai-porter on Linux or a Mac, for you alone; nothing asks for an administrator.
#   curl -fsSL https://raw.githubusercontent.com/limulidae/ai-porter/main/install.sh | sh
# It puts one file into ~/.local/bin, has it start when you sign in, and opens its page. `ai-porter uninstall` takes it all out.
set -eu

main() {
  from=${AI_PORTER_FROM:-https://github.com/limulidae/ai-porter/releases/latest/download}
  to=${AI_PORTER_BIN:-$HOME/.local/bin}
  say() { printf '%s\n' "$*" >&2; }
  fail() { say "ai-porter: $*"; exit 1; }

  case $(uname -s) in
    Linux) os=linux ;;
    Darwin) os=darwin ;;
    *) fail "this script is for Linux and Macs; for Windows there is install.ps1" ;;
  esac
  case $(uname -m) in
    x86_64 | amd64) arch=amd64 ;;
    aarch64 | arm64) arch=arm64 ;;
    *) fail "there is no build for $(uname -m)" ;;
  esac
  # A terminal under Rosetta says the wrong thing.
  if [ $os = darwin ] && [ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" = 1 ]; then arch=arm64; fi

  file=ai-porter-$os-$arch.tar.gz
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  get() {
    case $from in
      https://*) if command -v curl >/dev/null; then curl -fsSL --proto '=https' "$from/$1" -o "$tmp/$1"; else wget -q "$from/$1" -O "$tmp/$1"; fi ;;
      *) cp "$from/$1" "$tmp/$1" ;;
    esac || fail "could not get $1 from $from"
  }
  get "$file"
  get SHA256SUMS
  want=$(grep " \*\{0,1\}$file\$" "$tmp/SHA256SUMS" | cut -d' ' -f1)
  have=$( (sha256sum "$tmp/$file" 2>/dev/null || shasum -a 256 "$tmp/$file") | cut -d' ' -f1)
  [ -n "$want" ] && [ "$want" = "$have" ] || fail "what arrived is not what was published. Nothing was installed."

  tar -xzf "$tmp/$file" -C "$tmp" ai-porter
  mkdir -p "$to"
  # In one step, so that a running one is not written over.
  mv "$tmp/ai-porter" "$to/.ai-porter.new" && chmod 755 "$to/.ai-porter.new" && mv "$to/.ai-porter.new" "$to/ai-porter"
  "$to/ai-porter" install

  case ":$PATH:" in
    *":$to:"*) ;;
    *) say "To use the command, add this to your shell's profile:  export PATH=\"$to:\$PATH\"" ;;
  esac
  [ -n "${AI_PORTER_NO_BROWSER:-}" ] || "$to/ai-porter" open
}

main
