#!/bin/sh
# Makes what the Arch User Repository reads, and puts the package together as makepkg would, without an Arch computer: sh test/aur.sh
set -eu
ok() { echo "ok   $*"; }
no() { echo "NOT  $*"; exit 1; }
at=$(mktemp -d)
trap 'rm -rf "$at" dist' EXIT

TARGETS="linux/amd64 linux/arm64" sh pack/build.sh 0.0.1 >/dev/null
sh pack/linux/aur/make.sh 0.0.1 dist/anyowl-linux-amd64.tar.gz dist/anyowl-linux-arm64.tar.gz "$at/pkg"
bash -n "$at/pkg/PKGBUILD" || no "the PKGBUILD is not written as a shell reads it"
if grep -qE '\{(version|release|sha256)' "$at/pkg/PKGBUILD"; then no "something in braces was not filled in"; fi
for said in "pkgname=anyowl-bin" "pkgver=0.0.1" "arch=('x86_64' 'aarch64')" "provides=('anyowl')"; do
  grep -qF "$said" "$at/pkg/PKGBUILD" || no "the PKGBUILD does not say $said"
done
for said in "pkgbase = anyowl-bin" "	pkgver = 0.0.1" "	arch = x86_64" "	arch = aarch64" "pkgname = anyowl-bin"; do
  grep -qF "$said" "$at/pkg/.SRCINFO" || no "the .SRCINFO does not say $said"
done
# What the two files say about the downloads is the same.
for sum in $(grep -oE '[0-9a-f]{64}' "$at/pkg/PKGBUILD"); do
  grep -q "$sum" "$at/pkg/.SRCINFO" || no "a checksum is only in the PKGBUILD"
done
ok "the PKGBUILD and the .SRCINFO say the same"

# package() is run as makepkg runs it: the downloads lie beside it, unpacked, and $pkgdir is where the package is put together.
mkdir -p "$at/src" "$at/root"
tar -xzf dist/anyowl-linux-amd64.tar.gz -C "$at/src"
cp pack/icons/256.png "$at/src/anyowl-0.0.1.png"
(cd "$at/src" && pkgdir="$at/root" bash -c '. "$1"; package' bash "$at/pkg/PKGBUILD")
for file in usr/bin/anyowl usr/share/applications/anyowl.desktop usr/share/icons/hicolor/256x256/apps/anyowl.png \
  usr/share/metainfo/io.github.limulidae.AnyOwl.metainfo.xml usr/share/licenses/anyowl-bin/LICENSE; do
  [ -f "$at/root/$file" ] || no "the package has no $file"
done
[ -x "$at/root/usr/bin/anyowl" ] || no "the program in the package may not be run"
"$at/root/usr/bin/anyowl" version | grep -qF "anyowl 0.0.1" || no "the program in the package is another version"
grep -q "Exec=/usr/bin/anyowl link %u" "$at/root/usr/share/applications/anyowl.desktop" || no "the desktop entry does not open AnyOwl"
ok "the package holds the program, its desktop entry, its picture and its licence"
