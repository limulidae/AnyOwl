#!/bin/sh
# Makes the packages for Ubuntu and Debian out of what build.sh made: dist/anyowl-linux-amd64.deb and -arm64.deb.
#   sh pack/linux/apt/make.sh 0.1.0
# With the secret SIGNING_KEY it also makes the lists that APT reads (Packages, InRelease). They lie beside the packages in the release
# on GitHub, and a package that a person installs once tells APT to look there. So AnyOwl gets its updates together with the system.
# Without the secret it says so, and the packages bring no updates. The address is another one only in the test.
set -eu
version=$1 from=${2:-https://github.com/limulidae/AnyOwl/releases}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/sign" ./pack/sign
if [ -n "${SIGNING_KEY:-}" ]; then "$tmp/sign" apt-key > "$tmp/anyowl.asc"; else echo "SIGNING_KEY is missing: the packages bring no updates."; fi

for arch in amd64 arm64; do
  [ -f "dist/anyowl-linux-$arch.tar.gz" ] || continue
  at="$tmp/$arch"
  mkdir -p "$at/DEBIAN" "$at/usr/bin" "$at/usr/share/applications" "$at/usr/share/icons/hicolor/256x256/apps" "$at/usr/share/doc/anyowl" "$at/usr/share/metainfo"
  tar -xzf "dist/anyowl-linux-$arch.tar.gz" -C "$at/usr/bin" anyowl
  cp pack/icons/256.png "$at/usr/share/icons/hicolor/256x256/apps/anyowl.png"
  cp LICENSE "$at/usr/share/doc/anyowl/copyright"
  # When it is opened for the first time, AnyOwl writes this file once more for the person, and starts with their desktop from then on.
  cat > "$at/usr/share/applications/anyowl.desktop" <<END
[Desktop Entry]
Type=Application
Name=AnyOwl
Comment=Lets apps use your own AI, as far as you allow
Exec=/usr/bin/anyowl link %u
Icon=anyowl
Terminal=false
Categories=Utility;
MimeType=x-scheme-handler/anyowl;
END
  # By this the software centre knows it as a program, with its name and picture, and can remove it.
  cat > "$at/usr/share/metainfo/io.github.limulidae.AnyOwl.metainfo.xml" <<END
<?xml version="1.0" encoding="UTF-8"?>
<component type="desktop-application">
  <id>io.github.limulidae.AnyOwl</id>
  <metadata_license>CC0-1.0</metadata_license>
  <project_license>Apache-2.0</project_license>
  <name>AnyOwl</name>
  <summary>Lets any app use the AI you already have</summary>
  <developer id="io.github.limulidae"><name>limulidae</name></developer>
  <description>
    <p>AnyOwl connects your apps to your own AI: a Claude or ChatGPT plan, an API key, or a model on this computer. You decide what each app may do.</p>
  </description>
  <launchable type="desktop-id">anyowl.desktop</launchable>
  <url type="homepage">https://github.com/limulidae/AnyOwl</url>
  <url type="bugtracker">https://github.com/limulidae/AnyOwl/issues</url>
  <content_rating type="oars-1.1"/>
  <releases><release version="$version" date="$(date -u +%Y-%m-%d)"/></releases>
</component>
END
  if [ -f "$tmp/anyowl.asc" ]; then
    mkdir -p "$at/usr/share/keyrings" "$at/etc/apt/sources.list.d"
    cp "$tmp/anyowl.asc" "$at/usr/share/keyrings/"
    # Not named as a file that people change: it would stay when AnyOwl is removed, without its key, and APT would complain from then on.
    printf 'Types: deb\nURIs: %s\nSuites: latest/download/\nSigned-By: /usr/share/keyrings/anyowl.asc\n' "$from" > "$at/etc/apt/sources.list.d/anyowl.sources"
  fi
  # A Debian version may not have a "-" before the part that says what came earlier.
  cat > "$at/DEBIAN/control" <<END
Package: anyowl
Version: $(echo "$version" | tr - '~')
Architecture: $arch
Maintainer: AnyOwl <noreply@github.com>
Installed-Size: $(du -sk "$at" | cut -f1)
Section: utils
Priority: optional
Recommends: ca-certificates, xdg-utils
Homepage: https://github.com/limulidae/AnyOwl
Description: Lets any app use the AI you already have
 AnyOwl connects your apps to your own AI: a Claude or ChatGPT plan, an API
 key, or a model on this computer. You decide what each app may do.
END
  find "$at" -type d -exec chmod 755 {} +
  find "$at" -type f -exec chmod 644 {} +
  chmod 755 "$at/usr/bin/anyowl"
  dpkg-deb --root-owner-group --build "$at" "dist/anyowl-linux-$arch.deb"
done

cd dist
if [ -f "$tmp/anyowl.asc" ]; then
  : > Packages
  # Each package is named twice, and APT takes the name that it finds. The first one stays where it is when there is a newer version, so a
  # computer that has not looked for a while still gets what its list says. The second one is for the packages 0.1.0 and 0.1.1.
  for f in anyowl-linux-*.deb; do
    for name in "download/v$version/$f" "$f"; do
      { dpkg-deb --field "$f"; echo "Filename: $name"; echo "Size: $(stat -c %s "$f")"; echo "SHA256: $(sha256sum "$f" | cut -d' ' -f1)"; echo; } >> Packages
    done
  done
  {
    printf 'Origin: AnyOwl\nLabel: AnyOwl\nDate: %s\nArchitectures: amd64 arm64\nSHA256:\n' "$(LC_ALL=C date -u '+%a, %d %b %Y %H:%M:%S UTC')"
    printf ' %s %s Packages\n' "$(sha256sum Packages | cut -d' ' -f1)" "$(stat -c %s Packages)"
  } > "$tmp/Release"
  "$tmp/sign" apt < "$tmp/Release" > InRelease
fi
rm -f SHA256SUMS && sums=$(sha256sum *) && echo "$sums" > SHA256SUMS
ls -l
