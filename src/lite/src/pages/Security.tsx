// 账号安全页：登录密码入口 + 访问令牌管理。
// 列表是页面主体；创建走独立弹窗，创建与凭证交付是同一弹窗内的两个状态；
// 撤销走确认框二次确认；历史令牌折叠在次要区域。
import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { AuthError, type PersonalToken } from 'quanttide-auth'
import { authClient } from '../services/auth'
import { ROUTE_PATHS } from '../routes'

const DAY_OPTIONS = [
  { value: 0, label: '不过期' },
  { value: 90, label: '90 天' },
  { value: 365, label: '1 年' },
] as const

function formatTime(value?: string): string {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '-'
  return date.toLocaleString('zh-CN', { hour12: false })
}

function tokenState(token: PersonalToken): { text: string; tone: 'ok' | 'off' } {
  if (token.revokedAt) return { text: '已撤销', tone: 'off' }
  if (token.expiresAt && new Date(token.expiresAt).getTime() < Date.now()) {
    return { text: '已过期', tone: 'off' }
  }
  return { text: '生效中', tone: 'ok' }
}

function Security() {
  const [tokens, setTokens] = useState<PersonalToken[] | null>(null)
  const [listError, setListError] = useState<string | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)
  // 创建弹窗：null 关闭；'form' 创建表单；'delivery' 凭证交付（同一弹窗内切换）
  const [modal, setModal] = useState<'form' | 'delivery' | null>(null)
  const [name, setName] = useState('')
  const [days, setDays] = useState<number>(0)
  const [creating, setCreating] = useState(false)
  const [created, setCreated] = useState<{ name: string; token: string } | null>(null)
  const [copied, setCopied] = useState(false)
  const [pendingRevoke, setPendingRevoke] = useState<PersonalToken | null>(null)
  const [historyOpen, setHistoryOpen] = useState(false)

  const load = async () => {
    try {
      setListError(null)
      setTokens(await authClient.listTokens())
    } catch (err) {
      setListError(err instanceof AuthError ? err.message : '令牌列表加载失败，请稍后重试')
    }
  }

  // 首次装载拉列表：先 await 再 setState，避免在 effect 体内同步改状态（eslint react-hooks）
  useEffect(() => {
    let alive = true
    const run = async () => {
      try {
        const rows = await authClient.listTokens()
        if (alive) setTokens(rows)
      } catch (err) {
        if (alive) {
          setListError(err instanceof AuthError ? err.message : '令牌列表加载失败，请稍后重试')
        }
      }
    }
    void run()
    return () => {
      alive = false
    }
  }, [])

  const openCreate = () => {
    setName('')
    setDays(0)
    setActionError(null)
    setModal('form')
  }

  const create = async () => {
    setCreating(true)
    setActionError(null)
    setNotice(null)
    setCopied(false)
    try {
      const made = await authClient.createToken({ name: name.trim(), expiresInDays: days })
      setCreated({ name: made.name, token: made.token })
      setModal('delivery')
      await load()
    } catch (err) {
      setActionError(err instanceof AuthError ? err.message : '创建令牌失败，请稍后重试')
    } finally {
      setCreating(false)
    }
  }

  const revoke = async (token: PersonalToken) => {
    setPendingRevoke(null)
    setActionError(null)
    setNotice(null)
    try {
      await authClient.revokeToken(token.id)
      setNotice(`已撤销“${token.name}”`)
      await load()
    } catch (err) {
      setActionError(err instanceof AuthError ? err.message : '撤销失败，请稍后重试')
    }
  }

  const copy = async () => {
    if (!created) return
    try {
      await navigator.clipboard.writeText(created.token)
      setCopied(true)
    } catch {
      setActionError('复制失败，请手动选中令牌文本复制')
    }
  }

  const active = tokens?.filter((token) => tokenState(token).tone === 'ok') ?? []
  const history = tokens?.filter((token) => tokenState(token).tone === 'off') ?? []

  return (
    <section className="page">
      <header className="pageHead">
        <h2 className="pageTitle">账号安全</h2>
      </header>

      {notice && (
        <p className="notice noticeSuccess" role="status">
          {notice}
        </p>
      )}
      {actionError && (
        <p className="notice noticeError" role="alert">
          {actionError}
        </p>
      )}

      <h3 className="sectionTitle">登录密码</h3>
      <section className="card listCard">
        <Link className="entryRow" to={ROUTE_PATHS.changePassword}>
          <span className="entryMain">
            <span className="entryLabel">登录密码</span>
            <span className="entryNote">管理账号的登录凭证，修改后旧密码立即失效</span>
          </span>
          <span className="entryMeta">修改密码</span>
          <span className="entryChevron" aria-hidden="true">
            ›
          </span>
        </Link>
      </section>

      <h3 className="sectionTitle">访问令牌</h3>
      <p className="sectionHint">
        允许外部程序使用你的账号身份访问服务。请只向可信任的程序提供访问令牌。
      </p>

      {listError ? (
        <section className="card stateCard">
          <p className="notice noticeError">{listError}</p>
          <button type="button" className="primaryButton" onClick={() => void load()}>
            重试
          </button>
        </section>
      ) : tokens === null ? (
        <section className="card stateCard">
          <p className="liteHint">加载中…</p>
        </section>
      ) : (
        <>
          <div className="tokenToolbar">
            <span className="tokenCount">有效令牌：{active.length}</span>
            <button type="button" className="primaryButton" onClick={openCreate}>
              创建访问令牌
            </button>
          </div>

          {active.length === 0 && history.length === 0 ? (
            <section className="card stateCard">
              <p className="emptyState">还没有令牌。</p>
            </section>
          ) : (
            <div className="tokenList">
              {active.map((token) => {
                const state = tokenState(token)
                return (
                  <article className="tokenCard" key={token.id}>
                    <div className="tokenCardHead">
                      <span className="tokenName">{token.name}</span>
                      <span
                        className={`badge ${state.tone === 'ok' ? 'badgeSuccess' : 'badgeMuted'}`}
                      >
                        {state.text}
                      </span>
                    </div>
                    <code className="tokenPrefix">{token.prefix}…</code>
                    <p className="tokenMeta">创建于 {formatTime(token.createdAt)}</p>
                    <p className="tokenMeta">
                      最近使用 {formatTime(token.lastUsedAt)} ·{' '}
                      {token.expiresAt ? `到期 ${formatTime(token.expiresAt)}` : '不设期限'}
                    </p>
                    {!token.revokedAt && (
                      <div className="tokenCardActions">
                        <button
                          type="button"
                          className="buttonDangerText"
                          onClick={() => setPendingRevoke(token)}
                        >
                          撤销令牌
                        </button>
                      </div>
                    )}
                  </article>
                )
              })}
            </div>
          )}

          {history.length > 0 && (
            <section className="historySection">
              <button
                type="button"
                className="historyToggle"
                aria-expanded={historyOpen}
                onClick={() => setHistoryOpen((open) => !open)}
              >
                <span>历史令牌（{history.length}）</span>
                <span>{historyOpen ? '收起' : '展开'}</span>
              </button>
              {historyOpen && (
                <div className="historyList">
                  {history.map((token) => {
                    const state = tokenState(token)
                    return (
                      <div className="historyRow" key={token.id}>
                        <span className="historyName">{token.name}</span>
                        <span className="historyMeta">
                          {state.text} · {token.prefix}… · 创建于 {formatTime(token.createdAt)}
                        </span>
                      </div>
                    )
                  })}
                </div>
              )}
            </section>
          )}
        </>
      )}

      {modal && (
        <div
          className="modalBackdrop"
          role="presentation"
          onClick={() => {
            // 交付状态不允许点背景关闭：必须点“我已保存令牌”确认
            if (modal === 'form') setModal(null)
          }}
        >
          <div
            className="modalCard"
            role="dialog"
            aria-modal="true"
            aria-label={modal === 'form' ? '创建访问令牌' : '访问令牌已创建'}
            onClick={(event) => event.stopPropagation()}
          >
            {modal === 'form' ? (
              <>
                <h3 className="modalTitle">创建访问令牌</h3>
                <label className="fieldLabel" htmlFor="tokenName">
                  令牌名
                </label>
                <input
                  id="tokenName"
                  className="field"
                  maxLength={64}
                  placeholder="例如：workbuddy 连接器"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                />
                <label className="fieldLabel" htmlFor="tokenDays">
                  有效期
                </label>
                <select
                  id="tokenDays"
                  className="field"
                  value={days}
                  onChange={(e) => setDays(Number(e.target.value))}
                >
                  {DAY_OPTIONS.map((option) => (
                    <option key={option.value} value={option.value}>
                      {option.label}
                    </option>
                  ))}
                </select>
                <p className="formNote">
                  令牌持有者可以使用你的账号身份访问服务，请勿将令牌提交到公开代码仓库。
                </p>
                <div className="modalActions">
                  <button type="button" className="buttonSecondary" onClick={() => setModal(null)}>
                    取消
                  </button>
                  <button
                    type="button"
                    className="primaryButton"
                    disabled={creating}
                    onClick={() => void create()}
                  >
                    {creating ? '创建中…' : '创建令牌'}
                  </button>
                </div>
              </>
            ) : (
              <>
                <h3 className="modalTitle">访问令牌已创建</h3>
                <p className="modalWarn">请立即复制。关闭此窗口后将无法再次查看完整令牌。</p>
                <code className="tokenPlain">{created?.token}</code>
                <button type="button" className="primaryButton" onClick={() => void copy()}>
                  {copied ? '已复制' : '复制完整令牌'}
                </button>
                <button
                  type="button"
                  className="buttonSecondary modalClose"
                  onClick={() => {
                    setModal(null)
                    setCreated(null)
                  }}
                >
                  我已保存令牌
                </button>
              </>
            )}
          </div>
        </div>
      )}

      {pendingRevoke && (
        <div className="modalBackdrop" role="presentation" onClick={() => setPendingRevoke(null)}>
          <div
            className="modalCard"
            role="alertdialog"
            aria-modal="true"
            aria-label="确认撤销令牌"
            onClick={(event) => event.stopPropagation()}
          >
            <h3 className="modalTitle">确认撤销“{pendingRevoke.name}”？</h3>
            <p className="modalWarn">撤销后使用该令牌的客户端会立即失去访问权限，且无法恢复。</p>
            <div className="modalActions">
              <button
                type="button"
                className="buttonSecondary"
                onClick={() => setPendingRevoke(null)}
              >
                取消
              </button>
              <button
                type="button"
                className="buttonDangerSolid"
                onClick={() => void revoke(pendingRevoke)}
              >
                确认撤销
              </button>
            </div>
          </div>
        </div>
      )}
    </section>
  )
}

export default Security
