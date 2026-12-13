import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// 正式构建必须给身份云地址：产物带着空地址出去只会整页报错，在构建这层拦住。
function requireAuthBaseUrl() {
  return {
    name: 'require-auth-base-url',
    apply: 'build' as const,
    configResolved(config: { mode: string }) {
      const value = process.env.QTCLOUD_AUTH_BASE_URL
      if (!value || value.trim() === '') {
        throw new Error(
          `缺 QTCLOUD_AUTH_BASE_URL：正式构建必须给身份云地址（如 https://api.quanttide.com/qtcloud-auth）。当前 mode=${config.mode}`,
        )
      }
    },
  }
}

// 环境变量不带 VITE_ 前缀（仓库约定）：构建期把进程环境映射进 import.meta.env，
// quanttide-auth 的 DEFAULT_BASE_URL 从这里取。
function injectEnv() {
  return {
    name: 'inject-env',
    config() {
      return {
        define: {
          'import.meta.env.QTCLOUD_AUTH_BASE_URL': JSON.stringify(
            process.env.QTCLOUD_AUTH_BASE_URL ?? '',
          ),
        },
      }
    },
  }
}

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), requireAuthBaseUrl(), injectEnv()],
})
