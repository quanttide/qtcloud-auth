# 建号与注册

回答的问题：谁能建号、通过什么门建号。总纲见[人机边界](../intro/boundary.md)。

## 现状（代码事实）

建号有两条路径：

- `POST /oauth/register`：用户名加密码注册，可选邮箱与手机号，只做格式与唯一性校验，注册即激活——没有验证码门，是免验证旁门。
- `grant_type=sms_code`：手机验证码登录注册一体，无账号则验证码首登即建号，`phone_verified` 置真——国内习惯的正门。

## 决策：建号必须过手机验证码

验证码是人机门：没有真实手机收不到码，机器无法批量建号。免验证注册旁门关闭，注册统一走验证码首登建号，需要密码的账号注册后经 `/oauth/password/change` 设置。

落地采用方案 A（已实现）：环境开关 `REGISTRATION_DISABLED`，置真后 `POST /oauth/register` 返回 403 `access_denied`；Terraform 经 `var.registration_disabled` 注入，生产建议开启。方案 B（register 必须带验证码）不再需要。

邮箱验证端点已存在（`POST /oauth/email/send`、`POST /oauth/email/verify`，只认登录态），本期不作为注册门。

## 决策记录

- 为什么用手机验证而不是邮箱：国内账号习惯是手机号加验证码。
- 为什么验证码首登建号即可：验证码本身就是人工确认，建号与验证一步完成，无需第二道流程。
- 为什么不提供免验证注册：注册即激活的公开端点等于向任何机器开放建号，与敏感操作原则冲突。
- 为什么管理员代开账号暂不做：完整的做法是新增 `POST /admin/users` 并只认登录态，本期需求由验证码首登覆盖，原则与方案记录在[人机边界](../intro/boundary.md)。
