// 身份云客户端：登录态与账号信息走 react-quanttide-auth（内部即 quanttide-auth 的 AuthClient），
// 这里只保留需要直接调客户端实例的写操作（改昵称、改密码、邮箱验证、绑定手机）。
import { AuthClient, AuthError, DEFAULT_BASE_URL, WAKING_HINT } from 'quanttide-auth'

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

// ── 绑定手机号 ──
// 以下两步暂用页内 fetch：toolkit 0.1.2 还没有 sendSmsCode / bindPhone，等新版本上 npm 后换回
// （与 alpha.2 邮箱验证的先例一致）。服务端错误体为 OAuth 标准形状，参照 Activate 页内 fetch 解析。

// 绑定手机 / 换邮箱的服务端错误码 → 界面中文提示
const BIND_ERROR_HINTS: Record<string, string> = {
  invalid_grant: '验证码无效或已过期',
  phone_taken: '手机号已被其他账号使用',
  email_taken: '邮箱已被其他账号使用',
  login_required: '该操作只接受登录态，请重新登录后再试',
}

// 发码限流（60s 重发间隔 + 每日配额共用一条提示）
const SMS_RATE_HINT = '验证码发送太频繁或已达今日上限，请稍后再试'

/** 解析服务端 OAuth 错误体，取给界面看的消息 */
const oauthErrorMessage = async (resp: Response): Promise<string> => {
  const body = (await resp.json().catch(() => ({}))) as {
    error?: string
    error_description?: string
  }
  const hint = body.error ? BIND_ERROR_HINTS[body.error] : undefined
  return hint ?? body.error_description ?? body.error ?? `HTTP ${resp.status}`
}

/**
 * 给指定手机号发验证码（POST /oauth/sms/send，公开端点）。
 * 60 秒重发间隔 + 每日配额（手机号 10 条/天、来源 IP 50 条/天），超限 429。
 */
export const sendSmsCode = async (phone: string): Promise<void> => {
  let resp: Response
  try {
    resp = await fetch(`${DEFAULT_BASE_URL}/oauth/sms/send`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ phone }),
    })
  } catch {
    throw new AuthError(WAKING_HINT, 0)
  }
  if (!resp.ok) {
    if (resp.status === 429) {
      throw new AuthError(SMS_RATE_HINT, 429)
    }
    throw new AuthError(await oauthErrorMessage(resp), resp.status)
  }
}

/** 绑定手机号（POST /oauth/phone/bind，只认登录态）：验证码通过后 phone_verified 变 true */
export const bindPhone = async (phone: string, code: string): Promise<void> => {
  const token = authClient.token()
  if (!token) {
    throw new AuthError('未登录', 401)
  }
  let resp: Response
  try {
    resp = await fetch(`${DEFAULT_BASE_URL}/oauth/phone/bind`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ phone, code }),
    })
  } catch {
    throw new AuthError(WAKING_HINT, 0)
  }
  if (!resp.ok) {
    throw new AuthError(await oauthErrorMessage(resp), resp.status)
  }
}

/** 给新邮箱发验证码（POST /oauth/email/change，只认登录态）：用于更换登录邮箱 */
export const sendEmailChangeCode = async (email: string): Promise<void> => {
  const token = authClient.token()
  if (!token) {
    throw new AuthError('未登录', 401)
  }
  let resp: Response
  try {
    resp = await fetch(`${DEFAULT_BASE_URL}/oauth/email/change`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ email }),
    })
  } catch {
    throw new AuthError(WAKING_HINT, 0)
  }
  if (!resp.ok) {
    if (resp.status === 429) {
      throw new AuthError(RATE_LIMIT_HINT, 429)
    }
    throw new AuthError(await oauthErrorMessage(resp), resp.status)
  }
}

/** 校验新邮箱验证码并切换邮箱（POST /oauth/email/change/verify，只认登录态） */
export const verifyEmailChange = async (email: string, code: string): Promise<void> => {
  const token = authClient.token()
  if (!token) {
    throw new AuthError('未登录', 401)
  }
  let resp: Response
  try {
    resp = await fetch(`${DEFAULT_BASE_URL}/oauth/email/change/verify`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ email, code }),
    })
  } catch {
    throw new AuthError(WAKING_HINT, 0)
  }
  if (!resp.ok) {
    throw new AuthError(await oauthErrorMessage(resp), resp.status)
  }
}

// ── 短信验证码注册 ──
// 注册独立成页（pages/Register.tsx）；建号必须过手机验证码（docs/dev-guide/provider/registration.md）：
// 手机号 + 验证码 + 密码经 POST /oauth/sms/register 建号并签发令牌。
// toolkit 0.1.2 还没有短信注册方法，先页内 fetch 并写默认存储键，等新版本上 npm 后换回。

/** 登录态存储键：与 quanttide-auth 的默认 storageKey 一致，react-quanttide-auth 读同一个键 */
const TOKEN_STORAGE_KEY = 'quanttide-auth-jwt'

/** 短信注册错误映射：先按错误码，再按服务端描述细分 */
function smsRegisterErrorMessage(error: string | undefined, description: string | undefined, status: number): string {
  if (error === 'invalid_grant') return '验证码无效或已过期'
  if (error === 'phone_taken') return '该手机号已注册，请直接登录'
  if (error === 'invalid_request') {
    if (description?.includes('password')) return '设置密码至少 6 位'
    return '手机号或验证码格式无效'
  }
  return description ?? error ?? `HTTP ${status}`
}

/** 手机验证码注册（POST /oauth/sms/register）：验证码校验通过后以手机号 + 密码建号，成功写入本地 token */
export const registerWithSms = async (
  phone: string,
  code: string,
  password: string,
): Promise<void> => {
  let resp: Response
  try {
    resp = await fetch(`${DEFAULT_BASE_URL}/oauth/sms/register`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ phone, code, password }),
    })
  } catch {
    throw new AuthError(WAKING_HINT, 0)
  }
  if (!resp.ok) {
    const body = (await resp.json().catch(() => ({}))) as {
      error?: string
      error_description?: string
    }
    throw new AuthError(
      smsRegisterErrorMessage(body.error, body.error_description, resp.status),
      resp.status,
    )
  }
  const body = (await resp.json()) as { access_token?: string }
  if (!body.access_token) {
    throw new AuthError('注册响应缺少 access_token')
  }
  localStorage.setItem(TOKEN_STORAGE_KEY, body.access_token)
}
