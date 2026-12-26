# 标准 SSO（OIDC 授权码 + PKCE）

回答的问题：如何让 Gitea 这类标准 OIDC 客户端通过 qtcloud-auth 完成单点登录，以及浏览器可达入口与客户端登记怎么配。总纲见[人机边界](../intro/boundary.md)，协议升级背景见 provider v0.2.0 plan（`GET /repos/qtcloud-auth/scopes/provider/versions/v0.2.0/plan`）。

## 端点

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/oauth/authorize` | 浏览器授权入口；未登录渲染登录页，已登录签发一次性授权码并 302 回 `redirect_uri` |
| POST | `/oauth/authorize` | 登录表单提交（与 GET 同路径，避免网关前缀丢失） |
| POST | `/oauth/token` | `grant_type=authorization_code` 兑换 access_token / id_token（同时保留密码、短信、刷新、设备授权） |
| GET | `/.well-known/openid-configuration` | OIDC 发现文档 |
| GET | `/jwks`（兼容别名 `/keys`） | RS256 公钥（RFC 7517） |
| GET | `/userinfo` | 标准 claims（保留原有 `phone`/`phone_verified` 兼容字段） |
| POST/GET | `/admin/clients` | 客户端登记 / 列表（管理员鉴权，fail-closed） |
| PATCH | `/admin/clients/{id}` | 停用 / 启用客户端（`{"disabled":true}`） |
| POST | `/admin/clients/{id}/rotate-secret` | 轮换机密客户端 secret（明文只返回一次） |
| DELETE | `/admin/clients/{id}` | 注销客户端 |

发现文档里的所有端点都由 `OIDC_ISSUER` 拼接；部署时它必须是**浏览器可达的对外根地址**，例如 `https://api.quanttide.com/qtcloud-auth`，不能填 FC 内网触发器地址。

## 客户端登记

先以管理员账号通过 `POST /oauth/token`（`grant_type=password`）拿管理员访问令牌，再登记客户端：

```bash
curl -X POST https://api.quanttide.com/qtcloud-auth/admin/clients \
  -H "Authorization: Bearer <admin_access_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "gitea",
    "redirect_uris": ["https://git.auth.cloud.quanttide.com/user/oauth2/qtcloud/callback"],
    "scopes": ["openid", "profile", "email"]
  }'
```

- `client_secret` 明文只在创建响应里返回一次，库里只存 sha256 哈希；丢失只能删除重建。
- `public: true` 为公共客户端（无 secret），授权时必须带 PKCE；不传或 `false` 为机密客户端（Gitea 用这种）。
- `redirect_uris` 精确匹配，必须绝对 URL、无 fragment；除 localhost/127.0.0.1/::1 外只允许 HTTPS。
- 支持的 scope：`openid`、`profile`、`email`、`phone`；缺省 `openid profile email`。
- 服务账号（服务间调用，如 qtclass provider → qtcloud-pay）使用同一客户端的 `grant_types: ["client_credentials"]` + `scopes`（如 `pay:provider`）+ `audiences`（如 `qtcloud-pay`），无需 `redirect_uris`；`POST /oauth/token` 用 `client_credentials` 换 15 分钟 RS256 服务 token，详见 API 参考。

## 授权码 + PKCE 流程

1. 浏览器访问 `GET /oauth/authorize?response_type=code&client_id=...&redirect_uri=...&scope=openid%20profile%20email&state=...&nonce=...`（公共客户端再加 `code_challenge` 与 `code_challenge_method=S256`）。
2. 服务端校验 `client_id`、`redirect_uri` 精确匹配、`response_type=code`、scope 与 PKCE（公共客户端强制 S256；机密客户端可不带）。`redirect_uri` 不在登记列表时直接 400，绝不回跳。
3. 未登录时渲染内置登录页，账号密码复用现有密码登录规则（Argon2id、失败锁定、停用拒绝）；登录成功后写入 `qtcloud_sso` HttpOnly 会话 Cookie（库里只存哈希），303 回到授权端点。
4. 已登录则签发一次性授权码（存哈希、10 分钟 TTL），302 到 `redirect_uri?code=...&state=...`。
5. 客户端 `POST /oauth/token` 表单提交 `grant_type=authorization_code`、`code`、`redirect_uri`、`client_id`、`client_secret`（或 HTTP Basic）；带过 PKCE 的再提交 `code_verifier`。
6. 服务端校验客户端凭证、授权码归属与一次性、PKCE、用户仍启用，返回 `access_token` 与（scope 含 `openid` 时）`id_token`；token 响应带 `Cache-Control: no-store`。

当前授权码流程不签发 refresh_token；access_token 7 天有效，过期后重新走登录。`id_token` 有效期 1 小时，`nonce` 原样回写。

### id_token claims

`iss`（`OIDC_ISSUER`）、`sub`（用户 ID，稳定主键）、`aud`（client_id）、`iat`、`exp`、`nonce`；以及 `preferred_username`、`name`、`nickname`、`email`、`email_verified`、`phone_number`、`phone_number_verified`、`picture`、`updated_at`。签名固定 RS256，header 带 `kid`，与 `/jwks` 中公钥一一对应。

## Gitea 侧配置

### 1. 登记 qtcloud-auth 客户端

按上面的客户端登记接口登记 Gitea，`redirect_uris` 填 Gitea 的 OIDC 回调地址。Gitea 回调路径通常是：

```
https://<gitea 对外域名>/user/oauth2/<认证源名称>/callback
```

例如认证源名称叫 `qtcloud`，对外域名是 `git.auth.cloud.quanttide.com`，就填：

```
https://git.auth.cloud.quanttide.com/user/oauth2/qtcloud/callback
```

以 Gitea 认证源页面显示的回调地址为准，必须逐字符一致。

### 2. 添加 OpenID Connect 认证源

Gitea 管理员后台 → **Site Administration → Authentication Sources → Add Authentication Source → OAuth2 / OpenID Connect**：

| 字段 | 值 |
|------|-----|
| Authentication Name | `qtcloud` |
| OAuth2 Provider | `OpenID Connect` |
| Client ID | 登记返回的 `client_id` |
| Client Secret | 登记返回的 `client_secret` |
| OpenID Connect Auto Discovery URL | `https://api.quanttide.com/qtcloud-auth/.well-known/openid-configuration` |
| Scopes | `openid profile email` |
| Username claim | `preferred_username` |
| Display name claim | `name`（或 `nickname`） |
| Email claim | `email` |
| Avatar URL claim | `picture` |

如果 Gitea 版本只提供手动端点配置，按发现文档填写：

- Authorization URL：`https://api.quanttide.com/qtcloud-auth/oauth/authorize`
- Token URL：`https://api.quanttide.com/qtcloud-auth/oauth/token`
- Userinfo URL：`https://api.quanttide.com/qtcloud-auth/userinfo`
- JWKS URL：`https://api.quanttide.com/qtcloud-auth/jwks`

### 3. 用户匹配

- Gitea 会把 OIDC 的 `sub` 记为外部账号唯一标识（`external_login_user`），后续登录按 `sub` 认人；**不要把邮箱当主键**，用户改邮箱后 `sub` 不变。
- 首次通过 qtcloud 登录时，Gitea 按 `preferred_username` 建本地用户，按 `email` 写邮箱；如需把已有本地账号自动关联到 OIDC 身份，开启认证源里的账号关联（Account Linking / 按邮箱关联）选项；启用前确认 `email_verified` 语义，避免同邮箱多账号被串。
- 用户名与显示名来自 `preferred_username` / `name`，这是 Gitea 的本地展示字段，和身份云的 `sub` 分开。

### 4. 关闭本地注册，保留管理员应急登录

Gitea `app.ini`：

```ini
[service]
DISABLE_REGISTRATION = true
ALLOW_ONLY_EXTERNAL_REGISTRATION = true
SHOW_REGISTRATION_BUTTON = false
```

- `DISABLE_REGISTRATION = true` 关闭本地自助注册；`ALLOW_ONLY_EXTERNAL_REGISTRATION = true` 允许外部认证源首次登录自动建号。
- 保留一个本地 `admin` 账号及强密码，不把它关联到 OIDC 身份；确认 `/user/login` 仍可用它应急登录。修改配置后先用无痕窗口验证：OIDC 新用户能首登、本地注册入口不可用、admin 本地登录仍通。

### 5. 浏览器可达入口

Gitea 的对外域名（例：`git.auth.cloud.quanttide.com`）必须能让最终用户的浏览器直接访问：

1. DNS 增加指向 Gitea 入口的记录（与 lite/studio 同类的 CNAME/A；若 Gitea 跑在 FC/容器网关后面，走网关自定义域名或负载均衡，不要直接暴露内网触发器地址）。
2. 配置并续期 HTTPS 证书，绑定到入口。
3. Gitea 配置里把对外地址写死为该域名：
   ```ini
   [server]
   ROOT_URL = https://git.auth.cloud.quanttide.com/
   ```
4. 把 `https://git.auth.cloud.quanttide.com/user/oauth2/qtcloud/callback` 填进 qtcloud-auth 客户端登记的 `redirect_uris`，保证浏览器和 Gitea 服务端看到的地址一致。

同一个原则也适用于 qtcloud-auth 自己：`OIDC_ISSUER` 用公网 API 网关地址，不要用同 VPC 内网触发器。API 网关需要按现有手工流程补齐以下“方法 + 路径”（网关剥掉 `/qtcloud-auth` 前缀后转发到 FC）：

| 方法 | 网关路径 |
|------|----------|
| GET | `/qtcloud-auth/.well-known/openid-configuration` |
| GET | `/qtcloud-auth/jwks` |
| GET | `/qtcloud-auth/oauth/authorize` |
| POST | `/qtcloud-auth/oauth/authorize` |
| POST | `/qtcloud-auth/admin/clients` |
| GET | `/qtcloud-auth/admin/clients` |
| PATCH | `/qtcloud-auth/admin/clients/{id}` |
| POST | `/qtcloud-auth/admin/clients/{id}/rotate-secret` |
| DELETE | `/qtcloud-auth/admin/clients/{id}` |

`POST /qtcloud-auth/oauth/token` 与 `GET /qtcloud-auth/userinfo` 沿用既有路由。

## 部署配置

| 环境变量 | 说明 |
|----------|------|
| `OIDC_ISSUER` | 对外根地址，默认 `https://api.quanttide.com/qtcloud-auth`；Terraform 变量 `oidc_issuer` 注入 FC |
| `JWT_PRIVATE_KEY` | RS256 私钥；id_token 与 access_token 共用，`/jwks` 派生公钥，`kid` 按公钥 JWK 指纹自动计算 |

发现文档、JWKS 与授权端点无需额外开关，随 provider 启动即可用。

## 已知限制

- 授权端点内置登录页，登录后直接签发授权码，尚无独立 consent 页；所有登记客户端都视为可信第一方/内部应用，登记权限收在管理员端点。
- 不带 `offline_access`/refresh_token；需要更长会话时重新走授权码流程。
- 单密钥发布 JWKS；轮换密钥需要同时保留旧公钥的过渡窗口，当前尚未实现多密钥列表。
