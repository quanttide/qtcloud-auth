// 身份云客户端：登录态与账号信息走 react-quanttide-auth（内部即 quanttide-auth 的 AuthClient），
// 这里只保留需要直接调客户端实例的写操作（改昵称、改密码）。
import { AuthClient } from 'quanttide-auth'

export const authClient = new AuthClient()

// 邮箱验证：两个端点都是登录态接口，收件地址由服务端从当前账号取，前端不传。
// 仍走 fetch 而不是 SDK 方法，是因为 SDK 的发码/验码先进了 toolkit 尚未发版的预发布；
// 等 quanttide-auth 新版上 npm，这两段换回 SDK 调用即可。
const base = () => (import.meta.env.VITE_QTCLOUD_AUTH_BASE_URL ?? 'http://localhost:8080').replace(/\/$/, '')

const authedPost = async (path: string, body?: unknown): Promise<Response> => {
  const token = authClient.token()
  if (token === null) {
    throw new Error('未登录')
  }
  return fetch(`${base()}${path}`, {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${token}`,
      ...(body === undefined ? {} : { 'Content-Type': 'application/json' }),
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
}

/** 给当前账号的邮箱发验证码；同址 60 秒限流 */
export const sendEmailCode = async (): Promise<void> => {
  const resp = await authedPost('/oauth/email/send')
  if (!resp.ok) {
    throw new Error(resp.status === 429 ? '验证码发得太频繁，请 60 秒后再试' : '验证码发送失败')
  }
}

/** 验证邮箱：通过后 email_verified 变 true */
export const verifyEmail = async (code: string): Promise<void> => {
  const resp = await authedPost('/oauth/email/verify', { code })
  if (!resp.ok) {
    throw new Error('验证码无效或已过期')
  }
}
