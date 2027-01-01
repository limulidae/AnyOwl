#!/bin/sh
# The line that gets the code, builds it and puts it in the place of your AnyOwl, on a Mac or Linux computer that may be thrown away.
set -eu
[ -n "${CI:-}" ] || { echo "this is for a computer that may be thrown away"; exit 1; }
export ANYOWL_NO_BROWSER=1
tmp=$(mktemp -d) owl=$HOME/.local/bin/anyowl code=$HOME/AnyOwl
no() { echo "NOT  $*"; "$owl" status || true; ls -la "$HOME/.local/bin"; exit 1; }
git clone -q . "$tmp/origin"; git -C "$tmp/origin" checkout -q -B main
git -C "$tmp/origin" config user.name test; git -C "$tmp/origin" config user.email test@example.com
export ANYOWL_REPO="$tmp/origin"
change() { echo "$2" >> "$ANYOWL_REPO/$1"; git -C "$ANYOWL_REPO" commit -qam "A change of $1"; }
newest() { echo "code-$(git -C "$ANYOWL_REPO" log -1 --format=%cd --date=format-local:%Y-%m-%d-%H%M)-$(git -C "$ANYOWL_REPO" log -1 --format=%h --abbrev=7)"; }
is() { i=0; until "$owl" status 2>/dev/null | grep -qF "AnyOwl $1 runs at "; do i=$((i + 1)); [ $i -lt 80 ] || no "$1 does not run"; sleep 0.25; done; [ "$(pgrep -x anyowl | wc -l)" -ge 1 ] || no "it does not run"; [ ! -e "$HOME/.local/bin/.anyowl.old" ] && [ ! -e "$HOME/.local/bin/.anyowl.new" ] || no "something is left"; }
line() { sh < build.sh; }

sh install.sh; echo "ok   the version that is out: $("$owl" version)"
line; is "$(newest)"; echo "ok   over that one"
change main.go '// one more'; line; is "$(newest)"; echo "ok   again, after a change"
was=$(pgrep -x anyowl); said=$(line); case $said in *"Already on the newest code"*) ;; *) no "it built again: $said" ;; esac
[ "$(pgrep -x anyowl)" = "$was" ] || no "it started again"; echo "ok   again, with nothing new: it does nothing"
change main.go '// two more'; sh "$code/build.sh"; is "$(newest)"; echo "ok   from the folder with the code"
was=$("$owl" version | cut -d' ' -f2)
echo mine >> "$code/README.md"; change README.md theirs
if line; then no "it went over changes of their own"; fi
[ "$(tail -1 "$code/README.md")" = mine ] || no "they are gone"; is "$was"; echo "ok   changes of their own stay"
git -C "$code" checkout -q -- README.md
change main.go 'this is no code'
if line; then no "it cannot be built"; fi
is "$was"; echo "ok   code that cannot be built changes nothing"
git -C "$ANYOWL_REPO" revert --no-edit HEAD >/dev/null
sed 's/^func run() error {/& if keep.Version != "" { os.Exit(3) }/' "$ANYOWL_REPO/main.go" > "$tmp/m" && cp "$tmp/m" "$ANYOWL_REPO/main.go"; git -C "$ANYOWL_REPO" commit -qam 'It does not start'
if line; then no "it does not start"; fi
is "$was"; echo "ok   code that does not start: the one from before goes on"
git -C "$ANYOWL_REPO" revert --no-edit HEAD >/dev/null
# Without Go on the PATH it gets one of its own.
for g in $(echo "$PATH" | tr ':' '\n' | sed 's/$/\/go/') /usr/local/go/bin/go; do if [ -x "$g" ] && [ ! -d "$g" ]; then sudo mv "$g" "$g-away"; fi; done
line; is "$(newest)"; [ -x "${XDG_CACHE_HOME:-$HOME/.cache}/anyowl-build/go/bin/go" ] || no "Go was there"; echo "ok   without Go"
sh install.sh; is "$(curl -fsSL https://api.github.com/repos/limulidae/AnyOwl/releases/latest | sed -n 's/.*"tag_name": "v\(.*\)".*/\1/p')"; echo "ok   and back to the version that is out"
