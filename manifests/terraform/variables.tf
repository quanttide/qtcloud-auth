variable "region" {
  description = "阿里云地域"
  type        = string
  default     = "cn-hangzhou"
}

variable "project" {
  description = "项目名（资源命名前缀）"
  type        = string
  default     = "qtcloud-auth"
}

variable "environment" {
  description = "环境：dev / staging / prod"
  type        = string
  default     = "prod"
}

variable "base_domain" {
  description = "站点根域名：prod 用 quanttide.com，staging 用 quanttidetech.com；lite / studio 域名与 DNS 托管域均由此拼接"
  type        = string
  default     = "quanttide.com"
}

variable "db_name" {
  description = "RDS 数据库名（创建在系统级共享实例上，实例由 quanttide-platform 管理；staging 传 qtcloud_auth_staging，与 prod 库隔离）"
  type        = string
  default     = "qtcloud_auth"
}

variable "db_username" {
  description = "RDS 数据库账号名（staging 传 qtcloud_auth_staging，与 prod 账号隔离）"
  type        = string
  default     = "qtcloud_auth"
}

variable "db_password" {
  description = "RDS 数据库账号密码（8-32 位，含大小写字母与数字）"
  type        = string
  sensitive   = true
}

variable "image" {
  description = "FC 容器镜像。由 CI 注入（TF_VAR_image 拼接 secret ALIYUN_ACR_REGISTRY 的实例地址）或 terraform.tfvars 提供；实例地址属敏感信息不写默认值"
  type        = string
}

variable "jwt_private_key" {
  description = "JWT RS256 签名私钥（RSA PEM）。由 CI 注入（TF_VAR_jwt_private_key = secret JWT_PRIVATE_KEY）"
  type        = string
  sensitive   = true
}

variable "admin_password" {
  description = "种子管理员密码（provider 环境变量 ADMIN_PASSWORD，生产必须显式配置，勿用默认值）"
  type        = string
  sensitive   = true
}

variable "feature_sms" {
  description = "手机短信功能开关（provider 环境变量 FEATURE_SMS）：false 时强制 console 发送器（不发真实短信）；prod 默认 true，staging 传 false"
  type        = bool
  default     = true
}

variable "feature_email" {
  description = "邮件功能开关（provider 环境变量 FEATURE_EMAIL）：false 时强制 console 发送器（不发真实邮件）；prod 默认 true，staging 传 false"
  type        = bool
  default     = true
}

variable "sms_driver" {
  description = "短信发送器（provider 环境变量 SMS_DRIVER；console 输出到日志，aliyun 走阿里云短信，对接参考 data/library/aliyun-sms-integration.md）"
  type        = string
  default     = "console"
}

variable "sms_sign_name" {
  description = "短信签名（provider 环境变量 SMS_SIGN_NAME；由 CI 经 secret 注入，仓库不保存具体值）"
  type        = string
}

variable "sms_template_code" {
  description = "短信模板 ID（provider 环境变量 SMS_TEMPLATE_CODE；验证码模板，参数 $${code}，由 CI 经 secret 注入）"
  type        = string
}

variable "sms_access_key_id" {
  description = "阿里云短信 AccessKey ID（provider 环境变量 SMS_ACCESS_KEY_ID；复用 org 的 ALIYUN_ACCESS_KEY_ID，CI 注入 TF_VAR_sms_access_key_id）"
  type        = string
  sensitive   = true
}

variable "sms_access_key_secret" {
  description = "阿里云短信 AccessKey Secret（provider 环境变量 SMS_ACCESS_KEY_SECRET；复用 org 的 ALIYUN_ACCESS_KEY_SECRET，CI 注入 TF_VAR_sms_access_key_secret）"
  type        = string
  sensitive   = true
}

variable "email_driver" {
  description = "邮件发送器（provider 环境变量 EMAIL_DRIVER；console 输出到日志，aliyun 走阿里云邮件推送 DirectMail）"
  type        = string
  default     = "console"
}

variable "email_account_name" {
  description = "发信地址（provider 环境变量 EMAIL_ACCOUNT_NAME；须在邮件推送里创建并验证域名，发信子域 notify.quanttide.com 与主域飞书邮箱隔离）"
  type        = string
  default     = "noreply@notify.quanttide.com"
}

variable "email_from_alias" {
  description = "发件人显示名（provider 环境变量 EMAIL_FROM_ALIAS）"
  type        = string
  default     = "量潮科技"
}

variable "email_access_key_id" {
  description = "邮件推送 AccessKey ID（provider 环境变量 EMAIL_ACCESS_KEY_ID；复用 org 的 ALIYUN_ACCESS_KEY_ID，CI 注入 TF_VAR_email_access_key_id）"
  type        = string
  sensitive   = true
}

variable "email_access_key_secret" {
  description = "邮件推送 AccessKey Secret（provider 环境变量 EMAIL_ACCESS_KEY_SECRET；复用 org 的 ALIYUN_ACCESS_KEY_SECRET，CI 注入 TF_VAR_email_access_key_secret）"
  type        = string
  sensitive   = true
}

variable "registration_disabled" {
  description = "注册开关（provider 环境变量 REGISTRATION_DISABLED）：true 关闭免验证注册旁门（/oauth/register 403），建号统一走验证码首登；生产建议 true"
  type        = bool
  default     = false
}

variable "device_activate_url" {
  description = "设备授权确认页地址（DEVICE_ACTIVATE_URL）：在 lite 的自服务页上确认那台设备；staging 传 lite staging 域下的 /activate"
  type        = string
  default     = "https://lite.auth.cloud.quanttide.com/activate"
}

variable "oidc_issuer" {
  description = "OIDC issuer（provider 环境变量 OIDC_ISSUER）：浏览器可达的对外根地址，发现文档、id_token iss 与授权端点都基于它拼接；不要填 FC 内网触发器地址；staging 传 https://api.quanttidetech.com/qtcloud-auth"
  type        = string
  default     = "https://api.quanttide.com/qtcloud-auth"
}

variable "events_bus_name" {
  description = "事件总线名（体系级共享总线 quanttide，EVENTS_BUS 注入 FC；留空则不发事件）"
  type        = string
  default     = "quanttide"
}

variable "create_event_bus" {
  description = "是否在本环境状态下创建事件总线。总线是体系级共享资源（一个体系一条），只有 prod 管理；staging 置 false，避免把同一总线当新建"
  type        = bool
  default     = true
}

variable "fc_memory" {
  description = "FC 函数内存（MB）"
  type        = number
  default     = 512
}

variable "fc_timeout" {
  description = "FC 函数超时（秒）"
  type        = number
  default     = 60
}

variable "enable_lite" {
  description = "是否管理 lite 站（量潮账号中心）的桶 / CDN / DNS。lite 域名与桶全局唯一，只有 prod 管；dev 环境置 false，否则 dev 状态里会把同一套资源当新建（域名已存在直接失败）"
  type        = bool
  default     = true
}

variable "enable_studio" {
  description = "是否管理 studio 站（管理后台）的桶 / CDN / DNS。studio 域名与桶全局唯一，只有 prod 管；dev 环境置 false，否则 dev 状态里会把同一套资源当新建（域名已存在直接失败）"
  type        = bool
  default     = true
}

variable "oss_lite_bucket" {
  description = "lite 站（量潮账号中心）的 OSS 桶名，静态网站托管 + CDN 源站；staging 传 qtcloud-auth-staging-lite（桶名全局唯一）"
  type        = string
  default     = "qtcloud-auth-lite"
}

variable "oss_studio_bucket" {
  description = "studio 站（管理后台）的 OSS 桶名，静态网站托管 + CDN 源站；staging 传 qtcloud-auth-staging-studio（桶名全局唯一）"
  type        = string
  default     = "qtcloud-auth-studio"
}
