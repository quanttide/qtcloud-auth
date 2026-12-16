# 命令行参考

`qtcloud-auth` 是量潮身份云命令行工具，Cargo 包名为 `qtcloud-auth-cli`。它用设备授权（RFC 8628）登录，本地只保存长期令牌（PAT），提供 `login`、`whoami`、`logout` 三个子命令。

## 安装

从源码安装：

```bash
cargo install --path src/cli
```

当前 GitHub Release 不附带预编译二进制。

## 全局参数

`--base <BASE>` 指定身份云地址，也可通过环境变量 `QTCLOUD_AUTH_BASE_URL` 设置，默认 `https://api.quanttide.com/qtcloud-auth`。该参数对所有子命令生效；地址末尾的 `/` 会被去掉，本地凭据按去掉斜杠后的地址分节。

`--version` 打印命令行版本，`--help` 打印帮助。

## login

```bash
qtcloud-auth login [--name <NAME>]
```

先用 `POST /oauth/device_authorization` 领取设备码，请求携带 `client_id=qtcloud-auth-cli` 与 `scope=openid records:write`。命令打印确认页地址与短码，等待人在浏览器确认；短码有效期由服务端响应中的 `expires_in` 决定。

确认后客户端轮询 `POST /oauth/token`（`grant_type=urn:ietf:params:oauth:grant-type:device_code`），拿到登录态令牌，再用它调用 `POST /tokens` 创建长期令牌（`expires_in_days=0`，不过期），最后把长期令牌写入本地凭据文件并打印路径与令牌前缀。

`--name` 指定长期令牌名称；不传时默认使用 `qtcloud-auth cli @ <主机名>`。主机名依次从 `HOSTNAME`、`COMPUTERNAME` 读取，都取不到时为 `unknown`。

## whoami

```bash
qtcloud-auth whoami
```

按 `--base` 从本地凭据取令牌，调用 `GET /userinfo` 打印当前账号。第一行显示名称，优先昵称，其次用户名，最后是 `sub`；其后在字段非空时依次输出用户名、邮箱与地址。

服务端返回 `email_verified` 时，邮箱后附“已验证”或“未验证”；返回 `is_active` 时输出账号状态。当前 provider 的 `/userinfo` 不返回这两个字段，此时只显示邮箱，不输出推断值。

## logout

```bash
qtcloud-auth logout
```

先调用 `GET /tokens` 列出本人长期令牌，找出前缀与本地令牌一致且未撤销的记录，再逐个调用 `DELETE /tokens/{id}` 撤销，最后删除本地记录并保存。本地没有对应地址的记录时打印提示并以状态码 0 退出。

若 `GET /tokens` 失败，命令打印提示并照常删除本地记录；若 `DELETE /tokens/{id}` 失败，命令报错退出，本地记录保留。

## 凭据文件

默认路径为 `~/.config/quanttide/credentials.json`，可用环境变量 `QTCLOUD_CREDENTIALS` 覆盖。文件按身份云地址分节，只存长期令牌，不存密码与登录态 JWT：

```json
{
  "https://api.quanttide.com/qtcloud-auth": {
    "token": "qtpat_…",
    "name": "qtcloud-auth cli @ host",
    "created_at": "1765545000"
  }
}
```

`name` 为令牌名称，`created_at` 为写入时的 Unix 秒时间戳（字符串）。在 Unix 平台上文件权限为 `0600`，目录不存在时自动创建。

## 错误与重试

遇到网关 `502`、`503` 或 `504` 时，客户端认为认证服务正在冷启动，在标准错误输出重试提示并每隔 3 秒重试一次，最多重试 3 次；重试耗尽后提示“认证服务正在唤醒…请稍后再试”，不按登录失败处理。该重试覆盖所有 HTTP 调用。

其他失败以非零状态码退出并输出错误信息，格式包括：

- `还没登录，先跑 qtcloud-auth login`：本地没有当前地址的凭据；
- `身份云返回错误：<code>：<description>`：服务端返回结构化错误；
- `请求失败：<reason>`：网络或网关失败；
- `读写凭据失败：<reason>`：凭据文件读写或解析失败；
- `登录没完成：<reason>`：设备码过期或其他登录流程失败。
