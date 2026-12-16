// 账号信息页：个人资料摘要 + 用户名/手机号/邮箱 + 编辑昵称 + 邮箱验证 + 快捷入口。
import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { useAuth } from 'react-quanttide-auth'
import { DEFAULT_BASE_URL } from 'quanttide-auth'
import { ROUTE_PATHS } from '../routes'
import { authClient, bindPhone, sendEmailCode, sendSmsCode, verifyEmail } from '../services/auth'

function Account() {
  // 账号信息与登录态来自 react-quanttide-auth（装载时已拉取，401 自动退登录态）
  const { info, infoError, reload } = useAuth()
  const [draft, setDraft] = useState<string | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  // 邮箱验证：code 为 null 表示还没发码，非 null 时展示输入框
  const [code, setCode] = useState<string | null>(null)
  const [sending, setSending] = useState(false)
  // 手机绑定/验证：phoneOpen 为 false 时收起表单
  const [phoneOpen, setPhoneOpen] = useState(false)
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
    setSending(true)
    setNotice(null)
    try {
      await sendEmailCode()
      setCode('')
      setNotice('验证码已发到你的邮箱，5 分钟内有效')
    } catch (error) {
      setNotice(error instanceof Error ? error.message : '验证码发送失败')
    } finally {
      setSending(false)
    }
  }

  const submitEmailCode = async () => {
    const value = (code ?? '').trim()
    if (value === '') {
      return
    }
    try {
      await verifyEmail(value)
      setCode(null)
      setNotice('邮箱已验证')
      await reload()
    } catch (error) {
      setNotice(error instanceof Error ? error.message : '验证失败')
    }
  }

  const openPhoneForm = (initial: string) => {
    setPhone(initial)
    setSmsCode('')
    setSmsSent(false)
    setNotice(null)
    setPhoneOpen(true)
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
      await bindPhone(target, sms)
      setPhoneOpen(false)
      setNotice('手机号已绑定')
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
      <section className="page pageNarrow">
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
        <p className="eyebrow">个人资料</p>
        <h2 className="pageTitle">账号信息</h2>
        <p className="pageSubtitle">管理你的公开昵称与联系方式，账号信息仅在本人登录后可见。</p>
      </header>

      {notice && (
        <p className="notice noticeSuccess" role="status">
          {notice}
        </p>
      )}

      <div className="accountGrid">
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
                  编辑
                </button>
              </div>
              <p className="profileMeta">量潮账号 · 昵称可随时修改</p>
            </div>
          ) : (
            <div className="nicknameEditor">
              <label className="fieldLabel" htmlFor="nickname-input">
                昵称
              </label>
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

        <section className="card detailCard">
          <h3 className="cardTitle">基础信息</h3>
          <div className="detailList">
            <div className="detailRow">
              <span className="rowLabel">用户名</span>
              <span className="rowValue">{value(info?.username ?? '', '-')}</span>
            </div>
            <div className="detailRow">
              <span className="rowLabel">手机号</span>
              <span className="detailValue">
                <span className="rowValue">{value(info?.phone ?? '', '未绑定')}</span>
                {hasPhone && phoneVerified === true ? (
                  <span className="rowNote">（已验证）</span>
                ) : null}
                {hasPhone && phoneVerified === false ? (
                  <span className="rowNote">（未验证）</span>
                ) : null}
                {!hasPhone ? (
                  <span className="rowNote">绑定手机号后可用于登录</span>
                ) : null}
              </span>
              {!hasPhone && !phoneOpen ? (
                <button type="button" className="buttonGhost" onClick={() => openPhoneForm('')}>
                  绑定
                </button>
              ) : null}
              {hasPhone && phoneVerified === false && !phoneOpen ? (
                <button
                  type="button"
                  className="buttonGhost"
                  onClick={() => openPhoneForm(info?.phone ?? '')}
                >
                  验证
                </button>
              ) : null}
            </div>
            <div className="detailRow">
              <span className="rowLabel">邮箱</span>
              <span className="detailValue">
                <span className="rowValue">{value(info?.email ?? '', '未绑定')}</span>
                {info?.email ? (
                  <span className={`rowNote`}>
                    {emailVerified ? '（已验证）' : '（未验证）'}
                  </span>
                ) : null}
              </span>
              {!emailVerified && info?.email && code === null ? (
                <button
                  type="button"
                  className="buttonGhost"
                  disabled={sending}
                  onClick={() => void startEmailVerify()}
                >
                  验证
                </button>
              ) : null}
            </div>
          </div>
        </section>
      </div>

      {phoneOpen && (
        <section className="card verifyCard">
          <h3 className="cardTitle">{hasPhone ? '验证手机号' : '绑定手机号'}</h3>
          <p className="liteHint">验证码会发送到该手机号，60 秒内有效。</p>
          <div className="phoneForm">
            <div className="fieldGroup">
              <label className="fieldLabel" htmlFor="phone-input">
                手机号
              </label>
              <input
                id="phone-input"
                className="field"
                inputMode="tel"
                placeholder="请输入手机号"
                value={phone}
                onChange={(e) => setPhone(e.target.value)}
              />
            </div>
            <button
              type="button"
              className="buttonSecondary compactButton"
              disabled={smsSending}
              onClick={() => void requestSmsCode()}
            >
              {smsSending ? '发送中…' : '发验证码'}
            </button>
          </div>
          {smsSent && (
            <div className="phoneForm">
              <div className="fieldGroup">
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
              </div>
              <div className="inlineActions phoneActions">
                <button
                  type="button"
                  className="buttonPrimarySmall"
                  disabled={bindingPhone}
                  onClick={() => void confirmPhoneBind()}
                >
                  {bindingPhone ? '绑定中…' : '确认绑定'}
                </button>
                <button
                  type="button"
                  className="buttonGhost"
                  onClick={() => setPhoneOpen(false)}
                >
                  取消
                </button>
              </div>
            </div>
          )}
        </section>
      )}

      {code !== null && (
        <section className="card verifyCard">
          <h3 className="cardTitle">验证邮箱</h3>
          <p className="liteHint">输入发到 {info?.email} 的 6 位验证码，5 分钟内有效。</p>
          <div className="verifyRow">
            <input
              className="field"
              aria-label="邮箱验证码"
              inputMode="numeric"
              maxLength={6}
              placeholder="6 位验证码"
              autoFocus
              value={code}
              onChange={(e) => setCode(e.target.value)}
            />
            <button
              type="button"
              className="buttonPrimarySmall"
              onClick={() => void submitEmailCode()}
            >
              确认
            </button>
            <button type="button" className="buttonGhost" onClick={() => setCode(null)}>
              取消
            </button>
          </div>
        </section>
      )}

      <div className="quickGrid">
        <Link className="quickCard" to={ROUTE_PATHS.tokens}>
          <span className="quickTitle">访问令牌</span>
          <span className="quickHint">为连接器、Agent 与 CI 创建长期令牌</span>
        </Link>
        <Link className="quickCard" to={ROUTE_PATHS.changePassword}>
          <span className="quickTitle">修改密码</span>
          <span className="quickHint">定期更换密码，保护账号安全</span>
        </Link>
      </div>
    </section>
  )
}

export default Account
