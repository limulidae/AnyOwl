#!/bin/sh
# AnyOwl on a server that people reach over SSH: it goes on when they sign out, and its page opens on their own computer: sh test/server.sh
# This computer is both.
set -eu
[ -n "${CI:-}" ] || { echo "this is for a computer that may be thrown away"; exit 1; }
no() { echo "NOT  $*"; [ ! -e "$at/said" ] || cat "$at/said"; exit 1; }
at=$(mktemp -d)
TARGETS=linux/$(go env GOARCH) sh pack/build.sh 0.1.2 >/dev/null; mv dist "$at/files"; cp install.sh build.sh "$at/files/"; chmod -R a+rX "$at"
server() { ssh -o LogLevel=ERROR -i "$at/key" -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null "$@"; }
sudo sed -i "\|/home/runner|d" /etc/environment # GitHub gives everyone there its own folder.
sudo useradd -m -s /bin/bash pat
ssh-keygen -q -t ed25519 -N '' -f "$at/key"
sudo install -d -o pat -m 700 /home/pat/.ssh; sudo install -o pat -m 600 "$at/key.pub" /home/pat/.ssh/authorized_keys
sudo systemctl start ssh
server pat@127.0.0.1 true || { sudo journalctl -u ssh -n 20 --no-pager -o cat; sudo sshd -T | grep -i "allow\|deny\|pubkey\|authorizedkeys"; no "the server lets nobody in"; }

server pat@127.0.0.1 "ANYOWL_FROM=$at/files sh $at/files/install.sh" > "$at/said"
grep -q 'goes on when you sign out' "$at/said" || { server pat@127.0.0.1 'env | grep -i "xdg\|dbus"; ls -la /run/user/$(id -u); systemctl --user status | head -5; loginctl --no-ask-password enable-linger; loginctl user-status | head -5' || true; no "it does not say that it goes on"; }
sleep 15 # systemd ends what a person started ten seconds after the last sign-out.
pgrep -u pat -x anyowl >/dev/null || no "it stops when the person signs out"
echo "ok   goes on when the person signs out"

# What it says is done here as it stands, but for the address, which is this computer's own.
line=$(sed -n 's/^ *ssh -N \(-L [0-9:.]*\) pat@.*/\1/p' "$at/said"); page=$(sed -n 's/^ *\(http:.*ticket=.*\)/\1/p' "$at/said")
[ -n "$line" ] && [ -n "$page" ] || no "it does not say how to open the page"
server -N $line pat@127.0.0.1 & tunnel=$!
sleep 3
curl -fsS -H 'Content-Type: application/json' -H "Origin: ${page%%/#*}" -d "{\"ticket\":\"${page##*=}\"}" "${page%%/#*}/ui/enter" | grep -q '"key"' || no "the page does not open on the other computer"
kill $tunnel
echo "ok   its page opens on another computer, as it says"

server pat@127.0.0.1 "sh $at/files/build.sh" > "$at/said" 2>&1 || no "it cannot be built there"
grep -q 'the computer where you sit' "$at/said" || no "after it was built, it does not say how to open the page"
echo "ok   says so too when it was built there"

server pat@127.0.0.1 '.local/bin/anyowl uninstall --all' > "$at/said"
[ ! -e /var/lib/systemd/linger/pat ] || no "systemd still keeps the person's programs"
sudo find /home/pat -iname '*anyowl*' -not -path '/home/pat/AnyOwl*' -not -path '/home/pat/.cache/*' | grep . && no "something is left" || true
echo "ok   is taken out, with what it asked of systemd"
