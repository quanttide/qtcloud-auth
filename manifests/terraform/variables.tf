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
  description = "环境：dev / prod"
  type        = string
  default     = "prod"
}

variable "db_name" {
  description = "RDS 数据库名（创建在系统级共享实例上，实例由 quanttide-platform 管理）"
  type        = string
  default     = "qtcloud_auth"
}

variable "db_username" {
  description = "RDS 数据库账号名"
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

variable "sms_driver" {
  description = "短信发送器（provider 环境变量 SMS_DRIVER；当前实现仅 console，阿里云短信见 docs/dev-guide/index.md 与 data/library/aliyun-sms-integration.md）"
  type        = string
  default     = "console"
}

variable "device_activate_url" {
  description = "设备授权确认页地址（DEVICE_ACTIVATE_URL）：在 lite 的自服务页上确认那台设备"
  type        = string
  default     = "https://lite.auth.cloud.quanttide.com/activate"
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

variable "admin_token" {
  description = "运维端点保护令牌（X-Admin-Token，DELETE /admin/users/*）。由 CI 注入（TF_VAR_admin_token = secret ADMIN_TOKEN）；留空时端点返回 403（fail-closed）"
  type        = string
  sensitive   = true
  default     = ""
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
  description = "lite 站（量潮账号中心）的 OSS 桶名，静态网站托管 + CDN 源站"
  type        = string
  default     = "qtcloud-auth-lite"
}

variable "oss_studio_bucket" {
  description = "studio 站（管理后台）的 OSS 桶名，静态网站托管 + CDN 源站"
  type        = string
  default     = "qtcloud-auth-studio"
}
