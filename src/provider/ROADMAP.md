# provider 协议合规升级规划

目标：`src/provider` 严格遵循 OAuth 2.0（RFC 6749 / 6750）并成为完整的 OpenID Connect 提供方（OIDC Core 1.0）。当前实现是一个带私有扩展的 OAuth 2.0 子集，存在若干与规范的偏差；本规划逐项消除偏差，再补齐 OIDC 能力。

## 版本分档

分档原则：**v0.1.x 是收敛周期（beta → rc → 正式），只做不改契约的修复；所有需要调用方配合改造的变更全部打包进 v0.2.0，只协调一次。**

### v0.1.x — 收敛周期，只修不改

| Phase | 内容 | 理由 |
|---|---|---|
| 1 | 错误处理对齐 RFC 6749 / 6750 | **已完成**，纯修复，成功路径契约不变，测试可锁；是后续所有阶段的错误码地基 |
| 6-1 | refresh token 轮换 | **已完成**（`0.1.0-alpha.1`，见下） |

唯一注意点：401 → 400 会让按状态码分支的客户端提示文案变化，合并时回归一遍 lite / studio 的登录失败提示——文案级影响，非功能中断。

例外：`0.1.4-alpha.1` 提前交付了 Phase 5 与 Phase 4 的兼容部分（授权码 + PKCE、`id_token`、发现文档与 JWKS、客户端登记）——均为新增端点/字段，既有 `password` / `sms_code` / `refresh_token` 契约与 `/userinfo` 旧字段保留，不破坏调用方；Phase 4 的 scope 过滤与缺省收紧仍随 v0.2.0。

`0.1.5`（patch，已交付 `provider/v0.1.5-alpha.1`；后续客户端适配继续沿本版本 alpha 发布，不升 `0.1.6`）新增服务账号与 `client_credentials` 授权，供 qtcloud-pay / qtclass 等服务接入方替代静态共享凭据；复用现有 RS256 密钥、`/jwks` 与机密客户端登记模型，仅新增授权类型与服务 token 声明，不改变既有登录、刷新、OIDC 与 `/userinfo` 契约。alpha 续版补服务账号管理客户端适配（见 Phase 10）。

### v0.2.0 — 破坏性变更与 OIDC 能力，一次性协调发版

| Phase | 内容 | 理由 |
|---|---|---|
| 2 | 强制 `client_id` | 破坏性：现有第一方客户端（lite / studio / toolkit）无一发送 `client_id`，一刀切会打断全部登录；须先改客户端再收紧服务端 |
| 3 | OIDC claims 对齐 | 破坏性：lite 账号页读 `phone` / `phone_verified` |
| 4 | scope 与 id_token 签发（兼容部分已在 `0.1.4-alpha.1` 提前交付：`id_token` 签发；scope 过滤与缺省收紧待做） | 隐性破坏（缺省 scope 改变 userinfo 返回，见下）+ 依赖 Phase 3 的标准 claims 命名 |
| 5 | authorization code 流程与发现端点（**已在 `0.1.4-alpha.1` 提前交付**） | code 流换回 `id_token`，依赖 Phase 4；单独先发会产出「发现文档已声明、id_token 却没有」的半套 OIDC 中间态 |
| 7 | 访问令牌 profile 对齐（RFC 9068） | 依赖 Phase 5 的 JWKS；资源服务器需配合切换验签方式 |
| 8 | `/userinfo` 回归只读 | 破坏性：lite 改昵称走 `POST /userinfo`，需兼容窗口 |

依赖链：Phase 3 → 4 → 5 → 7，Phase 3 定在 v0.2.0，整条链随之落 v0.2.0（Phase 5 已提前至 `0.1.4-alpha.1` 交付）。

Phase 6 剩余两项（revoke / introspect）非破坏但属新功能，自定 P2 优先级最低，随 v0.2.0 一并交付；例外：若资源服务器「拿终端用户 token 打 `/userinfo` 猜有效性」已在生产造成实际问题，introspect 可提前。

v0.2.0 按版本规则走 alpha → beta → rc 预发布。

## 偏差清单

对照代码（`internal/api/oauth.go`、`response.go`、`middleware.go`）与规范，当前偏差如下：

- 客户端认证被架空：`ClientInfoHandler` 硬编码返回固定客户端，token 请求不校验 `client_id`（RFC 6749 §2.3、§4.3.2 要求公共客户端也须提供并校验）；
- 错误状态码不符：密码错误、验证码错误返回 401，规范规定 token 端点错误一律 400，仅 `invalid_client` 可用 401（RFC 6749 §5.2）；
- 受保护资源缺少 `WWW-Authenticate: Bearer error="invalid_token"` 响应头（RFC 6750 §3）；
- userinfo claims 命名偏离 OIDC：`phone` / `phone_verified` 应为 `phone_number` / `phone_number_verified`，`updated_at` 应为 NumericDate 而非 RFC3339 字符串（OIDC Core §5.1）；
- 缺少 OIDC 核心要素：无 `id_token` 签发、无 scope 支持、无 authorization code 流程、无发现与密钥分发端点。
- 访问令牌不符合 JWT access token profile（RFC 9068）：没有 `typ: at+jwt`，`iss` / `aud` 不保证存在，公钥不自动分发，资源服务器只能靠人工分发 PEM 做本地验签；
- `/userinfo` 承担了写语义：`POST /userinfo` 改昵称。OIDC Core §5.3 里 userinfo 是读端点，借它写数据会让标准客户端与资源服务器的假设失效（同一端点的 GET/POST 语义不同）；根因是网关不支持 PATCH 方法。

已消除的偏差（留档）：

- ~~refresh token 轮换~~：`0.1.0-alpha.1` 起每次刷新签发新 refresh_token 并作废旧值（复用返回 401 `invalid_grant`），实测确认。

## Phase 1 — 错误处理对齐 RFC 6749 / 6750（v0.1.x，已完成）

1. token 端点全部错误改为 400，`invalid_client` 场景保留 401；
2. `WriteOAuthError` 增加可选 `WWW-Authenticate` 头参数，受保护资源（userinfo、password/change 等）返回 401 时携带 `WWW-Authenticate: Bearer error="invalid_token"`；
3. 自定义扩展 `sms_code` 在文档中标注为私有授权类型，错误码沿用标准集合（`invalid_request` / `invalid_grant` / `unsupported_grant_type`）。

验证：集成测试断言各错误场景的状态码与响应头；合并前回归 lite / studio 登录失败提示文案。

## Phase 2 — 客户端认证与客户端模型（v0.2.0）

**前置**：所有第一方客户端（lite、studio、toolkit `quanttide-auth`、CLI）先改为发送 `client_id` 并发版，服务端后收紧——顺序不能反。

1. token 请求必须携带 `client_id`，未知客户端返回 `invalid_client`；
2. 保留「第一方公共客户端」模型：无 secret，但 `client_id` 必须匹配已注册值；`qtcloud-auth` 作为首个注册客户端；
3. 为后续第三方接入预留机密客户端支持（`client_secret` 走 Basic 或 body 认证，按 §2.3.1 禁止同时出现在两处）。

验证：无 `client_id` 与错误 `client_id` 的请求被拒绝；全部第一方客户端登录回归通过。

## Phase 3 — OIDC claims 对齐（v0.2.0，破坏性变更）

1. userinfo 响应字段重命名：`phone` → `phone_number`，`phone_verified` → `phone_number_verified`；
2. `updated_at` 改为 NumericDate（Unix 秒数）；
3. 补充 `email_verified` 字段；
4. 同步更新 API 文档与前端/客户端调用方，此阶段为破坏性变更，需协调发版。

验证：claims 与 OIDC Core §5.1 标准定义逐项比对。

## Phase 4 — scope 与 id_token 签发（v0.2.0）

1. 引入 scope：token 请求支持 `scope` 参数，缺省 `openid`；userinfo 按授权 scope 过滤返回 claims（`profile` / `email` / `phone` 分别对应三组标准 claims）；
   - **破坏性**：缺省 `openid` 只授权 `sub`，不传 scope 的现有客户端会拿不到 `phone` / `email`。兼容策略：首个版本缺省保持全量返回并记警告，下一版本再收紧为标准缺省；或与 Phase 3 同批发版、调用方一次性适配；
2. 授权类型含 `openid` scope 时，token 响应追加 `id_token`（RS256 签名，claims 含 `iss` / `sub` / `aud` / `exp` / `iat` / `nonce`）；
3. `iss` 取服务对外根 URL，经环境变量注入。

验证：解析 id_token 校验签名与标准 claims。

## Phase 5 — authorization code 流程与发现端点（v0.2.0）

1. 实现 authorization code 流程（§4.1），支持 PKCE（RFC 7636），公共客户端强制 `S256`；
2. 新增 `GET /.well-known/openid-configuration`（发现文档）与 `GET /keys`（JWKS，RFC 7517）；
3. 现有 `/oauth/register`、`/oauth/sms/send`、`/oauth/password/change` 保持私有扩展端点不变，不在发现文档中声明。

验证：用标准 OIDC 客户端库（如 `oidc-client-ts`）完成登录闭环。

## Phase 6 — 令牌生命周期增强（v0.2.0）

1. ~~refresh token 轮换：每次刷新签发新 refresh_token 并作废旧值~~ — **已完成**（`0.1.0-alpha.1`）；
2. 令牌撤销端点 `POST /oauth/revoke`（RFC 7009）；
3. 内省端点 `POST /oauth/introspect`（RFC 7662），供资源服务器使用——资源服务器以自身 client 凭证调用，取 `{active, sub, scope, exp}`，取代「拿终端用户 token 打 `/userinfo` 猜有效性」的做法。

## Phase 7 — 访问令牌 profile 对齐（RFC 9068）（v0.2.0）

1. token 端点签发的 JWT 加 `typ: at+jwt` 头，`iss` / `aud` / `exp` 必填（`iss` 取对外根 URL，`aud` 取目标资源）；
2. Phase 5 的 JWKS 端点成为唯一公钥来源，资源服务器按 `jwks_uri` 自动发现与轮换，不再人工分发 PEM；
3. 资源服务器可据此本地验签，省掉一跳；不透明长期令牌仍需 Phase 6 的内省端点。

验证：用标准 OIDC 客户端库取到的 access token 在资源服务器侧验签通过，`typ` / `iss` / `aud` 逐项断言。

## Phase 8 — `/userinfo` 回归只读（v0.2.0，破坏性变更）

1. 新增业务端点承接写操作（`POST /profile` 一类，或在网关注入转发头后改用 `PATCH /userinfo`），`/userinfo` 只保留读语义（OIDC Core §5.3）；
2. 旧写法保留一个兼容窗口，响应里带废弃提示；窗口结束后移除；
3. 同步更新 API 文档与前端/客户端调用方，属破坏性变更。

验证：`/userinfo` 上不再接受写请求；旧路径在兼容窗口内仍可用并有废弃标记。

## Phase 9 — 服务账号与 client_credentials（v0.1.5 patch，已完成：provider/v0.1.5-alpha.1）

目标：为服务间调用（如 qtclass provider 调 qtcloud-pay）提供可轮换的机器身份，替代静态共享 `SERVICE_TOKEN`。

1. 服务账号沿用机密客户端模型（`client_id` + `client_secret` 哈希，复用 `/admin/clients` 登记/删除与 `client_secret` 单次返回）；为只走服务调用的客户端允许不需要 `redirect_uris`，记录服务 scope 与禁用状态（必要时增加轮换端点）；
2. `POST /oauth/token` 增加 `grant_type=client_credentials`：校验客户端为启用的机密客户端，`client_id` / `client_secret` 支持 HTTP Basic 与表单二选一（禁止同时出现），签发短期 RS256 access_token（如 5–15 分钟，无 refresh_token），使用现有 `JWT_PRIVATE_KEY` 与 `kid`，可由 `/jwks` 验签；
3. 服务 token 声明：`iss`（`OIDC_ISSUER`）、`sub`（服务账号 / client_id）、`aud`、`scope`、`iat`、`exp`，与用户 access_token 声明区分，便于资源服务器按 `aud` + `scope` 授权（如 `aud=qtcloud-pay`、`scope=pay:provider`）；扩展 scope 校验以接受已登记的服务 scope，既有 OIDC scope 默认值不变；
4. 管理面：服务账号创建/禁用/轮换受 `ADMIN_TOKEN` 与既有管理员鉴权 fail-closed 保护；secret 仅存哈希，明文只在创建/轮换响应返回一次；复用既有 `/oauth/token` 与 `/admin/clients` 网关路由；
5. 验证：集成测试覆盖错误 grant_type、错误/缺失 secret、公共客户端拒绝、禁用账号、scope/audience、过期与签发后经 `/jwks` 验签通过；同步 `docs/api-references/provider/index.md` 与部署配置说明。

## 端到端测试规划（v0.1.2 收敛周期）

现状与缺口：`0.1.2` 新增能力（注册开关、密码失败锁定、验证码日配额、绑定手机、DirectMail 邮箱验证）仅有 Go 单元测试；pytest 分层中，OAuth API 集成（`pytest -m integration`）未覆盖新端点，系统测试仅 Studio 一条链路（`tests/test_studio_system.py`），lite ↔ provider 无端到端用例。

第一个端到端——**lite 验证码旅程**（真实浏览器 + 真实 lite 构建 + 真实 provider，独立 SQLite 测试库，复用 `run-studio-system-tests.sh` 的脚本模式；已实现，见 `scripts/run-lite-system-tests.sh` 与 `tests/test_lite_system.py`）：

1. 主场景：短信验证码首登建号（`/oauth/sms/send` + `grant_type=sms_code`）→ lite 账号页绑定手机号（`POST /oauth/phone/bind`，含占用 409 `phone_taken` 分支）→ 邮箱验证（`/oauth/email/send` / `/oauth/email/verify`，本地 `EMAIL_DRIVER=console` 打日志代替真实发信）；
2. 安全语义断言：同账号连续 5 次密码错误锁定 15 分钟（锁定期对外仍 `invalid_grant`）、同号验证码日配额超限 429 `rate_limit`、`REGISTRATION_DISABLED=true` 时 `/oauth/register` 403 `access_denied`；
3. 交付物与验收：`scripts/run-lite-system-tests.sh` + `tests/test_lite_system.py`，验收 = Playwright 全流程绿；新端点的 API 级断言并入 `tests/test_oauth.py`（`pytest -m integration`）；
4. 明确不覆盖：DirectMail 真实发信（生产 driver）、生产环境写路径（避免真实短信与配额消耗）、CLI 设备授权全链路（列为下一候选）。

后续候选：CLI 设备授权 + lite `/activate` 确认页全链路；toolkit（`quanttide-auth` / `react-quanttide-auth`）对 provider 的契约回归。

## 实施顺序与约束

- **v0.1.x**：Phase 1 可直接实施，成功路径契约不变；回归客户端错误提示即可；`0.1.5` patch 的服务账号与 `client_credentials` 为纯新增授权类型，复用现有密钥与 JWKS，不改既有登录契约；
- **v0.2.0**：Phase 2 必须先改完全部客户端再收紧服务端；Phase 3 与 Phase 8 是破坏性变更，实施前需盘点调用方；Phase 4 → 5 依赖密钥管理与 `iss` 配置就绪；Phase 7 依赖 Phase 5 的 JWKS 端点；Phase 6 剩余项优先级最低，随版交付。

统一约束：

- 签名算法固定 RS256，密钥经环境变量注入并支持 JWKS 轮换；
- 每阶段合并后更新 `docs/api-references/provider/index.md`，Phase 3 完成前文档不得再声称「遵循 OIDC 标准」；
- 每阶段以集成测试作为验收事实源，`pytest -m integration` 全绿方可合并。

## Phase 10 — 服务账号管理客户端适配（v0.1.5 alpha 续版，目标 `provider/v0.1.5-alpha.2`）

目标：让 CLI / Studio 通过管理员登录态自助完成服务账号（OAuth client）登记、查询、停用与 secret 轮换，不再依赖临时签发管理员 JWT 或共享 `X-Admin-Token` 的手工操作。

现有基础：`POST /admin/clients`、`GET /admin/clients`、`PATCH /admin/clients/{id}`、`POST /admin/clients/{id}/rotate-secret`、`DELETE /admin/clients/{id}` 已存在；列表不返回 secret 或哈希，创建/轮换的明文只返回一次；管理面沿用 fail-closed 鉴权（启用的管理员用户 JWT 或已配置的 `X-Admin-Token`）。

- [ ] 管理面鉴权核对与收口：确认 `/admin/clients*` 可被管理员用户 JWT 调用（CLI / Studio 默认路径）；如需支持 CLI 沿用本地 PAT，再评估放行管理员用户 PAT（解析 PAT → 用户 → 校验 `admin` 权限与启用状态，普通 PAT 与服务 JWT 一律 403），不放行则维持现状并由 CLI 获取管理员登录态
- [ ] 核对并必要时补齐客户端管理语义：列表不含 secret；轮换后旧 secret 立即失效且新 secret 只在响应返回一次；禁用客户端不能换取 token；补对应集成测试

版本口径：客户端适配不另开版本号，继续 `0.1.5` alpha 序列；本轮目标 `provider/v0.1.5-alpha.2`，不升 `0.1.6`。
