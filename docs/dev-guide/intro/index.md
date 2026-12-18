# 开发运维指南 · qtcloud-auth

文档按 scope 分组：`intro/` 放跨 scope 的总纲与部署，`provider/` 放认证服务的决策与开发，`studio/` 放管理后台的当前状态、开发、测试与发布。行为以代码为准，文档过时即刷新。

## intro · 跨 scope

- [人机边界](./boundary.md) —— Agent 威胁模型与敏感操作原则，全部安全决策的总纲
- [部署与基础设施](./deploy.md) —— CI 流水线、Terraform 与发布踩坑记录

## provider · 认证服务

- [建号与注册](../provider/registration.md) —— 谁能建号、怎么建号，验证码门与注册开关
- [登录与令牌](../provider/login.md) —— 密码登录、失败锁定、令牌签发与长期令牌
- [标准 SSO（OIDC 授权码 + PKCE）](../provider/oidc.md) —— 授权端点、客户端登记、发现文档/JWKS、id_token 与 Gitea 接入
- [验证码](../provider/verification-code.md) —— 验证码生命周期与防滥用
- [短信送达与签名报备](../provider/sms-delivery.md) —— 阿里云短信签名规则、运营商实名报备与送达排查
- [存量账号治理](../provider/legacy-accounts.md) —— 未验证手机账号的清理与补验
- [租户领域规范](../provider/tenant.md) —— 量潮云多租户模型：Organization、Tenant、Membership 与 Tenant Context
- [本地开发与配置](../provider/development.md) —— 环境变量、启动、测试与扩展点

## studio · 管理后台

- [Studio 当前情况](../studio/index.md) —— 定位、功能、版本与能力边界
- [本地开发与测试](../studio/development.md) —— 启动、环境变量与测试命令
- [测试分层与验收](../studio/testing.md) —— 单元、集成、系统三层测试
- [部署与发布](../studio/deploy.md) —— Studio 发布链路与当前版本
