# Studio 当前情况

`src/studio` 是量潮身份云管理后台（Flutter Web），线上地址为 <https://studio.auth.cloud.quanttide.com/>。它面向企业管理员，与同仓 `src/lite` 分工：后台管别人，前台管自己。

## 版本与发布

- 当前版本：`0.1.1-alpha.3`
- 最新 tag：`studio/v0.1.1-alpha.3`
- 发布链路：`studio/*` tag → `.github/workflows/deploy-studio.yml` → Terraform → `flutter build web` → OSS → CDN
- 依赖 provider：`provider/v0.1.2-alpha.2`（含管理员自删与最后一个有效管理员保护）

## 当前能力

- 管理员登录：账号、邮箱或手机号加密码；登录遇网关 5xx 自动重试。
- 系统账号列表：账号与昵称合并展示，手机号、邮箱、状态、角色、创建时间、操作七列。
- 搜索与筛选：按账号、昵称、手机号、邮箱搜索；按状态、角色、邮箱验证筛选，全部在客户端完成。
- 账号管理操作：调整或撤销管理员角色、修改用户名与邮箱、删除账号；操作菜单按账号维护与危险操作分组。
- 安全边界：当前登录账号不能修改自己的角色或删除自己；不能撤销或删除最后一个有效管理员；服务端同步保护。

## 当前边界

- 账号列表由 `GET /admin/users` 一次性全量返回，尚无服务端分页与查询参数。
- provider 尚未提供账号启用 / 停用与重置密码端点，Studio 不展示对应入口。
- 管理写操作的审计记录尚未接入。

## 文档

- [本地开发与测试](./development.md)
- [测试分层与验收](./testing.md)
- [部署与发布](./deploy.md)
