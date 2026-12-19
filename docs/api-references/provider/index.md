# API 参考

认证服务提供以下端点：

- `POST /oauth/register`：用户名密码注册；
- `POST /oauth/sms/register`：手机号验证码注册；
- `POST /oauth/token`：统一认证入口（密码 / 短信 / 刷新 / 授权码 / 设备码 / client_credentials）；
- `POST /oauth/sms/send`：发送短信验证码；
- `GET /userinfo`：获取当前用户信息；
- `POST /userinfo`：更新个人资料；
- `POST /oauth/password/change`：修改密码；
- `GET /oauth/authorize` 与 `POST /oauth/authorize`：OIDC 授权码登录；
- `GET /.well-known/openid-configuration`：OIDC 发现文档；
- `GET /jwks`（兼容 `/keys`）：RS256 验签公钥；
- `POST /admin/clients`、`GET /admin/clients`、`PATCH /admin/clients/{id}`、`POST /admin/clients/{id}/rotate-secret`、`DELETE /admin/clients/{id}`：OAuth/OIDC / 服务账号客户端登记、停用、secret 轮换与注销。

除注册与认证入口外，其余端点均须携带 `Authorization` 头（`Bearer <access_token>`）。

## OIDC 授权码与发现端点

标准 SSO 的完整流程、客户端登记与 Gitea 对接见[开发指南 · 标准 SSO](../../dev-guide/provider/oidc.md)。要点：

- `POST /oauth/token` 增加 `grant_type=authorization_code`，支持 PKCE（公共客户端强制 `S256`）；成功响应在 scope 含 `openid` 时返回 `id_token`（RS256，header 带 `kid`）。
- 发现文档返回 `issuer`、`authorization_endpoint`、`token_endpoint`、`userinfo_endpoint`、`jwks_uri`、`code_challenge_methods_supported` 等字段；所有端点由环境变量 `OIDC_ISSUER` 拼接。
- `/jwks` 返回当前 RS256 公钥（`kid` 为公钥 JWK 指纹）；`/userinfo` 在保留原有字段的同时补充 `preferred_username`、`name`、`phone_number`、`phone_number_verified`。
- `GET /oauth/authorize` 未登录时返回内置登录页；登录后写入 `qtcloud_sso` HttpOnly Cookie 并签发一次性授权码（10 分钟 TTL，库里只存哈希）。

## POST /oauth/register

用户名密码注册，可选补充邮箱、手机号与昵称。请求体为 JSON：

- `username`：必填，3-64 个字符；
- `password`：必填，至少 6 个字符；
- `email`：可选，须为合法邮箱格式；
- `phone`：可选，须为合法手机号格式；
- `nickname`：可选，缺省使用用户名。

用户名、邮箱、手机号三者均须唯一，任一冲突返回 409。注册成功即签发令牌，响应与 `/oauth/token` 相同（见下文）。

请求体非法、字段缺失或格式无效返回 400。

## POST /oauth/sms/register

手机号验证码注册，建号必须过手机验证码；不受 `REGISTRATION_DISABLED` 影响（它是验证码门正门，不是免验证旁门）。请求体为 JSON：

- `phone`：必填，手机号；
- `code`：必填，短信验证码，先经 `POST /oauth/sms/send` 发到该手机号；
- `password`：必填，至少 6 个字符。

验证码校验通过后，以手机号为用户名的账号建号并写入密码，`phone_verified` 置真；注册成功即签发令牌，响应与 `/oauth/token` 相同（见下文）。

验证码无效、过期或已使用返回 400 `invalid_grant`；手机号已注册返回 409 `phone_taken`；手机号格式无效、缺少验证码或密码少于 6 位返回 400 `invalid_request`。验证码先验证、后查重，未持验证码不能探测手机号是否已注册。

## POST /oauth/token

统一认证入口。请求以表单编码（`application/x-www-form-urlencoded`）提交，所有方式均须携带 `grant_type` 参数，服务端据此分发认证策略。

密码登录时携带 `grant_type=password`，并附 `username` 与 `password`。`username` 支持用户名、邮箱或手机号任一登录标识。

短信验证码登录时携带 `grant_type=sms_code`，并附 `phone` 与 `code`。`sms_code` 是私有扩展授权类型（非 RFC 6749 定义）；首次使用该手机号时自动注册账号，并将手机号标记为已验证。错误码沿用标准集合（`invalid_request` / `invalid_grant` / `unsupported_grant_type`），账号停用时额外返回私有错误码 `account_disabled`。

刷新令牌时携带 `grant_type=refresh_token`，并附 `refresh_token` 参数。

成功响应返回 200，JSON 字段如下：

```json
{
  "access_token": "eyJhbGciOiJSUzI1NiIs...",
  "token_type": "Bearer",
  "expires_in": 604800,
  "refresh_token": "eyJhbGciOiJSUzI1NiJ9..."
}
```

- `access_token`：JWT 访问令牌，RS256 签名，有效期 7 天；
- `token_type`：固定为 `Bearer`；
- `expires_in`：过期时间，单位秒；
- `refresh_token`：刷新令牌，有效期 30 天。

错误响应遵循 RFC 6749 §5.2：token 端点的错误一律返回 400（含密码错误、验证码无效或过期、`grant_type` 不支持），响应体为 `{"error": "invalid_grant", "error_description": "..."}`；仅 `invalid_client`（客户端身份无效）返回 401。

## 服务账号与 client_credentials

服务间调用（如 qtclass provider → qtcloud-pay）使用机密客户端登记 + `grant_type=client_credentials`，不再共享静态服务凭据。

登记服务账号（管理员鉴权，`X-Admin-Token` 或管理员 JWT）：

```bash
curl -X POST https://api.quanttide.com/qtcloud-auth/admin/clients \
  -H "X-Admin-Token: <ADMIN_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "qtclass-provider",
    "grant_types": ["client_credentials"],
    "scopes": ["pay:provider"],
    "audiences": ["qtcloud-pay"]
  }'
```

- 无需 `redirect_uris`，`public` 必须为 `false`；`scopes` 形如 `resource:action`，`audiences` 必填；`client_secret` 明文只在创建响应返回一次；
- `POST /oauth/token` 表单提交 `grant_type=client_credentials`、`client_id`、`client_secret`（或 HTTP Basic）；可选 `scope` / `audience`（只登记一个 audience 时缺省使用登记值）；
- 响应 `access_token` 为 RS256 JWT，15 分钟有效、无 `refresh_token`；claims 含 `iss`（`OIDC_ISSUER`）、`sub`（`client_id`）、`aud`（audience）、`scope`、`iat`、`exp`，header 带 `kid`，可由 `/jwks` 验签；
- 凭据错误或客户端停用返回 401 `invalid_client`；未登记 `client_credentials` 返回 400 `unauthorized_client`；scope 不允许返回 400 `invalid_scope`；audience 不允许返回 400 `invalid_target`；
- 停用客户端：`PATCH /admin/clients/{id}`，body `{"disabled":true}`；轮换 secret：`POST /admin/clients/{id}/rotate-secret`，新 secret 明文只返回一次。

## POST /oauth/sms/send

发送短信验证码。请求体为 JSON，仅需提供 `phone` 字段（手机号）。

成功响应返回 200：

```json
{
  "message": "code sent"
}
```

缺少 `phone` 或手机号格式无效时返回 400。

## GET /userinfo

获取当前用户信息，字段遵循 OIDC 标准 claims。

成功响应返回 200：

```json
{
  "sub": "u1",
  "username": "alice",
  "email": "alice@example.com",
  "email_verified": true,
  "phone": "13800138000",
  "phone_verified": true,
  "nickname": "Alice",
  "picture": null,
  "is_active": true,
  "updated_at": "2026-07-11T12:00:00Z"
}
```

- `sub`：用户唯一标识；
- `username`：用户名；
- `email`：邮箱，可为空；
- `email_verified`：邮箱是否已验证；
- `phone`：手机号，可为空；
- `phone_verified`：手机号是否已验证；
- `nickname`：昵称；
- `picture`：头像 URL，可为空；
- `is_active`：账号是否可用；
- `updated_at`：更新时间，ISO 8601 格式。

响应不包含 `password_hash` 等敏感字段。

未携带 `Authorization` 头、或 `access_token` 无效或已过期时，返回 401，并携带 `WWW-Authenticate` 响应头（`Bearer` 或 `Bearer error="invalid_token"`，见 RFC 6750 §3）；令牌对应的用户不存在时返回 404。

## POST /oauth/email/send 与 POST /oauth/email/verify

向当前账号自己的邮箱发验证码并校验。两个端点只认登录态；收件地址取自账号记录，调用方不能指定收件人。发码同址 60 秒限流（429），验证码 5 分钟过期。验证通过返回 200 `{"email_verified": true}`。

## POST /oauth/email/change 与 POST /oauth/email/change/verify

更换登录邮箱：先向新邮箱发验证码（`{"email": "new@example.com"}`），再提交新邮箱与验证码（`{"email": "new@example.com", "code": "123456"}`）切换。邮箱是登录凭证，两个端点都只认登录态（LoginOnly，长期令牌返回 401 `login_required`）。

- 新邮箱与当前邮箱相同返回 400；被其他账号占用返回 409 `email_taken`；同一目标邮箱 60 秒限流返回 429。
- 验证码无效或过期返回 400 `invalid_grant`。校验通过后邮箱切换为已填值、`email_verified=true`，旧邮箱立即失效、新邮箱可用于登录，推进 `updated_at`。成功返回 200 `{"email": "new@example.com", "email_verified": true}`。

## POST /oauth/phone/bind

绑定或换绑手机号。请求体 `{"phone": "...", "code": "..."}`，验证码先经 `/oauth/sms/send` 发到目标手机号。只认登录态（LoginOnly）。成功返回 204；验证码无效返回 400 `invalid_grant`；手机号被其他账号占用返回 409 `phone_taken`。可用于存量账号补验，也可用于更换已绑定的手机号。

## POST /userinfo

更新个人资料。当前仅支持更新昵称，用户名、邮箱、手机号作为登录凭证不允许通过此端点修改。路由使用 `POST` 而非 `PATCH`，原因是传统版 API 网关不支持 `PATCH` 方法。

请求体为 JSON，提供 `nickname` 字段，必填且不超过 64 个字符。

成功响应返回 200：

```json
{
  "sub": "u1",
  "nickname": "Alice"
}
```

缺少 `Authorization` 头或令牌无效返回 401（携带 `WWW-Authenticate` 响应头）；`nickname` 缺失、为空或超过 64 个字符返回 400。

## POST /oauth/password/change

修改当前登录用户密码。请求体为 JSON：

- `old_password`：当前密码；
- `new_password`：新密码，至少 6 个字符。

服务端验证旧密码正确后，以 Argon2id 哈希存储新密码。成功响应返回 200：

```json
{
  "success": true
}
```

未携带 `Authorization` 头或令牌无效返回 401（携带 `WWW-Authenticate` 响应头）；旧密码错误返回 401；新密码少于 6 个字符或请求体非法返回 400。

## GET /admin/users

列出系统里的全部账号，供管理后台展示。按创建时间排序，响应为数组，每项只含账号与归属信息，不含口令散列：

```json
[
  {
    "id": "u1",
    "username": "alice",
    "email": "",
    "phone": "13800000000",
    "phone_verified": true,
    "nickname": "张国",
    "role_id": "admin",
    "created_at": "2026-12-01T09:00:00Z"
  }
]
```

鉴权与 `/admin/users/{login}` 一致：管理员账号的 `Authorization: Bearer <access_token>`，或共享 `X-Admin-Token`。无有效凭证、令牌指向的用户不含 `admin` 权限或账号已停用时返回 403。

## PUT /admin/users/{login}/role

设置或撤销管理员角色。请求体为 JSON，提供 `role` 字段：`"admin"` 表示设为管理员，空字符串表示撤销。

```json
{
  "role": "admin"
}
```

成功返回 204；账号角色随之更新，撤销后该账号不再具备管理端权限。

无有效管理员凭证返回 403；账号不存在返回 404；请求体非法或角色不存在返回 400；不能修改当前登录账号自己的角色（按解析后的用户身份判断，经邮箱或手机号定位同样拦截）返回 403；撤销后系统将没有任何有效管理员（启用且角色含 `admin` 权限的账号）时返回 409。

## DELETE /admin/users/{login}

按用户名、邮箱或手机号删除账号。成功返回 204。

无有效管理员凭证返回 403；账号不存在返回 404；不能删除当前登录账号自己（按解析后的用户身份判断，经邮箱或手机号定位同样拦截）返回 403；删除后系统将没有任何有效管理员时返回 409。

## PUT /admin/users/{login}/username

改用户名。请求体为 JSON，提供 `username` 字段：

```json
{
  "username": "alice"
}
```

用户名长度 3–64 个字符，与注册同一条约束。改完后用户 ID 不变（令牌里的 `sub` 与业务侧引用都不受影响），邮箱、手机号作为登录凭证也不变——新旧用户名与手机号、邮箱都能登录（旧用户名不再可用）。

服务端先按 `login`（用户名/邮箱/手机号）定位账号，再检查新用户名是否已被其他账号的用户名、邮箱或手机号占用。成功返回 204。

无有效管理员凭证返回 403；账号不存在返回 404；用户名长度非法、请求体非法返回 400；新用户名已被占用返回 409。

## PUT /admin/users/{login}/email

改邮箱。请求体为 JSON，提供 `email` 字段：

```json
{
  "email": "alice@example.com"
}
```

邮箱同时是登录凭证：改完新邮箱可登录、旧邮箱失效，用户名与手机号不受影响。传空字符串表示清空邮箱。服务端检查新邮箱是否已被其他账号占用。

成功返回 204。无有效管理员凭证返回 403；账号不存在返回 404；邮箱格式非法返回 400；邮箱已被占用返回 409。
