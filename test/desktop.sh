#!/bin/bash
# AnyOwl on a real Linux desktop, in a computer inside this one, with pictures of what a person sees: bash test/desktop.sh <system>
#   ubuntu ubuntu24 debian fedora (GNOME), kde (Fedora), xfce (Debian), line (Fedora, with the one line instead of the package)
# It needs /dev/kvm. The system signs a person in by itself, as many home computers do.
set -eu
[ -n "${CI:-}" ] || { echo "this is for a computer that may be thrown away"; exit 1; }
system=$1 at=$(mktemp -d) out=${PICTURES:-/tmp/pictures}
mkdir -p "$out"
sudo chmod 666 /dev/kvm
sudo apt-get update -qq >/dev/null; sudo apt-get install -y -qq --no-install-recommends rpm createrepo-c qemu-system-x86 qemu-utils ovmf cloud-image-utils socat imagemagick >/dev/null
bad=0
trap 'echo "stopped at line $LINENO: $BASH_COMMAND"' ERR
ok() { echo "ok   $system: $*"; }
no() { echo "NOT  $system: $*"; bad=1; }

go=$(go env GOARCH)
for v in 0.1.1 0.1.2; do
  TARGETS=linux/$go sh pack/build.sh $v >/dev/null
  SIGNING_KEY=$(seq 40 | sha256sum | head -c 48) sh -c "sh pack/linux/apt/make.sh $v && sh pack/linux/rpm/make.sh $v" >/dev/null
  rm -rf lists
  mv dist "$at/$v"
done
tar -C "$at" -czf "$at/files.tgz" 0.1.1 0.1.2 -C "$PWD" install.sh

case $system in kde) shell=plasmashell ;; xfce) shell=xfce4-panel ;; *) shell=gnome-shell ;; esac
case $system in
  ubuntu) image=https://cloud-images.ubuntu.com/releases/26.04/release/ubuntu-26.04-server-cloudimg-amd64.img
    needs='DEBIAN_FRONTEND=noninteractive apt-get update -q && DEBIAN_FRONTEND=noninteractive apt-get install -y -q ubuntu-desktop-minimal linux-image-generic' ;;
  ubuntu24) image=https://cloud-images.ubuntu.com/releases/24.04/release/ubuntu-24.04-server-cloudimg-amd64.img
    needs='DEBIAN_FRONTEND=noninteractive apt-get update -q && DEBIAN_FRONTEND=noninteractive apt-get install -y -q ubuntu-desktop-minimal linux-image-generic' ;;
  debian | xfce) image=https://cloud.debian.org/images/cloud/trixie/latest/debian-13-generic-amd64.qcow2
    needs='DEBIAN_FRONTEND=noninteractive apt-get update -q && DEBIAN_FRONTEND=noninteractive apt-get install -y -q gnome-core gdm3 firefox-esr'
    [ $system = debian ] || needs="${needs% gnome-core*} task-xfce-desktop" ;;
  fedora | line | kde) from=https://dl.fedoraproject.org/pub/fedora/linux/releases/
    n=$(curl -fsSL $from | grep -o 'href="[0-9]*/' | grep -o '[0-9]*' | sort -n | tail -1)
    image=$from$n/Cloud/x86_64/images/ && image=$image$(curl -fsSL "$image" | grep -o 'Fedora-Cloud-Base-Generic-[^"<>]*x86_64.qcow2' | head -1)
    needs='dnf install -y -q gnome-shell gdm gnome-session-wayland-session ptyxis gnome-software nautilus firefox xdg-utils zenity'
    [ $system != kde ] || needs='dnf group install -y -q kde-desktop && dnf install -y -q sddm firefox && systemctl enable --force sddm' ;;
esac
echo "$image"
curl -fsSL "$image" -o "$at/disk.qcow2"
qemu-img resize -q "$at/disk.qcow2" 24G
ssh-keygen -q -t ed25519 -N '' -f "$at/key"
cat > "$at/user" <<END
#cloud-config
users:
  - name: sam
    shell: /bin/bash
    lock_passwd: false
    plain_text_passwd: owl
    sudo: "ALL=(ALL) NOPASSWD:ALL"
    ssh_authorized_keys: ["$(cat "$at/key.pub")"]
runcmd:
  - |
    $needs
    d=/etc/gdm3; [ -d \$d ] || d=/etc/gdm; f=\$d/custom.conf; [ ! -e \$d/daemon.conf ] || f=\$d/daemon.conf
    printf '[daemon]\nAutomaticLoginEnable=true\nAutomaticLogin=sam\n' > \$f
    mkdir -p /etc/sddm.conf.d /etc/lightdm/lightdm.conf.d
    printf '[Autologin]\nUser=sam\nSession=plasma\n' > /etc/sddm.conf.d/sam.conf
    printf '[Seat:*]\nautologin-user=sam\nautologin-user-timeout=0\n' > /etc/lightdm/lightdm.conf.d/sam.conf
    usermod -aG sudo sam || usermod -aG wheel sam
    install -d -o sam -g sam /home/sam/.config /home/sam/Downloads
    echo yes > /home/sam/.config/gnome-initial-setup-done
    systemctl set-default graphical.target
    touch /ready
    poweroff
END
cloud-localds "$at/seed.img" "$at/user"
boot() {
  sudo -u "$USER" qemu-system-x86_64 -enable-kvm -cpu host -smp 4 -m 6G -display none -vga none -device virtio-vga,xres=1280,yres=800 \
    -drive "file=$at/disk.qcow2,if=virtio" -drive "file=$at/seed.img,format=raw,if=virtio" -device virtio-tablet-pci -device virtio-keyboard-pci \
    -nic user,model=virtio,hostfwd=tcp:127.0.0.1:2222-:22 -monitor "unix:$at/monitor,server,nowait" -qmp "unix:$at/qmp,server,nowait" -serial "file:$at/serial" "$@" &
  qemu=$!
}
say() { echo "$*" | socat - "unix-connect:$at/monitor" >/dev/null; }
picture() { say "screendump $at/p.ppm"; sleep 1; convert "$at/p.ppm" -quality 80 "$out/$system-$1.jpg"; }
click() {
  { echo '{"execute":"qmp_capabilities"}'; sleep 0.3
    echo '{"execute":"input-send-event","arguments":{"events":[{"type":"abs","data":{"axis":"x","value":'$(($1 * 32767 / 1280))'}},{"type":"abs","data":{"axis":"y","value":'$(($2 * 32767 / 800))'}}]}}'; sleep 0.3
    for down in true false; do echo '{"execute":"input-send-event","arguments":{"events":[{"type":"btn","data":{"down":'$down',"button":"'${button:-left}'"}}]}}'; sleep 0.2; done
  } | socat - "unix-connect:$at/qmp" | grep error
}
type_() { for k in $(echo "$1" | grep -o .); do say "sendkey $k"; done; }
in_() { timeout 200 ssh -q -i "$at/key" -p 2222 -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o ConnectTimeout=5 sam@127.0.0.1 "$@"; }
# As the desktop would start it, with what a program there is given.
there() { in_ systemd-run --user --quiet --collect -p KillMode=process -- "$@"; }
until_() { local n=$1; shift; while ! "$@" >/dev/null 2>&1; do n=$((n - 1)); [ $n -gt 0 ] || return 1; sleep 1; done; }
menu() { if [ $shell = xfce4-panel ]; then say "sendkey alt-f3"; else say "sendkey meta_l"; fi; sleep 3; type_ anyowl; }
desktop() { until_ 120 in_ pgrep -u sam $shell && sleep 15; }

echo "making the desktop"; date
boot
wait $qemu
date
boot
desktop || { no "no desktop"; tail -30 "$at/serial"; picture 0-no-desktop; exit 1; }
in_ 'gsettings set org.gnome.desktop.session idle-delay 0; gsettings set org.gnome.desktop.screensaver lock-enabled false; . /etc/os-release; echo "$PRETTY_NAME"; gnome-shell --version || plasmashell --version || xfce4-panel --version | head -1; getenforce 2>/dev/null || true'
scp -q -i "$at/key" -P 2222 -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null "$at/files.tgz" sam@127.0.0.1:
in_ 'tar -xzf files.tgz; if [ -e /usr/bin/dpkg ]; then cp 0.1.2/anyowl-linux-amd64.deb Downloads/; else cp 0.1.2/anyowl-linux-x86_64.rpm Downloads/; fi'
set +e # From here on every step says itself what is wrong.
in_ 'pkill -f "[g]nome-initial-setup"; pkill -f "[c]heck-new-release"; true' # Windows that greet a person the first time.
say "sendkey esc"
picture 1-desktop

[ -z "${OWL:-}" ] || . test/tray.sh

if [ "$system" != line ]; then
  # Ubuntu's own computers come with it.
  case $system in ubuntu*) in_ 'sudo snap wait system seed.loaded; snap list snap-store >/dev/null 2>&1 || sudo snap install snap-store' 2>&1 | tail -2; sleep 5 ;; esac
  in_ 'snap list snap-store 2>/dev/null; xdg-mime query default $([ -e /usr/bin/dpkg ] && echo application/vnd.debian.binary-package || echo application/x-rpm)'
  there xdg-open '/home/sam/Downloads/anyowl-linux-*'
  in_ 'pkill -f "[p]lasma-welcome"; true'; sleep 60
  picture 2-software-centre
  if [ "${PRINT:-}" = true ]; then # When it does not come: what is there for such a file, and what does it say?
    in_ 'grep -l "x-rpm\|debian.binary" /usr/share/applications/*.desktop; rpm -qa 2>/dev/null | grep -i "discover\|packagekit\|gnome-software\|dnf5daemon"; journalctl --user --no-pager -o cat -n 40; sudo journalctl --no-pager -o cat -n 25 -u packagekit -u dnf5daemon-server; sudo ausearch -m avc -ts recent 2>/dev/null | tail -5'
  fi
  in_ 'ps -u sam -o args= | grep -iE "snap-store|gnome-software|app-center|discover" | grep -v grep | head -3' || true
  if [ -n "${CLICK:-}" ]; then # Its buttons for installing, as x,y and pass for the password, seen on the picture before.
    n=0
    for c in $CLICK; do n=$((n + 1)); if [ $c = pass ]; then type_ owl; say "sendkey ret"; sleep 25; else click "${c%,*}" "${c#*,}"; sleep 8; fi; picture "2a-pressed-$n"; done
    case $CLICK in *pass*) ;; *) type_ owl; say "sendkey ret"; sleep 25 ;; esac
    picture 2b-installed
    if in_ test -x /usr/bin/anyowl; then ok "the software centre installs it"; else no "the software centre does not install it"; fi
  fi
  in_ 'pkill -f "[g]nome-software"; pkill -f "[s]nap-store"; pkill -f "[p]lasma-discover"; pkill -f "[p]lasma-welcome"; true'
  in_ 'if [ -e /usr/bin/dpkg ]; then sudo apt-get install -y -q ~/Downloads/anyowl-linux-amd64.deb; else sudo dnf install -y -q ~/Downloads/anyowl-linux-x86_64.rpm; fi' >/dev/null 2>&1 || no "the system does not install it"
  in_ 'anyowl version; gio info -a standard::name /usr/share/applications/anyowl.desktop | tail -1; gio mime x-scheme-handler/anyowl'
  sleep 5
  if [ $shell = gnome-shell ]; then say "sendkey meta_l-a"; sleep 4; picture 3-programs; say "sendkey esc"; sleep 1; say "sendkey esc"; sleep 2; fi
  menu; sleep 12; picture 3-menu
  say "sendkey ret"
else
  there env ANYOWL_FROM=/home/sam/0.1.1 sh /home/sam/install.sh
fi
runs() { in_ '[ -x /usr/bin/anyowl ] && c=anyowl || c=~/.local/bin/anyowl; $c status' | grep "AnyOwl $1[^ ]* runs at "; }
if until_ 30 runs 0.1; then ok "is opened and runs"; else no "does not run after it was opened"; fi
sleep 20
picture 4-page

in_ sudo systemctl reboot; sleep 8
desktop || no "no desktop after it was started again"
if until_ 20 runs 0.1; then ok "starts when the person signs in"; else no "does not start when the person signs in"; fi
in_ 'systemctl --user is-active anyowl; echo "the desktop is $(tr "\0" "\n" < /proc/$(pgrep -x anyowl | head -1)/environ | grep -c DISPLAY=) times in what it was started with"' || true
cat > "$at/ask.sh" <<'END'
[ -x /usr/bin/anyowl ] && c=anyowl || c=~/.local/bin/anyowl
page=$($c page | head -1) base=
base=${page%%/#*}
key=$(curl -fsS -H 'Content-Type: application/json' -d "{\"ticket\":\"${page##*=}\"}" $base/ui/enter | sed 's/.*"key": *"\([^"]*\)".*/\1/')
curl -sS --max-time "${4:-8}" -X "$1" -H 'Content-Type: application/json' -H "X-Page-Key: $key" ${3:+-d "$3"} "$base$2"
END
in_ 'cat > ask.sh' < "$at/ask.sh"
if in_ "sh ask.sh GET '/ui/state?rev=-1'" | grep -qE '"screen": *true'; then ok "knows the desktop, though it started before it"; else no "does not know the desktop"; fi
(in_ "sh ask.sh POST /ui/folder '{}' 12" >"$at/folder" 2>&1 || true) & sleep 7; picture 5-folder; wait $!; say "sendkey esc"
if grep -q 'timed out' "$at/folder"; then ok "opens a window for choosing a folder"; else no "opens no window for choosing a folder: $(cat "$at/folder")"; fi # It waits for the person.
in_ "sh ask.sh POST /ui/ai/claude/terminal '{\"what\":\"install\"}'"; sleep 10; picture 6-terminal

if [ "$system" = line ]; then
  in_ "ANYOWL_NO_BROWSER=1 ANYOWL_FROM=/home/sam/0.1.2 sh install.sh" 2>&1 | tail -3
  if until_ 20 runs 0.1.2; then ok "comes up to date"; else no "does not come up to date"; fi
  in_ '~/.local/bin/anyowl uninstall --all'
else
  in_ 'if [ -e /usr/bin/dpkg ]; then sudo apt-get remove -y -q anyowl; else sudo dnf remove -y -q anyowl; fi' >/dev/null 2>&1
fi
gone() { in_ '! pgrep -x anyowl && [ ! -e ~/.config/systemd/user/anyowl.service ] && [ ! -e ~/.local/share/applications/anyowl.desktop ]'; }
if until_ 100 gone; then ok "is gone after it was removed"; else no "stays after it was removed"; fi
menu; sleep 4; picture 7-menu-after
kill $qemu
exit $bad
