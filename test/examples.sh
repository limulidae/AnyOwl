#!/bin/sh
# Plays the protocol's cases against the sites in examples/, each in its own language. Run from the root: sh test/examples.sh
set -e
export AI_PORTER_HOME="$(mktemp -d)" AI_PORTER_NO_BROWSER=1
exe="$AI_PORTER_HOME/ai-porter-test.exe"
go build -o "$exe" .
failed=0

# site <name> <port> <command>: each prints or gives its code at POST /api/link and answers at POST /api/ask.
site() {
  name=$1 port=$2; shift 2
  echo "== $name"
  (cd "examples/$name" && PORT=$port exec "$@") & pid=$!
  for _ in $(seq 100); do curl -s -o /dev/null "http://127.0.0.1:$port/api/me" && break; sleep 0.2; done
  code=$(curl -s -X POST "http://127.0.0.1:$port/api/link" | sed 's/.*"code" *: *"\([A-Z0-9]*\)".*/\1/')
  "$exe" check-site "http://127.0.0.1:$port/porter" "$code" --ask "exec curl -sN -X POST http://127.0.0.1:$port/api/ask -d '{\"id\":\"q\$\$\",\"text\":\"Count\"}'" || failed=1
  kill $pid 2>/dev/null || true
}

(cd examples/chat-site && npm install --silent --no-fund --no-audit)
site chat-site 7789 node server.js
exit $failed
