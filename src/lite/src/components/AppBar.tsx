// 导航：手机端顶部栏（品牌 + 头像菜单）+ 底部标签栏；桌面端顶部导航。
// 头像点击展开账号菜单，退出登录放在菜单里，不与头像并列。
import { useEffect, useRef, useState } from 'react'
import { NavLink } from 'react-router-dom'
import { useAuth } from 'react-quanttide-auth'
import BrandMark from './BrandMark'
import { ROUTE_PATHS } from '../routes'

const NAV_ITEMS = [
  { to: ROUTE_PATHS.account, label: '个人资料', end: true },
  { to: ROUTE_PATHS.security, label: '账号安全', end: false },
] as const

function AppBar() {
  const { logout, info } = useAuth()
  const [menuOpen, setMenuOpen] = useState(false)
  const menuRef = useRef<HTMLDivElement>(null)
  const seed = (info?.nickname || info?.username || info?.email || '').trim()
  const initial = seed === '' ? '量' : seed.slice(0, 1).toUpperCase()

  // 点击菜单外任意处收起账号菜单
  useEffect(() => {
    if (!menuOpen) return
    const onPointerDown = (event: PointerEvent) => {
      if (menuRef.current && !menuRef.current.contains(event.target as Node)) {
        setMenuOpen(false)
      }
    }
    document.addEventListener('pointerdown', onPointerDown)
    return () => document.removeEventListener('pointerdown', onPointerDown)
  }, [menuOpen])

  return (
    <>
      <header className="appBar">
        <div className="appBarInner">
          <div className="appBarBrand">
            <BrandMark size={28} />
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

          <div className="appBarActions" ref={menuRef}>
            <button
              type="button"
              className="appBarAvatar"
              aria-label="账号菜单"
              aria-expanded={menuOpen}
              onClick={() => setMenuOpen((open) => !open)}
            >
              {initial}
            </button>
            {menuOpen && (
              <div className="accountMenu" role="menu">
                <button
                  type="button"
                  className="accountMenuItem"
                  role="menuitem"
                  onClick={logout}
                >
                  退出登录
                </button>
              </div>
            )}
          </div>
        </div>
      </header>

      <nav className="tabBar" aria-label="底部导航">
        {NAV_ITEMS.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            end={item.end}
            className={({ isActive }) => `tabBarLink${isActive ? ' isActive' : ''}`}
          >
            {item.label}
          </NavLink>
        ))}
      </nav>
    </>
  )
}

export default AppBar
