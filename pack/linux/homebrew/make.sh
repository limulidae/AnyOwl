#!/bin/sh
# Writes the file that Homebrew on Linux reads: sh pack/linux/homebrew/make.sh 0.1.0 dist/anyowl-linux-amd64.tar.gz dist/anyowl-linux-arm64.tar.gz > anyowl.rb
set -eu
sum() { (sha256sum "$1" 2>/dev/null || shasum -a 256 "$1") | cut -d' ' -f1; }
sed -e 1d -e "s/\"{version}\"/\"$1\"/" -e "s/{sha256-amd64}/$(sum "$2")/" -e "s/{sha256-arm64}/$(sum "$3")/" pack/linux/homebrew/anyowl.rb
