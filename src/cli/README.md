# qtcloud-auth

量潮身份云命令行。用设备码登录（RFC 8628），本地只留长期令牌。

## 为什么是设备码

命令行不能开浏览器、收不到重定向，也绝不应当让用户把密码交给它。设备码把「确认」放到用户自己的浏览器里：命令行列短码，人在 lite 的 `activate` 页对照确认，命令行拿到一次登录态令牌，立刻换成长期令牌（PAT）存本地，登录态令牌丢掉。

## 用法

```bash
qtcloud-auth login            # 领短码 → 浏览器确认 → 存长期令牌
qtcloud-auth login --name 工作机
qtcloud-auth whoami           # 本地令牌问身份云：这是谁
qtcloud-auth logout           # 身份云上撤销，本地记录删掉

# 服务账号（OAuth 客户端）管理：需管理员账号的本地 PAT
qtcloud-auth clients list
qtcloud-auth clients get <client_id>
qtcloud-auth clients create --name qtclass-provider --scopes pay:provider --audiences qtcloud-pay
qtcloud-auth clients disable <client_id>
qtcloud-auth clients enable <client_id>
qtcloud-auth clients rotate-secret <client_id>
```

全局 `--json` 可输出 JSON。身份云地址默认走网关 `https://api.quanttide.com/qtcloud-auth`，用 `--base` 或 `QTCLOUD_AUTH_BASE_URL` 改。服务冷启动时网关可能返回 502/503/504，客户端会自动重试 3 次 × 3 秒。

## 凭据

存 `~/.config/quanttide/credentials.json`（权限 0600），按身份云地址分节，一条一个令牌：

```json
{
  "https://api.quanttide.com/qtcloud-auth": {
    "token": "qtpat_…",
    "name": "qtcloud-auth cli @ 主机名",
    "created_at": "1765545000"
  }
}
```

`QTCLOUD_CREDENTIALS` 可指向别的路径（多身份云、测试用）。文件里只有 PAT，没有密码，也没有登录态 JWT。

## 开发

```bash
cd src/cli
cargo test
cargo clippy --all-targets -- -D warnings
cargo fmt --check
cargo install --path .
```

## 许可

[Apache 2.0](../../LICENSE)
