# Changelog

## [0.1.5-alpha.4] - 2027-01-02

- 新增功能开关 `FEATURE_SMS` / `FEATURE_EMAIL`（Terraform 变量 `feature_sms` / `feature_email`）：置 `false` 时强制回落 console 发送器，不发真实短信与邮件；预发布（staging）关闭，正式默认开启
- 预发布关闭真实短信/邮件的同时放开免验证注册旁门（`REGISTRATION_DISABLED=false`），减少验证码阻碍

## [0.1.5-alpha.3] - 2027-01-02

- 预发布环境与 Release 触发：新增 staging 部署目标（域名 `quanttidetech.com`、issuer `https://api.quanttidetech.com/qtcloud-auth`、独立数据库与独立密钥），GitHub Release pre-release 走 Environment `staging`、正式 release 走 `production`
- Terraform 域名参数化：`base_domain` 变量（默认 `quanttide.com`，prod 行为不变）与 staging 独立 state key `qtcloud-auth/staging.tfstate`

## [0.1.4-beta.2] - 2027-01-02

- 预发布环境：新增 staging 部署目标（独立域名 `quanttidetech.com`、独立 issuer `https://api.quanttidetech.com/qtcloud-auth`、独立数据库与独立密钥），GitHub Release pre-release 走 Environment `staging`、正式 release 走 `production`
- 部署触发改为 GitHub Release（`release: [published]`，按 `provider/` 等 tag 前缀过滤），版本从 release tag 推导
- Terraform 域名参数化：新增 `base_domain` 变量（默认 `quanttide.com`，prod 行为不变）与 staging 独立 state key `qtcloud-auth/staging.tfstate`

## [0.1.5-alpha.2] - 2026-12-19

- 管理端点鉴权支持管理员长期访问令牌（PAT）：`/admin/clients` 等 `/admin/*` 在管理员用户 JWT 与 `X-Admin-Token` 之外，接受「启用且具备 admin 权限」的用户 PAT；普通用户 PAT、已撤销/过期 PAT 与服务 JWT 仍 fail-closed 拒绝
- 补齐管理员 PAT 访问、普通用户 PAT 拒绝、已撤销 PAT 拒绝的单元测试；管理面客户端（CLI / Studio）现在可用本地管理员登录态自助登记、停用、轮换服务账号

## [0.1.5-alpha.1] - 2026-12-19

- 新增服务账号与 `grant_type=client_credentials`：机密客户端可登记 `grant_types: ["client_credentials"]`、服务 scope（如 `pay:provider`）与 `audiences`（如 `qtcloud-pay`），`POST /oauth/token` 签发 15 分钟 RS256 服务 access_token（无 `refresh_token`）；claims 含 `iss` / `sub`（client_id） / `aud` / `scope` / `iat` / `exp`，header 带 `kid`，可由 `/jwks` 验签；凭据错误 401 `invalid_client`、未授权 grant 400 `unauthorized_client`、scope 400 `invalid_scope`、audience 400 `invalid_target`
- 客户端管理端点补齐：`PATCH /admin/clients/{id}` 停用/启用客户端、`POST /admin/clients/{id}/rotate-secret` 轮换 secret（明文只返回一次）；客户端登记支持 `audiences` 与 `grant_types`，`client_credentials` 无需 `redirect_uris` 但必须登记 audience
- 发现文档 `grant_types_supported` 增加 `client_credentials`；同步 API 参考、开发指南与 ROADMAP

## [0.1.4-beta.1] - 2026-12-18

- 将 `0.1.4-alpha.1` 提升为 `0.1.4-beta.1`：标准 OIDC SSO 能力（授权码 + PKCE、`id_token`、发现文档、JWKS、客户端登记与 `/userinfo` 标准 claims）纳入 beta 基线

## [0.1.4-alpha.1] - 2026-12-18

- 新增标准 SSO/OIDC 能力：`GET/POST /oauth/authorize` 授权码登录（内置登录页 + `qtcloud_sso` 会话 Cookie）、`grant_type=authorization_code` + PKCE（公共客户端强制 S256）、`id_token`（RS256，`kid` 对应 JWKS）、`GET /.well-known/openid-configuration`、`GET /jwks`（兼容 `/keys`）；`/userinfo` 补充 `preferred_username` / `name` / `phone_number` / `phone_number_verified` 标准 claims
- 新增客户端登记管理端点 `POST /admin/clients`、`GET /admin/clients`、`DELETE /admin/clients/{id}`：`client_secret` 明文只返回一次、库里只存哈希，重定向地址精确匹配校验
- 新增环境变量 `OIDC_ISSUER`（Terraform 变量 `oidc_issuer`，默认 `https://api.quanttide.com/qtcloud-auth`），用于发现文档、id_token `iss` 与授权端点 URL；配套 Gitea 接入文档 `docs/dev-guide/provider/oidc.md`

## [0.1.3] - 2026-12-17

- 0.1.3 正式版，代码与 `0.1.3-rc.1` 一致，无新增变更。自 `0.1.2` 起累积的能力自本版起按正式版维护：手机号验证码注册端点 `POST /oauth/sms/register`（验证码门建号并写入密码，不受 `REGISTRATION_DISABLED` 影响）；`go test ./...` 全绿

## [0.1.3-rc.1] - 2026-12-17

- 新增手机号验证码注册端点 `POST /oauth/sms/register`：请求体 `{phone, code, password}`，验证码校验通过后以手机号为用户名建号并写入密码（`phone_verified=true`），成功即签发令牌；验证码无效 400 `invalid_grant`、手机号已注册 409 `phone_taken`、密码少于 6 位或参数非法 400 `invalid_request`；验证码先验证后查重；不受 `REGISTRATION_DISABLED` 影响（验证码门正门）。配套单测 6 例；lite 注册页接上设置密码

## [0.1.2] - 2026-12-16

- 0.1.2 正式版，代码与 `0.1.2-rc.4` 一致，无新增变更。自 `0.1.1` 起累积的能力自本版起按正式版维护：注册与登录安全加固（注册开关、密码失败锁定、验证码日配额、绑定手机）、自服务换邮箱、`/userinfo` 字段与更新时间修正、验证码发送失败清理、邮箱验证接入阿里云邮件推送 DirectMail、短信接入阿里云。`go test ./...`、OAuth 集成测试 24/24、lite 系统测试 14/14 全绿
- 已知限制：生产短信签名运营商实名报备未完成期间，短信验证码可能被运营商退回 `PORT_NOT_REGISTERED`；邮件验证码与登录链路不受影响

## [0.1.2-rc.4] - 2026-12-16

- 文档：短信签名配置改为由部署环境注入（代码注释、Terraform、README、开发者文档），仓库不保存签名名与模板 ID；开发者文档新增《短信送达与签名报备》，记录签名命名规则、运营商实名报备周期与送达排查步骤

## [0.1.2-rc.3] - 2026-12-16

- 新增换邮箱：`POST /oauth/email/change` 向新邮箱发验证码、`POST /oauth/email/change/verify` 校验后切换邮箱并置 `email_verified=true`，旧邮箱立即失效、新邮箱可登录；两个端点只认登录态（LoginOnly，长期令牌 401 `login_required`），邮箱被占用 409 `email_taken`、与当前邮箱相同 400、同目标邮箱 60 秒限流，发送失败清理验证码记录。手机号换绑继续走既有 `POST /oauth/phone/bind`
- 修复：`GET /userinfo` 返回 `email_verified` 与 `is_active`，`updated_at` 改为真实更新时间（此前缺字段导致客户端邮箱验证后状态不刷新）

## [0.1.2-rc.2] - 2026-12-16

- 修复：验证码发送失败不再留下记录——短信 / 邮件发送器报错时删除已落库的验证码（`internal/api/sms.go`、`internal/api/email.go`），不再占用 60 秒重发间隔与当日配额，用户可直接重试；补发送失败路径单测
- 运维更正：生产短信签名恢复为审核通过的企业简称签名——省略地域信息的简称审核未通过，生产发送回执 `isv.SMS_SIGNATURE_ILLEGAL`；Terraform `sms_sign_name` 与 README 同步，实测发送成功

## [0.1.2-rc.1] - 2026-12-16

- 0.1.2 首个 rc，阶段晋级（beta → rc），代码与 `0.1.2-beta.2` 一致，无新增变更。功能冻结，只修 bug。生产验证：短信回执成功（签名与模板经环境变量注入）；邮件发信成功（`noreply@notify.quanttide.com`，DirectMail `250 Send Mail OK`）；FC 运行日志投递 SLS（`qtcloud-auth-prod/fc-logs`）；`go test ./...` 全绿、lite 验证码旅程端到端 2/2 通过

## [0.1.2-beta.2] - 2026-12-16

- 0.1.2 第二个 beta，代码与 `0.1.2-beta.1` 一致，无新增变更。本版携带生产短信签名修正：签名改为不带地域的简称——实测回执 `PORT_NOT_REGISTERED`（该签名与模板未按名报备），改后实测回执成功；Terraform `sms_sign_name` 与 README 同步，随本版 CI apply 生效
- 随本版附带 lite 验证码旅程端到端测试（`tests/test_lite_system.py` + `scripts/run-lite-system-tests.sh`，真实浏览器 + 真实 lite + 真实 provider，SMS 与手机侧以 `SMS_TEST_CODE` 模拟）与用户指南验证码登录（`docs/user-guide/sms-login.md`，含时序图）

## [0.1.2-beta.1] - 2026-12-16

- 0.1.2 首个 beta，阶段晋级（alpha → beta），代码与 `0.1.2-alpha.2` 一致，无新增变更。自 `0.1.1` 起累积的能力自本版起按 beta 维护：注册与登录安全加固（注册开关 `REGISTRATION_DISABLED`、密码失败锁定、验证码日配额、绑定手机 `POST /oauth/phone/bind`）、邮箱验证接入阿里云邮件推送 DirectMail。发布验证：`go test ./...` 全绿；OAuth 集成测试 14/14（真实 provider 二进制 + 真实 HTTP，独立测试库）；Studio 系统测试 7/7（真实浏览器 + 真实 Studio Web + 真实 provider）；生产网关 `/qtcloud-auth/healthz` 200（Deploy Provider CI ✓）

## [0.1.2-alpha.2] - 2026-12-16

- 邮箱验证接入真实发信：`EMAIL_DRIVER=aliyun` 时走阿里云邮件推送（DirectMail `SingleSendMail`，`internal/api/email_aliyun.go`），`EMAIL_ACCOUNT_NAME` / `EMAIL_FROM_ALIAS` / `EMAIL_ACCESS_KEY_ID` / `EMAIL_ACCESS_KEY_SECRET` 四项环境变量；默认仍为 `console`（打日志）。Terraform 新增对应变量并注入 FC，CI 复用 org 的 `ALIYUN_ACCESS_KEY_ID/SECRET` 并固定 `TF_VAR_registration_disabled=true`（防 CI apply 重开注册旁门）

## [0.1.2-alpha.1] - 2026-12-16

- 注册与登录安全加固（决策与实现对应 `docs/dev-guide/` 五篇决策主题）：免验证注册旁门可关闭——新增环境开关 `REGISTRATION_DISABLED`（Terraform `var.registration_disabled` 同步注入），开启后 `/oauth/register` 返回 403 `access_denied`，建号统一走验证码首登（`sms_code` 授权类型不受影响）。密码登录失败锁定——同一账号连续 5 次密码错误锁定 15 分钟（`internal/api/lockout.go`，新集合 `auth/login_locks`），按用户 ID 记账、用户名/邮箱/手机号任一形式登录失败都计到同一处，锁定期内不做 Argon2id 校验且对外仍返回 `invalid_grant`，成功登录即清账、到期后从 1 重新计数。验证码日配额——同一手机号每天 10 条、同一来源 IP（`X-Forwarded-For` 首跳，验证码记录新增 `ip` 列）每天 50 条，超限 429 `rate_limit`，与既有 60s 重发间隔叠加。绑定手机号——新增 `POST /oauth/phone/bind`（LoginOnly，长期令牌 401 `login_required`），存量未验证手机账号的补验通路：验证码校验（一次性、5 分钟 TTL）通过后写 `phone` 并置 `phone_verified`，发 `Updated` 事件；手机号被其他账号占用 409 `phone_taken`。配套单元测试覆盖开关、日配额、锁定、绑定全部分支

## [0.1.1] - 2026-12-16

- 0.1.1 正式版，代码与 `0.1.1-rc.1` 一致，无新增变更。自 `0.1.0` 起累积的能力自本版起按正式版维护：协议合规 Phase 1（RFC 6749 / 6750 错误处理）、令牌有效期修复、邮箱验证、账号状态、设备授权、长期令牌登录态专用门、`/healthz` 统一、部署移除 `ADMIN_TOKEN` 与种子管理员收口。

## [0.1.1-rc.1] - 2026-12-16

- 集成测试密码错误断言对齐 Phase 1：`/oauth/token` 返回 400 `invalid_grant`（原测试仍按 401 断言，套件此前为红）

## [0.1.1-beta.4] - 2026-12-16

- 部署配置移除 `ADMIN_TOKEN` 注入（FC 环境变量与 Terraform 变量一并删除）：运维端点只保留管理员 JWT 鉴权，`X-Admin-Token` 共享口令通道关闭；代码中的兼容路径保留，未配置时返回 403

## [0.1.1-beta.3] - 2026-12-16

- 种子管理员改为只在系统内没有任何 `admin` 角色账号时创建：已有个人管理员后不再自动重建或补挂 `admin`，删除初始化账号后冷启动不会复活；空库仍可用 `ADMIN_PASSWORD` 初始化首个管理员

## [0.1.1-beta.2] - 2026-12-15

- 协议合规 Phase 1：错误处理对齐 RFC 6749 / 6750。token 端点错误一律 400（`invalid_grant` / `unsupported_grant_type` 等），仅 `invalid_client` 保留 401；受保护资源 401 补 `WWW-Authenticate` 响应头（无凭证 `Bearer`，令牌无效 `Bearer error="invalid_token"`）；`sms_code` 文档标注为私有扩展授权类型。

## [0.1.1-beta.1] - 2026-12-15

- 修复：密码/短信/注册签发的 access_token 实际只有 2 小时——`SetupOAuth` 只挂了 `SetAuthorizeCodeTokenCfg`（授权码流程），而这三条路径都以 `PasswordCredentials` 授权类型签发，落回 go-oauth2 库默认值。补挂 `SetPasswordTokenCfg`，恢复既定口径：access 7 天、refresh 30 天（`expires_in=604800`）。API 参考文档此前已按 7 天/30 天书写，本次为代码向文档对齐。测试断言改为精确锁定 7 天。
- 文档：`docs/user-guide/provider.md` 重写为面向接入方的 API 使用指南（服务契约 → 认证流程 → 异常语义 → 集成参考）；补 502/503/504 冷启动唤醒语义与重试策略、刷新轮换要求、429 频控、令牌生命周期表；写明 `client_id`/`client_secret` 当前不校验的现状。

## 0.1.1-alpha.8 - 2026-12-14

- 新增 `GET /healthz` 存活检查（免鉴权），探活口径全树统一为 `/healthz`。

## 0.1.1-alpha.7

- 运维端点 `GET /admin/users` 的账号视图补 `email_verified`、`is_active`、`updated_at`，管理后台据此显示状态。


## 0.1.1-alpha.6

- 邮箱验证：`POST /oauth/email/send` 给当前账号的邮箱发验证码，`POST /oauth/email/verify` 验码。两个端点都只认登录态，收件地址取自账号自己的记录——调用方不能指定收件人，否则谁都能让服务给别人发码。
- 验证通过置 `email_verified=true` 并推进 `updated_at`；换邮箱自动把 `email_verified` 置回 `false`。发码与短信同口径限流（同址 60 秒一次，5 分钟过期），验码成功即标记已用。
- `VerificationCode` 增 `email` 列，短信码该列为空，两类码共用一张表。

## 0.1.1-alpha.5

- 用户模型补三字段：`email_verified`、`is_active`、`updated_at`。新列默认 `is_active=true`，AutoMigrate 加列时存量行自动补为可用，不必另写回填。
- 停用账号即时生效：密码登录对外仍是 `invalid_grant`（不透露停用状态），验证码登录与已签出的令牌（JWT 与 PAT 两条路径）一律 401 `account_disabled`；中间件在解析出 `sub` 后回查一次账号，这是唯一卡点。
- 换邮箱把 `email_verified` 置回 `false`；改口令、改资料、改角色、改用户名、换邮箱、补手机验证统一推进 `updated_at`，建号时 `updated_at` 与 `created_at` 同值。

## 0.1.1-alpha.4

- 安全：长期令牌（PAT）不能再铸新令牌、不能再批准设备授权。新增登录态专用门 `LoginOnlyMiddleware`（claims 带 `scope: pat` 一律 401 `login_required`），挂在 `POST /tokens` 与 `POST /oauth/device/approve` 上——此前一个 `qtpat_` 令牌既能给自己续一条新 PAT，也能批准设备码换回整套登录态。读端点（`/userinfo`、`GET /tokens`、`DELETE /tokens/{id}`）口径不变。

## 0.1.1-alpha.3

- 修：设备授权写库失败。`auth/device_codes` 没进 AutoMigrate，建表缺失导致 `cannot store device code`。
- lite 的 CDN 改写从「只兜根路径」改成「无扩展名路径都回 index.html」，`/activate`、`/tokens` 这类深链不再 404。

## 0.1.1-alpha.2

- 设备授权的确认页地址接上线上 lite（`DEVICE_ACTIVATE_URL`），设备授权自本版起可用。

## 0.1.1-alpha.1

- 设备授权（RFC 8628）：`POST /oauth/device_authorization` 领 `device_code` 与 `user_code`；`/oauth/token` 增 `grant_type=urn:ietf:params:oauth:grant-type:device_code`，按 `authorization_pending` / `slow_down` 口径轮询；`POST /oauth/device/approve` 由已登录的人在浏览器确认（也可拒绝）。
- 命令行走这条流程取令牌，不再需要把口令交给工具；`DEVICE_ACTIVATE_URL` 未配置时设备授权返回 503。

## 0.1.0 (2026-12-09)

首个正式版，代码与 `0.1.0-rc.2` 一致，无新增变更。此前 alpha / beta / rc 各版累积的能力自本版起按正式版维护：OAuth 2.0 登录与令牌签发、长期访问令牌（PAT）、`/admin/*` 运维端点、EventBridge 身份事实事件。

## 0.1.0-rc.2 (2026-12-09)

- 修复：事件发布致线上写路径全挂（注册/改昵称/改密/管理端操作 502，数据已写但响应断连）——`openapi.NewClient` 不会自动配凭证，`Credential` 为 nil 时 `CallApi` 签名处空指针；`NewBridge` 改显式创建凭证
- 修复：PutEvents 请求形态对齐官方 CLI 插件 dry-run——数据面 endpoint 是 `eventbridge-console.<region>.aliyuncs.com`（非普通 endpoint）、RPC 风格；响应为 `{Success, Code, Data}` 包装，`checkEntries` 按实际形态判定
- 防御：`Emitter.Emit` 吞 panic——事件发布是尽力而为，SDK 内部崩溃不再拖垮写路径（新增回归测试）

## 0.1.0-rc.1 (2026-12-09)

- 新增事件总线：六条写路径（注册、验证码首登建号、改昵称、改密、管理端删号/改角色/改用户名/改邮箱）在写库成功后向阿里云 EventBridge 自定义总线发一条事实事件，四种类型 `auth:user.created` / `auth:user.updated` / `auth:user.password_changed` / `auth:user.deleted`
- 事件载荷只带 `sub` / `event_id` / `occurred_at`，不带昵称/邮箱/手机与口令；下游要详情回查 `/userinfo`，因此给载荷加字段不会破坏订阅方
- 发布失败只记日志、不回滚、不阻塞：事实以数据库为准，事件丢了由消费方的回查与缓存 TTL 兜底（不做 outbox）
- 未配 `EVENTS_BUS` 时不发事件（本地开发与测试不需要总线）

## 0.1.0-beta.5 (2026-12-08)

- 令牌校验失败分三种错误码：`invalid_token`（不存在/格式不对）、`token_revoked`（已撤销）、`token_expired`（已过期），HTTP 一律 401——调用方据此给不同提示，不必再靠猜
- `hash` 列建唯一索引，校验改为按哈希直查单条（`Store.FindPersonalToken`），不再每请求拉全表；存储未实现直查时退回列表扫描（测试替身走这条）
- `expires_in_days` 加上限 3650 天：不传或 0 仍表示不过期，超过上限返回 400（`time.AddDate` 会接受天文数字，掩盖单位写错）
- README 补令牌有效期与错误码口径

## 0.1.0-beta.4 (2026-12-08)

- 新增长期访问令牌（PAT）：`POST /tokens` 创建（明文只返回一次，库里只存 sha256 哈希与前缀）、`GET /tokens` 列出本人令牌（不含明文与哈希）、`DELETE /tokens/{id}` 撤销（即时生效、幂等、不区分不存在与非本人）
- `AuthMiddleware` 同时接受登录态 JWT 与 `qtpat_` 前缀的长期令牌：后者查库校验并注入 `{"sub": <user_id>, "scope": "pat"}`，连接器/Agent 只调 `/userinfo` 即可
- 用途：连接器市场公开上线要求鉴权，provider 自身九条路由无鉴权、且 `run_blueprint` 会在服务端执行 bash/python——鉴权落在这层，作业归属由令牌账号决定

## 0.1.0-beta.3 (2026-12-08)

- 新增 `PUT /admin/users/{login}/email`：运维端点改邮箱（格式校验、唯一性查重、空值清空），邮箱作为登录凭证随之切换

## 0.1.0-beta.2 (2026-12-08)

- 新增 `PUT /admin/users/{login}/username`：运维端点改用户名（3–64 字符、唯一性查重、用户 ID 与手机号/邮箱等登录凭证不变）

## 0.1.0-beta.1 (2026-12-08)

- 新增 `GET /admin/users`：列出全部账号（剔除口令散列），供管理后台展示系统账号

## 0.1.0-alpha.17 (2026-08-15)

- 新增 `POST /userinfo`：更新当前用户昵称（账号中心编辑昵称所需；仅允许昵称字段，用户名/邮箱/手机号为登录凭证本期锁定；路由用 POST 而非 PATCH，传统版 API 网关不支持 PATCH 方法）

## 0.1.0-alpha.8 (2026-08-04)

- 安全加固：注入真实 `JWT_SECRET` / `ADMIN_PASSWORD`（替换默认值 quanttide-auth-secret / 123456）；部署后需删除旧 admin 记录并由实例冷启动重建（见 docs）

## 0.1.0-alpha.7 (2026-08-04)

- 修复 Ensure RDS 步骤成功路径误报失败：`[ x ] && { exit 1; }` 作为脚本最后一条命令时，条件为假返回 1 即脚本以 1 退出（与 set -e 无关）——改为 if 语句

## 0.1.0-alpha.6 (2026-08-04)

- 修复 Ensure RDS 步骤：`terraform state pull` 中 data source 类型为 `terraform_remote_state`（无 `data.` 前缀），outputs 嵌套在 `.outputs.value` 下——实例 ID 提取修正

## 0.1.0-alpha.5 (2026-08-04)

- CI：保留共享 RDS Serverless AutoPause（省钱）；deploy job 新增「Ensure RDS Instance Running」步骤（terraform 前幂等启动实例并轮询，最多 3 分钟）
- 注：GitHub Actions rerun 使用原 run 的 workflow 快照，workflow 变更后需发新 tag 生效

## 0.1.0-alpha.4 (2026-08-04)

- 修复 FC 无法拉取镜像：关闭 buildx provenance/sbom attestation（其 manifest 平台为 unknown/unknown，FC 镜像优化器拒绝，报 `ImageOptimizingFailed`）

## 0.1.0-alpha.3 (2026-08-04)

- CI 修复：ACR 地址改走 secret（`ALIYUN_ACR_REGISTRY`），实例专属域名不再写入代码；移除 CI 内 ACR 建仓步骤（RAM 用户无 ACR 权限，aliyun CLI cr API 漂移），仓库由主账号一次性创建（PUBLIC）
- 镜像地址敏感化：`image` 变量不再有默认值，由 CI 注入或 tfvars 提供

## 0.1.0-alpha.2 (2026-08-04)

- 项目结构对齐 Go 社区惯例：入口迁至 `cmd/server`，`api` / `model` 迁入 `internal/`
- Dockerfile：多阶段构建（alpine + musl/CGO），非 root 运行

## 0.1.0-alpha.1 (2026-08-04)

- 存储后端迁移：BuntDB → GORM（开发 SQLite / 生产 PostgreSQL），`DB_DRIVER` / `DATABASE_URL` / `DB_SQLITE_DSN` 环境变量替代 `DB_PATH`
- 密码哈希升级：SHA256 → bcrypt（DefaultCost）
- 短信发送器可配置：新增 `SMS_DRIVER` 环境变量
- 验证码与发送频率限制迁移到共享存储（FC 多实例可用）
- OAuth 令牌存储：GORM 实现 `oauth2.TokenStore`，refresh_token 跨实例可用、刷新轮换作废旧令牌

## 0.0.1 (2026-07-11)

- 初始化 provider 模块：OAuth 2.0 认证提供者
- 支持密码登录、短信验证码登录（含自动注册）、令牌刷新
- 支持 JWT (HS256) 签发与验证
- 支持 AuthMiddleware 中间件
