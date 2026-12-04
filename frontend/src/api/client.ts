import axios, { AxiosError, type AxiosInstance } from 'axios'
import type { ApiErrorBody } from './types'

export const TOKEN_KEY = 'pdm_token'
export const REQUEST_ID_HEADER = 'X-Request-ID'

export class ApiError extends Error {
  code: string
  status: number
  requestId: string
  details: Record<string, unknown> | null

  constructor(body: Partial<ApiErrorBody> | undefined, status: number, fallback = '请求失败') {
    super(body?.message || fallback)
    this.name = 'ApiError'
    this.code = body?.code || (status === 0 ? 'NETWORK_ERROR' : 'INTERNAL')
    this.status = status
    this.requestId = body?.requestId || ''
    this.details = (body?.details as Record<string, unknown> | null | undefined) || null
  }

  get field(): string {
    const field = this.details?.field
    return typeof field === 'string' ? field : ''
  }

  display(): string {
    const trace = this.requestId ? `（requestId: ${this.requestId}）` : ''
    return `${this.message}${trace}`
  }
}

export function isApiError(error: unknown): error is ApiError {
  return error instanceof ApiError
}

export function getToken(): string {
  if (typeof window === 'undefined') return ''
  try {
    return window.localStorage.getItem(TOKEN_KEY) || ''
  } catch {
    return ''
  }
}

export function setToken(token: string): void {
  if (typeof window === 'undefined') return
  try {
    window.localStorage.setItem(TOKEN_KEY, token)
  } catch {
    /* localStorage can be unavailable in private mode */
  }
}

export function clearToken(): void {
  if (typeof window === 'undefined') return
  try {
    window.localStorage.removeItem(TOKEN_KEY)
  } catch {
    /* ignore */
  }
}

export function resolveApiBaseURL(): string {
  const fromEnv = import.meta.env.VITE_API_BASE_URL
  if (typeof fromEnv === 'string' && fromEnv.trim()) return fromEnv.replace(/\/$/, '')
  if (typeof window !== 'undefined' && window.__PDM_ENV__?.apiBase) {
    return String(window.__PDM_ENV__.apiBase).replace(/\/$/, '')
  }
  return ''
}

export type UnauthorizedHandler = () => void
export type ForbiddenHandler = (message: string) => void

let unauthorizedHandler: UnauthorizedHandler | null = null
let forbiddenHandler: ForbiddenHandler | null = null

export function onUnauthorized(handler: UnauthorizedHandler | null): void {
  unauthorizedHandler = handler
}

export function onForbidden(handler: ForbiddenHandler | null): void {
  forbiddenHandler = handler
}

function redirectToLogin(): void {
  if (typeof window === 'undefined') return
  if (window.location.pathname.startsWith('/login')) return
  const redirect = encodeURIComponent(window.location.pathname + window.location.search)
  window.location.assign(`/login?redirect=${redirect}`)
}

function makeRequestId(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return `web-${Date.now()}-${Math.random().toString(16).slice(2, 10)}`
}

/**
 * `responseType: 'blob'`（导出/模板下载）失败时，axios 仍会把 JSON 错误体放进 Blob。
 * 这里还原统一错误体，避免把 EXPORT_LIMIT_EXCEEDED 等业务码吞成 INTERNAL。
 */
async function readBlobText(body: unknown): Promise<string | null> {
  const candidate = body as { text?: () => Promise<string> } | null
  if (candidate && typeof candidate.text === 'function') {
    try {
      return await candidate.text()
    } catch {
      return null
    }
  }
  // jsdom 的部分 Blob 实现缺少 text()，用 FileReader 兜底；真实浏览器不会走到这里。
  if (typeof FileReader !== 'undefined' && body && typeof body === 'object') {
    try {
      return await new Promise<string>((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = () => resolve(String(reader.result ?? ''))
        reader.onerror = () => reject(reader.error)
        reader.readAsText(body as Blob)
      })
    } catch {
      return null
    }
  }
  return null
}

async function decodeErrorBody(body: unknown): Promise<ApiErrorBody | undefined> {
  // 跨 realm（浏览器/jsdom/worker）时 instanceof Blob 可能不可靠，改用 Blob 的文本读取契约判断。
  const text = await readBlobText(body)
  if (text !== null) {
    try {
      return JSON.parse(text) as ApiErrorBody
    } catch {
      return undefined
    }
  }
  if (typeof body === 'string') {
    try {
      return JSON.parse(body) as ApiErrorBody
    } catch {
      return undefined
    }
  }
  return body as ApiErrorBody | undefined
}

export function createApiClient(): AxiosInstance {
  const client = axios.create({
    baseURL: resolveApiBaseURL(),
    timeout: 30_000,
    headers: { Accept: 'application/json' }
  })

  client.interceptors.request.use((config) => {
    const token = getToken()
    if (token) {
      config.headers.set('Authorization', `Bearer ${token}`)
    }
    if (!config.headers.get(REQUEST_ID_HEADER)) {
      config.headers.set(REQUEST_ID_HEADER, makeRequestId())
    }
    return config
  })

  client.interceptors.response.use(
    (response) => response,
    async (error: AxiosError<ApiErrorBody>) => {
      const status = error.response?.status ?? 0
      const body = await decodeErrorBody(error.response?.data)
      const isLoginRequest = String(error.config?.url || '').includes('/auth/login')
      const apiError = new ApiError(body, status, error.message || '网络异常，请稍后重试')

      if (status === 401 && !isLoginRequest) {
        clearToken()
        if (unauthorizedHandler) unauthorizedHandler()
        else redirectToLogin()
      }

      if (status === 403 && forbiddenHandler) {
        forbiddenHandler(apiError.message || '无权限执行该操作')
      }

      return Promise.reject(apiError)
    }
  )

  return client
}

export const api = createApiClient()

/** Test/mock-only hook: point the client at a live mock server. */
export function setApiBaseURL(baseURL: string): void {
  api.defaults.baseURL = baseURL.replace(/\/$/, '')
}

export function requestIdFrom(error: unknown): string {
  return isApiError(error) ? error.requestId : ''
}
