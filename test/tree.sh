#!/bin/sh
# Nothing lies in the repo that a program made, and nothing new lies at its top unless it is named here: sh test/tree.sh
set -eu
top='.gitattributes .github .gitignore CHANGELOG.md INSTALL.md LICENSE README.md adapters build.ps1 build.sh clients docs examples go.mod install.ps1 install.sh internal llms.txt main.go pack spec test'
bad=
for name in $(git ls-files | cut -d/ -f1 | sort -u); do
  case " $top " in *" $name "*) ;; *) echo "NOT  $name lies at the top. If it belongs there, name it in test/tree.sh"; bad=1 ;; esac
done
# What docs/build.mjs, pack/build.sh, npm and the compilers make.
made=$(git ls-files | grep -E '(^|/)(node_modules|site|dist|bin|obj|pictures|__pycache__)/|(^|/)(reference|errors|privacy|safety)\.html$|\.(syso|exe|dll|msi|msix|zip|gz|deb|rpm|log)$' || true)
if [ -n "$made" ]; then echo "NOT  these files are made by a program:"; echo "$made"; bad=1; fi
[ -z "$bad" ] || exit 1
echo "ok   $(git ls-files | wc -l) files, and all of them belong here"
