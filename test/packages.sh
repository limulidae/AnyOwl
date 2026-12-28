#!/bin/sh
# Installs what clients/pack.py made into empty places, on a computer where no ai-porter runs, and has each start the one it brought.
set -e
root=$(pwd) at=$(mktemp -d)
export AI_PORTER_HOME="$at/home" AI_PORTER_NO_BROWSER=1 XDG_CONFIG_HOME="$at/config"
one="$(ls "$root"/dist/npm/ai-porter-linux-*.tgz | head -1)"
pure="$(ls "$root"/dist/npm/ai-porter-[0-9]*.tgz)"
mkdir "$at/js" && cd "$at/js"
echo '{"type":"module"}' > package.json
npm install --silent --no-fund --no-audit --omit=optional "$one" "$pure"
cat > a.mjs <<'X'
import porter from 'ai-porter'
const no = setTimeout(() => process.exit(3), 30_000)
porter.connect({ app: 'Brought', onAsk: a => { console.log('asked', a.check.length); clearTimeout(no); process.exit(0) } })
X
[ "$(node a.mjs)" = "asked 4" ] && echo "ok   npm: it brought an ai-porter and asked"
pid=$(sed 's/.*"pid": *\([0-9]*\).*/\1/' "$AI_PORTER_HOME/daemon.json")
python3 -m venv "$at/py" && "$at/py/bin/pip" install --quiet --no-index "$root"/dist/pypi/*manylinux*.whl
cat > a.py <<'X'
import os, ai_porter
def asked(a):
    print("asked", len(a["check"]), flush=True)
    os._exit(0)
ai_porter.connect(app="Brought too", on_ask=asked)
X
[ "$("$at/py/bin/python" a.py)" = "asked 4" ] && echo "ok   pip: it asked"
[ "$pid" = "$(sed 's/.*"pid": *\([0-9]*\).*/\1/' "$AI_PORTER_HOME/daemon.json")" ] && echo "ok   the one that ran was used, and no second one was started"
kill "$pid"
