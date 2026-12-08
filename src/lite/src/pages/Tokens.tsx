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
      <main>
        <h2 className="liteSectionTitle">访问令牌</h2>
        <p className="liteError">{listError}</p>
        <button type="button" className="primaryButton" onClick={() => void load()}>
          重试
        </button>
      </main>
    )
  }

  return (
    <main>
      <h2 className="liteSectionTitle">访问令牌</h2>
      <p className="liteHint">
        给浏览器之外的客户端用：连接器、Agent、CI。令牌持有人的身份就是它调用接口时的身份，撤销即时生效。
      </p>

      <section className="tokenCreate">
        <label className="rowLabel" htmlFor="tokenName">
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
        <label className="rowLabel" htmlFor="tokenDays">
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
        <button type="button" className="primaryButton" disabled={creating} onClick={() => void create()}>
          {creating ? '创建中…' : '创建令牌'}
        </button>
      </section>

      {created && (
        <section className="tokenReveal" role="alert">
          <p className="tokenRevealTitle">令牌「{created.name}」已创建，请立即复制</p>
          <p className="liteHint">这一屏关掉就再也看不到明文了；服务端只存哈希。丢了就撤销后重建。</p>
          <code className="tokenPlain">{created.token}</code>
          <button type="button" className="rowAction" onClick={() => void copy()}>
            {copied ? '已复制' : '复制'}
          </button>
        </section>
      )}

      {notice && <p className="liteHint">{notice}</p>}
      {actionError && <p className="liteError">{actionError}</p>}

      <h3 className="liteSectionTitle">我的令牌</h3>
      {tokens === null ? (
        <p className="liteHint">加载中…</p>
      ) : tokens.length === 0 ? (
        <p className="liteHint">还没有令牌。</p>
      ) : (
        <section className="tokenList">
          {tokens.map((token) => {
            const state = tokenState(token)
            return (
              <div className="tokenRow" key={token.id}>
                <div className="tokenRowMain">
                  <span className="rowValue">{token.name}</span>
                  <span className={`tokenBadge tokenBadge-${state.tone}`}>{state.text}</span>
                </div>
                <div className="tokenRowMeta">
                  <code>{token.prefix}…</code>
                  <span>创建 {formatTime(token.createdAt)}</span>
                  <span>最近使用 {formatTime(token.lastUsedAt)}</span>
                  <span>到期 {token.expiresAt ? formatTime(token.expiresAt) : '不设期限'}</span>
                </div>
                {!token.revokedAt && (
                  <button type="button" className="rowAction" onClick={() => void revoke(token)}>
                    撤销
                  </button>
                )}
              </div>
            )
          })}
        </section>
      )}
    </main>
  )
}

export default Tokens
