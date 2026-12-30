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
runs() { hash -r; grep -q "\"version\":\"$1\"" "$HOME/.anyowl/daemon.json" && anyowl status | grep -q " runs at "; }

# As on GitHub: every version stays at its own address, and the newest one is also at "latest".
at=/tmp/apt
rm -rf $at && mkdir -p $at/download $at/latest
for v in 0.1.1 0.1.2 0.1.3; do
  sh pack/build.sh $v >/dev/null && sh pack/linux/apt/make.sh $v http://127.0.0.1:8124 >/dev/null
  mv dist $at/download/v$v
done
newest() { rm -rf $at/latest/download && cp -r "$at/download/v$1" $at/latest/download; }
newest 0.1.1
(cd $at && exec python3 -m http.server 8124 --bind 127.0.0.1 >/dev/null 2>&1) &
trap "kill $!" EXIT

# The package as 0.1.0 and 0.1.1 brought it out: another address, and a source that stays.
arch=$(dpkg --print-architecture)
dpkg-deb -R $at/download/v0.1.1/anyowl-linux-$arch.deb /tmp/older
printf 'Types: deb\nURIs: http://127.0.0.1:8124/latest/download\nSuites: /\nSigned-By: /usr/share/keyrings/anyowl.asc\n' > /tmp/older/etc/apt/sources.list.d/anyowl.sources
echo /etc/apt/sources.list.d/anyowl.sources > /tmp/older/DEBIAN/conffiles
sed -i 's/^Version: .*/Version: 0.1.0/' /tmp/older/DEBIAN/control
dpkg-deb --root-owner-group --build /tmp/older $at/older.deb >/dev/null

takes() {
  system=$1
  docker run --rm --network host -v $at:/apt:ro $system sh -euc '
    quiet() { apt-get update 2>&1 | tee /tmp/said | grep -q 127.0.0.1:8124; if grep -E "^(W|E|N):" /tmp/said; then exit 1; fi; }
    get() { apt-get install -y -qq --no-install-recommends "$@" >/tmp/said 2>&1 || { cat /tmp/said; exit 1; }; }
    has() { [ "$(dpkg-query -W -f "\${Version}" anyowl)" = "$1" ] || { echo "it has $(dpkg-query -W anyowl), not $1"; exit 1; }; }
    apt-get update -qq >/dev/null
    get /apt/older.deb && has 0.1.0
    quiet
    get --only-upgrade anyowl && has 0.1.1
    grep -qx "Suites: latest/download/" /etc/apt/sources.list.d/anyowl.sources
    [ -z "$(dpkg-query -W -f "\${Conffiles}" anyowl)" ]
    dpkg --add-architecture i386 && quiet
    apt-get remove -y -qq anyowl >/dev/null 2>&1
    [ ! -e /etc/apt/sources.list.d/anyowl.sources ]
    if apt-get update 2>&1 | tee /tmp/said | grep -E "^(W|E|N):|127.0.0.1"; then exit 1; fi' || no "$system: from an older package to this one, or removing it"
  ok "$system takes it, trusts its list, goes from an older package to this one, and is quiet after it was removed"
}
pids=
for system in ubuntu:22.04 ubuntu:24.04 ubuntu:26.04 debian:12 debian:13 debian:testing; do takes $system & pids="$pids $!"; done
for p in $pids; do wait "$p"; done

sudo apt-get install -y -qq --no-install-recommends appstream desktop-file-utils >/dev/null 2>&1
dpkg-deb -x $at/download/v0.1.1/anyowl-linux-$arch.deb /tmp/looked
appstreamcli validate --no-net /tmp/looked/usr/share/metainfo/*.xml || no "the software centre does not understand what it is"
desktop-file-validate /tmp/looked/usr/share/applications/anyowl.desktop || no "the desktop does not understand what it is"
ok "the software centre and the desktop understand what it is"

mkdir -p "$HOME/.local/share"
sudo -E apt-get install -y -qq "$at/download/v0.1.1/anyowl-linux-$arch.deb" >/dev/null
[ "$(command -v anyowl)" = /usr/bin/anyowl ] || no "is not where APT puts programs"
anyowl
until_ "runs after it was opened once" 20 runs 0.1.1
systemctl --user is-enabled anyowl >/dev/null || no "does not start with the desktop"
ok "is opened once, runs, and starts when the person signs in"

newest 0.1.2
echo "Description: changed on the way" >> $at/latest/download/Packages
if sudo apt-get update -o Dir::Etc::sourcelist=/etc/apt/sources.list.d/anyowl.sources -o Dir::Etc::sourceparts=- 2>&1 | grep -E '^(W|E):' >/tmp/said; then ok "a list that was changed is refused"; else no "takes a list that was changed"; fi
newest 0.1.2
sudo apt-get update -qq
newest 0.1.3 # It comes out after this computer looked, and before it takes what it saw.
sudo apt-get install -y -qq --only-upgrade anyowl >/dev/null
until_ "the new version does not run" 40 runs 0.1.2
ok "comes up to date with the system, also with a list that is not the newest, and goes on as the new version"

anyowl uninstall
[ -x /usr/bin/anyowl ] || no "removed what belongs to APT"
[ ! -e "$HOME/.config/systemd/user/anyowl.service" ] || no "still starts"
ok "is removed by the person, and leaves the program to APT"

# Both ways on one computer. The package goes on, with what the person chose, and there is one AnyOwl.
one() { [ ! -e "$HOME/.local/bin/anyowl" ] && grep -q '"/usr/bin/anyowl"' "$HOME/.config/systemd/user/anyowl.service" && grep -q '^Exec=/usr/bin/anyowl ' "$HOME/.local/share/applications/anyowl.desktop" && [ "$(readlink "/proc/$(pgrep -x anyowl)/exe")" = /usr/bin/anyowl ]; }
line() { ANYOWL_FROM=$at/download/v0.1.2 sh install.sh; }
anyowl uninstall --all >/dev/null
sudo apt-get remove -y -qq anyowl >/dev/null
line && until_ "the line does not install it" 20 runs 0.1.2
page=$(anyowl page | head -1)
post() { curl -fsS -H "Content-Type: application/json" -H "X-Page-Key: ${3:-}" -d "$2" "${page%%/#*}$1"; }
key=$(post /ui/enter "{\"ticket\":\"${page##*=}\"}" | sed 's/.*"key": *"\([^"]*\)".*/\1/')
post /ui/apps '{"name":"Notes"}' "$key" >/dev/null
sudo -E apt-get install -y -qq "$at/download/v0.1.2/anyowl-linux-$arch.deb" >/dev/null
until_ "the package does not take over from the line" 40 one
until_ "does not run after the package took over" 20 runs 0.1.2
systemctl --user is-active anyowl >/dev/null || no "systemd lost it when the package took over"
anyowl status | grep -q "  Notes " || no "forgot an app when the package took over"
ok "the package after the one line: the package goes on, and the other copy is gone"
line && one && until_ "does not run after the line" 20 runs 0.1.2
ok "the one line after the package: the package goes on, and nothing else is installed"
if SUDO_USER=someone sudo -E sh install.sh 2>/tmp/said || ! grep -q "without sudo" /tmp/said; then no "installs with sudo"; fi
ok "the one line with sudo says what is wrong"

sudo apt-get remove -y -qq anyowl >/dev/null
until_ "still runs or starts after apt remove" 100 sh -c '! pgrep -x anyowl && [ ! -e "$HOME/.config/systemd/user/anyowl.service" ]'
ok "ends and no longer starts after apt remove"
