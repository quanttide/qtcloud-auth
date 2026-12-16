# Changelog

provider 模块的变更记录见 `src/provider/CHANGELOG.md`，此处仅记录仓库级变更。

## Unreleased

- Studio 发 0.1.1 正式版（`studio/v0.1.1`，代码与 `0.1.1-beta.3` 一致，变更见 `src/studio/CHANGELOG.md`）
- Studio 登录令牌写入浏览器 sessionStorage：刷新页面恢复登录（关闭标签页失效），启动后接口返回 401 时清理令牌并回到登录页，退出同步清理（`studio/v0.1.1-beta.3`）
- Studio 页面骨架改为左侧导航侧边栏（可折叠，窄屏转覆盖式抽屉）+ 顶栏 + 主内容区，移除重复页面标题、统一表格单元格内边距并修复窄列溢出，同步页面参考文档；发 beta（`studio/v0.1.1-beta.2`）
- Studio 按 review 意见打磨并发 beta（`studio/v0.1.1-beta.1`）：抽屉去重（状态与角色只在顶部摘要呈现，用户 ID 上移并支持复制）、抽屉以用户 ID 为稳定身份（刷新发现账号已不存在时关闭并提示）、弹窗提交期间禁止背景关闭、角色 / 删除失败改为抽屉内危险色横幅（SnackBar 被模态层遮住）、手动刷新失败保留旧列表、顶栏改低高度面包屑、窄屏抽屉全屏
- Studio 系统账号页按管理员工作重组：“管理概览 + 账号目录 + 账号详情抽屉”结构（`studio/v0.1.1-alpha.4`）：概览统计卡片（账号总数 / 管理员 / 已停用，前端计算）、表格收敛为六列（联系方式合并邮箱与手机号）、整行与 `···` 均打开右侧账号详情抽屉（基本信息 + 账号维护 + 危险操作，替换弹出菜单）、筛选条件标签与“找到 n / m”计数、登录页品牌区收敏；API 与测试（widget 8 项、集成 10 项、系统 7 项）同步更新，页面参考文档重写

- 新增自服务换邮箱与手机换绑（provider `0.1.2-rc.3` / lite `0.1.2-rc.3`）：provider 新增 `POST /oauth/email/change` 与 `/oauth/email/change/verify`（LoginOnly、邮箱占用 409、同目标邮箱 60 秒限流），手机换绑复用 `/oauth/phone/bind`；lite 个人资料页补“更换 / 绑定邮箱 / 换绑”入口与表单；`/userinfo` 补 `email_verified`、`is_active` 并返回真实 `updated_at`；API 网关补两条换邮箱路由；测试覆盖 provider 单测与集成、lite 单测与端到端
- 运维：API 网关补齐 qtcloud-auth 三条路由（`POST /qtcloud-auth/oauth/email/send`、`/oauth/email/verify`、`/oauth/phone/bind`），此前网关未声明而返回 `I404NF`；路由声明同步到 quanttide-platform 的 `scripts/api-gateway/deploy.sh`
- 修复：provider 发码失败（短信 / 邮件发送器报错）不再保留验证码记录——原先先落库再发送，发送失败也占掉 60 秒重发间隔与当日配额，用户重试只看到限流（`src/provider`）
- provider 邮箱验证接入阿里云邮件推送（DirectMail）：`EMAIL_DRIVER=aliyun` 启用，Terraform 变量与 FC 注入、CI 注入（复用 org AK）同步接线（provider 0.1.2-alpha.2）；CI 固定 `TF_VAR_registration_disabled=true` 保持生产注册开关。生产收敛：发信子域 `notify.quanttide.com`（二级域名，与主域飞书邮箱隔离），5 条 DNS 记录（SPF/DKIM/MX/CNAME/DMARC）已添加并验证通过，发信地址 `noreply@notify.quanttide.com` 已创建，FC `EMAIL_ACCOUNT_NAME` 与 Terraform 默认值同步更新，实测发信成功
- 运维：FC 运行日志投递 SLS（`logs.tf`）——SLS 项目 `qtcloud-auth-prod` 与 logstore `fc-logs`，FC 角色配 `log:PostLogStoreLogs` 最小权限，`fc.tf` 挂 `log_config`
- 运维：生产接入阿里云短信——资质「量潮科技企业资质」（PASS，ID 3108490）、签名「[短信签名已脱敏]」（PASS）、验证码模板 `[模板 ID 已脱敏]`；Terraform 新增 `SMS_SIGN_NAME` / `SMS_TEMPLATE_CODE` / `SMS_ACCESS_KEY_ID` / `SMS_ACCESS_KEY_SECRET` 变量并注入 FC，CI 复用 org 的 `ALIYUN_ACCESS_KEY_ID/SECRET`，生产 `SMS_DRIVER=aliyun`。签名曾改为[已驳回签名已脱敏]，因简称省略主体信息被驳回（`AUDIT_STATE_NOT_PASS`），生产发送回执 `isv.SMS_SIGNATURE_ILLEGAL`，已恢复为审核通过的「[短信签名已脱敏]」
- provider 注册与登录安全加固（决策记录在 `docs/dev-guide/` 五篇决策主题）：`REGISTRATION_DISABLED` 关闭免验证注册旁门、密码登录失败锁定（5 次/15 分钟）、验证码日配额（手机号 10 条/天、IP 50 条/天）、新增 `POST /oauth/phone/bind` 绑定手机（存量账号补验通路，LoginOnly）
- 文档：`docs/dev-guide/` 按决策主题重写——人机边界、建号与注册、登录与令牌、验证码、存量账号治理五篇决策文档加本地开发与部署两篇操作手册；Terraform 文档密钥与短信驱动描述修正
- lite 0.1.2-beta.1 界面重写与手机号绑定（见 `src/lite/CHANGELOG.md`）

- provider 部署配置移除 `ADMIN_TOKEN` 注入：qtcloud-auth 运维端点不再接受共享口令，只认管理员账号 JWT

- provider：种子管理员只在系统内没有任何管理员时初始化；已有个人管理员后不再重建 `admin` 初始化账号

- 协议合规 Phase 1：provider 错误处理对齐 RFC 6749 / 6750——token 端点错误一律 400（仅 `invalid_client` 保留 401），受保护资源 401 补 `WWW-Authenticate` 响应头；`sms_code` 标注为私有扩展授权类型

- 修复：provider 密码/短信登录的 access_token 实际有效期 2 小时，与文档声明的 7 天不符——令牌配置只挂了授权码流程，补挂 `SetPasswordTokenCfg`（access 7 天 / refresh 30 天），测试锁定精确值
- 文档：`docs/user-guide/provider.md` 重写为面向接入方的 API 使用指南（服务契约 → 认证流程 → 异常语义 → 集成参考），补冷启动 502/503/504 重试策略、刷新轮换、429 频控与令牌生命周期

- 功能：邮箱验证（`POST /oauth/email/send`、`POST /oauth/email/verify`，只认登录态、收件地址取自账号自己的记录），验证通过置 `email_verified` 并推进 `updated_at`；换邮箱自动作废旧验证；验证码发送器默认打日志，可替换
- 用户模型补三字段：`email_verified`、`is_active`、`updated_at`。停用账号即拒绝登录与已签出令牌（`account_disabled`），改邮箱作废旧验证，改口令/资料/角色/换邮箱/补手机验证统一推进 `updated_at`；列默认 `is_active=true`，AutoMigrate 加列时存量行自动补为可用
- 文档：删除仓库级 `ROADMAP.md`（内容与代码脱节：仍写 BuntDB 内存存储、P2 持久化 0%）；`README.md`、`manifests/terraform/README.md`、`docs/dev-guide/auth.md` 中引用它的一并清理，风险表的「ROADMAP P3.x」改为直接写风险与措施
- 安全：provider 新增登录态专用门，长期令牌（PAT）不能再铸新令牌、不能批准设备授权（`POST /tokens`、`POST /oauth/device/approve` 改为只认登录态，401 `login_required`）；读端点口径不变（`provider/v0.1.1-alpha.4`）
- 文档：路线图从 `docs/dev-guide/` 移到各 scope 根——仓库级 `ROADMAP.md`、`src/provider/ROADMAP.md`；`docs/dev-guide/` 只放开发运维指南，不再放路线图。`src/provider/ROADMAP.md` 补两条合规偏差（RFC 9068 访问令牌 profile、`/userinfo` 写语义）与 Phase 7 / Phase 8。

- 发布：`apps/qtcloud-auth` 三个 scope 同步发 0.1.0 正式版——`provider/v0.1.0`（代码同 rc.2，变更见 `src/provider/CHANGELOG.md`）、`lite/v0.1.0`（站点同 beta.5，变更见 `src/lite/CHANGELOG.md`）、`studio/v0.1.0`（变更见 `src/studio/CHANGELOG.md`）

- 功能：provider 向 EventBridge 自定义总线发身份事实事件（`auth:user.created` / `updated` / `password_changed` / `deleted`），六条写路径埋点；载荷只带 `sub`/`event_id`/`occurred_at`，发布失败只记日志不阻塞；terraform 新增总线 + FC 角色 `PutEvents` 最小权限 + FC 环境变量（`EVENTS_BUS` 留空即关闭；`provider/v0.1.0-rc.1`）
- 变更：lite 登录接入收进 toolkit——改用 npm 包 `quanttide-auth`（`0.1.0-alpha.1`）的 `AuthClient`，删除手写 authService/accountApi（约 150 行）；唤醒重试由包内提供，行为不变（`lite/v0.1.0-beta.1`）
- 修复：studio 登录遇网关 5xx（RDS 冷启动）自动重试，不再当登录失败（`studio/v0.1.0-alpha.3`）
- 功能：运维端点新增 `PUT /admin/users/{login}/email`（改邮箱，邮箱作为登录凭证随之切换；`provider/v0.1.0-beta.3`）
- 功能：运维端点新增 `PUT /admin/users/{login}/username`（改用户名，ID 与手机号/邮箱登录凭证不变），补 `GET /admin/users` 的配套账号维护能力（`provider/v0.1.0-beta.2`）
- 修复：studio 站点标题 / PWA 名称从 `flutter create` 模板默认值改为「量潮身份云管理后台」（`studio/v0.1.0-alpha.2`）
- 部署：`src/studio` 上站 `studio.auth.cloud.quanttide.com`（`deploy-studio.yml` + `manifests/terraform/studio.tf`：私有 OSS 桶 `qtcloud-auth-studio` + CDN 私有回源 + 根路径改写 + 强制 HTTPS + DNS CNAME；acme.sh 单域名证书），首个 tag `studio/v0.1.0-alpha.1`
- 功能：新增 `GET /admin/users` 运维端点（列出全部账号，剔除口令散列；`provider/v0.1.0-beta.1`）；`src/studio` 增加「系统账号」页（管理员登录 → 账号列表，含角色与创建时间；`studio/v0.1.0-alpha.1`）
- 修复：lite 登录遇 502/503/504（RDS 冷启动）自动重试，不再当登录失败（`lite/v0.1.0-alpha.2`）
- 部署：`src/lite` 上站 `lite.auth.cloud.quanttide.com`（`deploy-lite.yml` + `manifests/terraform/lite.tf`：私有 OSS 桶 `qtcloud-auth-lite` + CDN 私有回源 + 根路径改写 + 强制 HTTPS + DNS CNAME；acme.sh 单域名证书；首个 tag `lite/v0.1.0-alpha.1`）
- 重构 `src/lite/`：改用 React + Vite + TypeScript（lite 家族惯例），下线 Flutter 客户端；页面自 qtaccount 账号侧迁入（登录 / 账号信息 / 修改密码；`lite/v0.1.0-alpha.1`）
- 新增 `src/lite/`：用户端自服务客户端（Flutter）骨架，定位用户管理自己的账号信息（自 qtaccount 迁入账号侧）
- 新增 `src/studio/`：管理后台客户端（Flutter）骨架，定位为企业管理账号信息的后台系统
- 功能：`GET /userinfo` 返回 `role` 字段；新增 CORS 中间件（浏览器 Web 客户端所需；`provider/v0.1.0-beta.1`）
- 功能：运维端点支持管理员账号鉴权（JWT + 角色 `admin` 权限），新增 `PUT /admin/users/{login}/role` 授予/撤销角色；共享 `ADMIN_TOKEN` 保留为兼容路径（`provider/v0.1.0-beta.1`）
- 文档：API 参考迁至 `docs/api-references/provider.md` 并按《量潮科技文档格式章程》重写（表格改段落与列表，标题收敛至三级）
- 文档：新增端点 `/oauth/register`、`POST /userinfo`、`/oauth/password/change`，修正 userinfo 响应字段与令牌有效期
- 规划：重写 `src/provider/ROADMAP.md` 为协议合规升级规划（严格对齐 RFC 6749 / 6750 与 OIDC Core）

## 0.0.1 (2026-07-11)

- 初始化认证服务仓库：集成 pytest 测试套件（11 项全部通过）
- 文档：用户指南、开发运维指南、API 参考
