# 运行日志：FC 函数的 stdout/stderr 投递到日志服务（SLS）。
# 用途：排查发码、发信、登录等线上问题——FC 控制台默认不落日志，出问题时只有这一步有第一现场。
# 命名按应用级约定（<app>-<env> = qtcloud-auth-prod），与平台共享资源区分。

resource "alicloud_log_project" "this" {
  project_name = local.app_name_prefix
  description  = "qtcloud-auth 运行日志（FC stdout/stderr）"
}

resource "alicloud_log_store" "fc" {
  project_name     = alicloud_log_project.this.project_name
  logstore_name    = "fc-logs"
  retention_period = 30
  shard_count      = 1
}

# 全文索引：不建索引时日志能写但控制台无法检索
resource "alicloud_log_store_index" "fc" {
  project  = alicloud_log_project.this.project_name
  logstore = alicloud_log_store.fc.logstore_name
  full_text {
    case_sensitive  = false
    include_chinese = true
    token           = ",;:!?"
  }
}

# FC 角色写日志的最小权限：只允许向本项目的 fc-logs 写日志，不给 SLS 全量策略
resource "alicloud_ram_policy" "fc_sls_logs" {
  policy_name = "${local.app_name_prefix}-sls-logs"

  policy_document = jsonencode({
    Version = "1"
    Statement = [
      {
        Effect   = "Allow"
        Action   = ["log:PostLogStoreLogs"]
        Resource = ["acs:log:${var.region}:${data.alicloud_account.current.id}:project/${alicloud_log_project.this.project_name}/logstore/${alicloud_log_store.fc.logstore_name}"]
      }
    ]
  })

  description = "允许 qtcloud-auth 的 FC 角色向 SLS 写入运行日志"
}

resource "alicloud_ram_role_policy_attachment" "fc_sls_logs" {
  policy_name = alicloud_ram_policy.fc_sls_logs.policy_name
  policy_type = "Custom"
  role_name   = alicloud_ram_role.fc.role_name
}
