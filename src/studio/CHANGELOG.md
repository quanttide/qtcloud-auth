# Changelog

## 0.1.0

首个正式版，代码与 `0.1.0-alpha.3` 一致，无新增变更。pubspec 版本 `0.1.0+4`，`+4` 是 Flutter 构建号，接 alpha.3 的 `+3` 递增。

## 0.1.0-alpha.3

- 修复：登录遇网关 5xx（RDS 冷启动）时提示唤醒并自动重试，不再直接报登录失败。

## 0.1.0-alpha.2

- 修复：站点标题与 PWA 名称从 `flutter create` 模板默认值改为「量潮身份云管理后台」。

## 0.1.0-alpha.1

- 新增管理后台客户端骨架（Flutter）：管理员登录后查看系统账号。
- 上站 `studio.auth.cloud.quanttide.com`：私有 OSS 桶 + CDN 私有回源 + 根路径改写 + 强制 HTTPS + DNS CNAME，证书走 acme.sh。
