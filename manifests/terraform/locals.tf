locals {
  # 应用级资源命名：<app>-<env>（系统级资源由 quanttide-platform 管理）
  app_name_prefix = "${var.project}-${var.environment}"

  # 前端域名：根据 base_domain 拼接（prod=quanttide.com，staging=quanttidetech.com）
  lite_domain   = "lite.auth.cloud.${var.base_domain}"
  studio_domain = "studio.auth.cloud.${var.base_domain}"
}
