# 用户指南 · 接入 qtcloud-auth

## 1. 概述

`qtcloud-auth` 是量潮云的统一认证授权服务，基于 OAuth 2.0 协议提供身份认证和访问令牌管理能力。

目前支持三种认证方式：

- **用户名密码登录**：使用已有账号和密码获取访问令牌。
- **手机验证码登录**：使用短信验证码登录，首次登录时自动注册账号。
- **令牌刷新**：使用 Refresh Token 获取新的 Access Token。

认证成功后，客户端可以使用 Access Token 访问受保护资源，并通过 `/userinfo` 获取当前用户的身份信息。

## 2. 接入准备

接入前需要获取：

| 配置项 | 说明 |
| --------------- | -------------------------------------- |
| `base_url` | 认证服务地址，例如 `https://auth.quanttide.com` |
| `client_id` | OAuth 客户端标识。**当前不需要**（见下方说明） |
| `client_secret` | OAuth 客户端密钥。**当前不需要**（见下方说明） |

关于客户端凭证的现状：服务端当前以第一方公开客户端（`qtcloud-auth`）处理所有令牌请求，**不校验请求中的 `client_id`**，也不要求 `client_secret`。因此现有接入方无需配置这两项即可完成认证。

协议合规升级（`src/provider/ROADMAP.md` Phase 2）计划改为强制校验 `client_id`。建议接入方预留传递 `client_id` 的能力，避免后续改造。

注意：`client_secret` 属于机密凭证，不得嵌入浏览器、移动端等公开客户端。

以下示例假设服务地址为：

```
https://auth.quanttide.com
```

## 3. 认证流程

所有认证方式均通过 `/oauth/token` 获取令牌。

### 3.1 用户名密码登录

使用已有账号的用户名和密码进行认证。

**请求**

```
POST /oauth/token
Content-Type: application/x-www-form-urlencoded

grant_type=password&username=admin&password=123456
```

**成功响应**

```
{
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "token_type": "Bearer",
  "expires_in": 604800,
  "refresh_token": "eyJhbGciOiJIUzI1NiJ9..."
}
```

字段说明：

| 字段 | 说明 |
| --------------- | --------------------- |
| `access_token` | 访问令牌，用于访问受保护资源 |
| `token_type` | 令牌类型，通常为 `Bearer` |
| `expires_in` | Access Token 有效期，单位为秒 |
| `refresh_token` | 刷新令牌，用于获取新的访问令牌 |

**令牌有效期**

| 令牌 | 有效期 | 说明 |
| -------- | ------ | ------------------------------------------------------------ |
| Access Token | 7 天（`expires_in=604800`） | 过期后用 Refresh Token 换新 |
| Refresh Token | 30 天 | 自首次登录签发起算，**刷新不延长该期限**（见 3.3） |

### 3.2 手机验证码登录

手机验证码登录分为两个步骤。

**第一步：获取验证码**

```
POST /oauth/sms/send
Content-Type: application/json

{
  "phone": "13800138000"
}
```

成功响应：

```
{
  "message": "code sent"
}
```

同一手机号 60 秒内重复请求会返回 429（见第 5 节）。

**第二步：使用验证码登录**

```
POST /oauth/token
Content-Type: application/x-www-form-urlencoded

grant_type=sms_code&phone=13800138000&code=123456
```

成功后返回与用户名密码登录相同结构的令牌响应，令牌有效期一致。

**自动注册机制**

如果手机号尚未注册，服务端会自动创建账号并完成登录。

因此，客户端不需要区分手机号是否已经注册，统一调用短信登录接口即可。

### 3.3 刷新访问令牌

当 Access Token 过期或需要更新时，可以使用 Refresh Token 获取新的令牌。

**请求**

```
POST /oauth/token
Content-Type: application/x-www-form-urlencoded

grant_type=refresh_token&refresh_token=<refresh_token>
```

**成功响应**：结构同 3.1，包含新的 `access_token` 和**新的 `refresh_token`**。

**刷新轮换（必须处理）**

服务端采用刷新轮换机制：

1. 每次刷新都会签发新的 `refresh_token`，同时**作废旧的 `refresh_token`**。
2. 旧 `refresh_token` 再次使用会返回 400 `invalid_grant`。
3. 客户端每次刷新成功后必须保存新返回的 `refresh_token`，覆盖旧值。
4. 刷新不延长 Refresh Token 的 30 天总期限——该期限自首次登录起算，连续刷新也需在 30 天内完成，否则需重新登录。

### 3.4 令牌生命周期小结

```
登录 ──► access_token（7 天）──► 过期
              │
              └─► refresh_token（30 天，自登录起算）
                       │
                  刷新 ──► 新 access_token + 新 refresh_token（旧 refresh 立即作废）
                       │
                  30 天期满 ──► 重新登录
```

## 4. 获取用户信息

认证成功后，可以使用 Access Token 获取当前用户信息。

**请求**

```
GET /userinfo
Authorization: Bearer <access_token>
```

**成功响应**

```
{
  "sub": "u1",
  "username": "admin",
  "email": "admin@example.com",
  "phone": "13800138000",
  "phone_verified": true,
  "nickname": "138****8000",
  "picture": null,
  "role": "admin",
  "updated_at": "2026-07-11T12:00:00Z"
}
```

字段说明：

| 字段 | 说明 |
| ---------------- | ---------- |
| `sub` | 用户唯一标识 |
| `username` | 用户名 |
| `email` | 邮箱（可为空） |
| `phone` | 用户手机号 |
| `phone_verified` | 手机号是否已经验证 |
| `nickname` | 用户昵称 |
| `picture` | 用户头像 |
| `role` | 角色 ID（空 = 普通用户，`admin` = 管理员），客户端据此展示/隐藏入口 |
| `updated_at` | 用户信息更新时间 |

其中，`sub` 是用户身份关联的核心标识。业务系统应使用该字段关联用户，不应将手机号或昵称作为用户主键。

## 5. 错误处理

客户端应根据 HTTP 状态码区分业务错误和服务可用性问题。

| HTTP 状态码 | 错误类型 | 常见原因 | 客户端处理 |
| -------- | ------ | -------------------------------- | -------- |
| 400 | 请求错误或认证失败 | 不支持的 `grant_type`、缺少必填参数、手机号格式无效、密码错误、验证码错误、令牌过期、已轮换的旧 Refresh Token | 按 `error` 字段区分：`invalid_request` 检查参数，`invalid_grant` 提示用户重新认证 |
| 401 | 令牌无效 | 访问受保护资源时凭证缺失、无效、过期或已撤销；`invalid_client`（客户端身份无效） | 提示用户重新登录或重新创建令牌 |
| 429 | 请求过于频繁 | 同一手机号 60 秒内重复请求验证码 | 按 `error_description` 中的 `retry after N seconds` 等待后重试 |
| 502 | 网关错误 | 服务冷启动或上游暂时不可用 | 自动重试 |
| 503 | 服务不可用 | 服务或依赖暂时不可用 | 自动重试 |
| 504 | 网关超时 | 上游响应超时 | 自动重试 |

认证端点（`/oauth/token`）的错误遵循 RFC 6749 §5.2：一律返回 400，仅 `invalid_client` 返回 401。访问受保护资源返回 401 时携带 `WWW-Authenticate` 响应头（`Bearer` 或 `Bearer error="invalid_token"`，见 RFC 6750 §3）。

`grant_type=sms_code` 是私有扩展授权类型，非 RFC 6749 定义；错误码沿用标准集合（`invalid_request` / `invalid_grant` / `unsupported_grant_type`），账号停用时还会返回私有错误码 `account_disabled`。

### 5.1 服务冷启动

认证服务部署在阿里云函数计算（FC）上，数据库使用 RDS Serverless，并配置了空闲自动暂停。

长时间没有请求后，首次访问可能触发数据库唤醒：

1. 客户端发起认证请求。
2. 函数计算启动服务并连接数据库。
3. RDS Serverless 从暂停状态恢复，通常需要约 1 分钟。
4. 数据库唤醒时间可能超过网关超时限制。
5. 首次请求因此可能返回 HTTP 502、503 或 504。
6. 数据库恢复后，后续请求即可正常处理。

这类错误属于基础设施层面的暂时不可用，并不意味着用户名、密码或验证码错误。

### 5.2 客户端重试策略

遇到 HTTP 502、503 或 504 时，客户端应当：

- 提示「认证服务正在唤醒」。
- 间隔 3 秒自动重试，最多重试 3 次。
- 重试成功后继续原有认证流程，不要求用户重新输入凭证。
- 重试耗尽后提示用户稍后重试，不要将其判定为登录失败。

建议将重试机制封装在认证客户端内部，对上层业务屏蔽基础设施冷启动细节。

**官方客户端实现**

仓库内已有客户端实现：

| 客户端 | 集成方式 |
| ---------- | ------------------------------- |
| TypeScript | `quanttide-auth` 的 `AuthClient` |
| React | 通过 `react-quanttide-auth` 集成 |
| Lite | 内置登录页面 |
| Studio | 内置登录页面 |

以上官方客户端均已实现「3 次 × 3 秒」的冷启动重试逻辑。

## 6. 客户端集成参考

### 6.1 Python

```
import time

import requests


class AuthClient:
    def __init__(self, base_url: str):
        self.base_url = base_url.rstrip("/")
        self.session = requests.Session()

    def _request(self, method: str, path: str, **kwargs):
        url = f"{self.base_url}{path}"

        for attempt in range(4):
            response = self.session.request(
                method, url, timeout=30, **kwargs
            )

            # 502/503/504 = 冷启动唤醒，透明重试而不是登录失败
            if response.status_code in (502, 503, 504) and attempt < 3:
                time.sleep(3)
                continue

            response.raise_for_status()
            return response.json()

        raise RuntimeError("Authentication service unavailable")

    def login_password(self, username: str, password: str) -> dict:
        return self._request(
            "POST",
            "/oauth/token",
            data={
                "grant_type": "password",
                "username": username,
                "password": password,
            },
        )

    def send_sms(self, phone: str) -> dict:
        return self._request(
            "POST",
            "/oauth/sms/send",
            json={"phone": phone},
        )

    def login_sms(self, phone: str, code: str) -> dict:
        return self._request(
            "POST",
            "/oauth/token",
            data={
                "grant_type": "sms_code",
                "phone": phone,
                "code": code,
            },
        )

    def refresh_token(self, refresh_token: str) -> dict:
        # 返回值含新 refresh_token，调用方必须保存并覆盖旧值（轮换）
        return self._request(
            "POST",
            "/oauth/token",
            data={
                "grant_type": "refresh_token",
                "refresh_token": refresh_token,
            },
        )

    def get_userinfo(self, access_token: str) -> dict:
        return self._request(
            "GET",
            "/userinfo",
            headers={
                "Authorization": f"Bearer {access_token}"
            },
        )
```

以上为集成参考。生产客户端还应根据实际网络错误、超时和令牌生命周期完善异常处理。

### 6.2 Go

Go 客户端可以使用 `net/http` 和 `net/url` 实现。

```
type AuthClient struct {
    BaseURL    string
    HTTPClient *http.Client
}

func (c *AuthClient) LoginPassword(
    username, password string,
) (*Token, error) {
    data := url.Values{
        "grant_type": {"password"},
        "username":   {username},
        "password":   {password},
    }

    resp, err := c.HTTPClient.PostForm(
        c.BaseURL+"/oauth/token",
        data,
    )
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    // 检查状态码并解析令牌响应
    // 生产实现应统一处理 502/503/504 重试
    return parseToken(resp)
}

func (c *AuthClient) GetUserInfo(
    accessToken string,
) (*UserInfo, error) {
    req, err := http.NewRequest(
        "GET",
        c.BaseURL+"/userinfo",
        nil,
    )
    if err != nil {
        return nil, err
    }

    req.Header.Set(
        "Authorization",
        "Bearer "+accessToken,
    )

    resp, err := c.HTTPClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    return parseUserInfo(resp)
}
```

其中 `Token`、`UserInfo`、`parseToken` 和 `parseUserInfo` 需要由具体客户端实现。

## 7. 开发调试

开发环境默认使用 `ConsoleSender` 发送短信验证码。

验证码不会通过真实短信通道发送，而是直接输出到服务端日志，便于本地开发和联调。

开发人员可以：

1. 调用 `/oauth/sms/send` 请求验证码。
2. 查看认证服务日志，获取验证码。
3. 使用验证码调用 `/oauth/token`。
4. 获取 Access Token 后调用 `/userinfo` 验证认证结果。

生产环境应使用正式短信发送实现，不应将开发环境的验证码输出机制暴露给终端用户。

## 8. 接入约定

业务系统接入 `qtcloud-auth` 时，应遵循以下约定：

1. **统一认证入口**：所有业务系统通过认证服务获取用户身份，不重复建设账号密码认证逻辑。
2. **统一用户标识**：使用 `/userinfo` 返回的 `sub` 关联业务数据。
3. **令牌管理**：妥善保存 Access Token 和 Refresh Token，刷新后保存新返回的 Refresh Token（轮换），不在日志中输出完整令牌。
4. **认证与授权分离**：`qtcloud-auth` 负责确认用户身份，业务系统负责自身资源的访问控制。
5. **统一异常处理**：区分认证失败和基础设施暂时不可用，避免将冷启动错误误报为登录失败。
6. **优先复用官方客户端**：TypeScript、React、Lite 和 Studio 项目优先使用仓库已有实现，避免重复实现认证协议和重试逻辑。

---

**文档定位：** 本文描述 `qtcloud-auth` 对接方可使用的认证接口和客户端接入约定。服务端内部实现、部署架构及数据库运维细节不属于业务系统必须了解的内容。
