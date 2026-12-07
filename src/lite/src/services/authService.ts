// 认证服务：qtcloud-auth 账号登录（账号系统统一入口）。
// 登录成功后 JWT 存本地（Web=localStorage）。

const TOKEN_KEY = 'qtcloud_account_jwt'

// 认证服务地址：由构建/部署注入 VITE_QTCLOUD_AUTH_BASE_URL，未注入则本地联调 localhost
export const AUTH_BASE_URL: string =
  import.meta.env.VITE_QTCLOUD_AUTH_BASE_URL ?? 'http://localhost:8080'

/** 登录异常：携带状态码与服务端错误信息 */
export class AuthError extends Error {
  constructor(
    message: string,
    readonly status?: number,
  ) {
    super(message)
  }

  /** 网关 502/503/504：共享 RDS Serverless 冷启动在唤醒，等一会儿重试即可恢复 */
  get waking(): boolean {
    return this.status === 502 || this.status === 503 || this.status === 504
  }
}

export const authService = {
  /** 已登录 token（本地存储） */
  storedToken(): string | null {
    return localStorage.getItem(TOKEN_KEY)
  },

  /** 账号密码登录（/oauth/token，grant_type=password） */
  async login(username: string, password: string): Promise<string> {
    const resp = await fetch(`${AUTH_BASE_URL}/oauth/token`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
      body: new URLSearchParams({
        grant_type: 'password',
        username,
        password,
      }),
    })
    if (!resp.ok) {
      throw new AuthError(await errorMessage(resp), resp.status)
    }
    const body = (await resp.json()) as { access_token?: string }
    if (!body.access_token) {
      throw new AuthError('登录响应缺少 access_token')
    }
    localStorage.setItem(TOKEN_KEY, body.access_token)
    return body.access_token
  },

  /** 登出（清除本地 token） */
  logout(): void {
    localStorage.removeItem(TOKEN_KEY)
  },
}

async function errorMessage(resp: Response): Promise<string> {
  try {
    const body = (await resp.json()) as {
      error_description?: string
      error?: string
    }
    return body.error_description ?? body.error ?? `HTTP ${resp.status}`
  } catch {
    return `HTTP ${resp.status}`
  }
}
