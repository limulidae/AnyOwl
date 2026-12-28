#!/bin/sh
# Makes the file that a person downloads on a Mac: dist/AnyOwl-Mac.zip, with an application for both kinds of processor that installs
# AnyOwl when it is opened. It needs a Mac, and what build.sh made. sh pack/mac/make.sh 0.1.0
set -eu
version=${1:-0.0.0-dev}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
app="$tmp/Install AnyOwl.app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
for arch in amd64 arm64; do
  if [ -f "dist/anyowl-darwin-$arch.tar.gz" ]; then
    mkdir "$tmp/$arch"
    tar -xzf "dist/anyowl-darwin-$arch.tar.gz" -C "$tmp/$arch"
  fi
done
lipo -create "$tmp"/*64/anyowl -output "$app/Contents/MacOS/anyowl"
cp internal/boot/owl.icns "$app/Contents/Resources/owl.icns"
cp LICENSE "$app/Contents/Resources/"
cat > "$app/Contents/Info.plist" <<END
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleDisplayName</key><string>Install AnyOwl</string>
<key>CFBundleExecutable</key><string>anyowl</string>
<key>CFBundleIconFile</key><string>owl</string>
<key>CFBundleIdentifier</key><string>dev.anyowl.install</string>
<key>CFBundleName</key><string>Install AnyOwl</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>${version%%-*}</string>
<key>CFBundleVersion</key><string>${version%%-*}</string>
<key>LSMinimumSystemVersion</key><string>12.0</string>
<key>LSUIElement</key><true/>
</dict></plist>
END
# Signed by nobody: enough to run, not enough for the Mac to know who made it. That takes a paid Apple account.
codesign --force --sign - "$app"
codesign --verify --strict "$app"
ditto -c -k --keepParent "$app" dist/AnyOwl-Mac.zip
(cd dist && shasum -a 256 AnyOwl-Mac.zip >> SHA256SUMS)
ls -l dist/AnyOwl-Mac.zip
