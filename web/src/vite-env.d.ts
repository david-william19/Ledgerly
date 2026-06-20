/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** Override the API base URL. Defaults to "/api" (same-origin). */
  readonly VITE_API_BASE_URL?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
