// 个人资料页：资料卡 + 联系方式（统一行布局与验证交互）+ 账号安全快捷入口。
import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { useAuth } from 'react-quanttide-auth'
import { DEFAULT_BASE_URL } from 'quanttide-auth'
import { ROUTE_PATHS } from '../routes'
import {
  authClient,
  bindPhone,
  sendEmailChangeCode,
  sendEmailCode,
  sendSmsCode,
  verifyEmail,
  verifyEmailChange,
} from '../services/auth'

// 手机号默认脱敏：保留前 3 位与后 4 位
function maskPhone(phone: string): string {
  if (phone.length < 8) return phone
  return `${phone.slice(0, 3)}****${phone.slice(-4)}`
}

function Account() {
  // 账号信息与登录态来自 react-quanttide-auth（装载时已拉取，401 自动退登录态）
  const { info, infoError, reload } = useAuth()
  const [draft, setDraft] = useState<string | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  // 验证表单同一时间只展开一张：'email' | 'emailChange' | 'phone' | null
  const [openForm, setOpenForm] = useState<'email' | 'emailChange' | 'phone' | null>(null)
  const [emailCode, setEmailCode] = useState('')
  const [emailSending, setEmailSending] = useState(false)
  const [newEmail, setNewEmail] = useState('')
  const [emailChangeCode, setEmailChangeCode] = useState('')
  const [emailChangeSent, setEmailChangeSent] = useState(false)
  const [emailChangeSending, setEmailChangeSending] = useState(false)
  const [emailChanging, setEmailChanging] = useState(false)
  const [phone, setPhone] = useState('')
  const [smsCode, setSmsCode] = useState('')
  const [smsSent, setSmsSent] = useState(false)
  const [smsSending, setSmsSending] = useState(false)
  const [bindingPhone, setBindingPhone] = useState(false)
  // toolkit 0.1.2 的 UserInfo 还没带 phone_verified，从原始 /userinfo 补读；读不到按缺失处理
  const [phoneVerified, setPhoneVerified] = useState<boolean | undefined>(undefined)
  // 还没拉到信息也没报错 = 加载中
  const loading = info === null && infoError === null

  useEffect(() => {
    let alive = true
    const token = authClient.token()
    if (!token) return
    const run = async () => {
      try {
        const resp = await fetch(`${DEFAULT_BASE_URL}/userinfo`, {
          headers: { Authorization: `Bearer ${token}` },
        })
        if (!resp.ok) return
        const body = (await resp.json()) as { phone_verified?: boolean }
        if (alive) setPhoneVerified(body.phone_verified)
      } catch {
        // 网络异常时不显示手机验证状态，不拦截页面其他功能
      }
    }
    void run()
    return () => {
      alive = false
    }
  }, [info])

  const saveNickname = async () => {
    const nickname = (draft ?? '').trim()
    setDraft(null)
    if (nickname === '' || nickname === info?.nickname) {
      return
    }
    try {
      await authClient.updateNickname(nickname)
      setNotice('昵称已更新')
      await reload()
    } catch {
      setNotice('昵称更新失败，请稍后重试')
    }
  }

  const startEmailVerify = async () => {
    setOpenForm('email')
    setEmailCode('')
    setEmailSending(true)
    setNotice(null)
    try {
      await sendEmailCode()
      setNotice('验证码已发到你的邮箱，5 分钟内有效')
    } catch (error) {
      setNotice(error instanceof Error ? error.message : '验证码发送失败')
    } finally {
      setEmailSending(false)
    }
  }

  const submitEmailCode = async () => {
    const value = emailCode.trim()
    if (value === '') {
      return
    }
    try {
      await verifyEmail(value)
      setOpenForm(null)
      setNotice('邮箱已验证')
      await reload()
    } catch (error) {
      setNotice(error instanceof Error ? error.message : '验证失败')
    }
  }

  const openEmailChangeForm = (initial: string) => {
    setNewEmail(initial)
    setEmailChangeCode('')
    setEmailChangeSent(false)
    setNotice(null)
    setOpenForm('emailChange')
  }

  const requestEmailChangeCode = async () => {
    const target = newEmail.trim()
    if (target === '' || !target.includes('@')) {
      setNotice('请输入有效的邮箱')
      return
    }
    setEmailChangeSending(true)
    setNotice(null)
    try {
      await sendEmailChangeCode(target)
      setEmailChangeSent(true)
      setNotice('验证码已发到新邮箱，5 分钟内有效')
    } catch (error) {
      setNotice(error instanceof Error ? error.message : '验证码发送失败')
    } finally {
      setEmailChangeSending(false)
    }
  }

  const confirmEmailChange = async () => {
    const target = newEmail.trim()
    const code = emailChangeCode.trim()
    if (target === '' || code === '') {
      setNotice('请输入新邮箱和验证码')
      return
    }
    setEmailChanging(true)
    setNotice(null)
    try {
      await verifyEmailChange(target, code)
      setOpenForm(null)
      setNotice('邮箱已更换')
      await reload()
    } catch (error) {
      setNotice(error instanceof Error ? error.message : '更换失败，请稍后重试')
    } finally {
      setEmailChanging(false)
    }
  }

  const openPhoneForm = (initial: string) => {
    setPhone(initial)
    setSmsCode('')
    setSmsSent(false)
    setNotice(null)
    setOpenForm('phone')
  }

  const requestSmsCode = async () => {
    const target = phone.trim()
    if (target === '') {
      setNotice('请输入手机号')
      return
    }
    setSmsSending(true)
    setNotice(null)
    try {
      await sendSmsCode(target)
      setSmsSent(true)
      setNotice('验证码已发送，请查收短信')
    } catch (error) {
      setNotice(error instanceof Error ? error.message : '验证码发送失败')
    } finally {
      setSmsSending(false)
    }
  }

  const confirmPhoneBind = async () => {
    const target = phone.trim()
    const sms = smsCode.trim()
    if (target === '' || sms === '') {
      setNotice('请输入手机号和验证码')
      return
    }
    setBindingPhone(true)
    setNotice(null)
    try {
      const previous = info?.phone ?? ''
      await bindPhone(target, sms)
      setOpenForm(null)
      setNotice(previous === '' ? '手机号已绑定' : previous === target ? '手机号已验证' : '手机号已更换')
      await reload()
    } catch (error) {
      setNotice(error instanceof Error ? error.message : '绑定失败，请稍后重试')
    } finally {
      setBindingPhone(false)
    }
  }

  if (loading) {
    return (
      <section className="page">
        <div className="card stateCard">
          <p className="liteHint">加载中…</p>
        </div>
      </section>
    )
  }

  if (infoError) {
    return (
      <section className="page">
        <div className="card stateCard">
          <p className="notice noticeError">{infoError}</p>
          <button type="button" className="primaryButton" onClick={() => void reload()}>
            重试
          </button>
        </div>
      </section>
    )
  }

  const value = (text: string, empty: string) => (text === '' ? empty : text)
  // 缺失（老服务端）时不显示验证入口，不按默认值推断
  const emailVerified = info?.email_verified
  const hasPhone = (info?.phone ?? '') !== ''
  const seed = (info?.nickname || info?.username || info?.email || '').trim()
  const initial = seed === '' ? '量' : seed.slice(0, 1).toUpperCase()

  return (
    <section className="page">
      <header className="pageHead">
        <h2 className="pageTitle">个人资料</h2>
      </header>

      {notice && (
        <p className="notice noticeSuccess" role="status">
          {notice}
        </p>
      )}

      <section className="card profileCard">
        <div className="avatarLarge" aria-hidden="true">
          {initial}
        </div>
        {draft === null ? (
          <div className="profileBody">
            <div className="profileNameRow">
              <span className="profileName">{value(info?.nickname ?? '', '未设置昵称')}</span>
              <button
                type="button"
                className="buttonGhost"
                onClick={() => setDraft(info?.nickname ?? '')}
              >
                编辑昵称
              </button>
            </div>
            <p className="profileMeta">{value(info?.username ?? '', '-')}</p>
          </div>
        ) : (
          <div className="nicknameEditor">
            <input
              id="nickname-input"
              className="field"
              aria-label="昵称"
              maxLength={64}
              autoFocus
              value={draft}
              onChange={(e) => setDraft(e.target.value)}
            />
            <div className="inlineActions">
              <button
                type="button"
                className="buttonPrimarySmall"
                onClick={() => void saveNickname()}
              >
                保存
              </button>
              <button type="button" className="buttonGhost" onClick={() => setDraft(null)}>
                取消
              </button>
            </div>
          </div>
        )}
      </section>

      <h3 className="sectionTitle">联系方式</h3>
      <section className="card listCard">
        <div className="contactRow">
          <div className="contactMain">
            <span className="contactLabel">用户名</span>
            <span className="contactValue">{value(info?.username ?? '', '-')}</span>
            <span className="contactNote">账号标识</span>
          </div>
        </div>

        <div className="contactRow">
          <div className="contactMain">
            <span className="contactLabel">手机号</span>
            <span className="contactValue">
              {hasPhone ? maskPhone(info?.phone ?? '') : '未绑定'}
            </span>
            {!hasPhone && <span className="contactNote">绑定手机号后可用于登录</span>}
          </div>
          <div className="contactSide">
            {hasPhone && phoneVerified === true && (
              <span className="statusText statusOk">已验证</span>
            )}
            {hasPhone && phoneVerified === false && <span className="statusText">未验证</span>}
            {!hasPhone && openForm !== 'phone' && (
              <button type="button" className="buttonGhost" onClick={() => openPhoneForm('')}>
                绑定
              </button>
            )}
            {hasPhone && phoneVerified === false && openForm !== 'phone' && (
              <button
                type="button"
                className="buttonGhost"
                onClick={() => openPhoneForm(info?.phone ?? '')}
              >
                验证
              </button>
            )}
            {hasPhone && openForm !== 'phone' && (
              <button type="button" className="buttonGhost" onClick={() => openPhoneForm('')}>
                换绑
              </button>
            )}
          </div>
        </div>

        {openForm === 'phone' && (
          <div className="verifyForm">
            <p className="liteHint">验证码会发送到该手机号，60 秒内有效。</p>
            <label className="fieldLabel" htmlFor="phone-input">
              手机号
            </label>
            <div className="fieldRow">
              <input
                id="phone-input"
                className="field"
                inputMode="tel"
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
                {smsSending ? '发送中…' : '发验证码'}
              </button>
            </div>
            {smsSent && (
              <>
                <label className="fieldLabel" htmlFor="sms-code-input">
                  短信验证码
                </label>
                <input
                  id="sms-code-input"
                  className="field"
                  inputMode="numeric"
                  maxLength={6}
                  placeholder="6 位验证码"
                  value={smsCode}
                  onChange={(e) => setSmsCode(e.target.value)}
                />
                <div className="inlineActions">
                  <button
                    type="button"
                    className="buttonPrimarySmall"
                    disabled={bindingPhone}
                    onClick={() => void confirmPhoneBind()}
                  >
                    {bindingPhone ? '绑定中…' : '确认绑定'}
                  </button>
                  <button type="button" className="buttonGhost" onClick={() => setOpenForm(null)}>
                    取消
                  </button>
                </div>
              </>
            )}
            {!smsSent && (
              <div className="inlineActions">
                <button type="button" className="buttonGhost" onClick={() => setOpenForm(null)}>
                  取消
                </button>
              </div>
            )}
          </div>
        )}

        <div className="contactRow">
          <div className="contactMain">
            <span className="contactLabel">邮箱</span>
            <span className="contactValue">{value(info?.email ?? '', '未绑定')}</span>
          </div>
          <div className="contactSide">
            {info?.email && emailVerified && <span className="statusText statusOk">已验证</span>}
            {info?.email && !emailVerified && <span className="statusText">未验证</span>}
            {info?.email && !emailVerified && openForm !== 'email' && openForm !== 'emailChange' && (
              <button
                type="button"
                className="buttonGhost"
                disabled={emailSending}
                onClick={() => void startEmailVerify()}
              >
                验证
              </button>
            )}
            {openForm !== 'emailChange' && (
              <button
                type="button"
                className="buttonGhost"
                onClick={() => openEmailChangeForm('')}
              >
                {info?.email ? '更换' : '绑定邮箱'}
              </button>
            )}
          </div>
        </div>

        {openForm === 'emailChange' && (
          <div className="verifyForm">
            <p className="liteHint">验证码会发送到新邮箱，5 分钟内有效。</p>
            <label className="fieldLabel" htmlFor="new-email-input">
              新邮箱
            </label>
            <div className="fieldRow">
              <input
                id="new-email-input"
                className="field"
                inputMode="email"
                placeholder="请输入新邮箱"
                value={newEmail}
                onChange={(e) => setNewEmail(e.target.value)}
              />
              <button
                type="button"
                className="buttonSecondary"
                disabled={emailChangeSending}
                onClick={() => void requestEmailChangeCode()}
              >
                {emailChangeSending ? '发送中…' : '发验证码'}
              </button>
            </div>
            {emailChangeSent && (
              <>
                <label className="fieldLabel" htmlFor="email-change-code-input">
                  新邮箱验证码
                </label>
                <input
                  id="email-change-code-input"
                  className="field"
                  inputMode="numeric"
                  maxLength={6}
                  placeholder="6 位验证码"
                  value={emailChangeCode}
                  onChange={(e) => setEmailChangeCode(e.target.value)}
                />
                <div className="inlineActions">
                  <button
                    type="button"
                    className="buttonPrimarySmall"
                    disabled={emailChanging}
                    onClick={() => void confirmEmailChange()}
                  >
                    {emailChanging ? '更换中…' : '确认更换'}
                  </button>
                  <button type="button" className="buttonGhost" onClick={() => setOpenForm(null)}>
                    取消
                  </button>
                </div>
              </>
            )}
            {!emailChangeSent && (
              <div className="inlineActions">
                <button type="button" className="buttonGhost" onClick={() => setOpenForm(null)}>
                  取消
                </button>
              </div>
            )}
          </div>
        )}

        {openForm === 'email' && (
          <div className="verifyForm">
            <p className="liteHint">输入发到 {info?.email} 的 6 位验证码，5 分钟内有效。</p>
            <div className="fieldRow">
              <input
                className="field"
                aria-label="邮箱验证码"
                inputMode="numeric"
                maxLength={6}
                placeholder="6 位验证码"
                autoFocus
                value={emailCode}
                onChange={(e) => setEmailCode(e.target.value)}
              />
              <button
                type="button"
                className="buttonPrimarySmall"
                onClick={() => void submitEmailCode()}
              >
                确认
              </button>
              <button type="button" className="buttonGhost" onClick={() => setOpenForm(null)}>
                取消
              </button>
            </div>
          </div>
        )}
      </section>

      <h3 className="sectionTitle">账号安全</h3>
      <section className="card listCard">
        <Link className="entryRow" to={ROUTE_PATHS.changePassword}>
          <span className="entryMain">
            <span className="entryLabel">登录密码</span>
          </span>
          <span className="entryMeta">修改密码</span>
          <span className="entryChevron" aria-hidden="true">
            ›
          </span>
        </Link>
        <Link className="entryRow" to={ROUTE_PATHS.security}>
          <span className="entryMain">
            <span className="entryLabel">访问令牌</span>
          </span>
          <span className="entryMeta">管理令牌</span>
          <span className="entryChevron" aria-hidden="true">
            ›
          </span>
        </Link>
      </section>
    </section>
  )
}

export default Account
