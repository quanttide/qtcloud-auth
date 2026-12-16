// 修改密码页：旧密码验证 + 新密码（qtcloud-auth /oauth/password/change）。
import { useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { ROUTE_PATHS } from '../routes'
import { AuthError } from 'react-quanttide-auth'
import { authClient } from '../services/auth'

function ChangePassword() {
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
    setLoading(true)
    setError(null)
    try {
      await authClient.changePassword(oldPassword, newPassword)
      setSucceeded(true)
    } catch (err) {
      // 无 token 时包直接抛 401「未登录」，不必先判 hasToken()
      setError(err instanceof AuthError && err.status === 401 ? '未登录' : '修改失败，请检查原密码是否正确')
    } finally {
      setLoading(false)
    }
  }

  if (succeeded) {
    return (
      <section className="page pageNarrow">
        <div className="card formCard successCard">
          <span className="successMark" aria-hidden="true">
            ✓
          </span>
          <h2 className="pageTitle">密码修改成功</h2>
          <p className="pageSubtitle">下次登录请使用新密码。</p>
          <div className="successActions">
            <Link className="buttonPrimaryLink" to={ROUTE_PATHS.account}>
              返回账号信息
            </Link>
            <Link className="buttonSecondary" to={ROUTE_PATHS.tokens}>
              管理访问令牌
            </Link>
          </div>
        </div>
      </section>
    )
  }

  return (
    <section className="page pageNarrow">
      <div className="card formCard">
        <h2 className="pageTitle">修改密码</h2>
        <p className="pageSubtitle">修改后旧密码立即失效，其他设备需用新密码重新登录。</p>

        <ul className="securityTips">
          <li>使用未在其他网站使用过的密码；</li>
          <li>不要将密码与访问令牌混用。</li>
        </ul>

        <form className="stackForm" onSubmit={submit} noValidate>
          <label className="fieldLabel" htmlFor="old-password">
            原密码
          </label>
          <input
            id="old-password"
            className="field"
            aria-label="原密码"
            placeholder="输入当前密码"
            type="password"
            autoComplete="current-password"
            value={oldPassword}
            onChange={(e) => setOldPassword(e.target.value)}
          />

          <label className="fieldLabel" htmlFor="new-password">
            新密码（至少 6 位）
          </label>
          <input
            id="new-password"
            className="field"
            aria-label="新密码（至少 6 位）"
            placeholder="输入新密码"
            type="password"
            autoComplete="new-password"
            value={newPassword}
            onChange={(e) => setNewPassword(e.target.value)}
          />

          <label className="fieldLabel" htmlFor="confirm-password">
            确认新密码
          </label>
          <input
            id="confirm-password"
            className="field"
            aria-label="确认新密码"
            placeholder="再次输入新密码"
            type="password"
            autoComplete="new-password"
            value={confirmPassword}
            onChange={(e) => setConfirmPassword(e.target.value)}
          />

          {error && (
            <p className="notice noticeError" role="alert">
              {error}
            </p>
          )}

          <button className="primaryButton" type="submit" disabled={loading}>
            {loading ? '提交中…' : '确认修改'}
          </button>
        </form>

        <Link className="backLink" to={ROUTE_PATHS.account}>
          返回账号信息
        </Link>
      </div>
    </section>
  )
}

export default ChangePassword
