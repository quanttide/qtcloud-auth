// 注册页：独立的手机号验证码注册。建号必须过手机验证码（docs/dev-guide/provider/registration.md）：
// 验证码首登即建号（POST /oauth/token，grant_type=sms_code），成功后写入本地 token，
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
  const [codeSending, setCodeSending] = useState(false)
  const [loading, setLoading] = useState(false)
  const [hint, setHint] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)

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
    if (target === '' || value === '') {
      setError('请输入手机号和验证码')
      return
    }
    setLoading(true)
    setHint(null)
    setError(null)
    try {
      await registerWithSms(target, value)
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
        <p className="authSubtitle">手机号验证后创建账号，注册完成即可管理个人资料与访问令牌</p>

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
