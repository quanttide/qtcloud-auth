# STATUS

qtcloud-auth 各 scope 的当前状态快照（2026-12-16）。版本事实源在各 scope 的 tag 与 CHANGELOG；本文件只做快照，过时即刷新。

> 最新提交：`4e279e3` chore: add CHANGELOG entry for 0.1.1
> 工作区：`src/provider` 与 `manifests/terraform` 有并行进行中的未提交改动，未纳入本快照

## 各 scope

| scope | 目录 | 技术栈 | 版本 | 最新 tag | 发布 / 部署 | 现状 |
|:--|:--|:--|:--|:--|:--|:--|
| `provider` | `src/provider` | Go | `0.1.1` | `provider/v0.1.1` | `deploy-provider.yml`（`provider/*` tag → Docker 双通道 → FC 3.0，Terraform 见 `manifests/terraform`） | 已是最新，未发布提交 0。0.1.1 正式版（代码与 0.1.1-rc.1 一致）：集成测试密码错误断言对齐 400 后全套通过。协议合规 Phase 1 已上线：token 端点错误一律 400（仅 `invalid_client` 保留 401）、受保护资源 401 补 `WWW-Authenticate`、`sms_code` 标注为私有扩展授权类型；部署配置移除 `ADMIN_TOKEN` 注入（运维端点只认管理员 JWT）；种子管理员只在系统内没有管理员时初始化。部署形态：FC 3.0 custom-container + 共享 RDS Serverless（空闲 AutoPause，首次访问冷启动约 1 分钟，网关可能回 502/503/504，官方客户端按「提示唤醒 + 重试 3 次 × 3 秒」处理）。下一阶段为 ROADMAP 的 v0.2.0 |
| `lite` | `src/lite` | TypeScript（React + Vite） | `0.1.2-beta.2` | `lite/v0.1.2-beta.2` | `lite.auth.cloud.quanttide.com`（`deploy-lite.yml`，`lite/**` tag） | 已是最新，未发布提交 0。依赖 `quanttide-auth@0.1.2`、`react-quanttide-auth@0.1.2`。界面重写后的第二轮打磨：账号页身份卡置顶、基础信息主区、安全入口独立区；访问令牌按有效 / 历史分组，撤销需展示令牌名的二次确认；修改密码补安全提示与双出口；设备授权页改为独立授权版式；移除背景渐变与玻璃效果。账号页支持手机号绑定 / 验证（`phone_verified` 缺失时不推断状态）。 |
| `studio` | `src/studio` | Dart（Flutter Web） | `0.1.2-alpha.1` | `studio/v0.1.2-alpha.1` | `studio.auth.cloud.quanttide.com`（`deploy-studio.yml`，`studio/*` tag） | 待发布：1 笔未发布提交（`a094be7` 四个 scope 的 CHANGELOG 归位，仅文档）。管理后台：管理员登录、系统账号列表（含启用状态与邮箱验证标记），登录遇 5xx 唤醒重试 |
| `cli` | `src/cli` | Rust | `0.1.1` | `cli/v0.1.1` | GitHub Release（`cli/*` tag，无独立 CI 发布流水线） | 已是最新，未发布提交 0；GitHub Release 无附件，安装仍靠 `cargo install --path .`。`whoami` 按 `/userinfo` 实际返回字段显示（未返回时不误报）；客户端遇 502/503/504 自动重试 3 次 × 3 秒。设备码登录（RFC 8628）、`whoami`、`logout`（先在身份云撤销 PAT） |
| `(root)` | `.` | Python（uv） | `0.0.1` | `v0.0.1` | — | 仓级配置、脚本、文档与 CHANGELOG；自 `v0.0.1` 以来积累大量仓级改动未发版 |

`docs/` 为用户指南、API 参考与开发指南，随仓维护，无独立版本与 tag。

## 近期已发（2026-12-15 ~ 2026-12-16）

- `cli/v0.1.1`：0.1.1 正式版（代码与 `0.1.1-beta.1` 一致）：设备码登录 / `whoami` / `logout`，`whoami` 按 `/userinfo` 返回显示，客户端补冷启动重试 3 次 × 3 秒。
- `cli/v0.1.1-beta.1`：首个 beta——`whoami` 字段按 `/userinfo` 返回显示，补冷启动重试 3 次 × 3 秒（GitHub Release 预发布）。
- `provider/v0.1.1`：0.1.1 正式版（代码与 `0.1.1-rc.1` 一致）。Deploy Provider CI ✓。
- `provider/v0.1.1-rc.1`：0.1.1 首个发布候选——集成测试密码错误断言对齐 Phase 1（400 `invalid_grant`），`go test ./...` 与 `pytest -m integration` 全绿。Deploy Provider CI ✓。
- `provider/v0.1.1-beta.4`：部署配置移除 `ADMIN_TOKEN` 注入，运维端点只认管理员 JWT。Deploy Provider CI ✓。
- `provider/v0.1.1-beta.3`：种子管理员只在系统内没有任何管理员时创建，已有管理员后不再重建初始化 `admin`。Deploy Provider CI ✓。
- `provider/v0.1.1-beta.2`：协议合规 Phase 1——错误处理对齐 RFC 6749 / 6750。Deploy Provider CI ✓（Terraform apply + 镜像构建）。
- `lite/v0.1.2-beta.2`：界面层次、撤销确认与安全语义打磨（账号页身份区前置、令牌分组与二次确认、改密安全提示、设备授权独立版式、收敛渐变与玻璃效果）。Deploy Lite CI ✓（构建 + OSS 上传 + CDN 刷新）。
- `lite/v0.1.2-beta.1`：界面整体重写（统一品牌外壳与顶部导航、卡片式布局、窄屏适配），账号页补手机号绑定 / 验证流程。Deploy Lite CI ✓（构建 + OSS 上传 + CDN 刷新）。
- `lite/v0.1.2-alpha.4`：依赖升 `quanttide-auth@0.1.2` / `react-quanttide-auth@0.1.2`，版本号升至 `0.1.2-alpha.4`。Deploy Lite CI ✓（构建 + OSS 上传 + CDN 刷新）。
- 配套 toolkit `quanttide-auth@0.1.2`、`react-quanttide-auth@0.1.2` 已发布（见 `packages/quanttide-auth-toolkit/STATUS.md`）。

## 已知事项 / 待办

- **provider v0.2.0 计划**（破坏性变更打包一次发版，详见 `src/provider/ROADMAP.md`）：Phase 2 强制 `client_id`（须先改全部第一方客户端）、Phase 3 OIDC claims 重命名（`phone` → `phone_number` 等，影响 lite 账号页）、Phase 4 scope 与 id_token、Phase 5 authorization code + 发现端点 + JWKS、Phase 6 剩余（revoke / introspect）、Phase 7 RFC 9068、Phase 8 `/userinfo` 只读（影响 lite 改昵称）。
- **冷启动**：共享 RDS Serverless AutoPause 保留省钱；首次访问数据库唤醒约 1 分钟、可能超过网关超时（502/503/504），属基础设施暂时不可用，不是认证失败——已在 `docs/user-guide/provider.md` 写明重试策略。
- **API 网关**：`api.quanttide.com/qtcloud-auth` 统一入口由系统层预留，不在本仓 Terraform 内。
