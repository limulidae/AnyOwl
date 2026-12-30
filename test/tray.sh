# The owl in the bar of a real Linux desktop: it is there while AnyOwl runs, and only then. A part of test/desktop.sh, with OWL=1.
cat > "$at/ask.sh" <<'END'
base=$(anyowl page | head -1) c="curl -fsS --max-time 8 -H Content-Type:application/json"
key=$($c -d "{\"ticket\":\"${base##*=}\"}" ${base%%/#*}/ui/enter | sed 's/.*"key": *"\([^"]*\)".*/\1/')
$c -X "$1" -H "X-Page-Key: $key" ${3:+-d "$3"} "${base%%/#*}$2"
END
owls() { in_ 'gdbus call --session --dest org.kde.StatusNotifierWatcher --object-path /StatusNotifierWatcher --method org.freedesktop.DBus.Properties.Get org.kde.StatusNotifierWatcher RegisteredStatusNotifierItems; for n in $(gdbus call --session --dest org.freedesktop.DBus --object-path / --method org.freedesktop.DBus.ListNames | grep -o "org.kde.StatusNotifierItem-[0-9]*-1"); do gdbus call --session --dest $n --object-path /StatusNotifierItem --method org.freedesktop.DBus.Properties.Get org.kde.StatusNotifierItem Id; done' | tee "$at/owls" | grep -c "'anyowl'"; }
many() { [ "$(owls)" = "$1" ]; }
# Where the bar is, the owl in it, and what its menu says last, as seen on the pictures before.
case $system in kde) bar=420x54+860+746 owl=982,768 last=1025,735 with=right ;; xfce) bar=420x34+860+0 owl=1152,13 last= with=right ;; *) bar=420x34+860+0 owl=1157,14 last=1125,208 with=left ;; esac
see() { sleep 3; picture "$1"; convert "$at/p.ppm" -crop $bar +repage -filter point -resize 300% -quality 90 "$out/$system-$1-bar.jpg"; }
# Where a press opens the page, the menu needs the other button. What is behind "Quit" opens by a press, or by the keys.
menu() {
  button=$with; click $owl; button=; sleep 2; picture "$1"
  if [ $# -gt 1 ]; then if [ -n "$2" ]; then click $2; else say "sendkey up"; sleep 1; say "sendkey right"; fi; sleep 2; picture "$1-2"; fi
  say "sendkey esc"; sleep 1; say "sendkey esc"; }
click_=$(declare -f click); eval "${click_/click ()/press_ ()}"; click() { [ $# -gt 1 ] || set -- ${1/,/ }; press_ "$@"; }
in_ 'if [ -e /usr/bin/dpkg ]; then sudo apt-get install -y -q ~/Downloads/anyowl-linux-amd64.deb fonts-noto-cjk curl; else sudo dnf install -y -q ~/Downloads/anyowl-linux-x86_64.rpm google-noto-sans-cjk-fonts curl; fi' >/dev/null 2>&1 || no "the system does not install it"
in_ 'cat > ask.sh' < "$at/ask.sh"
in_ 'pkill -f "[p]lasma-welcome"; true'
there env ANYOWL_NO_BROWSER=1 anyowl open; sleep 5
if until_ 30 many 1; then ok "there is an owl in the bar"; else no "there is no owl in the bar"; cat "$at/owls"; fi
see 1-here
menu 2-menu "$last"
in_ "sh ask.sh PATCH /ui/settings '{\"paused\":true}'"; see 3-paused; menu 4-menu-paused
in_ "sh ask.sh PATCH /ui/settings '{\"paused\":false}'"
(in_ "curl -sS --max-time 20 -H Content-Type:application/json -d '{\"app\":\"Notes\",\"about\":\"\",\"needs\":{}}' http://127.0.0.1:7717/v1/connect" || true); see 5-needs; menu 6-menu-needs
in_ 'anyowl stop'; sleep 2
if many 0; then ok "it goes with AnyOwl"; else no "it stays when AnyOwl has stopped"; cat "$at/owls"; fi
see 7-stopped
there anyowl start; if until_ 20 many 1; then ok "and comes back with it"; else no "it does not come back"; fi
in_ 'pkill -9 -x anyowl; sleep 1; systemctl --user is-active anyowl'; there anyowl start
if until_ 20 many 1; then ok "there is one after AnyOwl was ended by force"; else no "it is not one after AnyOwl was ended by force"; cat "$at/owls"; fi
in_ 'mkdir -p ~/.config/environment.d; echo LANG=zh_TW.UTF-8 > ~/.config/environment.d/lang.conf; gsettings set org.gnome.desktop.interface color-scheme prefer-dark'
in_ sudo systemctl reboot; sleep 8
desktop || no "no desktop after it was started again"
if until_ 40 many 1; then ok "it is there after a new start"; else no "it is not there after a new start"; cat "$at/owls"; fi
in_ 'tr "\0" "\n" < /proc/$(pgrep -x anyowl | head -1)/environ | grep LANG; pkill -f "[c]heck-new-release"; true'
say "sendkey esc"; [ $system != kde ] || sleep 20; see 8-chinese; [ $system != ubuntu ] || last=1125,227; menu 9-menu-chinese "$last"
kill $qemu
exit $bad
