# Changelog

各 scope 的详细变更见 [`src/provider/CHANGELOG.md`](src/provider/CHANGELOG.md)、[`src/lite/CHANGELOG.md`](src/lite/CHANGELOG.md)、[`src/studio/CHANGELOG.md`](src/studio/CHANGELOG.md) 与 [`src/cli/CHANGELOG.md`](src/cli/CHANGELOG.md)；此处记录仓库级与跨 scope 变更。

## Unreleased

### 发布与运维

- provider 功能开关 `FEATURE_SMS` / `FEATURE_EMAIL`：预发布（staging）关闭真实短信与邮件（回落 console 发送器）并放开免验证注册旁门
- 预发布部署触发收紧为 rc（tag 含 `-rc.`）；alpha/beta 预发布不再部署云上
- 实施预发布：新增预发布环境（域名 `quanttidetech.com`、独立 issuer `https://api.quanttidetech.com/qtcloud-auth`、独立数据库与独立密钥，staging state key `qtcloud-auth/staging.tfstate`）；部署触发由 tag push 改为 GitHub Release（pre-release → Environment `staging`，正式 release → `production`）；Terraform 域名参数化为 `base_domain` 变量（prod 默认 `quanttide.com`）
- provider 版本线由 `0.2.0` 挪回 `0.1.4`（provider / lite / studio 计划条目原样迁移）

### 文档

- `docs/dev-guide/provider` 新增 `tenant.md`：量潮云多租户模型 v1 领域规范——Organization 归属主体与 Tenant 隔离主体分离、Membership 成员关系、Tenant Role 与 Platform Role 拆分、Tenant Context 与租户选择规则、API 契约、OSS 桶存储结构与三阶段实施路径；开发指南索引同步。

### 移除

- 移除本地规划文件 `src/provider/ROADMAP.md`、`src/cli/ROADMAP.md`、`src/studio/ROADMAP.md` 与 `manifests/terraform/TODO.md`；规划正本迁至 provider plan（provider / cli / studio / root v0.2.0）

## 0.1.0 (2026-12-16)

首个多 scope 正式版基线：认证服务、用户自服务端、管理后台与命令行统一到 0.1 正式版。

### 组件版本

`provider/v0.1.2` 是 OAuth 2.0 认证服务，支持密码、短信验证码、刷新令牌与设备授权（RFC 8628）登录，长期访问令牌（PAT）、`/userinfo`、`/admin/*` 管理员运维端点与 EventBridge 身份事实事件。本版完成注册与登录安全加固（注册开关、密码失败锁定、验证码日配额、手机绑定），支持自服务更换邮箱与手机换绑，邮箱验证接入阿里云 DirectMail，短信接入阿里云。

`lite/v0.1.2` 是用户自服务 Web 端（React + Vite），账号中心收敛为“个人资料 / 账号安全”两页，支持手机号与邮箱绑定 / 更换、访问令牌管理与设备授权确认。

`studio/v0.1.1` 是管理后台（Flutter Web），提供管理员登录、管理概览、账号目录与账号详情抽屉，支持前端搜索筛选、账号角色 / 用户名 / 邮箱维护与删除，左侧导航与 `sessionStorage` 登录态保持。

`cli/v0.1.1` 是命令行（Rust），支持设备码登录、`whoami`、`logout`，本地凭据文件只保存 PAT。

### 仓库与运维

- 发布：provider、lite、studio 分别通过 GitHub Actions 与 Terraform 发布；provider 运行在 FC 3.0 + 共享 RDS Serverless，lite 与 studio 走 OSS + CDN。
- 文档：API 参考覆盖 provider / lite / studio，开发指南按决策主题组织（人机边界、建号与注册、登录与令牌、验证码、存量账号治理、Studio 登录态保持）。
- 测试：provider 单测与 OAuth / 邮箱集成测试、lite 单元与端到端测试、studio 单元 / 集成 / 系统三层测试、CLI 单测与仓库级 `tests/` 系统测试。
- 状态：`STATUS.md` 作为各 scope 版本与发布状态的当前快照。

## 0.0.1 (2026-07-11)

- 初始化认证服务仓库：集成 pytest 测试套件（11 项全部通过）
- 文档：用户指南、开发运维指南、API 参考
