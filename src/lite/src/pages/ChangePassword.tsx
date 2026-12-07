// 修改密码页：旧密码验证 + 新密码（qtcloud-auth /oauth/password/change）。
import { useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { ROUTE_PATHS } from '../routes'
import { AccountApi } from '../services/accountApi'
import { authService } from '../services/authService'

function ChangePassword() {
  const [api] = useState(() => {
    const token = authService.storedToken()
    return token ? new AccountApi(token) : null
  })
  const [oldPassword, setOldPassword] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [succeeded, setSucceeded] = useState(false)

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    if (newPassword.length < 6) {
      setError('新密码至少 6 位')
      return
    }
    if (newPassword !== confirmPassword) {
      setError('两次输入的新密码不一致')
      return
    }
    if (!api) {
      setError('未登录')
      return
    }
    setLoading(true)
    setError(null)
    try {
      await api.changePassword(oldPassword, newPassword)
      setSucceeded(true)
    } catch {
      setError('修改失败，请检查原密码是否正确')
    } finally {
      setLoading(false)
    }
  }

  if (succeeded) {
    return (
      <main className="formPage">
        <h2 className="formTitle">密码修改成功</h2>
        <Link className="accountLink" to={ROUTE_PATHS.account}>
          返回账号信息
        </Link>
      </main>
    )
  }

  return (
    <main className="formPage">
      <h2 className="formTitle">修改密码</h2>
      <form onSubmit={submit}>
        <input
          className="field"
          aria-label="原密码"
          placeholder="原密码"
          type="password"
          autoComplete="current-password"
          value={oldPassword}
          onChange={(e) => setOldPassword(e.target.value)}
        />
        <input
          className="field"
          aria-label="新密码（至少 6 位）"
          placeholder="新密码（至少 6 位）"
          type="password"
          autoComplete="new-password"
          value={newPassword}
          onChange={(e) => setNewPassword(e.target.value)}
        />
        <input
          className="field"
          aria-label="确认新密码"
          placeholder="确认新密码"
          type="password"
          autoComplete="new-password"
          value={confirmPassword}
          onChange={(e) => setConfirmPassword(e.target.value)}
        />
        {error && <p className="liteError">{error}</p>}
        <button className="primaryButton" type="submit" disabled={loading}>
          {loading ? '提交中…' : '确认修改'}
        </button>
      </form>
      <Link className="accountLink" to={ROUTE_PATHS.account}>
        返回账号信息
      </Link>
    </main>
  )
}

export default ChangePassword
