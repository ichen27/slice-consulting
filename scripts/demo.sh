#!/usr/bin/env bash
# Isolated, foreground demo. Only processes started here are stopped on exit.
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT="$PWD"
DEMO="$ROOT/.demo"
PORT="${DEMO_PORT:-8096}"
export HOST=127.0.0.1 PORT DEV_MODE=1
export DATA_DIR="$DEMO/data" DB_PATH="$DEMO/ekb.db" WEB_DIR="$ROOT/web/dist"
export BASE_URL="http://127.0.0.1:$PORT"
export JWT_SECRET="local-synthetic-demo-only-not-for-deployment"
for tool in go npm python3; do command -v "$tool" >/dev/null || { echo "Missing prerequisite: $tool" >&2; exit 1; }; done
python3 - "$PORT" <<'CHECK'
import socket, sys
with socket.socket() as sock:
    sock.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    try: sock.bind(('127.0.0.1', int(sys.argv[1])))
    except OSError: sys.exit('Demo port is already in use. Stop that demo or set DEMO_PORT.')
CHECK
mkdir -p "$DEMO/bin" "$DATA_DIR"
if [[ ! -d web/node_modules ]]; then (cd web && npm ci); fi
(cd web && npm run build)
go build -o "$DEMO/bin/ekb-server" ./cmd/server
"$DEMO/bin/ekb-server" >"$DEMO/server.log" 2>&1 &
SERVER_PID=$!
trap 'kill "$SERVER_PID" 2>/dev/null || true; wait "$SERVER_PID" 2>/dev/null || true' EXIT INT TERM
python3 scripts/demo_seed.py "$BASE_URL" "$DATA_DIR"
echo ""
echo "Enterprise Knowledge Base System"
echo "Demo: $BASE_URL"
echo "Choose Local demo login. All seeded content is synthetic."
echo "Data: $DEMO (existing demo edits are preserved)"
echo "Stop with Ctrl-C. Server log: $DEMO/server.log"
wait "$SERVER_PID"
