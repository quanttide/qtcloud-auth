# qtcloud-auth studio · 量潮身份云管理后台

企业管理账号信息的后台系统（Flutter 客户端，配合 `src/provider` 认证服务使用）。

## 定位

- 面向企业管理员，管理账号体系：用户、角色、权限等
- 后端为同仓 `src/provider`（qtcloud-auth 认证服务），本客户端经 API 调用
- 普通用户的账号前台是同仓 `src/lite`（`lite.auth.cloud.quanttide.com`），与本后台分工：后台管别人，前台管自己

## 功能

- 系统账号：管理员账号登录后列出系统里的全部账号（账号、昵称、手机号、邮箱、角色、创建时间），可从工具栏刷新
- 唤醒重试：登录遇网关 5xx（数据库冷启动）时隔 3 秒自动重试，最多 3 次，期间提示「认证服务正在唤醒」

数据来自 provider 的 `GET /admin/users`（需管理员角色或共享 `X-Admin-Token`）；非管理员登录会在账号页提示「需要管理员权限」。

## 部署

推送 `studio/*` tag 触发 `.github/workflows/deploy-studio.yml`：quality-gates（format/analyze/test）→ Terraform（`manifests/terraform/studio.tf`：私有 OSS 桶 `qtcloud-auth-studio` + CDN 私有回源 + 根路径改写 + 强制 HTTPS + DNS CNAME）→ `flutter build web`（`--dart-define=QTCLOUD_AUTH_BASE_URL` 取自 repo var）→ ossutil 上传（入口文件 no-cache）→ 刷新 CDN。

线上地址：<https://studio.auth.cloud.quanttide.com/>（`studio.auth.cloud` 为三层子域，证书由 acme.sh DNS-01 单域名签发，续期 reloadcmd 为 `~/.acme.sh/deploy-cdn-cert-auth-cloud-studio.sh`）。

## 开发

```bash
flutter pub get
flutter run -d linux --dart-define=QTCLOUD_AUTH_BASE_URL=http://localhost:8080
flutter analyze && flutter test
```
