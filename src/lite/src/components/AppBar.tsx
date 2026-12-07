// 顶部 AppBar（微信式）：居中标题，右侧登出
interface AppBarProps {
  onLogout?: () => void
}

function AppBar({ onLogout }: AppBarProps) {
  return (
    <header className="appBar">
      <span className="appBarSlot" aria-hidden="true" />
      <h1 className="appBarTitle">量潮账号中心</h1>
      {onLogout ? (
        <button type="button" className="appBarAction" onClick={onLogout}>
          退出
        </button>
      ) : (
        <span className="appBarSlot" aria-hidden="true" />
      )}
    </header>
  )
}

export default AppBar
