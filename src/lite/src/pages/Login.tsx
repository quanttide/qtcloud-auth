// 登录页：qtcloud-auth 账号登录（量潮账号统一入口）。
// 登录成功后回调 onSuccess（由 App 的登录闸门切换主界面）。
import { useState, type FormEvent } from 'react'
import { AuthError, authService } from '../services/authService'

const ATTEMPTS = 3
const RETRY_DELAY_MS = 3000

interface LoginProps {
  onSuccess: () => void
}

function Login({ onSuccess }: LoginProps) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  // 网关 5xx 多为共享 RDS 冷启动：自动重试，不把「服务正在唤醒」当成登录失败
  const submit = async (event: FormEvent) => {
    event.preventDefault()
    await login(ATTEMPTS)
  }

  async function login(retriesLeft: number) {
    setLoading(true)
    setError(null)
    try {
      await authService.login(username.trim(), password)
      onSuccess()
    } catch (err) {
      if (err instanceof AuthError && err.waking && retriesLeft > 1) {
        setError('认证服务正在唤醒（首次访问约 1 分钟），正在重试…')
        setTimeout(() => void login(retriesLeft - 1), RETRY_DELAY_MS)
        return
      }
      setError(err instanceof AuthError ? err.message : '登录失败，请检查网络')
      setLoading(false)
    }
  }

  return (
    <div className="liteApp">
      <main className="formPage">
        <h1 className="formTitle">量潮账号中心</h1>
        <p className="formHint">请使用量潮账号登录</p>
        <form onSubmit={submit}>
          <input
            className="field"
            aria-label="账号（手机号/邮箱/用户名）"
            placeholder="账号（手机号/邮箱/用户名）"
            autoComplete="username"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
          />
          <input
            className="field"
            aria-label="密码"
            placeholder="密码"
            type="password"
            autoComplete="current-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
          {error && <p className="liteError">{error}</p>}
          <button className="primaryButton" type="submit" disabled={loading}>
            {loading ? '登录中…' : '登录'}
          </button>
        </form>
      </main>
    </div>
  )
}

export default Login
