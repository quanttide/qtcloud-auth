# CHANGELOG

## [0.1.4-alpha.2] - 2027-01-02

### 变更

- 预发布构建注入 staging 基址：`QTCLOUD_AUTH_BASE_URL=https://api.quanttidetech.com/qtcloud-auth`，不再打正式接口

## [0.1.4-alpha.1] - 2027-01-02

### 变更

- 预发布环境适配：部署触发改为 GitHub Release（pre-release → staging），预发布域名 quanttidetech.com、issuer `https://api.quanttidetech.com/qtcloud-auth`；构建期认证服务地址按环境注入


## [0.1.3] - 2026-12-17

- 0.1.3 正式版，代码与 `0.1.3-rc.3` 一致，无新增变更。自 `0.1.2` 起累积的能力自本版起按正式版维护：登录与注册分离（登录页只做账号密码登录，注册独立成页），注册页手机号 + 短信验证码 + 设置登录密码（`POST /oauth/sms/register`），注册后可用手机号 + 密码登录。

## [0.1.3-rc.3] - 2026-12-17

### 新增

- 注册页支持设置登录密码：手机号 + 短信验证码 + 设置密码 / 确认密码，经 `POST /oauth/sms/register` 建号并登录，注册后可用手机号 + 密码登录；手机号已注册提示“该手机号已注册，请直接登录”。

## [0.1.3-rc.2] - 2026-12-17

### 变更

- 登录与注册分离：登录页恢复账号密码登录，注册独立成页（手机号 + 短信验证码，验证码首登建号）；登录页提供“注册”入口，注册页提供“登录”入口。

## [0.1.3-rc.1] - 2026-12-17

### 新增

- 登录页新增“验证码登录 / 注册”入口：手机号 + 短信验证码（`grant_type=sms_code`），未注册手机号验证后自动建号；保留账号密码登录，顶部可切换。

## [0.1.2] - 2026-12-16

- 0.1.2 正式版，代码与 `0.1.2-rc.3` 一致，无新增变更。自 `0.1.1` 起累积的能力自本版起按正式版维护：界面整体重写与统一品牌外壳、账号中心收敛为“个人资料 / 账号安全”两页、设备授权确认独立版式、个人资料页支持更换 / 绑定手机号与邮箱。

## [0.1.2-rc.3] - 2026-12-16

### 新增

- 个人资料页支持更换手机号与邮箱：已绑定手机号提供“换绑”，邮箱提供“更换”（无邮箱时“绑定邮箱”）；换邮箱走新邮箱验证码校验，切换后新邮箱可用登录、旧邮箱失效。

## [0.1.2-rc.2] - 2026-12-16

### 修复

- 主色恢复品牌靛蓝（`--primary: #4f46e5`），去掉上一版引入的微信绿；品牌标识底色同步，与 favicon 一致。

## [0.1.2-rc.1] - 2026-12-16

### 变更

- 账号中心按新信息架构改造：顶部导航收敛为「个人资料 / 账号安全」两页，访问令牌从独立页改为账号安全页主体，旧路由 `/tokens` 重定向到 `/security`。
- 设备授权确认页改用独立版式，不显示顶部导航与底部标签栏；未登录时保留原始地址，登录后自动回到授权页。
- 个人资料页整合资料卡、联系方式（用户名 / 手机号 / 邮箱）验证交互与账号安全快捷入口。

## lite/v0.1.2-beta.2 - 2026-12-16

### 变更

- 账号信息页调整信息层次：个人资料卡置顶为身份区，基础信息作为主内容，访问令牌与修改密码收进“账号安全”区。
- 访问令牌页按有效 / 历史分组；撤销增加展示令牌名称与后果说明的二次确认，可取消。
- 修改密码页补充密码安全提示，成功页提供返回账号信息与管理访问令牌两个入口。
- 设备授权确认页改为独立授权版式，突出风险提示与拒绝操作，短码输入加大。
- 整体收敛视觉：移除背景渐变、导航玻璃模糊与按钮 / 头像渐变，改为纯色表面与统一边框。
- 同步更新 `docs/api-references/lite.md` 的 ASCII 页面描述。

## lite/v0.1.2-beta.1 - 2026-12-16

### 变更

- 界面整体重写：统一品牌外壳与顶部导航（账号信息 / 访问令牌 / 修改密码），登录、账号信息、修改密码、访问令牌、设备授权确认五页改用卡片式布局与一致的表单、按钮、提示样式，适配窄屏。
- 账号页补手机号绑定 / 验证流程：未绑定时显示软提示与绑定入口，已绑定未验证时可重新发码验证；`phone_verified` 缺失（老服务端）时不推断状态、不给入口。

## 0.1.2-alpha.4 - 2026-12-15

- 依赖升 `quanttide-auth` `0.1.2`、`react-quanttide-auth` `0.1.2`：登录凭证错误兼容服务端 400 `invalid_grant`（保留旧版 401），登录失败提示仍是「账号或密码错误」。

## lite/v0.1.2-alpha.3

- 依赖固定 `quanttide-auth` `0.1.1`、`react-quanttide-auth` `0.1.1`（都写死版本）。
- 身份云地址改由 `QTCLOUD_AUTH_BASE_URL` 注入：`vite.config.ts` 的 `injectEnv` 映射进产物，正式构建缺项直接失败；变量名不带 `VITE_` 前缀。

## lite/v0.1.2-alpha.2

- 邮箱验证改走 SDK：`quanttide-auth` 升到 `0.1.0-beta.2`、`react-quanttide-auth` 升到 `0.1.0-alpha.9`，删掉上版的页内 `fetch` 兜底与 `email_verified` 类型断言。
- 限流提示仍由本页负责：服务端只回英文 `retry after 60 seconds`，页面按 429 换成中文。
- 邮箱验证状态单独成元素，不再与邮箱地址拼在同一个文本里。

## 0.1.2-alpha.1

- 账号信息页接上邮箱验证：未验证时给出「验证」入口，发码→填码两步完成；发码与验码都只走登录态接口，收件地址由服务端取，前端不传。同址 60 秒限流提示为中文。
- 发码与验码暂用页内 fetch 而非 SDK 方法：toolkit 的 `sendEmailCode` / `verifyEmail` 已在仓库里，等新版本上 npm 后换回 SDK 调用。

## [0.1.1-alpha.1]

### 新增

- 设备授权确认页（`/activate`）：命令行、连接器这类开不了浏览器的客户端发起授权后，用户在这里对照短码确认或拒绝。短码从地址带参、也容错手敲（`WDJB MJHT`、`wdjbmjht` 都认）；确认与拒绝都调 `POST /oauth/device/approve`，带登录态。

## [0.1.0] - 2026-12-09

首个正式版，站点与 `0.1.0-beta.5` 一致，无新增变更。登录、账号信息、修改密码、访问令牌四个页面自本版起按正式版维护。

## [0.1.0-beta.5] - 2026-12-08

### 新增

- 访问令牌页（`/tokens`）：给浏览器之外的客户端（连接器、Agent、CI）建令牌、看列表、撤销。明文只在创建成功那一屏出现一次（服务端只存哈希），列表给前缀/状态/到期/最近使用；创建与撤销走 `quanttide-auth@0.1.0-alpha.7` 的 `createToken`/`listTokens`/`revokeToken`
- 账号页加入口「访问令牌」

## [0.1.0-beta.4] - 2026-12-08

### 变更

- 登录态改用 `react-quanttide-auth`（`AuthProvider` + `useAuth`）：App 的登录闸门、AppBar 退出、Login 的 `login`、Account 的账号信息与重试全部走同一份登录态，页面不再各自持有 token 与 `fetchUserInfo`；`services/auth.ts` 只剩改昵称/改密码要用的客户端实例
- 核心包升 `quanttide-auth@0.1.0-alpha.6`：token 存储键统一为 `quanttide-auth-jwt`；注册与报错本地化由包提供（本页无注册入口，随包同步版本）

## [0.1.0-beta.3] - 2026-12-08

### 变更

- 升 `quanttide-auth@0.1.0-alpha.4`：登录凭证错误统一提示「账号或密码错误」，不再显示服务端那份两百多字符的英文 OAuth 原文

## [0.1.0-beta.2] - 2026-12-08

### 变更

- 升 `quanttide-auth@0.1.0-alpha.3`：唤醒提示改用包提供的 `RetryInfo.hint` 与 `WAKING_HINT`——页面不再自写文案，口径随包统一

- 升 `quanttide-auth@0.1.0-alpha.2`：唤醒重试期经页面 `onRetry` 重新显示「第 n/N 次重试」（不再是一句干等的「登录中…」）；账号信息页与改密页删掉 `hasToken()` 预判分支，改由包抛 401「未登录」统一处理；登录失败信息不再被吞成 `HTTP 401`

## [0.1.0-beta.1] - 2026-12-08

### 变更

- 登录接入收进 toolkit：删除手写的 `services/authService.ts` 与 `services/accountApi.ts`，改用 `quanttide-auth` 包（npm `0.1.0-alpha.1`）的 `AuthClient` 单例；唤醒重试（502/503/504 × 3 次 3 秒）由包内提供，页面只处理最终结果

## [0.1.0-alpha.2] - 2026-12-08

### Fixed

- 登录遇网关 502/503/504（共享 RDS Serverless 冷启动唤醒超网关超时）不再直接报「登录失败」：提示「认证服务正在唤醒」并自动重试，最多 3 次、间隔 3 秒

## [0.1.0-alpha.1] - 2026-12-07

### 部署

- 上站 `lite.auth.cloud.quanttide.com`：`lite/*` tag → `deploy-lite.yml`（Terraform 建桶/CDN/DNS → `npm ci` + `vite build` → OSS → 刷 CDN）
- 构建期注入 `VITE_QTCLOUD_AUTH_BASE_URL`（repo var `QTCLOUD_AUTH_BASE_URL`）

### Changed

- `src/lite` 换成 lite 家族惯例的 React + Vite + TypeScript 脚手架（eslint / vitest / tsconfig 照 `qtcloud-business-lite`），下线 Flutter 客户端（git 里可回溯）
- 页面自 qtaccount 账号侧迁入：登录闸门（未登录进登录页）、账号信息（昵称可编辑）、修改密码（至少 6 位且两次一致）

### 接口

- 沿用 qtcloud-auth provider：`POST /oauth/token`、`GET /userinfo`、`POST /userinfo`（改昵称）、`POST /oauth/password/change`
- 服务地址经 `VITE_QTCLOUD_AUTH_BASE_URL` 注入，未注入默认 `http://localhost:8080`
