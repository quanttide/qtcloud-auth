#!/usr/bin/env bash
# lite 系统测试：真实浏览器 + 真实 lite Web + 真实 Provider + 独立 SQLite 测试库。
# 短信与手机侧为模拟流程：SMS_TEST_CODE 固定验证码 + console 驱动打日志（不真发短信），
# 手机收到验证码这一步由测试代为输入。未设置 LITE_URL 时 tests/test_lite_system.py 自动跳过。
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
ADMIN_PASSWORD="lite-test-admin-password"

openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out "$TMP/jwt.pem" >/dev/null 2>&1
JWT_PRIVATE_KEY="$(base64 -w0 "$TMP/jwt.pem")"

(cd "$ROOT/src/provider" && go build -o "$TMP/provider" ./cmd/server)

env \
  LISTEN_ADDR="127.0.0.1:$API_PORT" \
  DB_SQLITE_DSN="$TMP/provider.db" \
  JWT_PRIVATE_KEY="$JWT_PRIVATE_KEY" \
  ADMIN_PASSWORD="$ADMIN_PASSWORD" \
  SMS_TEST_CODE="123456" \
  EMAIL_DRIVER="console" \
  DEVICE_ACTIVATE_URL="http://127.0.0.1:$WEB_PORT/activate" \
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

cd "$ROOT/src/lite"
if [ ! -d node_modules ]; then
  npm ci
fi
QTCLOUD_AUTH_BASE_URL="http://127.0.0.1:$API_PORT" npm run build

cd "$ROOT"
# 静态站托管带 SPA 深链回退（对齐线上 CDN：无扩展名路径回 index.html），否则直接打开 /security、/activate 会 404
cat >"$TMP/spa_server.py" <<'PY'
import http.server
import os
import sys

root = sys.argv[1]
port = int(sys.argv[2])


class Handler(http.server.SimpleHTTPRequestHandler):
    def __init__(self, *args, **kwargs):
        super().__init__(*args, directory=root, **kwargs)

    def do_GET(self):
        path = self.path.split("?", 1)[0]
        if path != "/" and "." not in os.path.basename(path) and not os.path.exists(os.path.join(root, path.lstrip("/"))):
            self.path = "/index.html"
        return super().do_GET()


http.server.ThreadingHTTPServer(("127.0.0.1", port), Handler).serve_forever()
PY
python3 "$TMP/spa_server.py" "$ROOT/src/lite/dist" "$WEB_PORT" >"$TMP/web.log" 2>&1 &
WEB_PID=$!
sleep 0.5

if [ -z "${PLAYWRIGHT_CHROMIUM_EXECUTABLE:-}" ] && command -v google-chrome >/dev/null 2>&1; then
  export PLAYWRIGHT_CHROMIUM_EXECUTABLE="$(command -v google-chrome)"
fi

set +e
env \
  LITE_URL="http://127.0.0.1:$WEB_PORT" \
  TEST_BASE_URL="http://127.0.0.1:$API_PORT" \
  SMS_TEST_CODE="123456" \
  uv run pytest tests/test_lite_system.py -v
STATUS=$?
set -e

if [ "$STATUS" -ne 0 ]; then
  echo "--- provider log ---"
  tail -n 80 "$TMP/provider.log"
  echo "--- web log ---"
  tail -n 40 "$TMP/web.log"
fi
exit "$STATUS"
