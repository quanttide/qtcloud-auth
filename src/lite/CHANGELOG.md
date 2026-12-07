# CHANGELOG

## [0.1.0-alpha.1] - 2026-12-07

### Changed

- `src/lite` 换成 lite 家族惯例的 React + Vite + TypeScript 脚手架（eslint / vitest / tsconfig 照 `qtcloud-business-lite`），下线 Flutter 客户端（git 里可回溯）
- 页面自 qtaccount 账号侧迁入：登录闸门（未登录进登录页）、账号信息（昵称可编辑）、修改密码（至少 6 位且两次一致）

### 接口

- 沿用 qtcloud-auth provider：`POST /oauth/token`、`GET /userinfo`、`POST /userinfo`（改昵称）、`POST /oauth/password/change`
- 服务地址经 `VITE_QTCLOUD_AUTH_BASE_URL` 注入，未注入默认 `http://localhost:8080`
