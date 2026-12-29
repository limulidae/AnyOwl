#!/bin/sh
# Plays the protocol's cases against the sites in examples/, each in its own language, and asks something with each program there.
# From the root: sh test/examples.sh, or for some of them: sh test/examples.sh chat-site php
set -e
export ANYOWL_HOME="$(mktemp -d)" ANYOWL_NO_BROWSER=1
exe="$ANYOWL_HOME/anyowl-test.exe"
go build -o "$exe" .
wanted=" $* "
failed=0

# site <name> <port> <command>: gives a code at POST /api/link and answers at POST /api/ask, as examples/README.md says.
site() {
  name=$1 port=$2; shift 2
  case "$wanted" in "  " | *" $name "*) ;; *) return 0 ;; esac
  echo "== $name"
  (cd "examples/$name" && PORT=$port exec "$@") & pid=$!
  for _ in $(seq 300); do curl -s -o /dev/null "http://127.0.0.1:$port/api/me" && break; sleep 0.2; done
  node test/no.mjs $port || failed=1
  code=$(curl -s -X POST "http://127.0.0.1:$port/api/link" | sed 's/.*"code" *: *"\([A-Z0-9]*\)".*/\1/')
  "$exe" check-site "http://127.0.0.1:$port/owl" "$code" --ask "exec curl -sN -X POST http://127.0.0.1:$port/api/ask -d '{\"id\":\"q'\$\$'\",\"text\":\"Count\"}'" || failed=1
  kill $pid 2>/dev/null || true
  wait $pid 2>/dev/null || true
}

case "$wanted" in "  " | *" chat-site "*) (cd examples/chat-site && npm install --silent --no-fund --no-audit) ;; esac
site chat-site 7789 node server.js
(cd examples/go-site && go build -o "$ANYOWL_HOME/go-site.exe" .)
site go-site 7790 "$ANYOWL_HOME/go-site.exe"
site php-site 7791 php server.php
site java-site 7792 java Server.java
site python-site 7794 env PYTHONPATH=../../clients/python python3 server.py
site csharp-site 7793 env UseSharedCompilation=false DOTNET_NOLOGO=1 dotnet run
exit $failed
