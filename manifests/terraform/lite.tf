# ============================================================
# 量潮账号中心 lite（lite.auth.cloud.quanttide.com）——用户自服务账号页
#
# 部署链路（.github/workflows/deploy-lite.yml）：
#   lite/* tag → Actions（terraform apply + npm ci + vite build + ossutil cp）
#   → 本桶（静态网站托管）→ 阿里云 CDN（lite.auth.cloud.quanttide.com）→ 用户浏览器
#
# 说明（对齐 qtcloud-pay / qtcloud-learn / qtsupport 的 lite.tf）：
#   - 桶私有，CDN 走私有回源鉴权：① 账号级 RAM 角色 AliyunCDNAccessingPrivateOSSRole
#     账号内唯一，已由兄弟仓首次部署创建，本仓不重复建；② 域名级开关 l2_oss_key
#     （private_oss_auth=on，STS 同账号回源）。
#   - 根路径改写：私有回源（签名请求）与 OSS 静态网站托管默认首页重写存在已知冲突
#     （/ 回源 403），改为 CDN 侧直接回源 /index.html。
#   - 单页路由：/password 这类深链由静态托管 error_document 回落 index.html，
#     页面内容不变（前端路由读路径），404 状态码仅影响浏览器标签语义。
#   - 证书：lite.auth.cloud.quanttide.com 是三层子域，*.quanttide.com 泛域名不覆盖，
#     用 acme.sh DNS-01 单域名证书（ZeroSSL ECC），
#     续期 reloadcmd 为 ~/.acme.sh/deploy-cdn-cert-auth-cloud-lite.sh（续期后自动重绑 CDN）。
#     terraform 不管理证书内容（避免私钥入库）；证书绑定后再开 lite_https_force。
#   - 前置：quanttide.com 已完成 ICP 备案。
# ============================================================

resource "alicloud_oss_bucket" "lite" {
  count         = var.enable_lite ? 1 : 0
  bucket        = var.oss_lite_bucket
  storage_class = "Standard"

  tags = {
    App         = "qtcloud-auth-lite"
    Environment = var.environment
  }

  # 静态网站托管：index.html 为入口，深链回落到同一入口（单页）
  website {
    index_document = "index.html"
    error_document = "index.html"
  }
}

resource "alicloud_cdn_domain_new" "lite" {
  count       = var.enable_lite ? 1 : 0
  domain_name = "lite.auth.cloud.quanttide.com"
  cdn_type    = "web"

  sources {
    content  = "${var.oss_lite_bucket}.oss-cn-hangzhou.aliyuncs.com"
    type     = "oss"
    port     = 80
    priority = 20
  }
}

# 私有 Bucket 回源开关（l2_oss_key：private_oss_auth=on）
resource "alicloud_cdn_domain_config" "lite_private_back" {
  count         = var.enable_lite ? 1 : 0
  domain_name   = alicloud_cdn_domain_new.lite[0].domain_name
  function_name = "l2_oss_key"
  function_args {
    arg_name  = "private_oss_auth"
    arg_value = "on"
  }
}

# 前端路由兜底：无扩展名的路径一律回 index.html（/activate、/tokens 这类深链直接访问时，
# OSS 上没有对应对象，回源会 404；站点是 BrowserRouter，路由由前端接管）。
# 私有回源与 OSS 网站托管默认首页重写的已知冲突（/ 回源 403）也一并由这条解决。
resource "alicloud_cdn_domain_config" "lite_root_rewrite" {
  count         = var.enable_lite ? 1 : 0
  domain_name   = alicloud_cdn_domain_new.lite[0].domain_name
  function_name = "back_to_origin_url_rewrite"
  function_args {
    arg_name  = "source_url"
    arg_value = "^/([^.]*)$"
  }
  function_args {
    arg_name  = "target_url"
    arg_value = "/index.html"
  }
  function_args {
    arg_name  = "flag"
    arg_value = "break"
  }
}

# 强制 HTTPS：证书绑定到 CDN 后再打开（首次部署不进 workflow target）
resource "alicloud_cdn_domain_config" "lite_https_force" {
  count         = var.enable_lite ? 1 : 0
  domain_name   = alicloud_cdn_domain_new.lite[0].domain_name
  function_name = "https_force"
  function_args {
    arg_name  = "enable"
    arg_value = "on"
  }
}

# ── DNS：CNAME 接入 ─────────────────────────────────────────

resource "alicloud_alidns_record" "lite" {
  count       = var.enable_lite ? 1 : 0
  domain_name = "quanttide.com"
  rr          = "lite.auth.cloud"
  type        = "CNAME"
  value       = alicloud_cdn_domain_new.lite[0].cname
  ttl         = 600
}
