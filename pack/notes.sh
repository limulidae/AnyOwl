#!/bin/sh
# Prints what the page of a release says: what CHANGELOG.md says about this version, and how to get it. sh pack/notes.sh 0.1.0
set -eu
notes=$(awk -v v="## $1" '$0 == v { on = 1; next } /^## / { on = 0 } on' CHANGELOG.md | sed '/./,$!d')
[ -n "$notes" ] || { echo "CHANGELOG.md says nothing about $1" >&2; exit 1; }
at=https://github.com/limulidae/AnyOwl/releases/download/v$1
cat <<END
$notes

**Download**

- **Windows:** [AnyOwl-x64.msi]($at/AnyOwl-x64.msi). No company has signed this file yet, so Windows may say "Windows protected your PC". Press **More info**, then **Run anyway**.
- **Mac:** [AnyOwl-Mac.zip]($at/AnyOwl-Mac.zip). Open it, and open **Install AnyOwl** in it.
- **Ubuntu and Debian:** [anyowl-linux-amd64.deb]($at/anyowl-linux-amd64.deb).
- **Fedora, Red Hat and openSUSE:** [anyowl-linux-x86_64.rpm]($at/anyowl-linux-x86_64.rpm).

[All ways to install it](https://github.com/limulidae/AnyOwl/blob/main/INSTALL.md), also for ARM processors and companies. Something does not work? [Tell us](https://github.com/limulidae/AnyOwl/issues).
END
