# ROADMAP — qtcloud-auth-cli

量潮身份云命令行（Rust，命令 `qtcloud-auth`）：设备码登录（RFC 8628）、`whoami`、`logout`、服务账号管理，本地凭据文件只保存 PAT。当前版本 `0.1.2-alpha.1`，命令以 `--help` 为准。

## [0.1.2] — 服务账号管理（patch，已交付 `cli/v0.1.2-alpha.1`）

目标版本：`cli/v0.1.2`（当前 `cli/v0.1.1` 的 patch；预发布可先发 `cli/v0.1.2-alpha.1`）。目标：通过管理员登录态管理服务账号（OAuth client），覆盖登记、查询、启停与 secret 轮换，替代临时管理员 JWT / 共享 `X-Admin-Token` 的手工操作。

### Added

- [x] 新增 `clients` 命令组：
  - [x] `clients list`：列出客户端（`client_id`、名称、`grant_types`、`scopes`、`audiences`、`public`、`disabled`、`created_at`），永不显示 secret
  - [x] `clients get <client_id>`：输出单个客户端，字段同列表
  - [x] `clients create`：支持 `--name`、`--grant-types`、`--scopes`、`--audiences`、`--public`，成功后一次性输出 `client_id` 与 `client_secret`
  - [x] `clients disable|enable <client_id>`：停用 / 启用客户端
  - [x] `clients rotate-secret <client_id>`：轮换后一次性输出新 secret，提示旧 secret 立即失效
  - [x] 管理命令支持 `--json`；写操作需确认或显式 `--yes`
- [x] 管理员凭据：管理命令优先使用管理员用户登录态 JWT；服务端放行管理员 PAT 后兼容本地 PAT；本地无可用凭据时提示先登录，不把令牌或密码写入命令行参数与日志
- [x] 管理员登录态获取：补齐管理命令所需的登录态获取 / 缓存与过期提示，不改变普通设备码登录只保存 PAT 的约定
- [x] 测试：mock 服务端覆盖 list / get / create 参数校验、启停与轮换；断言输出与日志不含 secret，401 / 403 给出明确提示并保持既有退出码约定

### Changed

- [x] 更新 `--help`、README 与 CHANGELOG
