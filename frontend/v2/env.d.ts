/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** Base URL the browser calls for the REST API. Default /api/v1 (proxied in dev). */
  readonly VITE_API_BASE_URL?: string
  /** Dev server only: backend the /api proxy forwards to. Default: hosted dev backend. */
  readonly VITE_API_PROXY_TARGET?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
