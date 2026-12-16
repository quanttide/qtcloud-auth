# Studio 本地开发与测试

## 启动

```bash
cd src/studio
flutter pub get
flutter run -d linux --dart-define=QTCLOUD_AUTH_BASE_URL=http://localhost:8080
```

认证服务地址通过 `QTCLOUD_AUTH_BASE_URL` 注入，本地联调默认 `http://localhost:8080`。

## 环境变量

| 变量 | 默认值 | 用途 |
|------|--------|------|
| `QTCLOUD_AUTH_BASE_URL` | `http://localhost:8080` | 浏览器调用的认证服务地址，构建期注入 |
| `QTCLOUD_TEST_ADMIN_PASSWORD` | `studio-test-admin-password` | 集成测试脚本注入的种子管理员密码 |
| `QTCLOUD_TEST_ADMIN_TOKEN` | 未设置 | 集成测试脚本注入的共享管理员口令，用于最后一个管理员保护测试 |

## 测试命令

```bash
# 单元与组件测试
cd src/studio && flutter test

# 集成测试（脚本自动启动 Provider 与独立 SQLite）
bash scripts/run-studio-integrated-tests.sh

# 系统测试（脚本自动启动 Provider、构建并托管 Studio Web）
bash scripts/run-studio-system-tests.sh
```

系统测试依赖 Playwright 浏览器；脚本优先使用本机 Chrome，否则需先执行 `uv run playwright install chromium`。未设置 `STUDIO_URL` 时，`tests/test_studio_system.py` 会自动跳过，不影响普通 `pytest -v`。

## 测试分层

- `src/studio/test`：Flutter 单元与组件测试，覆盖筛选、时间格式、错误映射、登录页、账号表格、弹窗与操作菜单。
- `src/studio/integrated_test`：真实 `HttpAuthApi` + 真实 Provider + 独立 SQLite 测试库的集成测试，覆盖登录、账号资料维护、角色调整、自删/自改角色、最后一个管理员保护与权限撤销即时生效。
- `tests`：系统测试，使用 Playwright 驱动真实 Studio Web 页面，覆盖登录、刷新、退出、搜索筛选、角色调整、用户名/邮箱修改、删除账号与自身保护。

详细验收清单见[测试分层与验收](./testing.md)。
