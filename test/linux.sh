#!/bin/sh
# Installs AnyOwl with the one line on many kinds of Linux, as a person without an administrator's rights, starts the system again, brings
# AnyOwl up to date and takes it out: sh test/linux.sh [system...]
# Each system is a container that starts like a computer. With PUBLIC=1 it takes what is out now, from the line that INSTALL.md shows. With
# CODE=1 it is the line that gets the newest code and builds it (build.sh), done twice, on fewer systems.
set -u

# Inside a container: one step, as root.
if [ "${1:-}" = in ]; then
  set -eu
  step=$2
  sam() { su - sam -s /bin/sh -c "export XDG_RUNTIME_DIR=$run ANYOWL_NO_BROWSER=1 ANYOWL_FROM=${from:-}; PATH=\$PATH:\$HOME/.local/bin; $1"; }
  systemd() { [ -d /run/systemd/system ]; }
  until_() { what=$1 n=60; shift; while ! "$@" >/dev/null 2>&1; do n=$((n - 1)); [ $n -gt 0 ] || { echo "$what"; exit 1; }; sleep 0.5; done; }
  runs() { sam "anyowl status" | grep "$1 runs at "; }
  signin() { mkdir -p /run/user && systemctl start user@1000; } # As it happens when somebody signs in.
  line() { if [ -n "${PUBLIC:-}" ]; then sam "curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh"; else from=/files/$1 && sam "cat /files/install.sh | sh"; fi 2>&1; }
  post() { at=$1 body=$2 key=${3:-}; sam "if command -v curl >/dev/null; then curl -fsS -H 'Content-Type: application/json' -H 'X-Page-Key: $key' -d '$body' $at; else wget -qO- --header 'Content-Type: application/json' --header 'X-Page-Key: $key' --post-data '$body' $at; fi"; }
  # Connects an app, as the person does on the page.
  app() {
    page=$(sam "anyowl page" | head -1)
    key=$(post "${page%%/#*}/ui/enter" "{\"ticket\":\"${page##*=}\"}" | sed 's/.*"key": *"\([^"]*\)".*/\1/')
    post "${page%%/#*}/ui/apps" '{"name":"Notes"}' "$key" >/dev/null
  }
  home() { (cd /home/sam && find . -not -path './.cache*' | sort); }
  run=
  case $step in
    install)
      # Nobody is signed in yet, as after "su".
      home > /before
      line 1
      until_ "it does not run" runs "$one"
      ;;
    again)
      # The computer was started again. The person signs in, and types nothing.
      if systemd; then signin; run=/run/user/1000
      else sam "$(sed -n 's/^Exec=//p' /home/sam/.config/autostart/anyowl.desktop) >/dev/null 2>&1 &"; fi
      until_ "it does not start when the person signs in" runs "$one"
      if systemd; then sam "systemctl --user is-active --quiet anyowl" || { echo "it runs, and not by systemd"; exit 1; }; fi
      ;;
    update)
      if systemd; then run=/run/user/1000; fi
      app
      line 2
      until_ "the new version does not run" runs "$two"
      sam "anyowl status" | grep -q "  Notes " || { echo "it forgot the app that was connected"; exit 1; }
      if systemd; then
        pkill -9 -x anyowl
        until_ "it does not come back after it was killed" runs "$two"
      fi
      ;;
    code)
      if systemd; then signin; run=/run/user/1000; fi
      for time in first second; do
        sam "cat /files/build.sh | sh" 2>&1
        until_ "it does not run the $time time" runs "AnyOwl code-[^ ]*"
      done
      ;;
    remove)
      if systemd; then run=/run/user/1000; fi
      sam "anyowl uninstall --all"
      until_ "it still runs" sh -c '! pgrep -x anyowl' # It ends a moment after the command does.
      if [ -d /home/sam/AnyOwl ]; then exit; fi # The code is the person's, and Go keeps notes of its own.
      home > /after
      # Empty folders that every program uses stay.
      if diff /before /after | sed -n 's/^> //p' | while read -r f; do [ -d "/home/sam/$f" ] || echo "left: $f"; done | grep .; then exit 1; fi
      ;;
  esac
  exit
fi

[ -n "${CI:-}" ] || { echo "this is for a computer that may be thrown away"; exit 1; }
one=0.1.1 two=0.1.2 at=$(mktemp -d) arch=$(uname -m) steps="install again update remove"
if [ -n "${CODE:-}" ]; then
  steps="code remove"
elif [ -n "${PUBLIC:-}" ]; then
  one=$PUBLIC two=$PUBLIC
else
  for v in $one $two; do TARGETS=linux/$(go env GOARCH) sh pack/build.sh $v >/dev/null || exit 1; mv dist "$at/$([ $v = $one ] && echo 1 || echo 2)"; done
fi
cp install.sh build.sh test/linux.sh "$at/"
chmod -R a+rX "$at"

rpm='dnf install -y -q systemd shadow-utils util-linux procps-ng tar gzip curl-minimal diffutils findutils || dnf install -y -q systemd shadow-utils util-linux procps-ng tar gzip curl diffutils findutils'
suse='zypper -q -n install systemd shadow util-linux procps tar gzip curl diffutils findutils'
deb='apt-get update -qq && apt-get install -y -qq --no-install-recommends systemd dbus dbus-user-session libpam-systemd procps passwd curl ca-certificates'
all="ubuntu:22.04 ubuntu:26.04 debian:12 debian:13 fedora:latest almalinux:9 almalinux:10 opensuse/leap:16.0 opensuse/tumbleweed:latest alpine:latest ghcr.io/void-linux/void-glibc-full:latest ghcr.io/void-linux/void-musl-full:latest"
[ "$arch" = x86_64 ] && all="$all archlinux:latest"
[ -z "${CODE:-}" ] || all="debian:12 fedora:latest almalinux:9 opensuse/leap:16.0 alpine:latest ghcr.io/void-linux/void-musl-full:latest$([ "$arch" = x86_64 ] && echo " archlinux:latest")"

# What this computer does not let its own programs do, it does not let those in a container do either.
if [ -e /etc/apparmor.d/unix-chkpwd ]; then sudo apparmor_parser -R /etc/apparmor.d/unix-chkpwd 2>/dev/null; fi

try() {
  image=$1 name=try-$(echo "$1" | tr -c 'a-z0-9\n' -)
  case $image in
    ubuntu* | debian*) needs=$deb ;;
    opensuse*) needs=$suse ;;
    archlinux*) needs=: ;;
    alpine*) needs=${PUBLIC:+apk add -q curl} needs=${needs:-:} ;; # Else the line does with the wget that is there.
    *void*) needs='xbps-install -Syu xbps >/dev/null; xbps-install -y curl >/dev/null' ;;
    *) needs=$rpm ;;
  esac
  if [ -n "${CODE:-}" ]; then
    case $image in
      debian*) needs="$needs git" ;;
      fedora* | alma*) needs="($needs) && dnf install -y -q git" ;;
      opensuse*) needs="$needs git" ;;
      arch*) needs="pacman -Sy --noconfirm git" ;;
      alpine*) needs="apk add -q git curl" ;;
      *void*) needs="$needs; xbps-install -y git >/dev/null" ;;
    esac
  fi
  case $image in alpine* | *void*) first='sleep infinity' box=--init ;; *) box=--cgroupns=private first='/usr/lib/systemd/systemd' ;; esac
  cat >"$at/$name.made" <<END
FROM $image
RUN $needs
RUN userdel -r ubuntu 2>/dev/null; rm -f /etc/systemd/system/systemd-logind.service; (useradd -m -u 1000 sam || adduser -D -u 1000 sam) && rm -f /etc/nologin /run/nologin
STOPSIGNAL SIGRTMIN+3
CMD exec $first
END
  # What the system comes from has its bad moments.
  for wait in 10 30 no; do
    docker build -q -t "$name" - <"$at/$name.made" >"$at/$name.log" 2>&1 && break
    [ $wait != no ] || { cat "$at/$name.log"; echo "NOT  $image: the system itself could not be made"; return 1; }
    sleep $wait
  done
  docker rm -f "$name" >/dev/null 2>&1
  docker run -d --name "$name" --privileged $box --tmpfs /run --tmpfs /tmp -v "$at:/files:ro" -e one -e two -e PUBLIC "$name" >/dev/null || return 1
  sleep 3
  began=$(date +%s)
  for step in $steps; do
    if [ $step = again ]; then docker restart -t 10 "$name" >/dev/null && sleep 3; fi
    if ! docker exec -e one -e two -e PUBLIC "$name" sh /files/linux.sh in $step >"$at/$name.$step" 2>&1; then
      echo "NOT  $image: $step"
      sed 's/^/     /' "$at/$name.$step" | tail -20
      docker exec "$name" sh -c 'journalctl -n 25 --no-pager 2>/dev/null' | sed 's/^/     | /'
      docker rm -f "$name" >/dev/null
      return 1
    fi
  done
  docker rm -f "$name" >/dev/null
  if [ -n "${CODE:-}" ]; then echo "ok   $image, $arch: gets the code, builds it twice, runs, and is taken out ($(($(date +%s) - began)) s)"; return; fi
  echo "ok   $image, $arch: installs without an administrator, starts when the person signs in, comes up to date, leaves nothing ($(($(date +%s) - began)) s)"
}
export one two PUBLIC="${PUBLIC:-}"
pids=
for image in ${*:-$all}; do try "$image" & pids="$pids $!"; done
bad=0
for p in $pids; do wait "$p" || bad=1; done
rm -rf "$at"
exit $bad
