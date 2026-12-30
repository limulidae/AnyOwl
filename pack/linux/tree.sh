#!/bin/sh
# Lays out what every package for Linux holds, in a folder: sh pack/linux/tree.sh <version> <amd64|arm64> <folder>
set -eu
version=$1 arch=$2 at=$3
mkdir -p "$at/usr/bin" "$at/usr/share/applications" "$at/usr/share/icons/hicolor/256x256/apps" "$at/usr/share/metainfo"
tar -xzf "dist/anyowl-linux-$arch.tar.gz" -C "$at/usr/bin" anyowl
cp pack/icons/256.png "$at/usr/share/icons/hicolor/256x256/apps/anyowl.png"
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
find "$at/usr/share" -type f -exec chmod 644 {} +
chmod 755 "$at/usr/bin/anyowl"
