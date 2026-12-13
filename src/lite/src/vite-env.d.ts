/// <reference types="vite/client" />

// 构建期注入的环境变量：不带 VITE_ 前缀（仓库约定），由 vite.config.ts 的 injectEnv 映射。
interface ImportMetaEnv {
  /** qtcloud-auth 服务地址（经系统级 API 网关）；不注入则按模式回本地/生产缺省 */
  readonly QTCLOUD_AUTH_BASE_URL: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
