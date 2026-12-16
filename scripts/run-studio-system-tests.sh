#!/usr/bin/env bash
# Studio 系统测试：真实浏览器 + 真实 Studio Web + 真实 Provider + 独立 SQLite 测试库。
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TMP="$(mktemp -d)"
SERVER_PID=""
WEB_PID=""

cleanup() {
  if [ -n "$WEB_PID" ]; then
    kill "$WEB_PID" 2>/dev/null || true
    wait "$WEB_PID" 2>/dev/null || true
  fi
  if [ -n "$SERVER_PID" ]; then
    kill "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
  fi
  rm -rf "$TMP"
}
trap cleanup EXIT

API_PORT="$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1]); s.close()')"
WEB_PORT="$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1]); s.close()')"
ADMIN_PASSWORD="studio-test-admin-password"
ADMIN_TOKEN="studio-test-admin-token"

openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out "$TMP/jwt.pem" >/dev/null 2>&1
JWT_PRIVATE_KEY="$(base64 -w0 "$TMP/jwt.pem")"

(cd "$ROOT/src/provider" && go build -o "$TMP/provider" ./cmd/server)

env \
  LISTEN_ADDR="127.0.0.1:$API_PORT" \
  DB_SQLITE_DSN="$TMP/provider.db" \
  JWT_PRIVATE_KEY="$JWT_PRIVATE_KEY" \
  ADMIN_PASSWORD="$ADMIN_PASSWORD" \
  ADMIN_TOKEN="$ADMIN_TOKEN" \
  SMS_TEST_CODE="123456" \
  "$TMP/provider" >"$TMP/provider.log" 2>&1 &
SERVER_PID=$!

READY=0
for _ in $(seq 1 100); do
  if curl -sf "http://127.0.0.1:$API_PORT/healthz" >/dev/null 2>&1; then
    READY=1
    break
  fi
  sleep 0.2
done
if [ "$READY" -ne 1 ]; then
  echo "Provider 未能启动："
  cat "$TMP/provider.log"
  exit 1
fi

cd "$ROOT/src/studio"
flutter pub get >/dev/null
flutter build web \
  --dart-define=QTCLOUD_AUTH_BASE_URL="http://127.0.0.1:$API_PORT" >/dev/null

cd "$ROOT"
python3 -m http.server "$WEB_PORT" --directory "$ROOT/src/studio/build/web" >"$TMP/web.log" 2>&1 &
WEB_PID=$!
sleep 0.5

if [ -z "${PLAYWRIGHT_CHROMIUM_EXECUTABLE:-}" ] && command -v google-chrome >/dev/null 2>&1; then
  export PLAYWRIGHT_CHROMIUM_EXECUTABLE="$(command -v google-chrome)"
fi

set +e
env \
  STUDIO_URL="http://127.0.0.1:$WEB_PORT" \
  TEST_BASE_URL="http://127.0.0.1:$API_PORT" \
  STUDIO_ADMIN_PASSWORD="$ADMIN_PASSWORD" \
  STUDIO_ADMIN_TOKEN="$ADMIN_TOKEN" \
  uv run pytest tests/test_studio_system.py -v
STATUS=$?
set -e

if [ "$STATUS" -ne 0 ]; then
  echo "--- provider log ---"
  tail -n 80 "$TMP/provider.log"
  echo "--- web log ---"
  tail -n 40 "$TMP/web.log"
fi
exit "$STATUS"
