// 账号信息页：查看用户名/昵称/手机号/邮箱 + 编辑昵称 + 修改密码入口。
import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useAuth } from 'react-quanttide-auth'
import { ROUTE_PATHS } from '../routes'
import { authClient } from '../services/auth'

function Account() {
  // 账号信息与登录态来自 react-quanttide-auth（装载时已拉取，401 自动退登录态）
  const { info, infoError, reload } = useAuth()
  const [draft, setDraft] = useState<string | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  // 还没拉到信息也没报错 = 加载中
  const loading = info === null && infoError === null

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

  if (loading) {
    return <p className="liteHint">加载中…</p>
  }

  if (infoError) {
    return (
      <main>
        <p className="liteError">{infoError}</p>
        <button type="button" className="primaryButton" onClick={() => void reload()}>
          重试
        </button>
      </main>
    )
  }

  const value = (text: string, empty: string) => (text === '' ? empty : text)

  return (
    <main>
      <h2 className="liteSectionTitle">账号信息</h2>
      {notice && <p className="liteHint">{notice}</p>}
      <section className="accountList">
        <div className="accountRow">
          <span className="rowLabel">昵称</span>
          {draft === null ? (
            <>
              <span className="rowValue">{value(info?.nickname ?? '', '未设置')}</span>
              <button
                type="button"
                className="rowAction"
                onClick={() => setDraft(info?.nickname ?? '')}
              >
                编辑
              </button>
            </>
          ) : (
            <span className="nicknameForm">
              <input
                className="field"
                style={{ marginTop: 0 }}
                aria-label="昵称"
                maxLength={64}
                autoFocus
                value={draft}
                onChange={(e) => setDraft(e.target.value)}
              />
              <button type="button" className="rowAction" onClick={() => void saveNickname()}>
                保存
              </button>
              <button type="button" className="rowAction" onClick={() => setDraft(null)}>
                取消
              </button>
            </span>
          )}
        </div>
        <div className="accountRow">
          <span className="rowLabel">用户名</span>
          <span className="rowValue">{value(info?.username ?? '', '-')}</span>
        </div>
        <div className="accountRow">
          <span className="rowLabel">手机号</span>
          <span className="rowValue">{value(info?.phone ?? '', '未绑定')}</span>
        </div>
        <div className="accountRow">
          <span className="rowLabel">邮箱</span>
          <span className="rowValue">{value(info?.email ?? '', '未绑定')}</span>
        </div>
      </section>
      <Link className="accountLink" to={ROUTE_PATHS.tokens}>
        访问令牌
      </Link>
      <Link className="accountLink" to={ROUTE_PATHS.changePassword}>
        修改密码
      </Link>
    </main>
  )
}

export default Account
