// 登录页：qtcloud-auth 账号登录（量潮账号统一入口）。
// 两种方式：密码登录；手机验证码登录 / 注册——建号必须过手机验证码（docs/dev-guide/provider/registration.md），
// 未注册手机号验证后自动建号。登录态由 react-quanttide-auth 管理：密码登录走 useAuth().login
// （唤醒重试在 quanttide-auth 包内，页面通过 onRetry 拿进度显示「第 n/N 次」）；
// 短信登录成功后 token 已写入本地存储，由 App 重挂 AuthProvider 切到主界面。
import { useState, type FormEvent } from 'react'
import { AuthError, WAKING_HINT, useAuth } from 'react-quanttide-auth'
import BrandMark from '../components/BrandMark'
import { sendSmsCode, smsLogin } from '../services/auth'

type LoginMode = 'password' | 'sms'

interface LoginProps {
  /** 短信登录已写入本地 token：通知外层重挂登录态 */
  onLoggedIn: () => void
}

function Login({ onLoggedIn }: LoginProps) {
  const { login } = useAuth()
  const [mode, setMode] = useState<LoginMode>('password')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [phone, setPhone] = useState('')
  const [smsCode, setSmsCode] = useState('')
  const [smsSending, setSmsSending] = useState(false)
  const [loading, setLoading] = useState(false)
  const [hint, setHint] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)

  const switchMode = (next: LoginMode) => {
    if (next === mode) {
      return
    }
    setMode(next)
    setHint(null)
    setError(null)
  }

  const showError = (err: unknown, fallback: string) => {
    setHint(null)
    if (err instanceof AuthError && err.waking) {
      setError(WAKING_HINT)
    } else {
      setError(err instanceof AuthError ? err.message : fallback)
    }
  }

  const submitPassword = async () => {
    setLoading(true)
    setHint(null)
    setError(null)
    try {
      await login(username.trim(), password, {
        // 唤醒提示口径由包提供（hint 已含「第 n/N 次」），页面不自写文案
        onRetry: ({ hint: retryHint }) => setHint(retryHint),
      })
    } catch (err) {
      showError(err, '登录失败，请检查网络')
      setLoading(false)
    }
  }

  const requestSmsCode = async () => {
    const target = phone.trim()
    if (target === '') {
      setError('请输入手机号')
      return
    }
    setSmsSending(true)
    setHint(null)
    setError(null)
    try {
      await sendSmsCode(target)
      setHint('验证码已发送，请查收短信')
    } catch (err) {
      showError(err, '验证码发送失败')
    } finally {
      setSmsSending(false)
    }
  }

  const submitSms = async () => {
    const target = phone.trim()
    const code = smsCode.trim()
    if (target === '' || code === '') {
      setError('请输入手机号和验证码')
      return
    }
    setLoading(true)
    setHint(null)
    setError(null)
    try {
      await smsLogin(target, code)
      onLoggedIn()
    } catch (err) {
      showError(err, '登录失败，请检查网络')
      setLoading(false)
    }
  }

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    if (mode === 'password') {
      await submitPassword()
    } else {
      await submitSms()
    }
  }

  return (
    <div className="authShell">
      <div className="authCard">
        <div className="authBrand">
          <BrandMark size={44} />
        </div>
        <h1 className="authTitle">量潮账号中心</h1>
        <p className="authSubtitle">登录后管理个人资料、密码与访问令牌</p>

        <form className="authForm" onSubmit={submit} noValidate>
          <div className="authTabs">
            <button
              type="button"
              className={mode === 'password' ? 'authTab authTabActive' : 'authTab'}
              aria-pressed={mode === 'password'}
              onClick={() => switchMode('password')}
            >
              密码登录
            </button>
            <button
              type="button"
              className={mode === 'sms' ? 'authTab authTabActive' : 'authTab'}
              aria-pressed={mode === 'sms'}
              onClick={() => switchMode('sms')}
            >
              验证码登录 / 注册
            </button>
          </div>

          {mode === 'password' ? (
            <>
              <label className="fieldLabel" htmlFor="login-username">
                账号
              </label>
              <input
                id="login-username"
                className="field"
                aria-label="账号（手机号/邮箱/用户名）"
                placeholder="手机号 / 邮箱 / 用户名"
                autoComplete="username"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
              />

              <label className="fieldLabel" htmlFor="login-password">
                密码
              </label>
              <input
                id="login-password"
                className="field"
                aria-label="密码"
                placeholder="请输入密码"
                type="password"
                autoComplete="current-password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
              />
            </>
          ) : (
            <>
              <p className="liteHint">未注册的手机号验证后自动创建账号。</p>
              <label className="fieldLabel" htmlFor="login-phone">
                手机号
              </label>
              <div className="fieldRow">
                <input
                  id="login-phone"
                  className="field"
                  inputMode="tel"
                  autoComplete="tel"
                  placeholder="请输入手机号"
                  value={phone}
                  onChange={(e) => setPhone(e.target.value)}
                />
                <button
                  type="button"
                  className="buttonSecondary"
                  disabled={smsSending}
                  onClick={() => void requestSmsCode()}
                >
                  {smsSending ? '发送中…' : '发送验证码'}
                </button>
              </div>

              <label className="fieldLabel" htmlFor="login-sms-code">
                验证码
              </label>
              <input
                id="login-sms-code"
                className="field"
                inputMode="numeric"
                maxLength={6}
                autoComplete="one-time-code"
                placeholder="6 位验证码"
                value={smsCode}
                onChange={(e) => setSmsCode(e.target.value)}
              />
            </>
          )}

          {hint && (
            <p className="notice noticeInfo" role="status">
              {hint}
            </p>
          )}
          {error && (
            <p className="notice noticeError" role="alert">
              {error}
            </p>
          )}

          <button className="primaryButton" type="submit" disabled={loading}>
            {loading ? '登录中…' : mode === 'password' ? '登录' : '登录 / 注册'}
          </button>
        </form>

        <p className="authFoot">量潮身份云 · 你的账号由你自己管理</p>
      </div>
    </div>
  )
}

export default Login
