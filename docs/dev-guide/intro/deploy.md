# 部署与基础设施

部署入口是 [.github/workflows/deploy-provider.yml](../../.github/workflows/deploy-provider.yml)，lite 与 studio 各有独立流水线。本地开发见 [Provider 本地开发与配置](../provider/development.md) 与 [Studio 本地开发与测试](../studio/development.md)。

## 部署选型

- 数据库：阿里云 RDS Serverless（PostgreSQL），系统级共享实例，各应用独立库与账号。
- 计算：FC 3.0 custom-container，镜像双通道发布（Docker Hub 对外 + ACR 部署）。
- 网络：VPC 内网，RDS 与 FC 互通。
- API 网关：预留，系统层统一规划 `api.quanttide.com`。
- 事件：EventBridge 总线，发布身份事实。

## CI 流水线

provider 由 `provider/*` tag 触发，无手动触发。构建镜像双通道发布后先 Ensure RDS Running，再执行 `terraform apply`，远程状态 `qtcloud-auth/terraform.tfstate`，挂 GitHub production 环境，并发控制避免状态竞争。

lite 由 `lite/*` tag 触发，terraform 只 `-target` 站点资源，质量门禁为 `npm ci`、lint 与 test，构建后 ossutil 上传并刷 CDN。

studio 由 `studio/*` tag 触发，分支与 PR 只跑门禁（format、analyze、test），tag 才发布，构建用 `--dart-define=QTCLOUD_AUTH_BASE_URL`。Studio 专属发布细节见 [Studio 部署与发布](../studio/deploy.md)。

证书：lite 与 studio 域名是三层子域，泛域名证书不覆盖，用 acme.sh DNS-01 单域名证书，续期后自动重绑 CDN。

## 凭证（org secrets）

- `ALIYUN_ACCESS_KEY_ID` 与 `ALIYUN_ACCESS_KEY_SECRET`：RAM 用户 AccessKey，terraform 与 aliyun CLI 共用，两套变量名不互通（见踩坑 7）。
- `ALIYUN_ACR_USERNAME`、`ALIYUN_ACR_PASSWORD`、`ALIYUN_ACR_REGISTRY`：ACR 登录凭证与实例地址，实例地址敏感，只放 secret。
- `DB_PASSWORD`、`JWT_PRIVATE_KEY`、`ADMIN_PASSWORD`：经 `TF_VAR_` 加下划线变量名注入 terraform。
- `DOCKERHUB_USERNAME` 与 `DOCKERHUB_PASSWORD`：Docker Hub 凭证。

> secrets 为空时 terraform 接受空字符串，provider 会落回代码默认值（如 `ADMIN_PASSWORD` 默认 `123456`），上线前必须确认已配置，部署后查 FC env 是否有值。

## Terraform 结构（manifests/terraform）

- `platform.tf`：引用 quanttide-platform 远程状态（VPC、交换机、安全组、共享 RDS 实例）。
- `rds.tf`：应用级数据库与账号。
- `fc.tf`：FC 函数、RAM 角色、HTTP 触发器与环境变量注入。
- `events.tf`：EventBridge 总线。
- `lite.tf`、`studio.tf`：站点桶、CDN、DNS；`enable_lite` 与 `enable_studio` 控制，域名全局唯一仅 prod 管理。
- `variables.tf`：`image` 无默认值（实例地址敏感，CI 注入）；`jwt_private_key`、`admin_password`、`db_password` 为敏感变量。
- `providers.tf`、`versions.tf`、`locals.tf`、`outputs.tf`：远程状态、版本与输出约定。

资源命名：应用级 `<app>-<env>`；系统级由 quanttide-platform 管理。

## RDS Serverless

- AutoPause 保留：空闲自动暂停，首次访问唤醒约 1 分钟，可能触发网关 502/503/504，属基础设施暂时不可用而非认证失败，客户端按提示唤醒加重试处理。
- CI 适配：deploy 前幂等启动实例并轮询（Ensure RDS Instance Running），实例 ID 从 platform 远程状态提取。
- 本地连库走临时公网通道，用完即回收：申请公网地址、白名单追加本机 IP、执行 SQL、白名单恢复、释放公网地址；操作前先启动实例，先读原白名单再改，窗口越短越好。

## 密钥管理方向

`JWT_PRIVATE_KEY`、`ADMIN_PASSWORD`、`DATABASE_URL` 现经 FC 环境变量注入，明文落 tfstate 为已知风险，方向是迁移到配置中心或 KMS；CI 凭证方向是 OIDC 联邦，不落长期凭证。

## 发布流程

```bash
# 1. 补 CHANGELOG 并提交（先推修复再发 tag，tag 指向的 commit 决定 CI 用的代码）
# 2. 打 tag 并推送，触发 workflow
git tag -a provider/v0.1.1-beta.N -m "provider v0.1.1-beta.N"
git push origin provider/v0.1.1-beta.N
# 3. 观察 Actions：build-image → deploy
```

- 失败版本直接发下一版，不重发旧 tag。
- 预发布系列只递增末位序号，阶段晋级与版本号提升须明示。
- 发布成功判定：ACR tags/list 匿名可列，`terraform output fc_http_url` 登录闭环可用。
- 调试用 `gh run view <run-id> --repo quanttide/qtcloud-auth --log-failed` 看失败步骤日志。

## 发布踩坑记录

实战沉淀，按杀伤力排序：

1. buildx 默认生成 attestation，manifest 平台 `unknown/unknown` 会被 FC 拒绝：build-push-action 显式 `provenance: false` 加 `sbom: false`。
2. GitHub Actions rerun 用旧 run 的 workflow 快照：改 workflow 后必须发新 tag 才生效。
3. bash 脚本最后一条命令决定退出码：`[ x ] && { exit 1; }` 条件为假时整行返回 1，改用 `if` 结构。
4. aliyun CLI 必须锁版本：`latest` 漂移会使 API 参数失效，用 setup action 固定版本。
5. ACR 个人版必须用实例专属域名：老地址被拒（Forbidden Host），实例地址只放 secret 不写代码与文档。
6. ACR 仓库由主账号一次性创建（PUBLIC）：CI 的 RAM 用户无管理权限，CI 只做 docker login 与推送。
7. `ALICLOUD_*` 新旧变量名不互通：terraform 读 `ALICLOUD_ACCESS_KEY`，aliyun CLI 3.x 读 `ALICLOUD_ACCESS_KEY_ID`。
8. 含 secret 的值只写 `$GITHUB_ENV`：写 `$GITHUB_OUTPUT` 会被脱敏置空。
9. 空仓库 `tags/list` 返回 `NAME_UNKNOWN` 属正常：验证存在性用 `docker manifest inspect`。
10. `terraform state pull` 的 data source 类型无 `data.` 前缀，outputs 在 `.instances[0].attributes.outputs.value` 下。

原则：改 workflow 前本地预演（本机有 aliyun CLI 与 terraform 及真实状态），不要进“发 tag、等失败、看日志”循环。

## 待办

- 过期验证码未清理。
- FC 函数未配 logConfig，拉镜像失败等错误无日志可查，建议配 SLS。
- 镜像体积优化（当前约 34MB，CGO 加 musl sqlite 所致；小于 20MB 需纯 Go sqlite 驱动或生产仅 postgres 镜像）。
- API 网关统一接入（系统层预留，接入后 FC 触发器可关闭公网直连）。
