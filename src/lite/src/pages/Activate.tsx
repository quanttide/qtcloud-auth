// 设备授权确认页：独立授权版式，不出现常规导航。
// 短码是页面视觉中心；确认与拒绝是两个明确的安全决策，拒绝不是取消。
import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { AuthError, DEFAULT_BASE_URL } from 'quanttide-auth'
import { authClient } from '../services/auth'
import { ROUTE_PATHS } from '../routes'

type Result = 'approved' | 'denied' | null

// 短码容错：去掉空格与连字符，转大写，再按四位一组补上连字符。
function normalize(raw: string): string {
  const clean = raw.replace(/[\s-]/g, '').toUpperCase()
  return clean.length === 8 ? `${clean.slice(0, 4)}-${clean.slice(4)}` : clean
}

async function approve(userCode: string, deny: boolean): Promise<void> {
  const token = authClient.token()
  if (!token) {
    throw new AuthError('未登录', 401)
  }
  const resp = await fetch(`${DEFAULT_BASE_URL}/oauth/device/approve`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
    body: JSON.stringify({ user_code: userCode, deny }),
  })
  if (!resp.ok) {
    const body = (await resp.json().catch(() => ({}))) as {
      error?: string
      error_description?: string
    }
    throw new AuthError(body.error_description ?? body.error ?? `HTTP ${resp.status}`, resp.status)
  }
}

function Activate() {
  const [params] = useSearchParams()
  const [code, setCode] = useState(normalize(params.get('user_code') ?? ''))
  const [busy, setBusy] = useState(false)
  const [result, setResult] = useState<Result>(null)
  const [error, setError] = useState<string | null>(null)

  const submit = async (deny: boolean) => {
    if (normalize(code).length !== 9) {
      setError('短码是四位一组、共八位，如 WDJB-MJHT')
      return
    }
    setBusy(true)
    setError(null)
    try {
      await approve(normalize(code), deny)
      setResult(deny ? 'denied' : 'approved')
    } catch (caught) {
      setError(caught instanceof AuthError ? caught.message : '确认失败，请稍后再试')
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="activatePage">
      <div className="activateCard">
        <div className="activateHead">
          <span className="activateMark" aria-hidden="true">
            <svg width="28" height="28" viewBox="0 0 24 24" fill="none">
              <rect x="3" y="4" width="18" height="13" rx="2.5" stroke="currentColor" strokeWidth="1.8" />
              <path d="M8 21h8M12 17v4" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
            </svg>
          </span>
          <p className="activateLabel">设备授权</p>
          <h2 className="activateTitle">确认外部设备登录</h2>
        </div>

        {result === null ? (
          <>
            <p className="activateIntro">请核对另一台设备显示的短码</p>

            <input
              id="user-code"
              className="codeInput"
              aria-label="设备屏幕上的短码"
              value={code}
              onChange={(event) => setCode(event.target.value)}
              placeholder="WDJB-MJHT"
              autoFocus
            />
            {error && (
              <p className="fieldError" role="alert">
                {error}
              </p>
            )}

            <p className="activateWarn">
              只有两边短码完全一致时才确认。确认后，另一台设备将获得当前账号的访问权限。
            </p>

            <button
              type="button"
              className="primaryButton"
              disabled={busy}
              onClick={() => void submit(false)}
            >
              确认设备登录
            </button>
            <button
              type="button"
              className="buttonReject"
              disabled={busy}
              onClick={() => void submit(true)}
            >
              拒绝此次请求
            </button>

            <p className="activateFoot">如果不是你发起的操作，请拒绝。</p>
          </>
        ) : (
          <>
            <div
              className={`resultCard ${result === 'approved' ? 'resultApproved' : 'resultDenied'}`}
            >
              <span className="resultIcon" aria-hidden="true">
                {result === 'approved' ? '✓' : '×'}
              </span>
              <p className="resultText">
                {result === 'approved'
                  ? '已确认。回到那台设备，它会在几秒内拿到令牌。'
                  : '已拒绝。那台设备这次拿不到令牌。'}
              </p>
            </div>
            <Link className="backLink" to={ROUTE_PATHS.account}>
              返回账号中心
            </Link>
          </>
        )}

        <p className="activateRevokeHint">
          确认后想收回授权，到账号安全页的访问令牌区撤销对应令牌。
        </p>
      </div>
    </section>
  )
}

export default Activate
