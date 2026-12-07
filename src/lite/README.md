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
├── routes.ts          # 路由路径的唯一来源（账号信息 / 修改密码）
├── pages/             # Login（登录）/ Account（账号信息）/ ChangePassword（修改密码）
├── components/        # AppBar（微信式外壳，右侧登出）
├── services/          # authService（登录、登出、token）/ accountApi（账号信息、改密码）
└── App.tsx            # 登录闸门 + 路由装配
```

## 接口

后端是同仓 `src/provider`（qtcloud-auth 认证服务）：

| 动作 | 端点 |
|------|------|
| 登录 | `POST /oauth/token`（`grant_type=password`） |
| 账号信息 | `GET /userinfo` |
| 改昵称 | `POST /userinfo`（网关不支持 PATCH） |
| 改密码 | `POST /oauth/password/change` |

服务地址经 `VITE_QTCLOUD_AUTH_BASE_URL` 注入（部署指向生产网关），未注入时默认本地 `http://localhost:8080`。

## 部署

推送 `lite/*` tag → `.github/workflows/deploy-lite.yml`（Terraform → `npm ci` + `vite build` → 上传 OSS → 刷 CDN）：

- 线上：<https://lite.auth.cloud.quanttide.com>
- 桶：`qtcloud-auth-lite`（私有 + CDN 私有回源）；IaC 见 `manifests/terraform/lite.tf`
- 认证服务地址在构建期经 repo var `QTCLOUD_AUTH_BASE_URL` 注入（`VITE_` 前缀才进产物）
- 证书：三层子域，`*.quanttide.com` 泛域名不覆盖，须 acme.sh 单域名证书（reloadcmd `~/.acme.sh/deploy-cdn-cert-auth-cloud-lite.sh`）
