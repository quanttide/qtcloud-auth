# provider · 认证提供者

认证提供者模块，封装 OAuth 2.0 身份认证核心逻辑，支持密码登录、手机验证码登录、令牌刷新与用户信息查询。

## 包结构

| 包 | 说明 |
|---|------|
| [`auth`](./auth/) | JWT 签名与验证（HS256） |
| [`model`](./model/) | 数据模型：`User`、`Role`、`VerificationCode` |
| [`api`](./api/)  | OAuth 2.0 端点：统一认证、短信验证码、用户信息、中间件 |

## auth — JWT

基于 HMAC-SHA256 的 JWT 签发与验证。

- `Sign(payload, secret)` — 签发 HS256 JWT
- `Verify(token, secret)` — 验证签名、检查 exp 过期时间

## model — 数据模型

| 类型 | 字段 |
|------|------|
| `User` | `id`, `username`, `password_hash`, `phone`, `phone_verified`, `nickname`, `avatar`, `role_id`, `created_at` |
| `Role` | `id`, `name`, `permissions` |
| `VerificationCode` | `phone`, `code`, `expires_at`, `used`, `created_at` |

## api — OAuth 2.0 端点

### 端点

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/healthz` | 存活检查（免鉴权，只回状态） |
| GET/POST | `/oauth/authorize` | OIDC 授权码登录（未登录渲染登录页） |
| POST | `/oauth/token` | 统一认证入口（密码/短信/刷新令牌/授权码/设备码） |
| GET | `/.well-known/openid-configuration` | OIDC 发现文档 |
| GET | `/jwks`（别名 `/keys`） | RS256 公钥（JWKS） |
| POST | `/oauth/sms/send` | 发送手机验证码 |
| GET  | `/userinfo` | 获取当前用户信息（OIDC 标准） |
| POST | `/oauth/register` | 注册账号（用户名 3—64 位、密码至少 6 位），成功即返回令牌 |
| POST | `/oauth/sms/register` | 手机号验证码 + 密码注册（验证码门），成功即返回令牌 |
| POST | `/oauth/password/change` | 改密码（需登录态） |
| POST | `/userinfo` | 更新当前用户昵称（需登录态） |
| POST | `/tokens` | 创建长期访问令牌（需登录态），明文只返回一次 |
| GET  | `/tokens` | 列出本人长期访问令牌（不含明文与哈希） |
| DELETE | `/tokens/{id}` | 撤销本人长期访问令牌（即时生效） |
| POST/GET | `/admin/clients` | 登记 / 列出 OAuth/OIDC 与服务账号客户端（管理员鉴权） |
| PATCH | `/admin/clients/{id}` | 停用 / 启用客户端（`{"disabled":true}`） |
| POST | `/admin/clients/{id}/rotate-secret` | 轮换机密客户端 secret（明文只返回一次） |
| DELETE | `/admin/clients/{id}` | 注销客户端 |

### `/oauth/token` — 统一认证

根据 `grant_type` 分发：

| grant_type | 参数 | 说明 |
|------------|------|------|
| `password` | `username`, `password` | 用户名密码登录 |
| `sms_code` | `phone`, `code` | 手机验证码登录/自动注册 |
| `refresh_token` | `refresh_token` | 刷新访问令牌 |
| `client_credentials` | `client_id`, `client_secret`（Basic 或表单）, 可选 `scope` / `audience` | 服务账号换取 15 分钟 RS256 服务 token（无 `refresh_token`） |

成功响应（OAuth 2.0 标准格式）：

```json
{
  "access_token": "eyJ...",
  "token_type": "Bearer",
  "expires_in": 604800,
  "refresh_token": "eyJ..."
}
```

### `/oauth/sms/send` — 发送验证码

```json
// 请求
{ "phone": "13800138000" }
// 响应
{ "message": "code sent" }
```

内置频率限制（默认 60 秒重发间隔）和验证码有效期（默认 5 分钟）。

### `/userinfo` — 用户信息

需携带 `Authorization: Bearer <access_token>`。

```json
{
  "sub": "u1",
  "phone": "13800138000",
  "phone_verified": true,
  "nickname": "138****8000",
  "picture": null,
  "updated_at": "2026-07-11T..."
}
```

不暴露 `password_hash` 等敏感字段。

### `/tokens` — 长期访问令牌（PAT）

浏览器之外的客户端用它：连接器、Agent、CI。网页登录态的 JWT 只有几分钟、撤不掉，也不该让第三方长期保存。

`Bearer` 头两种形态都接受，调用方不必区分——校验入口是同一个 `AuthMiddleware`：

- 登录态 JWT（网页）——按签名与过期校验；
- 长期令牌（`qtpat_` 前缀的不透明串）——查库比对 sha256 哈希，未撤销、未过期即通过，并注入 `{"sub": <user_id>, "scope": "pat"}`。

```
POST /tokens   {"name":"workbuddy 连接器","expires_in_days":365}   → 201 {"id","name","prefix","token",...}
GET  /tokens                                                        → 200 {"tokens":[{"id","name","prefix","created_at","last_used_at",...}]}
DELETE /tokens/{id}                                                 → 204
```

`expires_in_days`：不传或 `0` = **不过期**（连接器用户建完不想再管，撤销随时可用）；上限 3650 天，超过直接 400。

令牌校验失败的三个稳定错误码（HTTP 一律 401，`error` 字段用于区分）：

| `error` | 含义 | 建议提示 |
|---|---|---|
| `invalid_token` | 不存在 / 格式不对（也含网页 JWT 无效） | 令牌无效 |
| `token_revoked` | 已撤销 | 令牌已撤销，请重新创建 |
| `token_expired` | 已过期 | 令牌已过期，请重新创建 |

「令牌有效但无权访问某个客户」不属于本层：那是调用方（MCP Server）的业务判断，应回 403。

**错误码约定（对外契约，别退化）**：`invalid_token` 只表示「不存在 / 格式不对」。撤销与过期各有专码，不再并入 `invalid_token`；将来若出现新的鉴权结论（例如「令牌被冻结」），必须新增错误码，不许复用 `invalid_token`——下游的提示文案是按这三种分开设计的，合并一次就退化一次。

校验按 `hash` 唯一索引直查单条，不拉全表；撤销即时生效，调用方不需要缓存。

库里只存哈希与前缀，明文只在创建响应里出现一次；撤销即时生效（每次校验都查库），不依赖令牌过期。

## 事件总线

账号变了要能让别的应用知道（清身份缓存、刷名单），但不该把 auth 的表结构变成公共契约。因此只向总线播「谁、发生了什么、什么时候」。

| 事件类型 | 何时发 |
|---|---|
| `auth:user.created` | 注册、验证码首次登录建号 |
| `auth:user.updated` | 改昵称、管理端改角色/用户名/邮箱 |
| `auth:user.password_changed` | 改密 |
| `auth:user.deleted` | 管理端删号 |

载荷只有三个字段：`sub`（账号 ID，非用户名）、`event_id`（投递是至少一次，消费方靠它去重）、`occurred_at`。没有昵称/邮箱/手机——事件是通知不是数据，要详情就回查 `/userinfo`。

三条约定：写库成功后发，**发失败只记日志**，不回滚也不阻塞响应（事实以库为准，事件丢了由消费方的回查与缓存 TTL 兜底）；未配总线时全为空操作；事件类型是契约，只增不改，新增鉴权结论另立类型。

配置环境变量即启用（terraform 已建总线与最小权限）：

| 变量 | 说明 |
|---|---|
| `EVENTS_BUS` | 体系总线名（当前 `quanttide`——一个体系一条，不分服务；事件的 source/type 才是命名空间），留空则不启用 |
| `EVENTS_REGION` | 总线所在地域，默认 `cn-hangzhou` |
| `ALIBABA_CLOUD_ECS_METADATA` | 指向 FC 角色名，SDK 默认凭证链据此向元数据服务取临时凭证（不把 AK 塞进容器） |

### 中间件

`AuthMiddleware(secret)` — 从请求头解析 Bearer Token，验证后将 claims 注入请求上下文。

### SMS 短信

`SMSSender` 接口抽象短信发送通道：

- `ConsoleSender` — 开发调试用，验证码直接输出到日志
- 可对接阿里云/腾讯云等短信 SDK（实现 `SMSSender` 接口即可）

## Storer 接口

```go
type Storer interface {
    List(collection string) ([]byte, error)
    Create(collection string, data []byte) (string, error)
    Get(collection string, id string) ([]byte, error)
    Update(collection string, id string, data []byte) error
}
```

`AuthHandler` 依赖 `Storer` 接口实现持久化，可对接任意存储后端（文件、内存、数据库等）。

## 模块路径

```
github.com/quanttide/qtcloud-auth
```

## 许可

Apache 2.0 — 见项目根目录 [LICENSE](../../LICENSE)。
