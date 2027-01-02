# FC 默认角色：允许 FC 服务挂载弹性网卡访问 VPC（应用级）
resource "alicloud_ram_role" "fc" {
  role_name                   = "${local.app_name_prefix}-fc"
  assume_role_policy_document = <<EOF
{
  "Statement": [
    {
      "Action": "sts:AssumeRole",
      "Effect": "Allow",
      "Principal": {
        "Service": ["fc.aliyuncs.com"]
      }
    }
  ],
  "Version": "1"
}
EOF
  description                 = "Function Compute 默认角色（qtcloud-auth）"
}

resource "alicloud_ram_role_policy_attachment" "fc_vpc" {
  policy_name = "AliyunECSNetworkInterfaceManagementAccess"
  policy_type = "System"
  role_name   = alicloud_ram_role.fc.role_name
}

# 函数计算（FC 3.0）：custom-container 容器镜像，VPC 内网访问 RDS（应用级）
resource "alicloud_fcv3_function" "this" {
  function_name     = local.app_name_prefix
  description       = "qtcloud-auth 身份认证与权限管理 API"
  runtime           = "custom-container"
  handler           = "index.handler" # custom-container 必填占位，实际由容器监听端口决定
  cpu               = 0.5
  memory_size       = var.fc_memory
  disk_size         = 512 # FC 3.0 必填（MB）
  timeout           = var.fc_timeout
  internet_access   = true
  role              = alicloud_ram_role.fc.arn
  resource_group_id = data.terraform_remote_state.platform.outputs.resource_group_id

  vpc_config {
    vpc_id            = data.terraform_remote_state.platform.outputs.vpc_id
    vswitch_ids       = [data.terraform_remote_state.platform.outputs.vswitch_id]
    security_group_id = data.terraform_remote_state.platform.outputs.security_group_id
  }

  custom_container_config {
    image = var.image
    port  = 8080
  }

  # 对齐 provider 运行时约定（见 src/provider/cmd/server/main.go）：容器监听 8080（LISTEN_ADDR 默认 :8080）
  # 注意：密码/密钥会以明文落入 tfstate，生产环境建议改用 FC 配置中心/密钥管理注入
  environment_variables = {
    DB_DRIVER       = "postgres"
    DATABASE_URL    = "postgres://${alicloud_db_account.this.account_name}:${var.db_password}@${data.terraform_remote_state.platform.outputs.rds_connection_string}:${data.terraform_remote_state.platform.outputs.rds_port}/${alicloud_db_database.this.data_base_name}?sslmode=disable"
    JWT_PRIVATE_KEY = var.jwt_private_key
    ADMIN_PASSWORD  = var.admin_password
    SMS_DRIVER      = var.sms_driver
    # 功能开关：staging 置 false 时强制 console，不发真实短信/邮件
    FEATURE_SMS   = var.feature_sms ? "true" : "false"
    FEATURE_EMAIL = var.feature_email ? "true" : "false"
    # 阿里云短信发送器（SMS_DRIVER=aliyun 时必需）：签名、验证码模板、AccessKey（复用 org 的 ALIYUN_ACCESS_KEY_ID/SECRET）
    SMS_SIGN_NAME         = var.sms_sign_name
    SMS_TEMPLATE_CODE     = var.sms_template_code
    SMS_ACCESS_KEY_ID     = var.sms_access_key_id
    SMS_ACCESS_KEY_SECRET = var.sms_access_key_secret
    # 阿里云邮件推送（EMAIL_DRIVER=aliyun 时必需）：发信地址、发件人显示名、AccessKey（复用 org AK）
    EMAIL_DRIVER            = var.email_driver
    EMAIL_ACCOUNT_NAME      = var.email_account_name
    EMAIL_FROM_ALIAS        = var.email_from_alias
    EMAIL_ACCESS_KEY_ID     = var.email_access_key_id
    EMAIL_ACCESS_KEY_SECRET = var.email_access_key_secret
    # 注册开关：true 关闭免验证注册旁门（/oauth/register 403），建号统一走验证码首登
    REGISTRATION_DISABLED = var.registration_disabled ? "true" : ""
    # 设备授权确认页：命令行类客户端拿 PAT 时，人在这里确认那台设备
    DEVICE_ACTIVATE_URL = var.device_activate_url
    # OIDC issuer：必须是浏览器可达的对外地址（勿填 FC 内网触发器）
    OIDC_ISSUER = var.oidc_issuer
    # 事件总线：EVENTS_BUS 为空则不发事件（本地/测试不需要总线）
    EVENTS_BUS    = var.events_bus_name
    EVENTS_REGION = var.region
    # 让阿里云 SDK 默认凭证链从实例元数据服务取本角色临时凭证（IMPORTANT: 不把 AK 塞进容器）
    ALIBABA_CLOUD_ECS_METADATA = alicloud_ram_role.fc.role_name
  }

  tags = {
    project     = var.project
    environment = var.environment
  }

  # 运行日志投递 SLS（logs.tf）：不配置时 FC 不落日志，线上排障无日志可查
  log_config {
    project                 = alicloud_log_project.this.project_name
    logstore                = alicloud_log_store.fc.logstore_name
    enable_request_metrics  = false
    enable_instance_metrics = false
    log_begin_rule          = "None"
  }
}

# HTTP 触发器：使服务可直接访问（后续由系统级 API 网关统一接入，此触发器保留为直连通道）
resource "alicloud_fcv3_trigger" "http" {
  function_name = alicloud_fcv3_function.this.function_name
  trigger_name  = "http"
  trigger_type  = "http"
  qualifier     = "LATEST"
  trigger_config = jsonencode({
    authType = "anonymous"
    methods  = ["GET", "POST", "PUT", "DELETE", "HEAD", "OPTIONS"]
  })
}
