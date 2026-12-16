// 访问令牌页：给浏览器之外的客户端（连接器、Agent、CI）建令牌、看列表、撤销。
// 明文只在创建成功那一刻显示一次——后端只存哈希，关掉这一屏就再也拿不到。
import { useEffect, useState } from 'react'
import { AuthError, type PersonalToken } from 'quanttide-auth'
import { authClient } from '../services/auth'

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

interface TokenGroupsProps {
  tokens: PersonalToken[]
  pendingRevoke: string | null
  onAskRevoke: (id: string) => void
  onCancelRevoke: () => void
  onRevoke: (token: PersonalToken) => void
}

function TokenGroups({
  tokens,
  pendingRevoke,
  onAskRevoke,
  onCancelRevoke,
  onRevoke,
}: TokenGroupsProps) {
  const active = tokens.filter((token) => tokenState(token).tone === 'ok')
  const history = tokens.filter((token) => tokenState(token).tone === 'off')

  const renderRows = (rows: PersonalToken[]) => (
    <div className="tokenList">
      {rows.map((token) => {
        const state = tokenState(token)
        return (
          <article className="tokenRow" key={token.id}>
            <div className="tokenRowMain">
              <span className="tokenName">{token.name}</span>
              <span className={`badge ${state.tone === 'ok' ? 'badgeSuccess' : 'badgeMuted'}`}>
                {state.text}
              </span>
            </div>
            <div className="tokenRowMeta">
              <code>{token.prefix}…</code>
              <span>创建 {formatTime(token.createdAt)}</span>
              <span>最近使用 {formatTime(token.lastUsedAt)}</span>
              <span>到期 {token.expiresAt ? formatTime(token.expiresAt) : '不设期限'}</span>
            </div>
            {pendingRevoke === token.id ? (
              <div className="revokeConfirm" role="group" aria-label="确认撤销令牌">
                <p className="revokeText">
                  确认撤销「{token.name}」？撤销后使用该令牌的客户端会立即失去访问权限，且无法恢复。
                </p>
                <div className="revokeActions">
                  <button
                    type="button"
                    className="buttonDangerSolid"
                    onClick={() => onRevoke(token)}
                  >
                    确认撤销
                  </button>
                  <button type="button" className="buttonGhost" onClick={onCancelRevoke}>
                    取消
                  </button>
                </div>
              </div>
            ) : !token.revokedAt ? (
              <div className="tokenRowActions">
                <button
                  type="button"
                  className="buttonDanger"
                  onClick={() => onAskRevoke(token.id)}
                >
                  撤销
                </button>
              </div>
            ) : null}
          </article>
        )
      })}
    </div>
  )

  return (
    <>
      {active.length > 0 && (
        <section className="tokenGroup">
          <h4 className="tokenGroupTitle">有效令牌</h4>
          {renderRows(active)}
        </section>
      )}
      {history.length > 0 && (
        <section className="tokenGroup">
          <h4 className="tokenGroupTitle">历史令牌</h4>
          {renderRows(history)}
        </section>
      )}
    </>
  )
}

function Tokens() {
  const [tokens, setTokens] = useState<PersonalToken[] | null>(null)
  const [listError, setListError] = useState<string | null>(null)
  const [name, setName] = useState('')
  const [days, setDays] = useState<number>(0)
  const [creating, setCreating] = useState(false)
  const [created, setCreated] = useState<{ name: string; token: string } | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)
  const [copied, setCopied] = useState(false)
  const [pendingRevoke, setPendingRevoke] = useState<string | null>(null)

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

  const create = async () => {
    setCreating(true)
    setActionError(null)
    setNotice(null)
    setCopied(false)
    try {
      const made = await authClient.createToken({ name: name.trim(), expiresInDays: days })
      setCreated({ name: made.name, token: made.token })
      setName('')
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
      setNotice(`已撤销「${token.name}」`)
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

  if (listError) {
    return (
      <section className="page pageNarrow">
        <div className="card stateCard">
          <h2 className="pageTitle">访问令牌</h2>
          <p className="notice noticeError">{listError}</p>
          <button type="button" className="primaryButton" onClick={() => void load()}>
            重试
          </button>
        </div>
      </section>
    )
  }

  return (
    <section className="page">
      <header className="pageHead">
        <p className="eyebrow">安全</p>
        <h2 className="pageTitle">访问令牌</h2>
        <p className="pageSubtitle">
          给浏览器之外的客户端用：连接器、Agent、CI。令牌持有人的身份就是它调用接口时的身份，撤销即时生效。
        </p>
      </header>

      {created && (
        <section className="secretCard" role="alert">
          <div className="secretHead">
            <p className="secretTitle">令牌「{created.name}」已创建，请立即复制</p>
            <span className="secretBadge">仅显示一次</span>
          </div>
          <p className="secretHint">这一屏关掉就再也看不到明文了；服务端只存哈希。丢了就撤销后重建。</p>
          <div className="secretValue">
            <code className="tokenPlain">{created.token}</code>
            <button type="button" className="buttonOnDark" onClick={() => void copy()}>
              {copied ? '已复制' : '复制'}
            </button>
          </div>
        </section>
      )}

      <div className="tokensLayout">
        <section className="card tokenCreate">
          <h3 className="cardTitle">新建令牌</h3>
          <div className="stackForm">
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

            <button
              type="button"
              className="primaryButton"
              disabled={creating}
              onClick={() => void create()}
            >
              {creating ? '创建中…' : '创建令牌'}
            </button>
            <p className="formNote">令牌等同于程序密码，只交给可信的客户端。</p>
          </div>
        </section>

        <section className="card tokenListCard">
          <div className="listHead">
            <h3 className="cardTitle">我的令牌</h3>
          </div>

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

          {tokens === null ? (
            <p className="emptyState">加载中…</p>
          ) : tokens.length === 0 ? (
            <div className="emptyState">
              <p>还没有令牌。</p>
              <p className="emptyHint">在左侧填写名称与有效期，创建第一个令牌。</p>
            </div>
          ) : (
            <TokenGroups
              tokens={tokens}
              pendingRevoke={pendingRevoke}
              onAskRevoke={setPendingRevoke}
              onCancelRevoke={() => setPendingRevoke(null)}
              onRevoke={(token) => void revoke(token)}
            />
          )}
        </section>
      </div>
    </section>
  )
}

export default Tokens
