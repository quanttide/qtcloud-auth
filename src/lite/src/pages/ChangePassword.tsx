// 修改密码页：轻量表单，字段级实时校验，页内成功反馈。
import { useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { ROUTE_PATHS } from '../routes'
import { AuthError } from 'react-quanttide-auth'
import { authClient } from '../services/auth'

function ChangePassword() {
  const [oldPassword, setOldPassword] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [showOld, setShowOld] = useState(false)
  const [showNew, setShowNew] = useState(false)
  const [showConfirm, setShowConfirm] = useState(false)
  const [loading, setLoading] = useState(false)
  const [oldError, setOldError] = useState<string | null>(null)
  const [newError, setNewError] = useState<string | null>(null)
  const [confirmError, setConfirmError] = useState<string | null>(null)
  const [succeeded, setSucceeded] = useState(false)

  // 校验在输入过程中反馈，不等提交后才告诉用户
  const onNewPasswordChange = (value: string) => {
    setNewPassword(value)
    setNewError(value !== '' && value.length < 6 ? '新密码至少 6 位' : null)
    if (confirmPassword !== '') {
      setConfirmError(value !== confirmPassword ? '两次输入的密码不一致' : null)
    }
  }

  const onConfirmPasswordChange = (value: string) => {
    setConfirmPassword(value)
    setConfirmError(value !== '' && value !== newPassword ? '两次输入的密码不一致' : null)
  }

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    const nextOldError = oldPassword === '' ? '请输入当前密码' : null
    const nextNewError = newPassword.length < 6 ? '新密码至少 6 位' : null
    const nextConfirmError =
      confirmPassword !== newPassword ? '两次输入的密码不一致' : null
    setOldError(nextOldError)
    setNewError(nextNewError)
    setConfirmError(nextConfirmError)
    if (nextOldError || nextNewError || nextConfirmError) {
      return
    }
    setLoading(true)
    try {
      await authClient.changePassword(oldPassword, newPassword)
      setSucceeded(true)
    } catch (err) {
      // 无 token 时包直接抛 401「未登录」，不必先判 hasToken()
      setOldError(
        err instanceof AuthError && err.status === 401
          ? '未登录'
          : '修改失败，请检查原密码是否正确',
      )
    } finally {
      setLoading(false)
    }
  }

  if (succeeded) {
    return (
      <section className="page">
        <div className="card successCard">
          <span className="successMark" aria-hidden="true">
            ✓
          </span>
          <h2 className="pageTitle">密码修改成功</h2>
          <p className="pageSubtitle">下次登录请使用新密码。</p>
          <Link className="primaryButton successBack" to={ROUTE_PATHS.security}>
            返回账号安全
          </Link>
        </div>
      </section>
    )
  }

  return (
    <section className="page">
      <header className="pageHead">
        <h2 className="pageTitle">修改密码</h2>
        <p className="pageSubtitle">修改后旧密码立即失效，其他设备需用新密码重新登录。</p>
      </header>

      <form className="card formCard" onSubmit={submit} noValidate>
        <label className="fieldLabel" htmlFor="old-password">
          原密码
        </label>
        <div className="passwordField">
          <input
            id="old-password"
            className="field"
            aria-label="原密码"
            placeholder="请输入当前密码"
            type={showOld ? 'text' : 'password'}
            autoComplete="current-password"
            value={oldPassword}
            onChange={(e) => {
              setOldPassword(e.target.value)
              setOldError(null)
            }}
          />
          <button
            type="button"
            className="passwordToggle"
            aria-label={showOld ? '隐藏原密码' : '显示原密码'}
            onClick={() => setShowOld((v) => !v)}
          >
            {showOld ? '隐藏' : '显示'}
          </button>
        </div>
        {oldError && (
          <p className="fieldError" role="alert">
            {oldError}
          </p>
        )}

        <label className="fieldLabel" htmlFor="new-password">
          新密码
        </label>
        <div className="passwordField">
          <input
            id="new-password"
            className="field"
            aria-label="新密码"
            placeholder="请输入新密码"
            type={showNew ? 'text' : 'password'}
            autoComplete="new-password"
            value={newPassword}
            onChange={(e) => onNewPasswordChange(e.target.value)}
          />
          <button
            type="button"
            className="passwordToggle"
            aria-label={showNew ? '隐藏新密码' : '显示新密码'}
            onClick={() => setShowNew((v) => !v)}
          >
            {showNew ? '隐藏' : '显示'}
          </button>
        </div>
        <p className="fieldRule">至少 6 位</p>
        {newError && (
          <p className="fieldError" role="alert">
            {newError}
          </p>
        )}

        <label className="fieldLabel" htmlFor="confirm-password">
          确认新密码
        </label>
        <div className="passwordField">
          <input
            id="confirm-password"
            className="field"
            aria-label="确认新密码"
            placeholder="请再次输入新密码"
            type={showConfirm ? 'text' : 'password'}
            autoComplete="new-password"
            value={confirmPassword}
            onChange={(e) => onConfirmPasswordChange(e.target.value)}
          />
          <button
            type="button"
            className="passwordToggle"
            aria-label={showConfirm ? '隐藏确认密码' : '显示确认密码'}
            onClick={() => setShowConfirm((v) => !v)}
          >
            {showConfirm ? '隐藏' : '显示'}
          </button>
        </div>
        {confirmError && (
          <p className="fieldError" role="alert">
            {confirmError}
          </p>
        )}

        <button className="primaryButton formSubmit" type="submit" disabled={loading}>
          {loading ? '提交中…' : '确认修改'}
        </button>
      </form>

      <Link className="backLink" to={ROUTE_PATHS.security}>
        返回账号安全
      </Link>
    </section>
  )
}

export default ChangePassword
