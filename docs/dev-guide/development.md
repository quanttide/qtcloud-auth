# 本地开发与配置

## 启动与测试

```bash
cd src/provider
go run ./cmd/server                          # 普通启动
SMS_TEST_CODE=123456 go run ./cmd/server     # 固定验证码，用于集成测试
go test ./...                                # Go 单元测试
```

集成测试需服务已启动：

```bash
uv sync --dev
TEST_BASE_URL=http://localhost:8081 pytest -v
```

服务默认监听 `:8080`，经 `LISTEN_ADDR` 修改。环境要求 Go 1.23 及以上；可选 Python 3.12 及以上用于集成测试。

## Studio 测试分层

Studio 的测试按仓库规范分三层：

- `src/studio/test`：Flutter 单元与组件测试，覆盖筛选、时间格式、错误映射、登录页、账号表格、弹窗与操作菜单。
- `src/studio/integrated_test`：真实 `HttpAuthApi` + 真实 Provider + 独立 SQLite 测试库的集成测试，覆盖登录、账号资料维护、角色调整、自删/自改角色、最后一个管理员保护与权限撤销即时生效。
- `tests`：系统测试，使用 Playwright 驱动真实 Studio Web 页面，覆盖登录、刷新、退出、搜索筛选、角色调整、用户名/邮箱修改、删除账号与自身保护。

运行命令：

```bash
# 单元与组件测试
cd src/studio && flutter test

# 集成测试（脚本自动启动 Provider 与独立 SQLite）
bash scripts/run-studio-integrated-tests.sh

# 系统测试（脚本自动启动 Provider、构建并托管 Studio Web）
bash scripts/run-studio-system-tests.sh
```

系统测试依赖 Playwright 浏览器；脚本优先使用本机 Chrome，否则需先执行 `uv run playwright install chromium`。未设置 `STUDIO_URL` 时，`tests/test_studio_system.py` 会自动跳过，不影响普通 `pytest -v`。

## 环境变量

| 变量 | 默认值 | 用途 |
|------|--------|------|
| `LISTEN_ADDR` | `:8080` | HTTP 监听地址 |
| `JWT_PRIVATE_KEY` | 必配 | RS256 签名私钥，`base64(PEM)` 单行（GitHub Actions env 不支持多行值） |
| `ADMIN_PASSWORD` | `123456` | 种子管理员密码，仅系统内无管理员时生效；生产必须显式配置强随机值 |
| `SMS_DRIVER` | `console` | `console` 输出到日志，`aliyun` 走阿里云短信 |
| `SMS_SIGN_NAME` | 未设置 | 阿里云短信签名（`SMS_DRIVER=aliyun` 时必需） |
| `SMS_TEMPLATE_CODE` | 未设置 | 验证码模板 ID，模板参数 `code`（`SMS_DRIVER=aliyun` 时必需） |
| `SMS_ACCESS_KEY_ID` / `SMS_ACCESS_KEY_SECRET` | 未设置 | 阿里云短信 AccessKey（`SMS_DRIVER=aliyun` 时必需） |
| `EMAIL_DRIVER` | `console` | `console` 输出到日志，`aliyun` 走阿里云邮件推送（DirectMail） |
| `EMAIL_ACCOUNT_NAME` / `EMAIL_FROM_ALIAS` | 未设置 | 发信地址与发件人显示名（`EMAIL_DRIVER=aliyun` 时必需） |
| `EMAIL_ACCESS_KEY_ID` / `EMAIL_ACCESS_KEY_SECRET` | 未设置 | 阿里云邮件推送 AccessKey（`EMAIL_DRIVER=aliyun` 时必需） |
| `REGISTRATION_DISABLED` | 未设置 | `true` 关闭免验证注册旁门（`/oauth/register` 403），建号统一走验证码首登；生产建议开启 |
| `SMS_TEST_CODE` | 未设置 | 固定验证码，仅集成测试，生产禁止配置 |
| `DB_DRIVER` | SQLite | `postgres` 时使用 `DATABASE_URL` |
| `DATABASE_URL` | 未设置 | PostgreSQL DSN，生产对接共享 RDS |
| `DB_SQLITE_DSN` | `qtcloud-auth.db` | SQLite 路径，`:memory:` 为纯内存 |
| `EVENTS_BUS` | 未设置 | EventBridge 总线名，不配则不发身份事件 |
| `EVENTS_REGION` | `cn-hangzhou` | 事件总线地域 |
| `DEVICE_ACTIVATE_URL` | 未设置 | 设备授权确认页地址，指向 lite 自服务页 |
| `ADMIN_TOKEN` | 未设置 | 共享口令兼容路径，生产不注入，路径即关闭 |

## 硬编码常量

- 密码哈希：Argon2id（PHC，m=64MB t=3 p=2）。
- access token 有效期：7 天。
- refresh token 有效期：30 天，轮换不重置。
- 验证码 TTL：5 分钟。
- 验证码重发间隔：60 秒。

## 扩展点

- `SMSSender`（`api/sms.go`）：`Send(ctx, phone, code) error`，实现后注入 `AuthHandler`，参考 `ConsoleSender` 与阿里云实现（`sms_aliyun.go`）。
- `Storer`（`api/handler.go`）：集合加 JSON 记录的持久化抽象，当前由 GORM 实现（`internal/store`）；开发默认 SQLite，生产 PostgreSQL，多实例共享同一份数据。

## 项目结构

```
src/provider/
├── cmd/server/      服务入口与路由
├── internal/api/    HTTP 端点（鉴权、验证码、运维端点、中间件）
├── internal/app/    数据库打开与迁移
├── internal/model/  User / Role / VerificationCode / PersonalToken
└── internal/store/  Storer 与令牌存储的 GORM 实现
```

事件出口：配置 `EVENTS_BUS` 后，建号、更新、删除等身份事实经 EventBridge 发布，订阅方据此同步缓存，订阅告警是行为边界的兜底观测，见[人机边界](./boundary.md)。
