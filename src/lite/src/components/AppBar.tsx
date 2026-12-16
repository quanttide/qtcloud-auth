// 顶部导航：品牌 + 主导航 + 当前账号入口与退出（登录态来自 react-quanttide-auth）
import { NavLink } from 'react-router-dom'
import { useAuth } from 'react-quanttide-auth'
import BrandMark from './BrandMark'
import { ROUTE_PATHS } from '../routes'

const NAV_ITEMS = [
  { to: ROUTE_PATHS.account, label: '账号信息', end: true },
  { to: ROUTE_PATHS.tokens, label: '访问令牌', end: false },
  { to: ROUTE_PATHS.changePassword, label: '修改密码', end: false },
] as const

function AppBar() {
  const { logout, info } = useAuth()
  const seed = (info?.nickname || info?.username || info?.email || '').trim()
  const initial = seed === '' ? '量' : seed.slice(0, 1).toUpperCase()

  return (
    <header className="appBar">
      <div className="appBarInner">
        <div className="appBarBrand">
          <BrandMark size={30} />
          <span className="appBarBrandName">量潮账号中心</span>
        </div>

        <nav className="appNav" aria-label="主导航">
          {NAV_ITEMS.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              end={item.end}
              className={({ isActive }) => `appNavLink${isActive ? ' isActive' : ''}`}
            >
              {item.label}
            </NavLink>
          ))}
        </nav>

        <div className="appBarActions">
          <span className="appBarAvatar" aria-hidden="true">
            {initial}
          </span>
          <button type="button" className="appBarLogout" onClick={logout}>
            退出
          </button>
        </div>
      </div>
    </header>
  )
}

export default AppBar
