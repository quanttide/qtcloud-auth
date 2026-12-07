#!/usr/bin/env bash
# 本地运行 studio（管理后台）：构建 Linux 桌面版并启动。
# 缺省连线上认证服务；本地联调改用 QTCLOUD_AUTH_BASE_URL=http://localhost:8080。
set -euo pipefail
cd "$(dirname "$0")/../src/studio"
BASE_URL="${QTCLOUD_AUTH_BASE_URL:-https://api.quanttide.com/qtcloud-auth}"
flutter pub get
flutter build linux --dart-define=QTCLOUD_AUTH_BASE_URL="$BASE_URL"
exec ./build/linux/x64/release/bundle/qtcloud_auth_studio
