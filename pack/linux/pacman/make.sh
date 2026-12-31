#!/bin/sh
# Makes the packages for Arch Linux out of what build.sh made: dist/anyowl-<version>-1-x86_64.pkg.tar.zst and -aarch64.
#   sh pack/linux/pacman/make.sh 0.1.0
# With the secret SIGNING_KEY it also makes the lists that pacman reads, in lists/pacman/<arch>: a release writes them into
# pack/linux/pacman here, once its files are out, as it does for Fedora. The packages themselves lie in the release, and the list names
# them by the way from its own folder to there. A person adds this source once, and from then on pacman brings AnyOwl with the system's
# own updates. The second argument is that way, and is another one only in the test.
set -eu
version=$1 way=${2:-../../../../../../releases/download/v$version}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/sign" ./pack/sign
if [ -n "${SIGNING_KEY:-}" ]; then "$tmp/sign" apt-key > "$tmp/anyowl.asc"; else echo "SIGNING_KEY is missing: the packages bring no updates."; fi

for arch in amd64 arm64; do
  [ -f "dist/anyowl-linux-$arch.tar.gz" ] || continue
  case $arch in amd64) cpu=x86_64 ;; arm64) cpu=aarch64 ;; esac
  at="$tmp/$arch"
  sh pack/linux/tree.sh "$version" "$arch" "$at"
  mkdir -p "$at/usr/share/licenses/anyowl" && cp LICENSE "$at/usr/share/licenses/anyowl/"
  find "$at" -type f ! -path "$at/usr/bin/*" -exec chmod 644 {} +
  find "$at" -type d -exec chmod 755 {} +
  cat > "$at/.PKGINFO" <<END
pkgname = anyowl
pkgbase = anyowl
pkgver = $(echo "$version" | tr - _)-1
pkgdesc = Lets any app use the AI you already have
url = https://github.com/limulidae/AnyOwl
builddate = $(date +%s)
packager = AnyOwl <noreply@github.com>
size = $(du -sb "$at" | cut -f1)
arch = $cpu
license = Apache-2.0
optdepend = ca-certificates: to reach the companies of your AIs
optdepend = xdg-utils: to open the AnyOwl page in your browser
END
  file="anyowl-$(echo "$version" | tr - _)-1-$cpu.pkg.tar.zst"
  tar --sort=name --owner=0 --group=0 --numeric-owner -cf - -C "$at" .PKGINFO usr | zstd -q -19 -T0 > "dist/$file"
  if [ -f "$tmp/anyowl.asc" ]; then
    mkdir -p "lists/pacman/$cpu" "$tmp/db-$cpu/anyowl-$(echo "$version" | tr - _)-1"
    "$tmp/sign" file "$tmp/$file.sig" "dist/$file"
    cat > "$tmp/db-$cpu/anyowl-$(echo "$version" | tr - _)-1/desc" <<END
%FILENAME%
$way/$file

%NAME%
anyowl

%VERSION%
$(echo "$version" | tr - _)-1

%DESC%
Lets any app use the AI you already have

%CSIZE%
$(stat -c %s "dist/$file")

%ISIZE%
$(du -sb "$at" | cut -f1)

%SHA256SUM%
$(sha256sum "dist/$file" | cut -d' ' -f1)

%PGPSIG%
$(base64 -w0 "$tmp/$file.sig")

%URL%
https://github.com/limulidae/AnyOwl

%LICENSE%
Apache-2.0

%ARCH%
$cpu

%BUILDDATE%
$(date +%s)

%PACKAGER%
AnyOwl <noreply@github.com>

%OPTDEPENDS%
ca-certificates: to reach the companies of your AIs
xdg-utils: to open the AnyOwl page in your browser
END
    tar --sort=name --owner=0 --group=0 --numeric-owner -czf "lists/pacman/$cpu/anyowl.db.tar.gz" -C "$tmp/db-$cpu" "anyowl-$(echo "$version" | tr - _)-1"
    cp "lists/pacman/$cpu/anyowl.db.tar.gz" "lists/pacman/$cpu/anyowl.db"
    "$tmp/sign" file "lists/pacman/$cpu/anyowl.db.sig" "lists/pacman/$cpu/anyowl.db"
  fi
done
if [ -f "$tmp/anyowl.asc" ]; then cp "$tmp/anyowl.asc" lists/pacman/anyowl.asc; fi
cd dist && rm -f SHA256SUMS && sums=$(sha256sum *) && echo "$sums" > SHA256SUMS
ls -l
