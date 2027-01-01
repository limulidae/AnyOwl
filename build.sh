#!/bin/sh
# Gets the newest code of AnyOwl, builds it on this Mac or Linux computer, and puts it in the place of your AnyOwl. The same line does it
# every time:
#   curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/build.sh | sh
# Or in the folder with the code: sh build.sh
# The code is in the folder AnyOwl of your own folder. It needs Git and Go: what is missing or too old, it gets. Your apps and settings
# stay. When something goes wrong, the AnyOwl that you have goes on. For Windows there is build.ps1.
set -eu

main() {
  say() { printf '  %s\n' "$*"; }
  done_() { say "ok  $*"; }
  fail() { printf '\n  %s\n\n' "$*" >&2; exit 1; }
  has() { command -v "$1" >/dev/null 2>&1; }
  began=$(date +%s)
  to=$HOME/.local/bin owl=$HOME/.local/bin/anyowl
  case $(uname -s) in
    Linux) os=linux ;;
    Darwin) os=darwin ;;
    *) fail "This is for Linux and Mac. For Windows, use build.ps1." ;;
  esac
  printf '\n  AnyOwl, from its newest code\n\n'
  [ "$(id -u)" != 0 ] || [ "${SUDO_USER:-root}" = root ] || fail "Run this without sudo. AnyOwl is only for your own account."
  [ ! -x /usr/bin/anyowl ] || fail "AnyOwl came here with the packages of your system, and this changes only one of your own. Remove that one first, for example: sudo apt remove anyowl"
  # Homebrew is not on the PATH of every terminal.
  for p in /opt/homebrew/bin /usr/local/bin; do if ! has brew && [ -x $p/brew ]; then PATH=$PATH:$p; fi; done

  # Git, and the code. On a Mac without Apple's tools, git is there and does nothing.
  if ! git --version >/dev/null 2>&1; then
    say "Installing Git..."
    if has brew; then brew install -q git
    elif [ $os = darwin ]; then fail "Git is missing. Get it with this line, and then do this again: xcode-select --install"
    elif has apt-get; then sudo apt-get install -y -qq git
    elif has dnf; then sudo dnf install -y -q git
    elif has zypper; then sudo zypper -q install -y git
    elif has pacman; then sudo pacman -S --noconfirm git
    fi || true
    git --version >/dev/null 2>&1 || fail "Git was not installed. Install it, and then do this again: https://git-scm.com"
  fi
  done_ "$(git --version)"
  if [ -n "$here" ]; then at=$here; else at=${ANYOWL_CODE:-$HOME/AnyOwl}; fi
  from=${ANYOWL_REPO:-https://github.com/limulidae/AnyOwl}
  if [ ! -d "$at" ] || [ -z "$(ls -A "$at")" ]; then
    say "Getting the code..."
    git clone -q "$from" "$at" || fail "The code could not be fetched."
  else
    [ -e "$at/.git" ] && [ -f "$at/internal/keep/keep.go" ] || fail "The folder $at is there, and it is not the code of AnyOwl. Give it another name, and then do this again."
    on=$(git -C "$at" rev-parse --abbrev-ref HEAD)
    [ "$on" = main ] || fail "The folder $at is on \"$on\" and not on main. Nothing was changed. To go on: git -C \"$at\" switch main"
    was=$(cksum < "$at/build.sh" 2>/dev/null || true)
    git -C "$at" fetch -q origin main || fail "The newest code could not be fetched."
    git -C "$at" merge -q --ff-only FETCH_HEAD || fail "There are changes of your own in $at. They stay, and nothing was built. Put them away with: git -C \"$at\" stash"
    # A newer version of this script takes over.
    if [ -n "$here" ] && [ -z "${ANYOWL_AGAIN:-}" ] && [ "$was" != "$(cksum < "$at/build.sh")" ]; then ANYOWL_AGAIN=1 exec sh "$at/build.sh"; fi
  fi
  commit=$(git -C "$at" log -1 --format=%h --abbrev=7) when=$(git -C "$at" log -1 --format=%cd --date=format-local:%Y-%m-%d-%H%M)
  if [ -n "$(git -C "$at" status --porcelain --untracked-files=no)" ]; then commit=$commit+; fi
  done_ "The newest code: $commit, $(git -C "$at" log -1 --format=%s)"
  case $commit in *+) say "There are changes of your own in $at. They are a part of this." ;; esac
  # Already on this code: nothing to build. The one that runs stays running; one that was closed starts again.
  if [ -x "$owl" ] && [ "$commit" = "${commit%+}" ] && [ "$("$owl" version 2>/dev/null)" = "anyowl code-$when-$commit" ]; then
    if "$owl" status 2>/dev/null | grep -q ' runs at '; then
      done_ "Already on the newest code ($commit). Nothing to do."
    else
      say "Already on the newest code, and AnyOwl was not running. Starting it..."
      "$owl" start >/dev/null || fail "It does not start. To see why: $owl run"
      done_ "It runs: AnyOwl from the newest code ($commit)."
      if [ -z "${ANYOWL_NO_BROWSER:-}" ]; then
        said=$("$owl" open) && case $said in *"is open in your browser"*) done_ "Its page is open in your browser." ;; *) printf '%s\n' "$said" ;; esac
      fi
    fi
    echo
    return
  fi

  # Go, as new as the code asks for. One that this script got lies in a folder of its own, and changes nothing else on the computer.
  need=$(sed -n 's/^go \([0-9]*\.[0-9]*\).*/\1/p' "$at/go.mod")
  own=${XDG_CACHE_HOME:-$HOME/.cache}/anyowl-build
  fits() { v=$("$1" env GOVERSION 2>/dev/null | sed -n 's/^go\([0-9]*\.[0-9]*\).*/\1/p') && [ -n "$v" ] && [ "${v%.*}" -eq "${need%.*}" ] && [ "${v#*.}" -ge "${need#*.}" ]; }
  go=
  for g in go /usr/local/go/bin/go "$own/go/bin/go"; do if [ -z "$go" ] && has "$g" && fits "$g"; then go=$g; fi; done
  if [ -z "$go" ]; then
    say "Getting Go from go.dev..."
    case $(uname -m) in x86_64 | amd64) arch=amd64 ;; aarch64 | arm64) arch=arm64 ;; *) fail "Go $need or newer is missing. Install it, and then do this again: https://go.dev/dl" ;; esac
    mkdir -p "$own"
    # The newest one is the first in the list: its name, and further down the same file's checksum.
    curl -fsSL "https://go.dev/dl/?mode=json" -o "$own/list" || fail "Go could not be fetched. Install it, and then do this again: https://go.dev/dl"
    file=$(sed -n 's/.*"filename": "\(go[0-9.]*\.'$os-$arch'\.tar\.gz\)".*/\1/p' "$own/list" | head -1)
    want=$(sed -n "/\"$file\"/,/}/s/.*\"sha256\": \"\([0-9a-f]*\)\".*/\1/p" "$own/list" | head -1)
    [ -n "$file" ] && curl -fsSL "https://go.dev/dl/$file" -o "$own/go.tar.gz" || fail "Go could not be fetched. Install it, and then do this again: https://go.dev/dl"
    have=$( (sha256sum "$own/go.tar.gz" 2>/dev/null || shasum -a 256 "$own/go.tar.gz") | cut -d' ' -f1)
    [ -n "$want" ] && [ "$want" = "$have" ] || fail "What came from go.dev is not what it says there. Nothing was changed."
    rm -rf "$own/go"; tar -xzf "$own/go.tar.gz" -C "$own"; rm "$own/go.tar.gz" "$own/list"
    go=$own/go/bin/go
    fits "$go" || fail "Go does not start here. Install it, and then do this again: https://go.dev/dl"
  fi
  done_ "Go $("$go" env GOVERSION | sed 's/^go//')"

  say "Building it..."
  mkdir -p "$to"
  trap 'rm -f "$to/.anyowl.new"' EXIT
  (cd "$at" && CGO_ENABLED=0 GOOS='' GOARCH='' "$go" build -trimpath -buildvcs=false -ldflags "-s -w -X github.com/limulidae/AnyOwl/internal/keep.Version=code-$when-$commit -X github.com/limulidae/AnyOwl/internal/keep.Made=$(printf %.10s "$when")" -o "$to/.anyowl.new" .) || fail "It could not be built. Your AnyOwl stays as it was."
  [ "$("$to/.anyowl.new" version)" = "anyowl code-$when-$commit" ] || fail "What was built does not start. Your AnyOwl stays as it was."
  done_ "It is built."

  # In the place of the one that is there. The old one waits beside it until the new one runs.
  runs() { i=0; while [ $i -lt 80 ]; do if "$owl" status 2>/dev/null | grep -q ' runs at '; then return; fi; sleep 0.25; i=$((i + 1)); done; return 1; }
  # Linux does not start what was started five times within five minutes, unless it is told to forget that.
  again() { if [ $os = linux ] && has systemctl; then systemctl --user reset-failed anyowl >/dev/null 2>&1 || true; fi; "$owl" install >/dev/null; }
  if [ -x "$owl" ]; then cp -p "$owl" "$to/.anyowl.old"; fi
  mv "$to/.anyowl.new" "$owl"
  if ! { again && runs; }; then
    if [ -x "$to/.anyowl.old" ]; then
      "$owl" stop >/dev/null 2>&1 || true
      mv "$to/.anyowl.old" "$owl"; again || true
      fail "The new one did not work, and your AnyOwl from before goes on."
    fi
    fail "It does not start. To see why: $owl run"
  fi
  rm -f "$to/.anyowl.old"
  done_ "It runs: AnyOwl from the code of $(printf %s "$when" | sed 's/-\(..\)\(..\)$/ \1:\2/') ($commit). That took $(($(date +%s) - began)) seconds."
  if [ -z "${ANYOWL_NO_BROWSER:-}" ]; then
    # On a server it says instead how the page opens on the person's own computer.
    said=$("$owl" open) && case $said in *"is open in your browser"*) done_ "Its page is open in your browser." ;; *) printf '%s\n' "$said" ;; esac
  fi
  echo
}

# Where this file is, when it was started as one.
here=
case $0 in *build.sh) here=$(cd "$(dirname "$0")" && pwd); [ -e "$here/.git" ] || here= ;; esac
main
