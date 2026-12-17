// 注册页：独立的手机号验证码注册，同时设置登录密码。
// 建号必须过手机验证码（docs/dev-guide/provider/registration.md）：验证码校验通过后
// 以手机号 + 密码建号（POST /oauth/sms/register），成功后写入本地 token，
// 由 App 重挂 AuthProvider 切到主界面。登录在独立的登录页（pages/Login.tsx）。
import { useState, type FormEvent } from 'react'
import { AuthError, WAKING_HINT } from 'react-quanttide-auth'
import BrandMark from '../components/BrandMark'
import { registerWithSms, sendSmsCode } from '../services/auth'

interface RegisterProps {
  /** 验证码注册成功并已写入本地 token：通知外层重挂登录态 */
  onLoggedIn: () => void
  /** 切回登录页 */
  onLogin: () => void
}

function Register({ onLoggedIn, onLogin }: RegisterProps) {
  const [phone, setPhone] = useState('')
  const [code, setCode] = useState('')
  const [password, setPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [showPassword, setShowPassword] = useState(false)
  const [showConfirm, setShowConfirm] = useState(false)
  const [codeSending, setCodeSending] = useState(false)
  const [loading, setLoading] = useState(false)
  const [hint, setHint] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [passwordError, setPasswordError] = useState<string | null>(null)
  const [confirmError, setConfirmError] = useState<string | null>(null)

  // 校验在输入过程中反馈，不等提交后才告诉用户
  const onPasswordChange = (value: string) => {
    setPassword(value)
    setPasswordError(value !== '' && value.length < 6 ? '设置密码至少 6 位' : null)
    if (confirmPassword !== '') {
      setConfirmError(value !== confirmPassword ? '两次输入的密码不一致' : null)
    }
  }

  const onConfirmPasswordChange = (value: string) => {
    setConfirmPassword(value)
    setConfirmError(value !== '' && value !== password ? '两次输入的密码不一致' : null)
  }

  const showError = (err: unknown, fallback: string) => {
    setHint(null)
    if (err instanceof AuthError && err.waking) {
      setError(WAKING_HINT)
    } else {
      setError(err instanceof AuthError ? err.message : fallback)
    }
  }

  const requestCode = async () => {
    const target = phone.trim()
    if (target === '') {
      setError('请输入手机号')
      return
    }
    setCodeSending(true)
    setHint(null)
    setError(null)
    try {
      await sendSmsCode(target)
      setHint('验证码已发送，请查收短信')
    } catch (err) {
      showError(err, '验证码发送失败')
    } finally {
      setCodeSending(false)
    }
  }

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    const target = phone.trim()
    const value = code.trim()
    const nextPasswordError = password.length < 6 ? '设置密码至少 6 位' : null
    const nextConfirmError = confirmPassword !== password ? '两次输入的密码不一致' : null
    setPasswordError(nextPasswordError)
    setConfirmError(nextConfirmError)
    if (target === '' || value === '') {
      setError('请输入手机号和验证码')
      return
    }
    if (nextPasswordError || nextConfirmError) {
      return
    }
    setLoading(true)
    setHint(null)
    setError(null)
    try {
      await registerWithSms(target, value, password)
      onLoggedIn()
    } catch (err) {
      showError(err, '注册失败，请检查网络')
      setLoading(false)
    }
  }

  return (
    <div className="authShell">
      <div className="authCard">
        <div className="authBrand">
          <BrandMark size={44} />
        </div>
        <h1 className="authTitle">注册量潮账号</h1>
        <p className="authSubtitle">手机号验证后创建账号并设置登录密码</p>

        <form className="authForm" onSubmit={submit} noValidate>
          <p className="liteHint">验证码用于确认手机号，5 分钟内有效。</p>

          <label className="fieldLabel" htmlFor="register-phone">
            手机号
          </label>
          <div className="fieldRow">
            <input
              id="register-phone"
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
              disabled={codeSending}
              onClick={() => void requestCode()}
            >
              {codeSending ? '发送中…' : '发送验证码'}
            </button>
          </div>

          <label className="fieldLabel" htmlFor="register-code">
            验证码
          </label>
          <input
            id="register-code"
            className="field"
            inputMode="numeric"
            maxLength={6}
            autoComplete="one-time-code"
            placeholder="6 位验证码"
            value={code}
            onChange={(e) => setCode(e.target.value)}
          />

          <label className="fieldLabel" htmlFor="register-password">
            设置密码
          </label>
          <div className="passwordField">
            <input
              id="register-password"
              className="field"
              aria-label="设置密码"
              placeholder="请输入登录密码"
              type={showPassword ? 'text' : 'password'}
              autoComplete="new-password"
              value={password}
              onChange={(e) => onPasswordChange(e.target.value)}
            />
            <button
              type="button"
              className="passwordToggle"
              aria-label={showPassword ? '隐藏设置密码' : '显示设置密码'}
              onClick={() => setShowPassword((v) => !v)}
            >
              {showPassword ? '隐藏' : '显示'}
            </button>
          </div>
          <p className="fieldRule">至少 6 位</p>
          {passwordError && (
            <p className="fieldError" role="alert">
              {passwordError}
            </p>
          )}

          <label className="fieldLabel" htmlFor="register-confirm">
            确认密码
          </label>
          <div className="passwordField">
            <input
              id="register-confirm"
              className="field"
              aria-label="确认密码"
              placeholder="请再次输入登录密码"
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

          <button className="primaryButton formSubmit" type="submit" disabled={loading}>
            {loading ? '注册中…' : '注册'}
          </button>
        </form>

        <p className="authSwitch">
          已有账号？
          <button type="button" className="buttonGhost" onClick={onLogin}>
            登录
          </button>
        </p>

        <p className="authFoot">量潮身份云 · 你的账号由你自己管理</p>
      </div>
    </div>
  )
}

export default Register
