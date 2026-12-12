// 身份云客户端：登录态与账号信息走 react-quanttide-auth（内部即 quanttide-auth 的 AuthClient），
// 这里只保留需要直接调客户端实例的写操作（改昵称、改密码、邮箱验证）。
import { AuthClient, AuthError } from 'quanttide-auth'

export const authClient = new AuthClient()

// 服务端只回英文 `retry after N seconds`，界面上换成中文
const RATE_LIMIT_HINT = '验证码发得太频繁，请 60 秒后再试'

/** 把底层异常包成界面上可读的中文提示，原始异常挂在 cause 上便于排查 */
const fail = (error: unknown, fallback: string): Error => {
  const hint = error instanceof AuthError && error.status !== 429 ? error.message : null
  const wrapped = new Error(error instanceof AuthError && error.status === 429 ? RATE_LIMIT_HINT : (hint ?? fallback))
  return Object.assign(wrapped, { cause: error })
}

/** 给当前账号的邮箱发验证码：收件地址由服务端取，前端不传；同址 60 秒限流 */
export const sendEmailCode = async (): Promise<void> => {
  try {
    await authClient.sendEmailCode()
  } catch (error) {
    throw fail(error, '验证码发送失败')
  }
}

/** 验证邮箱：通过后 email_verified 变 true */
export const verifyEmail = async (code: string): Promise<void> => {
  try {
    await authClient.verifyEmail(code)
  } catch (error) {
    throw fail(error, '验证码无效或已过期')
  }
}
