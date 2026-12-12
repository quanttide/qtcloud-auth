# CHANGELOG

## v0.1.0-alpha.1

- `login`：设备码登录（RFC 8628），打印短码与确认网址，轮询到确认后用登录态令牌换长期令牌（PAT），存本地凭据文件。
- `whoami`：用本地令牌问 `/userinfo`，打印昵称、用户名与身份云地址。
- `logout`：先在身份云上撤销对应令牌，再删本地记录；撤销失败也删本地，不留死链。
- 凭据存 `~/.config/quanttide/credentials.json`（0600），按身份云地址分节；`QTCLOUD_CREDENTIALS` 可改路径。
