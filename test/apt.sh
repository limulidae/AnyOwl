#!/bin/sh
# Installs AnyOwl with APT, brings it up to date and removes it, on a computer that may be thrown away: sh test/apt.sh
# The key is made up here. The packages come from a server on this computer.
set -eu
[ -n "${CI:-}" ] || { echo "this is for a computer that may be thrown away"; exit 1; }
export ANYOWL_NO_BROWSER=1 DEBIAN_FRONTEND=noninteractive TARGETS="linux/amd64 linux/arm64"
SIGNING_KEY=$(head -c 48 /dev/urandom | base64 -w0) && export SIGNING_KEY
ok() { echo "ok   $*"; }
no() { echo "NOT  $*"; exit 1; }
until_() { what=$1 n=$2; shift 2; while ! "$@" >/dev/null 2>&1; do n=$((n - 1)); [ $n -gt 0 ] || no "$what"; sleep 1; done; }
runs() { grep -q "\"version\":\"$1\"" "$HOME/.anyowl/daemon.json" && anyowl status | grep -q " runs at "; }

mkdir -p /tmp/apt
for v in 0.1.0 0.1.1; do
  sh pack/build.sh $v >/dev/null && sh pack/linux/apt/make.sh $v http://127.0.0.1:8124 >/dev/null
  rm -rf "/tmp/apt-$v" && mv dist "/tmp/apt-$v"
done
cp /tmp/apt-0.1.0/* /tmp/apt/
(cd /tmp/apt && exec python3 -m http.server 8124 --bind 127.0.0.1 >/dev/null 2>&1) &
trap 'kill $!' EXIT

for system in ubuntu:22.04 ubuntu:24.04 debian:12 debian:13; do
  docker run --rm --network host -v /tmp/apt:/apt:ro $system sh -euc '
    apt-get update -qq >/dev/null
    apt-get install -y -qq --no-install-recommends /apt/anyowl-linux-$(dpkg --print-architecture).deb >/dev/null 2>&1
    anyowl version | grep -qF 0.1.0
    apt-get update 2>&1 | tee /tmp/said | grep -q 127.0.0.1:8124
    if grep -E "^(W|E):" /tmp/said; then exit 1; fi
    apt-cache policy anyowl | grep -q 127.0.0.1:8124' || no "$system does not take it"
  ok "$system installs it, and trusts its list"
done

mkdir -p "$HOME/.local/share"
sudo -E apt-get install -y -qq "/tmp/apt/anyowl-linux-$(dpkg --print-architecture).deb" >/dev/null
[ "$(command -v anyowl)" = /usr/bin/anyowl ] || no "is not where APT puts programs"
anyowl
until_ "runs after it was opened once" 20 runs 0.1.0
systemctl --user is-enabled anyowl >/dev/null || no "does not start with the desktop"
ok "is opened once, runs, and starts when the person signs in"

cp /tmp/apt-0.1.1/* /tmp/apt/
echo "Description: changed on the way" >> /tmp/apt/Packages
if sudo apt-get update -o Dir::Etc::sourcelist=/etc/apt/sources.list.d/anyowl.sources -o Dir::Etc::sourceparts=- 2>&1 | grep -E '^(W|E):' >/tmp/said; then ok "a list that was changed is refused"; else no "takes a list that was changed"; fi
cp /tmp/apt-0.1.1/* /tmp/apt/
sudo apt-get update -qq
sudo apt-get install -y -qq --only-upgrade anyowl >/dev/null
until_ "the new version does not run" 40 runs 0.1.1
ok "comes up to date with the system, and goes on as the new version"

anyowl uninstall
[ -x /usr/bin/anyowl ] || no "removed what belongs to APT"
[ ! -e "$HOME/.config/systemd/user/anyowl.service" ] || no "still starts"
ok "is removed by the person, and leaves the program to APT"
anyowl >/dev/null
until_ "runs after it was opened again" 20 runs 0.1.1
sudo apt-get remove -y -qq anyowl >/dev/null
until_ "still runs or starts after apt remove" 100 sh -c '! pgrep -x anyowl && [ ! -e "$HOME/.config/systemd/user/anyowl.service" ]'
ok "ends and no longer starts after apt remove"
