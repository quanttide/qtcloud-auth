// 登录页：qtcloud-auth 账号登录（量潮账号统一入口）。
// 登录成功后回调 onSuccess（由 App 的登录闸门切换主界面）。
// 唤醒重试在 quanttide-auth 包内（502/503/504 自动重试 3 次 × 3 秒），
// 页面通过 onRetry 拿到进度显示「第 n/N 次」，不各写重试循环。
import { useState, type FormEvent } from 'react'
import { AuthError, authClient } from '../services/auth'

interface LoginProps {
  onSuccess: () => void
}

function Login({ onSuccess }: LoginProps) {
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
      await authClient.login(username.trim(), password, {
        onRetry: ({ attempt, retries }) =>
          setHint(`认证服务正在唤醒（首次访问约 1 分钟），第 ${attempt}/${retries} 次重试…`),
      })
      onSuccess()
    } catch (err) {
      setHint(null)
      if (err instanceof AuthError && err.waking) {
        setError('认证服务正在唤醒（首次访问约 1 分钟），请稍后重试')
      } else {
        setError(err instanceof AuthError ? err.message : '登录失败，请检查网络')
      }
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
          {hint && <p className="liteHint">{hint}</p>}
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
