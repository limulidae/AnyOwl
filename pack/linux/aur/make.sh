#!/bin/sh
# Writes what the Arch User Repository reads, into a folder: sh pack/linux/aur/make.sh 0.1.0 dist/anyowl-linux-amd64.tar.gz dist/anyowl-linux-arm64.tar.gz /tmp/anyowl-bin
set -eu
sum() { (sha256sum "$1" 2>/dev/null || shasum -a 256 "$1") | cut -d' ' -f1; }
version=$(echo "$1" | tr - _)
icon=$(sum pack/icons/256.png)
amd64=$(sum "$2")
arm64=$(sum "$3")
mkdir -p "$4"
sed -e 2d -e "s/{version}/$version/" -e "s/{release}/$1/g" -e "s/{sha256-icon}/$icon/" \
  -e "s/{sha256-x86_64}/$amd64/" -e "s/{sha256-aarch64}/$arm64/" pack/linux/aur/PKGBUILD > "$4/PKGBUILD"
# The same, in the form that the AUR reads without running the PKGBUILD. makepkg --printsrcinfo writes this; here it is written from the
# same values, so that a release needs no Arch computer.
cat > "$4/.SRCINFO" <<END
pkgbase = anyowl-bin
	pkgdesc = Lets any app use the AI you already have
	pkgver = $version
	pkgrel = 1
	url = https://github.com/limulidae/AnyOwl
	arch = x86_64
	arch = aarch64
	license = Apache-2.0
	provides = anyowl
	conflicts = anyowl
	optdepends = ca-certificates: to reach the companies of your AIs
	optdepends = xdg-utils: to open the AnyOwl page in your browser
	source = anyowl-$version.png::https://raw.githubusercontent.com/limulidae/AnyOwl/v$1/pack/icons/256.png
	sha256sums = $icon
	source_x86_64 = anyowl-$version-x86_64.tar.gz::https://github.com/limulidae/AnyOwl/releases/download/v$1/anyowl-linux-amd64.tar.gz
	sha256sums_x86_64 = $amd64
	source_aarch64 = anyowl-$version-aarch64.tar.gz::https://github.com/limulidae/AnyOwl/releases/download/v$1/anyowl-linux-arm64.tar.gz
	sha256sums_aarch64 = $arm64

pkgname = anyowl-bin
END
