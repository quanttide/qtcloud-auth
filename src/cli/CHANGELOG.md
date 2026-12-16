# CHANGELOG

## Unreleased

## [0.1.1-beta.1] - 2026-12-16

- 修复 `whoami` 误报：`/userinfo` 未返回 `email_verified` / `is_active` 时不再显示推断值，避免把已验证邮箱显示成「未验证」、把账号状态固定显示成「启用」
- 客户端补冷启动重试：遇到网关 502 / 503 / 504 自动重试 3 次 × 3 秒，重试耗尽后提示稍后再试，不再当作登录失败

## 0.1.1-alpha.1

- `whoami` 输出邮箱及其验证状态、账号状态；`/userinfo` 未返回 `is_active` 时按启用处理。


## v0.1.0-alpha.1

- `login`：设备码登录（RFC 8628），打印短码与确认网址，轮询到确认后用登录态令牌换长期令牌（PAT），存本地凭据文件。
- `whoami`：用本地令牌问 `/userinfo`，打印昵称、用户名与身份云地址。
- `logout`：先在身份云上撤销对应令牌，再删本地记录；撤销失败也删本地，不留死链。
- 令牌前缀按身份云的长度取（`qtpat_` 加 8 位）：`logout` 靠前缀在服务端列表里认出自己那条，取短了就撤不掉。
- 凭据存 `~/.config/quanttide/credentials.json`（0600），按身份云地址分节；`QTCLOUD_CREDENTIALS` 可改路径。
