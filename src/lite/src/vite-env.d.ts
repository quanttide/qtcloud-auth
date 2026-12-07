/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** qtcloud-auth 服务地址（经系统级 API 网关）；不注入则本地联调 localhost */
  readonly VITE_QTCLOUD_AUTH_BASE_URL?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
