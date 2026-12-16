import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { AuthProvider, useAuth } from 'react-quanttide-auth'
import AppBar from './components/AppBar'
import Account from './pages/Account'
import Activate from './pages/Activate'
import ChangePassword from './pages/ChangePassword'
import Login from './pages/Login'
import Tokens from './pages/Tokens'
import { ROUTE_PATHS } from './routes'
import './App.css'

// 登录后外壳：顶部导航 + 账号信息 / 修改密码 / 访问令牌 / 设备确认；路由表单独导出便于测试
export function AppRoutes() {
  return (
    <>
      <AppBar />
      <main className="liteMain">
        <Routes>
          <Route path={ROUTE_PATHS.account} element={<Account />} />
          <Route path={ROUTE_PATHS.changePassword} element={<ChangePassword />} />
          <Route path={ROUTE_PATHS.tokens} element={<Tokens />} />
          <Route path={ROUTE_PATHS.activate} element={<Activate />} />
          <Route path="*" element={<Navigate to={ROUTE_PATHS.account} replace />} />
        </Routes>
      </main>
    </>
  )
}

// 登录闸门：本地有 token 进账号页，否则进登录页（登录态由 react-quanttide-auth 统一管理）
function Shell() {
  const { token } = useAuth()

  if (!token) {
    return <Login />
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
  return (
    <AuthProvider>
      <Shell />
    </AuthProvider>
  )
}

export default App
