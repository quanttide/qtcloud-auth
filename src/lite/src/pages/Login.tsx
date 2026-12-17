// 登录页：qtcloud-auth 账号登录（量潮账号统一入口）。只做登录，注册独立成页（pages/Register.tsx）。
// 登录态由 react-quanttide-auth 管理：login 成功即进登录态，App 的闸门自动切换主界面。
// 唤醒重试在 quanttide-auth 包内（502/503/504 自动重试 3 次 × 3 秒），
// 页面通过 onRetry 拿到进度显示「第 n/N 次」，不各写重试循环。
import { useState, type FormEvent } from 'react'
import { AuthError, WAKING_HINT, useAuth } from 'react-quanttide-auth'
import BrandMark from '../components/BrandMark'

interface LoginProps {
  /** 切到独立的注册页 */
  onRegister: () => void
}

function Login({ onRegister }: LoginProps) {
  const { login } = useAuth()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [loading, setLoading] = useState(false)
  const [hint, setHint] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setLoading(true)
    setHint(null)
    setError(null)
    try {
      await login(username.trim(), password, {
        // 唤醒提示口径由包提供（hint 已含「第 n/N 次」），页面不自写文案
        onRetry: ({ hint: retryHint }) => setHint(retryHint),
      })
    } catch (err) {
      setHint(null)
      if (err instanceof AuthError && err.waking) {
        setError(WAKING_HINT)
      } else {
        setError(err instanceof AuthError ? err.message : '登录失败，请检查网络')
      }
      setLoading(false)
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
            {loading ? '登录中…' : '登录'}
          </button>
        </form>

        <p className="authSwitch">
          还没有账号？
          <button type="button" className="buttonGhost" onClick={onRegister}>
            注册
          </button>
        </p>

        <p className="authFoot">量潮身份云 · 你的账号由你自己管理</p>
      </div>
    </div>
  )
}

export default Login
