// 身份云客户端统一入口：quanttide-auth toolkit 包（登录/token 存储/账号信息）。
// baseUrl 由包内默认逻辑读取 VITE_QTCLOUD_AUTH_BASE_URL（缺省 localhost:8080），
// token 存 localStorage 键 qtcloud_account_jwt——两处约定随包收敛，页面不再各自实现。
import { AuthClient } from 'quanttide-auth'

export { AuthError, WAKING_HINT } from 'quanttide-auth'
export type { UserInfo } from 'quanttide-auth'

export const authClient = new AuthClient()
