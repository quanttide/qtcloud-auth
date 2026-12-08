// 顶部 AppBar（微信式）：居中标题，右侧登出（登录态由 react-quanttide-auth 提供）
import { useAuth } from 'react-quanttide-auth'

function AppBar() {
  const { logout } = useAuth()

  return (
    <header className="appBar">
      <span className="appBarSlot" aria-hidden="true" />
      <h1 className="appBarTitle">量潮账号中心</h1>
      <button type="button" className="appBarAction" onClick={logout}>
        退出
      </button>
    </header>
  )
}

export default AppBar
