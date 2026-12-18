# qtcloud-auth 部署选型（IaC）

依据 qtcloud-auth 开发运维指南（[docs/dev-guide/intro/index.md](../../docs/dev-guide/intro/index.md)），部署方案对齐 qtcloud-pay 已落地选型（阿里云 RDS Serverless + FC 容器镜像 + 统一 API 网关预留），作为 Terraform 基础设施代码的设计依据。

## 部署选型

| 维度 | 选型 | 说明 |
|------|------|------|
| 数据库 | 阿里云 RDS Serverless（PostgreSQL） | 系统级共享实例（由 quanttide-platform 管理）；provider 已支持 GORM 方言切换（开发 SQLite / 生产 PostgreSQL） |
| 服务计算 | FaaS（函数计算）+ 容器镜像 | Dockerfile 构建镜像，双通道发布（Docker Hub 对外分发 + 阿里云 ACR 同地域直拉，FC 中国区拉不到 Docker Hub）；服务无需常驻、按调用计费 |
| 存储与网络 | 随计算/数据库一并解决 | VPC 内网互通（RDS ↔ FC） |
| API 网关 | **预留（系统层面统一规划）** | 统一 `api.quanttide.com`，路径按应用名（如 `/qtcloud-auth`）；不在本应用 IaC 范围内，由系统级网关统一接入 |

## 本 IaC 范围

- **系统级共享**（quanttide 体系统一管理，`quanttide-<env>` 命名）：VPC / 交换机 / 安全组、RDS 实例
- **应用级**（`qtcloud-auth-<env>` 命名）：数据库与账号（`qtcloud_auth`）、FC 函数与默认角色
- **应用级前端**（`lite.tf`）：lite 站（量潮账号中心）的 OSS 桶 `qtcloud-auth-lite`、CDN 域名 `lite.auth.cloud.quanttide.com`、DNS CNAME
- **应用级前端**（`studio.tf`）：studio 管理后台的 OSS 桶 `qtcloud-auth-studio`、CDN 域名 `studio.auth.cloud.quanttide.com`、DNS CNAME
- **应用级事件出口**（`events.tf`）：EventBridge 自定义总线（身份事实事件）+ 给 FC 角色的 `PutEvents` 最小权限策略
- **应用级日志**（`logs.tf`）：SLS 日志项目 `qtcloud-auth-<env>` 与 logstore `fc-logs`（FC 运行日志投递）+ 给 FC 角色的最小写日志权限
- **不含** API 网关（系统层面预留）

## 运行时配置（注入 FC 环境变量）

对齐 provider 运行时约定（[src/provider/cmd/server/main.go](../../src/provider/cmd/server/main.go)）：

| 环境变量 | 来源 | 说明 |
|----------|------|------|
| `JWT_PRIVATE_KEY` | `var.jwt_private_key` | RS256 签名私钥，`base64(PEM)` 单行，生产必须显式配置 |
| `ADMIN_PASSWORD` | `var.admin_password` | 种子管理员密码，生产必须显式配置 |
| `SMS_DRIVER` | `var.sms_driver` | `console` 输出到日志，`aliyun` 走阿里云短信，对接参考 [aliyun-sms-integration](../../../../data/library/aliyun-sms-integration.md) |
| `SMS_SIGN_NAME` | `var.sms_sign_name` | 短信签名（必填变量，CI 经 `secrets.SMS_SIGN_NAME` 注入，仓库不保存具体值） |
| `SMS_TEMPLATE_CODE` | `var.sms_template_code` | 验证码模板 ID（必填变量，CI 经 `secrets.SMS_TEMPLATE_CODE` 注入，模板参数 `${code}`） |
| `SMS_ACCESS_KEY_ID` / `SMS_ACCESS_KEY_SECRET` | `var.sms_access_key_id` / `var.sms_access_key_secret` | 短信 AccessKey（复用 org 的 `ALIYUN_ACCESS_KEY_ID/SECRET`，CI 注入 `TF_VAR_sms_access_key_*`） |
| `EMAIL_DRIVER` | `var.email_driver` | `console` 输出到日志，`aliyun` 走阿里云邮件推送（DirectMail） |
| `EMAIL_ACCOUNT_NAME` / `EMAIL_FROM_ALIAS` | `var.email_account_name` / `var.email_from_alias` | 发信地址（`noreply@notify.quanttide.com`，发信子域 `notify.quanttide.com` 与主域飞书邮箱隔离）与发件人显示名 |
| `EMAIL_ACCESS_KEY_ID` / `EMAIL_ACCESS_KEY_SECRET` | `var.email_access_key_id` / `var.email_access_key_secret` | 邮件推送 AccessKey（复用 org 的 `ALIYUN_ACCESS_KEY_ID/SECRET`，CI 注入 `TF_VAR_email_access_key_*`） |
| `REGISTRATION_DISABLED` | `var.registration_disabled` | `true` 关闭免验证注册旁门（`/oauth/register` 403），建号统一走验证码首登；生产建议 `true` |
| `DEVICE_ACTIVATE_URL` | `var.device_activate_url` | 设备授权确认页地址，指向 lite 自服务页 |
| `OIDC_ISSUER` | `var.oidc_issuer` | OIDC issuer（浏览器可达的对外根地址，默认 `https://api.quanttide.com/qtcloud-auth`）；发现文档、id_token `iss` 与授权端点由其拼接，勿填 FC 内网触发器地址 |
| `DB_DRIVER` / `DATABASE_URL` | RDS 资源自动生成 | 对齐共享 RDS 方案，provider 已支持（GORM） |
| `EVENTS_BUS` | `alicloud_event_bridge_event_bus.this` | 事件总线名（events.tf 建），留空则不发事件 |
| `EVENTS_REGION` | `var.region` | 总线所在地域 |
| `ALIBABA_CLOUD_ECS_METADATA` | `alicloud_ram_role.fc.role_name` | SDK 默认凭证链从元数据服务取本角色临时凭证（PutEvents 所需），不向容器注入 AK |

## 使用

```sh
terraform init \
  -backend-config="bucket=quanttide-terraform-state" \
  -backend-config="key=qtcloud-auth/terraform.tfstate" \
  -backend-config="region=cn-hangzhou"
terraform plan -var-file=terraform.tfvars
terraform apply -var-file=terraform.tfvars
```
