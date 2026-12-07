import { useState } from 'react'
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import AppBar from './components/AppBar'
import Account from './pages/Account'
import ChangePassword from './pages/ChangePassword'
import Login from './pages/Login'
import { ROUTE_PATHS } from './routes'
import { authService } from './services/authService'
import './App.css'

interface ShellProps {
  onLogout: () => void
}

// 登录后外壳：顶部 AppBar + 账号信息 / 修改密码两页；路由表单独导出便于测试
export function AppRoutes({ onLogout }: ShellProps) {
  return (
    <>
      <AppBar onLogout={onLogout} />
      <div className="liteMain">
        <Routes>
          <Route path={ROUTE_PATHS.account} element={<Account />} />
          <Route path={ROUTE_PATHS.changePassword} element={<ChangePassword />} />
          <Route path="*" element={<Navigate to={ROUTE_PATHS.account} replace />} />
        </Routes>
      </div>
    </>
  )
}

// 登录闸门：本地有 token 进账号页，否则进登录页；登出回登录页
function App() {
  const [token, setToken] = useState(() => authService.storedToken())

  if (!token) {
    return <Login onSuccess={() => setToken(authService.storedToken())} />
  }

  const logout = () => {
    authService.logout()
    setToken(null)
  }

  return (
    <BrowserRouter>
      <div className="liteApp">
        <AppRoutes onLogout={logout} />
      </div>
    </BrowserRouter>
  )
}

export default App
