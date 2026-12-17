# 用户指南 · 验证码登录

## 1. 流程总览

验证码登录让用户只凭手机号与短信验证码完成登录，无需密码；手机号未注册时自动创建账号。整个过程分为发码与验码两段，全程时序如下：

```mermaid
sequenceDiagram
    actor 用户
    participant 客户端 as 客户端（如 lite）
    participant Provider as qtcloud-auth
    participant 短信平台 as 短信平台
    participant 手机 as 用户手机

    用户->>客户端: 输入手机号，请求发送验证码
    客户端->>Provider: POST /oauth/sms/send {phone}
    Provider->>Provider: 生成 6 位验证码，写入共享存储（5 分钟有效、一次性）
    Provider->>短信平台: 按签名与模板下发短信
    短信平台->>手机: 送达验证码短信
    用户->>手机: 查看验证码
    用户->>客户端: 输入验证码
    客户端->>Provider: POST /oauth/token grant_type=sms_code
    Provider->>Provider: 校验验证码（未过期、未使用、账号未停用）
    Provider-->>客户端: 200 access_token + refresh_token
    Note over Provider,客户端: 手机号未注册时自动建号（验证码首登建号）
```

## 2. 接口说明

验证码登录分两个步骤，均以 `https://api.quanttide.com/qtcloud-auth` 为服务地址。

### 2.1 发送验证码

```http
POST /oauth/sms/send
Content-Type: application/json

{
  "phone": "13800138000"
}
```

成功响应：

```json
{
  "message": "code sent"
}
```

### 2.2 验证码换令牌

```http
POST /oauth/token
Content-Type: application/x-www-form-urlencoded

grant_type=sms_code&phone=13800138000&code=123456
```

成功后返回与密码登录相同结构的令牌响应，有效期一致（Access Token 7 天、Refresh Token 30 天，刷新轮换规则见接入指南）。

`grant_type=sms_code` 是私有扩展授权类型：验证码 5 分钟内有效、用后即废；手机号未注册时自动创建账号并完成登录，客户端不需要区分手机号是否已注册。

## 3. 频率与配额

发短信是花钱的动作，滥发即短信轰炸，服务端对发码动作有三道闸：

- 同一手机号 60 秒内只能发送一次；
- 同一手机号每天最多 10 条；
- 同一来源 IP 每天最多 50 条。

超限统一返回 429 `rate_limit`，重发间隔场景的 `error_description` 带 `retry after N seconds` 供客户端倒计时。

## 4. 错误处理

| HTTP 状态码 | error | 场景 |
| :-- | :-- | :-- |
| 400 | `invalid_request` | 手机号格式无效、缺少参数 |
| 400 | `invalid_grant` | 验证码错误、已过期或已被使用 |
| 429 | `rate_limit` | 触发重发间隔或日配额 |
| 400 | `account_disabled` | 账号已停用 |

## 5. lite 上的验证码旅程

lite 的登录页只做账号密码登录；注册独立成页，入口在登录页的“注册”链接上。注册页收集手机号、验证码与登录密码：输入手机号点“发送验证码”→ 手机收到短信后输入验证码 → 设置密码后点“注册”，服务端走 `POST /oauth/sms/register` 校验验证码并建号（写密码、置 `phone_verified`），注册成功即登录，之后可用手机号 + 密码登录。手机号已注册时返回 409 `phone_taken`，提示用户直接登录。

验证码链路也用于账号页的手机号绑定与验证（存量账号补验手机的通路）：账号页点“绑定”→ 输入手机号点“发验证码”→ 手机收到短信后输入验证码 → 点“确认绑定”，服务端校验通过后写入手机号并置 `phone_verified=true`。绑定是登录态操作（长期令牌一律拒绝），验证码在人机门位置——只有真实手机收到验证码才能完成绑定。绑定后的手机号即可按第 2 节走验证码登录。

## 6. 端到端测试口径

短信与手机侧在测试中以模拟流程代替：provider 以 `SMS_TEST_CODE` 固定验证码、短信驱动为 `console`（验证码打日志，不真发短信），手机收到验证码这一步由测试代为输入。完整旅程测试见 `tests/test_lite_system.py`，运行方式：

```bash
bash scripts/run-lite-system-tests.sh
```

测试环境使用独立 SQLite 测试库，与生产数据隔离。
