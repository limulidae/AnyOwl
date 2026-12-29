#!/bin/sh
# Writes what WinGet reads for a release into dist/winget: sh pack/windows/winget/make.sh 0.1.0 [address]
# It takes the checksums from the files in dist/. The address is where the files are; it is another one only in the test.
set -eu
at=${2:-https://github.com/limulidae/AnyOwl/releases/download/v$1}
sum() { sha256sum "dist/$1" | cut -d' ' -f1 | tr a-f A-F; }
x64=$(sum AnyOwl-Setup.exe) arm64=$(sum AnyOwl-Setup-arm64.exe)
rm -rf dist/winget && mkdir dist/winget
for f in pack/windows/winget/*.yaml; do
  sed -e "s#{address}#$at#" -e "s/{version}/$1/" -e "s/{x64}/$x64/" -e "s/{arm64}/$arm64/" "$f" > "dist/winget/$(basename "$f")"
done
if grep -v "^#" dist/winget/*.yaml | grep "[{}]"; then echo "something was not filled in" >&2; exit 1; fi
