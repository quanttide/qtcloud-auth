// 账号中心 API：账号信息 + 修改密码（复用 qtcloud-auth）。

import { AUTH_BASE_URL } from './authService'

export interface UserInfo {
  sub: string
  username: string
  email: string
  phone: string
  nickname: string
}

/** 账号 API 异常：携带服务端错误信息 */
export class AccountApiError extends Error {}

export class AccountApi {
  constructor(
    private readonly token: string,
    private readonly baseUrl: string = AUTH_BASE_URL,
  ) {}

  private get headers(): Record<string, string> {
    return {
      Authorization: `Bearer ${this.token}`,
      'Content-Type': 'application/json',
    }
  }

  async fetchUserInfo(): Promise<UserInfo> {
    const resp = await fetch(`${this.baseUrl}/userinfo`, {
      headers: this.headers,
    })
    if (!resp.ok) {
      throw new AccountApiError(`获取账号信息失败（HTTP ${resp.status}）`)
    }
    const body = (await resp.json()) as Partial<UserInfo>
    return {
      sub: body.sub ?? '',
      username: body.username ?? '',
      email: body.email ?? '',
      phone: body.phone ?? '',
      nickname: body.nickname ?? '',
    }
  }

  /** 用 POST 而非 PATCH：传统版 API 网关不支持 PATCH 方法（网关实测报错） */
  async updateNickname(nickname: string): Promise<void> {
    const resp = await fetch(`${this.baseUrl}/userinfo`, {
      method: 'POST',
      headers: this.headers,
      body: JSON.stringify({ nickname }),
    })
    if (!resp.ok) {
      throw new AccountApiError(await errorMessage(resp))
    }
  }

  async changePassword(oldPassword: string, newPassword: string): Promise<void> {
    const resp = await fetch(`${this.baseUrl}/oauth/password/change`, {
      method: 'POST',
      headers: this.headers,
      body: JSON.stringify({
        old_password: oldPassword,
        new_password: newPassword,
      }),
    })
    if (!resp.ok) {
      throw new AccountApiError(await errorMessage(resp))
    }
  }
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
