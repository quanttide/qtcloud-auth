# 人机边界与敏感操作

安全决策的总纲：先明确威胁模型与原则，再读各主题的具体决策。

## 威胁模型

Agent（编码助手、自动化脚本）与管理员共用同一台机器、同一套命令行工具、同一份凭据。它能执行交互式 shell 能执行的一切，因此基于“机器上有什么”划出的边界全部失效；它也不需要窃取凭据——以管理员身份正常调用即可。

客户端约束（AGENTS.md、提示词、行为规范）只能降低概率，挡不住失误与越权，不作为防线。防线必须设在服务端。

## 敏感操作原则

开账号等敏感操作默认拒绝机器直做，完成操作的门由服务端把守，门的形式是只有人才能通过的验证：

- 建号必须持有真实手机收到的短信验证码，见[建号与注册](../provider/registration.md)。
- 需要交互式登录态的操作只认浏览器登录，长期令牌一律 401 `login_required`（`LoginOnlyMiddleware`）。

## 凭据分层（代码事实）

| 凭据 | 形态 | 存放 | 能过哪些门 |
|------|------|------|-----------|
| 登录态 JWT | RS256，7 天 | 浏览器会话，不落盘 | 全部端点 |
| 长期令牌（PAT） | `qtpat_` 前缀不透明串，可撤销 | CLI 凭据文件（`~/.config/quanttide/credentials.json`） | 仅挂 `AuthMiddleware` 的端点 |

分层的关键效果是命令行侧拿不到登录态 JWT，由此形成四条硬边界：

- CLI 凭据文件只存 PAT，不存密码与登录态 JWT；命令行侧拿不到 JWT，只认登录态的门对命令行天然有效。
- PAT 不能铸 PAT、不能批准设备授权（`POST /tokens`、`POST /oauth/device/approve` 为 LoginOnly，401 `login_required`）。
- 运维端点（`/admin/...`）鉴权 fail-closed，只认含 `admin` 权限角色的 JWT，PAT 过不了 `parseToken`；`X-Admin-Token` 共享口令为兼容路径，生产未注入即关闭（403）。
- 停用账号的令牌立即失效，`AuthMiddleware` 校验 `is_active`。

## 已知风险与推迟的决策

- `POST /oauth/password/change` 只挂 `AuthMiddleware`，收 PAT：持有某人 PAT 的机器侧程序可改其密码再登录拿 JWT，若该账号有 `admin` 角色则成为管理员。待办是收紧为 LoginOnly。
- 管理员代开账号端点（`POST /admin/users`，LoginOnly）讨论过，本期不做；原则保留，需要时按此实现。

速率类防线已全部落地：建号旁门关闭（`REGISTRATION_DISABLED`，见[建号与注册](../provider/registration.md)）、密码失败锁定（见[登录与令牌](../provider/login.md)）、验证码日配额（见[验证码](../provider/verification-code.md)）。

身份事实出口是 `EVENTS_BUS` 事件总线：建号、更新、删除等事实经 EventBridge 发布，订阅方可做异常量告警，是行为边界的兜底观测。

## 决策记录

- 为什么门设在服务端：客户端约束挡不住失误与越权；服务端验证（验证码、登录态）不依赖调用方自觉。
- 为什么 CLI 只存 PAT：PAT 可单独撤销，泄露影响可控；JWT 不落盘使只认登录态的门对命令行自动生效。
- 为什么不靠卸工具或不放凭据来防 Agent：日常工作要求工具与凭据就在本机，此路不通；能依赖的只有服务端行为边界与身份事实出口。
