# Studio 测试分层与验收

Studio 的测试按仓库规范分三层，分别验证纯逻辑、真实 API 协作与完整用户任务。

## 分层

| 层级 | 目录 | 工具 | 主要验证 |
|------|------|------|----------|
| 单元与组件 | `src/studio/test` | Flutter Test | 搜索筛选、时间格式、错误映射、登录页、账号表格、弹窗、操作菜单 |
| 集成 | `src/studio/integrated_test` | Flutter Test + 真实 Provider | 登录、账号资料维护、角色调整、自删/自改角色、最后一个管理员保护、权限撤销即时生效 |
| 系统 | `tests` | Playwright + 真实 Studio Web + 真实 Provider | 登录、刷新、退出、搜索筛选、角色调整、用户名/邮箱修改、删除账号、自身保护 |

## 当前验收

- 单元与组件：32 项通过。
- 集成：10 项通过。
- 系统：7 项通过。

## 运行

```bash
cd src/studio && flutter test
bash scripts/run-studio-integrated-tests.sh
bash scripts/run-studio-system-tests.sh
```

集成与系统测试脚本会自动启动 Provider、生成 RSA 密钥、创建独立 SQLite 测试库，并在结束后清理。系统测试未设置 `STUDIO_URL` 时自动跳过。

## 覆盖重点

- 普通用户可以完成认证，但管理接口返回 `403`。
- 修改用户名不改变用户 ID，旧用户名失效、新用户名可登录。
- 修改邮箱后验证状态重置，旧邮箱失效、新邮箱可登录。
- 角色撤销后，已签发的旧令牌立即失去管理权限。
- 当前登录账号不能修改自己的角色或删除自己，邮箱 / 手机号定位同样拦截。
- 不能删除或撤销最后一个有效管理员。
