import { useState } from 'react'
import { BrowserRouter, Navigate, Route, Routes, useLocation } from 'react-router-dom'
import { AuthProvider, useAuth } from 'react-quanttide-auth'
import AppBar from './components/AppBar'
import Account from './pages/Account'
import Activate from './pages/Activate'
import ChangePassword from './pages/ChangePassword'
import Login from './pages/Login'
import Register from './pages/Register'
import Security from './pages/Security'
import { ROUTE_PATHS } from './routes'
import './App.css'

// 登录后外壳：常规页面带顶部导航与底部标签栏；设备授权页用独立版式。
// 路由表单独导出便于测试。
export function AppRoutes() {
  const { pathname } = useLocation()
  const standalone = pathname === ROUTE_PATHS.activate

  return (
    <>
      {!standalone && <AppBar />}
      <main className={standalone ? 'liteMain liteMainStandalone' : 'liteMain'}>
        <Routes>
          <Route path={ROUTE_PATHS.account} element={<Account />} />
          <Route path={ROUTE_PATHS.security} element={<Security />} />
          <Route path={ROUTE_PATHS.changePassword} element={<ChangePassword />} />
          <Route path={ROUTE_PATHS.activate} element={<Activate />} />
          <Route
            path={ROUTE_PATHS.tokens}
            element={<Navigate to={ROUTE_PATHS.security} replace />}
          />
          <Route path="*" element={<Navigate to={ROUTE_PATHS.account} replace />} />
        </Routes>
      </main>
    </>
  )
}

// 未登录闸门内页：登录与注册各成独立一页，不挂路由，
// 浏览器地址保持原始目标（如 /activate?user_code=…），登录/注册成功后自动回到原始目标。
function AuthGate({ onLoggedIn }: { onLoggedIn: () => void }) {
  const [view, setView] = useState<'login' | 'register'>('login')

  if (view === 'register') {
    return <Register onLoggedIn={onLoggedIn} onLogin={() => setView('login')} />
  }

  return <Login onRegister={() => setView('register')} />
}

// 登录闸门：本地有 token 进主界面，否则进登录/注册页。
// 未登录时不挂路由，浏览器地址保持原始目标（如 /activate?user_code=…）；
// 登录成功后 BrowserRouter 挂载并读取当前地址，自动回到原始目标，否则落到 /。
function Shell({ onLoggedIn }: { onLoggedIn: () => void }) {
  const { token } = useAuth()

  if (!token) {
    return <AuthGate onLoggedIn={onLoggedIn} />
  }

  return (
    <BrowserRouter>
      <div className="liteApp">
        <AppRoutes />
      </div>
    </BrowserRouter>
  )
}

function App() {
  // 验证码注册成功后 token 已写入本地存储；换 key 重挂 AuthProvider，
  // 让它按存储重新初始化登录态（useAuth 未提供 setToken）。
  const [sessionEpoch, setSessionEpoch] = useState(0)

  return (
    <AuthProvider key={sessionEpoch}>
      <Shell onLoggedIn={() => setSessionEpoch((n) => n + 1)} />
    </AuthProvider>
  )
}

export default App
