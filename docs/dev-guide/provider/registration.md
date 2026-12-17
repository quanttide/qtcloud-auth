# 建号与注册

回答的问题：谁能建号、通过什么门建号。总纲见[人机边界](../intro/boundary.md)。

## 现状（代码事实）

建号有三条路径：

- `POST /oauth/register`：用户名加密码注册，可选邮箱与手机号，只做格式与唯一性校验，注册即激活——没有验证码门，是免验证旁门。
- `POST /oauth/sms/register`：手机号 + 验证码 + 密码注册，验证码校验通过后以手机号为用户名建号并写入密码，`phone_verified` 置真——独立注册页的正门。
- `grant_type=sms_code`：手机验证码登录注册一体，无账号则验证码首登即建号，`phone_verified` 置真——保留给既有客户端与接口调用方。

## 决策：建号必须过手机验证码

验证码是人机门：没有真实手机收不到码，机器无法批量建号。免验证注册旁门关闭，注册统一走验证码门；lite 的独立注册页走 `POST /oauth/sms/register`，手机号、验证码与登录密码一次填齐，注册完成即可用密码登录。

落地采用方案 A（已实现）：环境开关 `REGISTRATION_DISABLED`，置真后 `POST /oauth/register` 返回 403 `access_denied`；Terraform 经 `var.registration_disabled` 注入，生产建议开启。`/oauth/sms/register` 是验证码门正门，不受该开关影响。

邮箱验证端点已存在（`POST /oauth/email/send`、`POST /oauth/email/verify`，只认登录态），本期不作为注册门。

## 决策记录

- 为什么用手机验证而不是邮箱：国内账号习惯是手机号加验证码。
- 为什么注册独立成端点 `/oauth/sms/register` 而不给 `/oauth/register` 加验证码：`/oauth/register` 是免验证旁门，生产已关闭且 toolkit 的 `register(username, password)` 依赖其现有语义；验证码注册另开正门，登录与注册分离。
- 为什么注册页要设置登录密码：验证码建的账号若没有密码，`/oauth/password/change` 需校验旧密码、密码登录也校验不过，下次只能验证码登录；注册时设置密码把登录闭环补齐。
- 为什么注册端点先验验证码再查手机号是否已注册：未持验证码不能拿注册端点探测手机号是否已注册；手机号已注册返回 409 `phone_taken`，引导去登录。
- 为什么不提供免验证注册：注册即激活的公开端点等于向任何机器开放建号，与敏感操作原则冲突。
- 为什么管理员代开账号暂不做：完整的做法是新增 `POST /admin/users` 并只认登录态，本期需求由验证码首登覆盖，原则与方案记录在[人机边界](../intro/boundary.md)。
