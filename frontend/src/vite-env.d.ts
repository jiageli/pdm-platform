/// <reference types="vite/client" />

interface PdmRuntimeEnv {
  apiBase?: string
  appName?: string
}

declare interface Window {
  __PDM_ENV__?: PdmRuntimeEnv
  __PDM_APP__?: unknown
}
