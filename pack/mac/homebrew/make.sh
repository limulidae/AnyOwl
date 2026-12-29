#!/bin/sh
# Writes the file that Homebrew reads: sh pack/mac/homebrew/make.sh 0.1.0 dist/AnyOwl-Mac.zip > anyowl.rb
set -eu
sum=$( (sha256sum "$2" 2>/dev/null || shasum -a 256 "$2") | cut -d' ' -f1)
sed -e 1d -e "s/\"{version}\"/\"$1\"/" -e "s/{sha256}/$sum/" pack/mac/homebrew/anyowl.rb
