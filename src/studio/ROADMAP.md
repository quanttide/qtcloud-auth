# ROADMAP — qtcloud-auth-studio

量潮身份云管理后台（Flutter Web，`studio.auth.cloud.quanttide.com`）：管理员登录、管理概览、账号目录与账号详情抽屉、服务账号管理。当前版本 `0.1.2-alpha.1`，定位与模块划分见 [README.md](README.md)。

## [0.1.2] — 服务账号管理（patch，已交付 `studio/v0.1.2-alpha.1`）

目标版本：`studio/v0.1.2`（当前 `studio/v0.1.1` 的 patch；预发布可先发 `studio/v0.1.2-alpha.1`）。目标：管理员可在后台自助管理服务账号（OAuth client），不再依赖临时管理员 JWT 或共享 `X-Admin-Token`。

### Added

- [x] 左侧导航新增「服务账号」入口与独立管理页
- [x] 服务账号列表：展示名称、`client_id`、`grant_types`、`scopes`、`audiences`、公/机密、启停状态与创建时间，支持刷新
- [x] 创建服务账号：表单填写名称、授权类型（`client_credentials` 等）、scopes（如 `pay:provider`）、audiences（如 `qtcloud-pay`），前端校验必填与格式，错误按服务端返回提示
- [x] 启停服务账号：停用 / 启用切换，操作前二次确认
- [x] 轮换 secret：二次确认后调用轮换接口，新 secret 只在弹窗内展示一次
- [x] API 客户端补齐客户端管理端点（列表、创建、启停、轮换）与错误映射

### Security / UX

- [x] 使用管理员登录态 Bearer JWT 调用 `/admin/clients*`；仅管理员可见与可操作，前端守卫之外服务端仍强制校验
- [x] 不内嵌、不下发 `X-Admin-Token`、PAT 或服务账号 secret；创建 / 轮换得到的 secret 关闭弹窗后不可再次查看
- [x] 登录态过期 401 回到登录页；非管理员 403 给出明确提示；创建 / 启停 / 轮换失败保留页面内错误提示

### Tests / Docs

- [x] 单元与组件测试覆盖列表渲染、创建、启停、轮换一次性 secret 展示与权限拒绝
- [x] 更新页面参考、README 与 CHANGELOG
