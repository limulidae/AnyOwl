#!/bin/sh
# Adds the source that AnyOwl itself keeps for Arch Linux, installs AnyOwl from it, brings it up to date with the system, and removes it:
# sh test/pacman.sh
# The computer is a container that starts like Arch Linux. The key is made up here, and the files lie where a release would put them:
# the lists in pack/linux/pacman, the packages in releases/download.
set -eu
if [ "${1:-}" = in ]; then
  no() { echo "NOT  $*"; exit 1; }
  sam() { su - sam -s /bin/sh -c "export ANYOWL_NO_BROWSER=1; $1"; }
  until_() { what=$1 n=60; shift; while ! "$@" >/dev/null 2>&1; do n=$((n - 1)); [ $n -gt 0 ] || no "$what"; sleep 1; done; }
  runs() { sam "anyowl status" | grep -q "$1 runs at "; }
  has() { is=$(pacman -Q anyowl | cut -d' ' -f2) && [ "$is" = "$1" ] || no "it has $is, and not $1"; }

  pacman-key --init >/dev/null
  pacman-key --add /srv/pack/linux/pacman/anyowl.asc >/dev/null
  pacman-key --lsign-key AnyOwl >/dev/null
  cat >> /etc/pacman.conf <<'END'

[anyowl]
SigLevel = Required DatabaseRequired
Server = file:///srv/pack/linux/pacman/$arch
END
  pacman -Sy --noconfirm anyowl >/tmp/said 2>&1 || { tail -20 /tmp/said; no "it does not install"; }
  has 0.0.1-1
  sam anyowl >/dev/null
  until_ "it does not run after it was opened" runs 0.0.1
  echo "ok   the source installs it, signed, and it runs"

  cp -r /srv2/pack/linux/pacman/. /srv/pack/linux/pacman/
  cp -r /srv2/releases/. /srv/releases/
  pacman -Syu --noconfirm anyowl >/tmp/said 2>&1 || { tail -20 /tmp/said; no "the system's update fails"; }
  has 0.0.2-1
  sam "anyowl restart" >/dev/null
  until_ "the new version does not run" runs 0.0.2
  echo "ok   comes up to date with the system"

  sam "anyowl uninstall" >/dev/null
  pacman -R --noconfirm anyowl >/tmp/said 2>&1 || { tail -20 /tmp/said; no "it does not come out"; }
  [ ! -e /usr/bin/anyowl ] || no "the program is still there"
  echo "ok   and comes out again"
  exit 0
fi

at=$(mktemp -d)
trap 'rm -rf "$at" dist lists' EXIT
export SIGNING_KEY="made up for this test, 0123456789 abcdefghijklmnopqrstuvwxyz"
for version in 0.0.1 0.0.2; do
  TARGETS="linux/amd64 linux/arm64" sh pack/build.sh "$version" >/dev/null
  sh pack/linux/pacman/make.sh "$version" "../../../../releases/download/v$version" >/dev/null
  mkdir -p "$at/$version/pack/linux" "$at/$version/releases/download/v$version"
  cp -r lists/pacman "$at/$version/pack/linux/"
  cp dist/*.pkg.tar.zst "$at/$version/releases/download/v$version/"
  rm -rf lists
done
docker run --rm -v "$at/0.0.1:/srv" -v "$at/0.0.2:/srv2" -v "$PWD/test/pacman.sh:/pacman.sh:ro" archlinux:latest \
  sh -c 'useradd -m sam && sh /pacman.sh in'
