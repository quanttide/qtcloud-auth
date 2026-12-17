# STATUS

qtcloud-auth 各 scope 的当前状态快照（2026-12-16）。版本事实源在各 scope 的 tag 与 CHANGELOG；本文件只做快照，过时即刷新。

> 最新提交：`8e743fa` release: 0.1.0 正式版——qtcloud-auth 首个多 scope 正式版基线
> 工作区：干净

## 各 scope

| scope | 目录 | 技术栈 | 版本 | 最新 tag | 发布 / 部署 | 现状 |
|:--|:--|:--|:--|:--|:--|:--|
| `provider` | `src/provider` | Go | `0.1.2` | `provider/v0.1.2` | `deploy-provider.yml`（`provider/*` tag → Docker 双通道 → FC 3.0，Terraform 见 `manifests/terraform`） | 已是最新，未发布提交 0。0.1.2 正式版（代码与 0.1.2-rc.4 一致）：OAuth 2.0 认证服务，支持密码 / 短信 / 刷新令牌 / 设备授权（RFC 8628）登录、长期访问令牌（PAT）、`/userinfo`、`/admin/*` 运维端点与 EventBridge 身份事实事件；注册与登录安全加固（注册开关、密码失败锁定、验证码日配额、手机绑定），支持自服务更换邮箱与手机换绑，邮箱验证接入阿里云 DirectMail，短信接入阿里云；协议合规 Phase 1 已上线。部署形态：FC 3.0 custom-container + 共享 RDS Serverless（空闲 AutoPause，首次访问冷启动约 1 分钟，网关可能回 502/503/504，官方客户端按“提示唤醒 + 重试 3 次 × 3 秒”处理）。下一阶段为 ROADMAP 的 v0.2.0 |
| `lite` | `src/lite` | TypeScript（React + Vite） | `0.1.2` | `lite/v0.1.2` | `lite.auth.cloud.quanttide.com`（`deploy-lite.yml`，`lite/**` tag） | 已是最新，未发布提交 0。依赖 `quanttide-auth@0.1.2`、`react-quanttide-auth@0.1.2`。账号中心收敛为“个人资料 / 账号安全”两页，支持手机号与邮箱绑定 / 更换、访问令牌管理（有效 / 历史分组与撤销二次确认）与设备授权确认；界面整体重写为统一品牌外壳、卡片式布局并适配窄屏 |
| `studio` | `src/studio` | Dart（Flutter Web） | `0.1.1` | `studio/v0.1.1` | `studio.auth.cloud.quanttide.com`（`deploy-studio.yml`，`studio/*` tag） | 已是最新，未发布提交 0。管理后台：管理概览 + 账号目录 + 账号详情抽屉，六列表格与前端搜索筛选，账号角色 / 用户名 / 邮箱维护与删除，左侧导航（桌面可折叠、窄屏覆盖抽屉），登录令牌接入 `sessionStorage` 刷新恢复；组件测试 34 项、集成测试 10 项、系统测试 7 项 |
| `cli` | `src/cli` | Rust | `0.1.1` | `cli/v0.1.1` | GitHub Release（`cli/*` tag，无独立 CI 发布流水线） | 已是最新，未发布提交 0；GitHub Release 无附件，安装仍靠 `cargo install --path .`。设备码登录（RFC 8628）、`whoami`、`logout`（先在身份云撤销 PAT），本地凭据文件只保存 PAT；客户端遇 502/503/504 自动重试 3 次 × 3 秒 |
| `(root)` | `.` | Python（uv） | `0.1.0` | `v0.1.0` | GitHub Release（`v0.1.0`） | 已是最新，未发布提交 0。qtcloud-auth 首个多 scope 正式版基线，仓级配置、脚本、文档、测试与 CHANGELOG 随本版发布 |

`docs/` 为用户指南、API 参考与开发指南，随仓维护，无独立版本与 tag。

## 近期已发（2026-12-16）

- `v0.1.0`：qtcloud-auth 首个多 scope 正式版基线，包含 `provider/v0.1.2`、`lite/v0.1.2`、`studio/v0.1.1`、`cli/v0.1.1`（变更见 `CHANGELOG.md`）。
- `studio/v0.1.1`：管理后台正式版（代码与 `0.1.1-beta.3` 一致）。Deploy Studio CI ✓。
- `lite/v0.1.2`：用户自服务端正式版（代码与 `0.1.2-rc.3` 一致）。Deploy Lite CI ✓。
- `provider/v0.1.2`：认证服务正式版（代码与 `0.1.2-rc.4` 一致）。Deploy Provider CI ✓。
- `cli/v0.1.1`：命令行正式版（代码与 `0.1.1-beta.1` 一致）。
- 配套 toolkit `quanttide-auth@0.1.2`、`react-quanttide-auth@0.1.2` 已发布（见 `packages/quanttide-auth-toolkit/STATUS.md`）。

## 已知事项 / 待办

- **provider v0.2.0 计划**（破坏性变更打包一次发版，详见 `src/provider/ROADMAP.md`）：Phase 2 强制 `client_id`（须先改全部第一方客户端）、Phase 3 OIDC claims 重命名（`phone` → `phone_number` 等，影响 lite 账号页）、Phase 4 scope 与 id_token、Phase 5 authorization code + 发现端点 + JWKS、Phase 6 剩余（revoke / introspect）、Phase 7 RFC 9068、Phase 8 `/userinfo` 只读（影响 lite 改昵称）。
- **短信签名报备**：生产短信签名的运营商实名报备状态通过阿里云控制台或 `aliyun dysmsapi get-sms-sign` 查询（命令与状态码见 `docs/dev-guide/provider/sms-delivery.md`），仓库不记录签名名、模板 ID 与报备状态；报备完成前短信验证码可能被运营商退回 `PORT_NOT_REGISTERED`，邮件验证码与登录链路不受影响。
- **冷启动**：共享 RDS Serverless AutoPause 保留省钱；首次访问数据库唤醒约 1 分钟、可能超过网关超时（502/503/504），属基础设施暂时不可用，不是认证失败——已在 `docs/user-guide/provider.md` 写明重试策略。
- **API 网关**：`api.quanttide.com/qtcloud-auth` 统一入口由系统层预留，不在本仓 Terraform 内。
