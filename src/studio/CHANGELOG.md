# Changelog

## [0.1.2-alpha.1] - 2026-12-13

### Added
- 运维端用户列表新增 `email_verified`、`is_active`、`updated_at` 字段
- Studio 用户列表展示账号状态与邮箱验证信息
- CLI `whoami` 命令输出邮箱与账号状态
- Lite 端接入邮箱验证

### Changed
- Lite 与 Studio 版本号同步至 0.1.2-alpha.1
- 各端统一跟进账号状态信息，保持展示与数据一致

## 0.1.1-alpha.1

- 补 scope 级 CHANGELOG：`0.1.0` 与此前 alpha 的变更从仓库级 CHANGELOG 迁入本文件。
- 版本号去掉自加的构建号（`0.1.0+4` → `0.1.0`），与 `studio/v0.1.0` 标签口径一致。
- 界面与行为无改动。

## 0.1.0

首个正式版，代码与 `0.1.0-alpha.3` 一致，无新增变更。

## 0.1.0-alpha.3

- 修复：登录遇网关 5xx（RDS 冷启动）时提示唤醒并自动重试，不再直接报登录失败。

## 0.1.0-alpha.2

- 修复：站点标题与 PWA 名称从 `flutter create` 模板默认值改为「量潮身份云管理后台」。

## 0.1.0-alpha.1

- 新增管理后台客户端骨架（Flutter）：管理员登录后查看系统账号。
- 上站 `studio.auth.cloud.quanttide.com`：私有 OSS 桶 + CDN 私有回源 + 根路径改写 + 强制 HTTPS + DNS CNAME，证书走 acme.sh。
