#!/usr/bin/env bash
# Studio 集成测试：启动真实 Provider（独立 SQLite 测试库），运行 integrated_test。
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TMP="$(mktemp -d)"
SERVER_PID=""

cleanup() {
  if [ -n "$SERVER_PID" ]; then
    kill "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
  fi
  rm -rf "$TMP"
}
trap cleanup EXIT

PORT="$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1]); s.close()')"
ADMIN_PASSWORD="studio-test-admin-password"
ADMIN_TOKEN="studio-test-admin-token"

openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out "$TMP/jwt.pem" >/dev/null 2>&1
JWT_PRIVATE_KEY="$(base64 -w0 "$TMP/jwt.pem")"

(cd "$ROOT/src/provider" && go build -o "$TMP/provider" ./cmd/server)

env \
  LISTEN_ADDR="127.0.0.1:$PORT" \
  DB_SQLITE_DSN="$TMP/provider.db" \
  JWT_PRIVATE_KEY="$JWT_PRIVATE_KEY" \
  ADMIN_PASSWORD="$ADMIN_PASSWORD" \
  ADMIN_TOKEN="$ADMIN_TOKEN" \
  SMS_TEST_CODE="123456" \
  "$TMP/provider" >"$TMP/provider.log" 2>&1 &
SERVER_PID=$!

READY=0
for _ in $(seq 1 100); do
  if curl -sf "http://127.0.0.1:$PORT/healthz" >/dev/null 2>&1; then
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

set +e
flutter test -j 1 integrated_test \
  --dart-define=QTCLOUD_AUTH_BASE_URL="http://127.0.0.1:$PORT" \
  --dart-define=QTCLOUD_TEST_ADMIN_PASSWORD="$ADMIN_PASSWORD" \
  --dart-define=QTCLOUD_TEST_ADMIN_TOKEN="$ADMIN_TOKEN"
STATUS=$?
set -e

if [ "$STATUS" -ne 0 ]; then
  echo "--- provider log ---"
  tail -n 80 "$TMP/provider.log"
fi
exit "$STATUS"
