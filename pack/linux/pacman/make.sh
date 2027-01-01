#!/bin/sh
# Makes the packages for Arch Linux out of what build.sh made: dist/anyowl-<version>-1-x86_64.pkg.tar.zst and -aarch64.
#   sh pack/linux/pacman/make.sh 0.1.0
# With the secret SIGNING_KEY it also makes the lists that pacman reads, dist/anyowl-x86_64.db and dist/anyowl-aarch64.db
# with their signatures, and the key, dist/anyowl.asc. A release puts the packages, the lists and the key side by side as
# its files, and the source a person adds once is that folder of the newest release: pacman takes its list and the package
# from there, and brings AnyOwl with the system's own updates. Each kind of processor has a list of its own, because a
# list may not hold the same package twice; a person adds both, and pacman takes the one that is its own.
set -eu
version=$1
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
  builddate=$(date +%s) size=$(du -sb "$at" | cut -f1)
  cat > "$at/.PKGINFO" <<END
pkgname = anyowl
pkgbase = anyowl
pkgver = $(echo "$version" | tr - _)-1
pkgdesc = Lets any app use the AI you already have
url = https://github.com/limulidae/AnyOwl
builddate = $builddate
packager = AnyOwl <noreply@github.com>
size = $size
arch = $cpu
license = Apache-2.0
optdepend = ca-certificates: to reach the companies of your AIs
optdepend = xdg-utils: to open the AnyOwl page in your browser
END
  file="anyowl-$(echo "$version" | tr - _)-1-$cpu.pkg.tar.zst"
  tar --sort=name --owner=0 --group=0 --numeric-owner -cf - -C "$at" .PKGINFO usr | zstd -q -19 -T0 > "dist/$file"
  if [ -f "$tmp/anyowl.asc" ]; then
    mkdir -p "$tmp/db-$cpu/anyowl-$(echo "$version" | tr - _)-1"
    "$tmp/sign" file "dist/$file.sig" "dist/$file"
    cat > "$tmp/db-$cpu/anyowl-$(echo "$version" | tr - _)-1/desc" <<END
%FILENAME%
$file

%NAME%
anyowl

%VERSION%
$(echo "$version" | tr - _)-1

%DESC%
Lets any app use the AI you already have

%CSIZE%
$(stat -c %s "dist/$file")

%ISIZE%
$size

%SHA256SUM%
$(sha256sum "dist/$file" | cut -d' ' -f1)

%PGPSIG%
$(base64 -w0 "dist/$file.sig")

%URL%
https://github.com/limulidae/AnyOwl

%LICENSE%
Apache-2.0

%ARCH%
$cpu

%BUILDDATE%
$builddate

%PACKAGER%
AnyOwl <noreply@github.com>

%OPTDEPENDS%
ca-certificates: to reach the companies of your AIs
xdg-utils: to open the AnyOwl page in your browser
END
    tar --sort=name --owner=0 --group=0 --numeric-owner -czf "dist/anyowl-$cpu.db" -C "$tmp/db-$cpu" "anyowl-$(echo "$version" | tr - _)-1"
    "$tmp/sign" file "dist/anyowl-$cpu.db.sig" "dist/anyowl-$cpu.db"
  fi
done
if [ -f "$tmp/anyowl.asc" ]; then cp "$tmp/anyowl.asc" dist/anyowl.asc; fi
cd dist && rm -f SHA256SUMS && sums=$(sha256sum *) && echo "$sums" > SHA256SUMS
ls -l
