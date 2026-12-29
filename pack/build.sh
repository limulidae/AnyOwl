#!/bin/sh
# Builds AnyOwl for every system into dist/. sh pack/build.sh 0.1.0
# The same source and the same Go give the same bytes, wherever this runs.
set -e
version=${1:-0.0.0-dev}
made=$(TZ=UTC0 git log -1 --date=format-local:%Y-%m-%d --format=%cd 2>/dev/null || true)
name=$(sed -n 's/^\tName *= "\(.*\)"$/\1/p' internal/keep/keep.go)
rm -rf dist && mkdir dist
go run ./pack/looks windows "$version" .
for target in ${TARGETS:-linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64}; do
  os=${target%/*} arch=${target#*/} at="dist/$name-$(echo "$target" | tr / -)"
  mkdir "$at"
  cp LICENSE "$at/"
  flags="-s -w -buildid= -X $(go list -m)/internal/keep.Version=$version -X $(go list -m)/internal/keep.Made=$made"
  export GOOS=$os GOARCH=$arch CGO_ENABLED=0
  if [ "$os" = windows ]; then
    go build -trimpath -buildvcs=false -ldflags "$flags" -o "$at/$name.exe" .
    go build -trimpath -buildvcs=false -ldflags "$flags -H windowsgui -X $(go list -m)/internal/boot.Windowless=yes" -o "$at/${name}w.exe" .
    if command -v zip >/dev/null; then (cd "$at" && zip -qX "../$(basename "$at").zip" ./*); else (cd "$at" && powershell -NoProfile -Command "Compress-Archive * ../$(basename "$at").zip"); fi
    # The file for a double click is that same program: outside of its place, it puts itself there.
    if [ "$arch" = amd64 ]; then cp "$at/${name}w.exe" dist/AnyOwl-Setup.exe; else cp "$at/${name}w.exe" "dist/AnyOwl-Setup-$arch.exe"; fi
  else
    go build -trimpath -buildvcs=false -ldflags "$flags" -o "$at/$name" .
    tar -C "$at" -czf "$at.tar.gz" "$name" LICENSE
  fi
  rm -r "$at"
done
rm -f looks_windows_*.syso
cd dist && sums=$(sha256sum * 2>/dev/null || shasum -a 256 *) && echo "$sums" > SHA256SUMS && ls -l
