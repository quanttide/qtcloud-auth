# 量潮账号中心 Lite

用户的轻量自服务端：登录后只管自己的账号——看昵称/用户名/手机号/邮箱、改昵称、改密码。企业管理别人的账号走同仓 `src/studio`，钱包与支付属支付域。

Web 形态（不发小程序），React + Vite + TypeScript，遵循 `qtclass-lite` / `qtcloud-business-lite` 惯例；页面内容自 qtaccount（量潮账号中心）账号侧迁入。

## 开发

```bash
npm install
npm run dev      # 本地预览
npm run build    # tsc + vite 构建
npm run lint
npm test
```

## 结构

```
src/
├── routes.ts          # 路由路径的唯一来源（账号信息 / 访问令牌 / 修改密码 / 设备确认）
├── pages/             # Login / Register / Account / ChangePassword / Security / Activate
├── components/        # AppBar（顶部导航）/ BrandMark（品牌标识）
├── services/          # authClient 实例与邮箱/手机号验证等登录态写操作
└── App.tsx            # 登录闸门 + 路由装配
```

## 接口

后端是同仓 `src/provider`（qtcloud-auth 认证服务）：

| 动作 | 端点 |
|------|------|
| 登录 | `POST /oauth/token`（`grant_type=password`） |
| 注册（手机号验证码） | `POST /oauth/sms/send`、`POST /oauth/token`（`grant_type=sms_code`） |
| 账号信息 | `GET /userinfo` |
| 改昵称 | `POST /userinfo`（网关不支持 PATCH） |
| 改密码 | `POST /oauth/password/change` |
| 验证码 | `POST /oauth/email/send`、`POST /oauth/email/verify` |
| 绑定手机 | `POST /oauth/sms/send`、`POST /oauth/phone/bind` |
| 访问令牌 | `GET/POST /tokens`、`DELETE /tokens/:id` |
| 设备授权确认 | `POST /oauth/device/approve` |

服务地址经 `QTCLOUD_AUTH_BASE_URL` 注入（不带 `VITE_` 前缀，部署指向生产网关）；正式构建缺它直接失败。

## 部署

推送 `lite/*` tag → `.github/workflows/deploy-lite.yml`（Terraform → `npm ci` + `vite build` → 上传 OSS → 刷 CDN）：

- 线上：<https://lite.auth.cloud.quanttide.com>
- 桶：`qtcloud-auth-lite`（私有 + CDN 私有回源）；IaC 见 `manifests/terraform/lite.tf`
- 认证服务地址在构建期经 repo var `QTCLOUD_AUTH_BASE_URL` 注入（`VITE_` 前缀才进产物）
- 证书：三层子域，`*.quanttide.com` 泛域名不覆盖，须 acme.sh 单域名证书（reloadcmd `~/.acme.sh/deploy-cdn-cert-auth-cloud-lite.sh`）
