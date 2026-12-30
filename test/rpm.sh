#!/bin/sh
# Installs AnyOwl as a package on Fedora, relatives of Red Hat and openSUSE, brings it up to date with the system, mixes it with the one line,
# and removes it: sh test/rpm.sh [system...]
# Each system is a container that starts like a computer. The key is made up here, and GitHub is a server on this computer.
set -u
if [ "${1:-}" = in ]; then
  set -eu
  no() { echo "$*"; [ ! -e /tmp/said ] || tail -15 /tmp/said; exit 1; }
  sam() { su - sam -s /bin/sh -c "export XDG_RUNTIME_DIR=/run/user/1000 ANYOWL_NO_BROWSER=1 ANYOWL_FROM=/files/$1; PATH=\$PATH:\$HOME/.local/bin; $2"; }
  until_() { what=$1 n=100; shift; while ! "$@" >/dev/null 2>&1; do n=$((n - 1)); [ $n -gt 0 ] || no "$what"; sleep 1; done; }
  runs() { sam . "anyowl status" | grep "$1 runs at "; }
  has() { is=$(rpm -q --qf '%{VERSION}' anyowl) && [ "$is" = "$1" ] || no "it has $is, and not $1"; }
  one() { [ ! -e /home/sam/.local/bin/anyowl ] && grep -q '"/usr/bin/anyowl"' /home/sam/.config/systemd/user/anyowl.service && [ "$(readlink "/proc/$(pgrep -x anyowl)/exe")" = /usr/bin/anyowl ]; }
  newest() { curl -fsS "http://github/newest/$1" >/dev/null; }
  if command -v zypper >/dev/null; then
    get() { rpm --import http://github/o/raw/main/pack/linux/rpm/repodata/repomd.xml.key && zypper -n install "$1" >/tmp/said 2>&1; }
    update() { zypper -n refresh anyowl >/tmp/said 2>&1 && zypper -n update anyowl >>/tmp/said 2>&1; }
    remove() { zypper -n remove anyowl >/tmp/said 2>&1; }
    asks() { zypper lr -u 2>&1 | grep -i anyowl; }
  else
    get() { dnf install -y "$1" >/tmp/said 2>&1; }
    update() { dnf upgrade -y --refresh anyowl >/tmp/said 2>&1; }
    remove() { dnf remove -y anyowl >/tmp/said 2>&1; }
    asks() { dnf repolist 2>&1 | grep -i anyowl; }
  fi
  mkdir -p /run/user /var/lib/systemd/linger && touch /var/lib/systemd/linger/sam && systemctl start user@1000 # Signed in, all the time.
  cpu=$(uname -m)

  newest 0.1.1
  get "http://github/o/releases/latest/download/anyowl-linux-$cpu.rpm" || no "it does not install"
  has 0.1.1
  sam . anyowl >/dev/null
  until_ "it does not run after it was opened" runs 0.1.1
  sam . "systemctl --user is-active --quiet anyowl" || no "it does not start when the person signs in"
  echo "installs, and runs once it was opened"

  newest 0.1.2
  update || no "the system's update fails"
  has 0.1.2
  until_ "the new version does not run" runs 0.1.2
  ! grep -iE '^(error|warning:.*anyowl)' /tmp/said || no "the update complains"
  echo "comes up to date with the system, and goes on as the new version"

  newest 0.1.9 # Signed by somebody else.
  update || true
  has 0.1.2
  newest 0.1.2
  echo "refuses a newer one that somebody else signed"

  sam 0.1.2 "sh /files/install.sh" >/tmp/said 2>&1 || no "the one line fails after the package"
  until_ "the one line after the package: there are two" one
  sam . "anyowl uninstall --all" >/tmp/said && grep -q "sudo $(command -v zypper dnf | head -1 | xargs basename) remove anyowl" /tmp/said || no "it does not say how to remove the program"
  remove || no "it is not removed"
  sam 0.1.2 "sh /files/install.sh" >/tmp/said 2>&1 || no "the one line fails"
  until_ "the one line does not install it" runs 0.1.2
  get "/files/0.1.2/anyowl-linux-$cpu.rpm" || no "it does not install after the one line"
  until_ "the package after the one line: there are two" one
  until_ "does not run after the package took over" runs 0.1.2
  echo "there is one AnyOwl, whichever way came first"

  remove || no "it is not removed"
  until_ "it still runs or starts after it was removed" sh -c '! pgrep -x anyowl && [ ! -e /home/sam/.config/systemd/user/anyowl.service ]'
  if asks; then no "the system still asks for updates of it"; fi
  left=$(find /etc /usr /opt /var/lib -xdev -iname '*anyowl*' -not -path '/var/lib/*/history*'; find /home/sam -iname '*anyowl*' -not -name .anyowl; for d in /etc/zypp /etc/yum.repos.d; do [ ! -d $d ] || rpm -qf $d >/dev/null || echo $d; done)
  [ -z "$left" ] || no "left: $left"
  echo "is removed, and leaves nothing of the system's behind"
  exit
fi

[ -n "${CI:-}" ] || { echo "this is for a computer that may be thrown away"; exit 1; }
at=$(mktemp -d) arch=$(go env GOARCH)
sudo apt-get install -y -qq rpm createrepo-c >/dev/null 2>&1
SIGNING_KEY=$(head -c 48 /dev/urandom | base64 -w0) && export SIGNING_KEY
for v in 0.1.1 0.1.2 0.1.9; do
  if [ $v = 0.1.9 ]; then SIGNING_KEY=$(head -c 48 /dev/urandom | base64 -w0); fi # Not ours.
  TARGETS=linux/$arch sh pack/build.sh $v >/dev/null && sh pack/linux/rpm/make.sh $v http://github/o >/dev/null 2>"$at/said" || { cat "$at/said"; exit 1; }
  mv dist "$at/$v" && mv lists/repodata "$at/$v/repodata" && rmdir lists
done
cp install.sh test/rpm.sh "$at/"
chmod -R a+rX "$at"
# As GitHub does it: main and "latest" lead to other addresses. Each system has its own "newest version".
cat > "$at/server.py" <<'END'
import http.server, os, sys
newest = {}
class GitHub(http.server.SimpleHTTPRequestHandler):
    def do_GET(self, give=http.server.SimpleHTTPRequestHandler.do_GET):
        who, p = self.client_address[0], self.path
        if p.startswith("/newest/"):
            newest[who] = p[8:]
            self.send_response(204)
            return self.end_headers()
        for a, b in (("/o/raw/main/pack/linux/rpm/", "/raw/" + newest.get(who, "") + "/"), ("/o/releases/latest/download/", "/o/releases/download/v" + newest.get(who, "") + "/")):
            if p.startswith(a):
                self.send_response(302); self.send_header("Location", "http://github" + b + p[len(a):]); return self.end_headers()
        for a in ("/raw/", "/o/releases/download/v"):
            if p.startswith(a) and ".." not in p:
                self.path = "/" + p[len(a):]
                return give(self)
        self.send_error(404)

    def do_HEAD(self):
        self.do_GET(http.server.SimpleHTTPRequestHandler.do_HEAD)

os.chdir(sys.argv[1])
http.server.ThreadingHTTPServer(("0.0.0.0", 80), GitHub).serve_forever()
END
sudo python3 -I "$at/server.py" "$at" >"$at/log" 2>&1 &
server=$!
if [ -e /etc/apparmor.d/unix-chkpwd ]; then sudo apparmor_parser -R /etc/apparmor.d/unix-chkpwd 2>/dev/null; fi

try() {
  image=$1 name=rpm-$(echo "$1" | tr -c 'a-z0-9\n' -)
  case $image in
    opensuse*) needs='zypper -q -n install systemd shadow util-linux procps tar gzip curl diffutils findutils' ;;
    *) needs='dnf install -y -q systemd shadow-utils util-linux procps-ng tar gzip diffutils findutils' ;;
  esac
  cat >"$at/$name.made" <<END
FROM $image
RUN $needs
RUN rm -f /etc/systemd/system/systemd-logind.service; useradd -m -u 1000 sam; rm -f /etc/nologin /run/nologin
STOPSIGNAL SIGRTMIN+3
CMD exec /usr/lib/systemd/systemd
END
  for wait in 10 30 no; do
    docker build -q -t "$name" - <"$at/$name.made" >"$at/$name.log" 2>&1 && break
    [ $wait != no ] || { cat "$at/$name.log"; echo "NOT  $image: the system itself could not be made"; return 1; }
    sleep $wait
  done
  docker rm -f "$name" >/dev/null 2>&1
  docker run -d --name "$name" --privileged --cgroupns=private --tmpfs /run --tmpfs /tmp --add-host github:host-gateway -v "$at:/files:ro" "$name" >/dev/null || return 1
  sleep 3
  good=0
  docker exec "$name" sh /files/rpm.sh in >"$at/$name.said" 2>&1 || good=1
  if [ $good = 0 ]; then sed "s#^#ok   $image: #" "$at/$name.said"; else echo "NOT  $image"; sed 's/^/     /' "$at/$name.said"; fi
  docker rm -f "$name" >/dev/null
  return $good
}
pids= bad=0
for image in ${*:-fedora:latest almalinux:9 almalinux:10 rockylinux/rockylinux:9 opensuse/leap:16.0 opensuse/tumbleweed:latest}; do try "$image" & pids="$pids $!"; done
for p in $pids; do wait "$p" || bad=1; done
sudo kill $server
exit $bad
