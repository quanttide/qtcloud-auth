# STATUS

qtcloud-auth 各 scope 的当前状态快照（2026-12-18）。版本事实源在各 scope 的 tag 与 CHANGELOG；本文件只做快照，过时即刷新。

> 最新提交：`98c45d6` release(provider): 0.1.4-beta.1
> 工作区：干净

## 各 scope

| scope | 目录 | 技术栈 | 版本 | 最新 tag | 发布 / 部署 | 现状 |
|:--|:--|:--|:--|:--|:--|:--|
| `provider` | `src/provider` | Go | `0.1.4-beta.1` | `provider/v0.1.4-beta.1` | `deploy-provider.yml`（`provider/*` tag → Docker 双通道 → FC 3.0，Terraform 见 `manifests/terraform`） | 已是最新，未发布提交 0。0.1.4-beta.1 承接 0.1.4-alpha.1 的标准 OIDC SSO 能力：`GET/POST /oauth/authorize` 授权码登录（内置登录页、`qtcloud_sso` 会话 Cookie）、`grant_type=authorization_code` + PKCE（公共客户端强制 S256）、RS256 `id_token`、`GET /.well-known/openid-configuration`、`GET /jwks`（兼容 `/keys`）、`/admin/clients` 客户端登记管理；`/userinfo` 补充标准 claims（保留旧字段）；新增 `OIDC_ISSUER` 配置、Terraform 变量注入与 Gitea 接入文档。API 网关已补 7 条 OIDC 路由。Deploy Provider CI ✓。部署形态：FC 3.0 custom-container + 共享 RDS Serverless（空闲 AutoPause，首次访问冷启动约 1 分钟，网关可能回 502/503/504，官方客户端按“提示唤醒 + 重试 3 次 × 3 秒”处理）。下一阶段为 provider v0.2.0 计划 |
| `lite` | `src/lite` | TypeScript（React + Vite） | `0.1.3` | `lite/v0.1.3` | `lite.auth.cloud.quanttide.com`（`deploy-lite.yml`，`lite/**` tag） | 已是最新，未发布提交 0。依赖 `quanttide-auth@0.1.2`、`react-quanttide-auth@0.1.2`。0.1.3 正式版（代码与 0.1.3-rc.3 一致）：登录与注册分离——登录页只做账号密码登录，注册独立成页（手机号 + 短信验证码 + 设置登录密码 / 确认密码，经 `POST /oauth/sms/register` 建号并登录）；账号中心收敛为“个人资料 / 账号安全”两页，支持手机号与邮箱绑定 / 更换、访问令牌管理与设备授权确认 |
| `studio` | `src/studio` | Dart（Flutter Web） | `0.1.1` | `studio/v0.1.1` | `studio.auth.cloud.quanttide.com`（`deploy-studio.yml`，`studio/*` tag） | 已是最新，未发布提交 0。管理后台：管理概览 + 账号目录 + 账号详情抽屉，六列表格与前端搜索筛选，账号角色 / 用户名 / 邮箱维护与删除，左侧导航（桌面可折叠、窄屏覆盖抽屉），登录令牌接入 `sessionStorage` 刷新恢复；组件测试 34 项、集成测试 10 项、系统测试 7 项 |
| `cli` | `src/cli` | Rust | `0.1.1` | `cli/v0.1.1` | GitHub Release（`cli/*` tag，无独立 CI 发布流水线） | 已是最新，未发布提交 0；GitHub Release 无附件，安装仍靠 `cargo install --path .`。设备码登录（RFC 8628）、`whoami`、`logout`（先在身份云撤销 PAT），本地凭据文件只保存 PAT；客户端遇 502/503/504 自动重试 3 次 × 3 秒 |
| `(root)` | `.` | Python（uv） | `0.1.0` | `v0.1.0` | GitHub Release（`v0.1.0`） | 待发布：20 笔未发布提交（租户领域规范、provider 0.1.4-alpha.1 OIDC 能力与文档等）；随本版发布的仓级基线与配置仍按 0.1.0 维护 |

`docs/` 为用户指南、API 参考与开发指南，随仓维护，无独立版本与 tag。

## 近期已发（2026-12-18）

- `provider/v0.1.4-beta.1`：`0.1.4-alpha.1` 提升为 beta 基线（代码不变：OIDC SSO 授权码 + PKCE、`id_token`、发现文档、JWKS、客户端登记）；Deploy Provider CI ✓。
- `provider/v0.1.4-alpha.1`：新增标准 OIDC SSO 能力（授权码 + PKCE、`id_token`、发现文档、JWKS、客户端登记、`OIDC_ISSUER`）；API 网关新增 7 条 OIDC 路由。Deploy Provider CI ✓。

## 近期已发（2026-12-17）

- `provider/v0.1.3`：0.1.3 正式版（代码与 `0.1.3-rc.1` 一致）：新增手机号验证码注册端点 `POST /oauth/sms/register`（验证码门建号并写入密码）；API 网关新增 `POST /qtcloud-auth/oauth/sms/register` 路由。Deploy Provider CI ✓。
- `lite/v0.1.3`：0.1.3 正式版（代码与 `0.1.3-rc.3` 一致）：登录与注册分离，注册独立成页并设置登录密码。Deploy Lite CI ✓。
- `lite/v0.1.3-rc.3`：注册页设置登录密码（接 `POST /oauth/sms/register`）。Deploy Lite CI ✓。
- `lite/v0.1.3-rc.2`：登录与注册分离，注册独立成页。Deploy Lite CI ✓。
- `provider/v0.1.3-rc.1`：手机号验证码注册端点。Deploy Provider CI ✓。
- `lite/v0.1.3-rc.1`：登录页新增验证码登录 / 注册入口（rc.2 起改为登录与注册分离）。Deploy Lite CI ✓。

## 近期已发（2026-12-16）

- `v0.1.0`：qtcloud-auth 首个多 scope 正式版基线，包含 `provider/v0.1.2`、`lite/v0.1.2`、`studio/v0.1.1`、`cli/v0.1.1`（变更见 `CHANGELOG.md`）。
- `studio/v0.1.1`：管理后台正式版（代码与 `0.1.1-beta.3` 一致）。Deploy Studio CI ✓。
- `lite/v0.1.2`：用户自服务端正式版（代码与 `0.1.2-rc.3` 一致）。Deploy Lite CI ✓。
- `provider/v0.1.2`：认证服务正式版（代码与 `0.1.2-rc.4` 一致）。Deploy Provider CI ✓。
- `cli/v0.1.1`：命令行正式版（代码与 `0.1.1-beta.1` 一致）。
- 配套 toolkit `quanttide-auth@0.1.2`、`react-quanttide-auth@0.1.2` 已发布（见 `packages/quanttide-auth-toolkit/STATUS.md`）。

## 已知事项 / 待办

- **provider v0.2.0 计划**（破坏性变更打包一次发版，规划正本在 provider plan：`GET /repos/qtcloud-auth/scopes/provider/versions/v0.2.0/plan`）：Phase 2 强制 `client_id`（须先改全部第一方客户端）、Phase 3 OIDC claims 重命名（`phone` → `phone_number` 等，影响 lite 账号页）、Phase 4 scope 与 id_token、Phase 5 authorization code + 发现端点 + JWKS、Phase 6 剩余（revoke / introspect）、Phase 7 RFC 9068、Phase 8 `/userinfo` 只读（影响 lite 改昵称）。
- **短信签名报备**：生产短信签名的运营商实名报备状态通过阿里云控制台或 `aliyun dysmsapi get-sms-sign` 查询（命令与状态码见 `docs/dev-guide/provider/sms-delivery.md`），仓库不记录签名名、模板 ID 与报备状态；报备完成前短信验证码可能被运营商退回 `PORT_NOT_REGISTERED`，邮件验证码与登录链路不受影响。
- **冷启动**：共享 RDS Serverless AutoPause 保留省钱；首次访问数据库唤醒约 1 分钟、可能超过网关超时（502/503/504），属基础设施暂时不可用，不是认证失败——已在 `docs/user-guide/provider.md` 写明重试策略。
- **API 网关**：`api.quanttide.com/qtcloud-auth` 统一入口由系统层预留，不在本仓 Terraform 内；新端点须按 `quanttide-infra` API 网关手册用 `aliyun cloudapi` 手工建「方法 + 路径」并发布（`POST /qtcloud-auth/oauth/sms/register` 已建，API id `b3053be1a9ce4b9aa8474296055552ab`；2026-12-18 已补 OIDC 7 条：`GET /.well-known/openid-configuration`、`GET /jwks`、`GET/POST /oauth/authorize`、`GET/POST /admin/clients`、`DELETE /admin/clients/{id}`，授权端点透传 `Cookie` 头与授权查询参数）
