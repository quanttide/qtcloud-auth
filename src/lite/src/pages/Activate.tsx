// 设备授权确认页：命令行、连接器这类开不了浏览器的客户端在这里被认领。
//
// 短码由那台设备显示，人敲进这个页面。确认前要比对短码——确认的是“屏幕上这台设备”，
// 不是“某个请求”；比对不上就拒绝。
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
    <section className="page pageNarrow">
      <div className="card activateCard">
        <div className="activateHeader">
          <span className="activateMark" aria-hidden="true">
            <svg width="26" height="26" viewBox="0 0 24 24" fill="none">
              <rect x="3" y="4" width="18" height="13" rx="2.5" stroke="currentColor" strokeWidth="1.8" />
              <path d="M8 21h8M12 17v4" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
            </svg>
          </span>
          <div>
            <p className="eyebrow">设备授权</p>
            <h2 className="pageTitle">确认命令行登录</h2>
          </div>
        </div>

        <p className="pageSubtitle">
          在那台设备的屏幕上会显示一个短码，对照无误再确认。确认的是那台设备，不是你当前这台。
        </p>

        {result === null ? (
          <>
            <div className="authorizeNotice">
              <p className="authorizeNoticeTitle">只在短码与面前那台设备一致时确认</p>
              <p className="authorizeNoticeText">如果不是你刚发起的登录，请选择拒绝。</p>
            </div>

            <label className="fieldLabel" htmlFor="user-code">
              设备屏幕上的短码
            </label>
            <input
              id="user-code"
              className="field codeInput"
              value={code}
              onChange={(event) => setCode(event.target.value)}
              placeholder="WDJB-MJHT"
              autoFocus
            />
            <p className="liteHint codeHint">格式如 WDJB-MJHT，确认后那台设备会立即拿到登录态。</p>

            <div className="activateActions">
              <button
                type="button"
                className="primaryButton"
                onClick={() => void submit(false)}
                disabled={busy}
              >
                确认这台设备
              </button>
              <button
                type="button"
                className="buttonReject"
                onClick={() => void submit(true)}
                disabled={busy}
              >
                不是我发起的，拒绝
              </button>
            </div>
          </>
        ) : (
          <div className={`resultCard ${result === 'approved' ? 'resultApproved' : 'resultDenied'}`}>
            <span className="resultIcon" aria-hidden="true">
              {result === 'approved' ? '✓' : '×'}
            </span>
            <p className="resultText">
              {result === 'approved'
                ? '已确认。回到那台设备，它会在几秒内拿到令牌。'
                : '已拒绝。那台设备这次拿不到令牌。'}
            </p>
          </div>
        )}

        {error && (
          <p className="notice noticeError" role="alert">
            {error}
          </p>
        )}

        <p className="liteHint activateFoot">
          短码在这些设备上由程序显示；确认后想收回，去
          <Link className="inlineLink" to={ROUTE_PATHS.tokens}>
            访问令牌
          </Link>
          撤销。
        </p>
      </div>
    </section>
  )
}

export default Activate
