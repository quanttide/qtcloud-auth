# qtcloud-auth studio · 量潮身份云管理后台

企业管理账号信息的后台系统（Flutter 客户端，配合 `src/provider` 认证服务使用）。

## 定位

- 面向企业管理员，管理账号体系：用户、角色、权限等
- 后端为同仓 `src/provider`（qtcloud-auth 认证服务），本客户端经 API 调用
- 普通用户的账号前台是同仓 `src/lite`（`lite.auth.cloud.quanttide.com`），与本后台分工：后台管别人，前台管自己

## 功能

- 系统账号管理：管理员账号登录后列出系统里的全部账号（账号、昵称、手机号、邮箱、状态、角色、创建时间），可从工具栏刷新；支持按账号 / 昵称 / 手机号 / 邮箱搜索，按状态、角色、邮箱验证筛选（前端过滤，不新增接口参数）
- 服务账号管理：左侧导航进入「服务账号」，支持列出 OAuth 客户端、创建服务账号（`client_credentials` / scopes / audiences）、停用/启用与轮换 secret；secret 只在创建或轮换后的弹窗展示一次，关闭后不可再查看
- 账号操作：调整或撤销管理员角色、修改用户名与邮箱、删除账号；菜单按账号维护与危险操作分组，修改操作需二次确认。当前登录账号不能改自己的角色或删除自己，不能撤销或删除最后一个有效管理员（服务端同步保护）。启用状态当前只读（provider 未提供启停端点）
- 唤醒重试：登录遇网关 5xx（数据库冷启动）时隔 3 秒自动重试，最多 3 次，期间提示「认证服务正在唤醒」

视觉上与同仓 lite 共用品牌主色、状态色与圆角 token（见 `lib/theme.dart` 与 `src/lite/src/index.css`），页面骨架按管理后台定位独立实现：左侧导航（品牌与模块入口，桌面可折叠、窄屏转抽屉）+ 顶栏 + 主内容区。

数据来自 provider 的 `GET /admin/users`（需管理员角色或共享 `X-Admin-Token`）；非管理员登录会在账号页提示「需要管理员权限」。写操作使用 `GET /userinfo` 识别当前账号，并调用 `PUT /admin/users/{login}/role`、`PUT /admin/users/{login}/username`、`PUT /admin/users/{login}/email` 与 `DELETE /admin/users/{login}`。

## 部署

推送 `studio/*` tag 触发 `.github/workflows/deploy-studio.yml`：quality-gates（format/analyze/test）→ Terraform（`manifests/terraform/studio.tf`：私有 OSS 桶 `qtcloud-auth-studio` + CDN 私有回源 + 根路径改写 + 强制 HTTPS + DNS CNAME）→ `flutter build web`（`--dart-define=QTCLOUD_AUTH_BASE_URL` 取自 repo var）→ ossutil 上传（入口文件 no-cache）→ 刷新 CDN。

线上地址：<https://studio.auth.cloud.quanttide.com/>（`studio.auth.cloud` 为三层子域，证书由 acme.sh DNS-01 单域名签发，续期 reloadcmd 为 `~/.acme.sh/deploy-cdn-cert-auth-cloud-studio.sh`）。

## 开发

```bash
flutter pub get
flutter run -d linux --dart-define=QTCLOUD_AUTH_BASE_URL=http://localhost:8080
flutter analyze && flutter test
```

## 测试

- `test/`：单元与组件测试（`flutter test`）。
- `integrated_test/`：真实 Provider 集成测试，运行 `bash ../../scripts/run-studio-integrated-tests.sh`。
- 根目录 `tests/`：Playwright 系统测试，运行 `bash ../../scripts/run-studio-system-tests.sh`。
