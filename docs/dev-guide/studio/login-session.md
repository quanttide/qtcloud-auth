# 登录态保持

Studio 管理后台的登录令牌保存在浏览器 `sessionStorage` 中：刷新页面保持登录，关闭标签页即失效。

## 背景

管理后台最初把登录令牌放在 Flutter 应用的内存状态 `_token` 中。浏览器刷新会重新加载整个 Web 应用，内存状态清空，管理员被退回登录页；provider 签发的访问令牌实际有效期为 7 天，刷新掉登录并不是令牌失效。

## 决策

- 令牌存入 `sessionStorage`，键为 `qtcloud_auth_studio_token`；应用启动时读回并进入系统账号页。
- 登录成功后写入令牌，退出登录时清除。
- 启动后账号接口返回 `401` 时清除本地令牌并回到登录页；非管理员 `403` 仍在页内显示错误与重试。
- 不保存 `refresh_token`：当前登录响应只消费 `access_token`，令牌失效时直接重新登录。

## 为什么选 sessionStorage

`localStorage` 同样能跨刷新保存，但会一直留存到显式清理，管理后台的高权限令牌暴露窗口更长；`sessionStorage` 在关闭标签页时自动清除，刷新保留，符合后台管理按会话使用的习惯。

服务端没有提供 HttpOnly cookie 形式的会话：Studio 与认证服务分属不同域名，改用 cookie 需要调整跨域 CORS、Credentials 与 CSRF 策略；provider 现有接口按 Bearer JWT 鉴权，改动范围超出客户端。当前选择与既有 Bearer 认证兼容的最小方案。

`sessionStorage` 对同源脚本可读，XSS 仍能窃取令牌。这是已知边界，风险控制依赖页面不渲染不可信 HTML 与部署侧 CSP；后续若服务端提供 cookie 会话可再收紧。

## 实现

- `lib/session_store.dart`：`SessionStore` 接口与 `MemorySessionStore`，供非 Web 环境与测试使用。
- `lib/session_store_web.dart`：Web 实现，读写 `window.sessionStorage`。
- `lib/main.dart`：启动读回令牌，登录写入，退出清除。
- `lib/pages/accounts_page.dart`：账号接口返回 `401` 时触发会话失效回调。

组件测试通过 `MemorySessionStore` 注入令牌模拟刷新恢复，覆盖刷新恢复登录、退出清理与 `401` 清理三种场景。
