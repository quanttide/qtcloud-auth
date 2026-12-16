// 路由路径的唯一来源
export const ROUTE_PATHS = {
  account: '/',
  security: '/security',
  changePassword: '/password',
  activate: '/activate',
  // 旧路由，重定向到账号安全页
  tokens: '/tokens',
} as const
