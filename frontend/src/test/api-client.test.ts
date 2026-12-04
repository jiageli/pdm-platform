import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { AxiosError } from 'axios'
import {
  ApiError,
  api,
  clearToken,
  getToken,
  onForbidden,
  onUnauthorized,
  setApiBaseURL,
  setToken
} from '../api/client'

function failureAdapter(status: number, data: Record<string, unknown>) {
  return (config: any) => {
    const response = { status, statusText: 'ERROR', headers: {}, config, data }
    return Promise.reject(new AxiosError('Request failed', AxiosError.ERR_BAD_REQUEST, config, undefined, response as never))
  }
}

describe('api client', () => {
  beforeEach(() => {
    setApiBaseURL('')
    clearToken()
    onUnauthorized(null)
    onForbidden(null)
  })

  afterEach(() => {
    onUnauthorized(null)
    onForbidden(null)
  })

  it('请求自动携带 Bearer 与 X-Request-ID', async () => {
    setToken('abc-token')
    let captured: any = null
    const { data } = await api.get('/api/v1/ping', {
      adapter: async (config) => {
        captured = config
        return { data: { ok: true }, status: 200, statusText: 'OK', headers: {}, config }
      }
    })
    expect(data.ok).toBe(true)
    expect(captured?.headers?.Authorization).toBe('Bearer abc-token')
    expect(captured?.headers?.['X-Request-ID']).toBeTruthy()
  })

  it('401 清 token、调用跳登录 handler 并保留 requestId', async () => {
    setToken('expired')
    const unauthorized = vi.fn()
    onUnauthorized(unauthorized)
    const promise = api.get('/api/v1/equipments', {
      adapter: failureAdapter(401, { code: 'UNAUTHORIZED', message: '登录已失效', requestId: 'req-401' })
    })
    await expect(promise).rejects.toBeInstanceOf(ApiError)
    await expect(promise).rejects.toMatchObject({ code: 'UNAUTHORIZED', status: 401, requestId: 'req-401' })
    expect(getToken()).toBe('')
    expect(unauthorized).toHaveBeenCalledTimes(1)
  })

  it('登录接口 401 不触发全局跳转', async () => {
    setToken('keep-me')
    const unauthorized = vi.fn()
    onUnauthorized(unauthorized)
    await expect(
      api.post(
        '/api/v1/auth/login',
        { username: 'admin', password: 'bad' },
        { adapter: failureAdapter(401, { code: 'INVALID_CREDENTIALS', message: '用户名或密码错误', requestId: 'req-login' }) }
      )
    ).rejects.toMatchObject({ code: 'INVALID_CREDENTIALS' })
    expect(getToken()).toBe('keep-me')
    expect(unauthorized).not.toHaveBeenCalled()
  })

  it('403 触发统一无权限提示', async () => {
    setToken('viewer-token')
    const forbidden = vi.fn()
    onForbidden(forbidden)
    await expect(
      api.post(
        '/api/v1/equipments',
        {},
        { adapter: failureAdapter(403, { code: 'FORBIDDEN', message: '无权限', requestId: 'req-403' }) }
      )
    ).rejects.toBeInstanceOf(ApiError)
    expect(forbidden).toHaveBeenCalledWith('无权限')
  })

  it('网络错误统一为 NETWORK_ERROR', async () => {
    await expect(
      api.get('/api/v1/health', {
        adapter: (config) => Promise.reject(new AxiosError('Network Error', 'ERR_NETWORK', config))
      })
    ).rejects.toMatchObject({ code: 'NETWORK_ERROR', status: 0 })
  })

  it('blob 响应的 JSON 错误体保留业务码与 requestId（导出超限）', async () => {
    const blob = new Blob(
      [JSON.stringify({ code: 'EXPORT_LIMIT_EXCEEDED', message: '导出最多 50000 行', requestId: 'req-export' })],
      { type: 'application/json' }
    )
    await expect(
      api.get('/api/v1/equipments/export', {
        responseType: 'blob',
        adapter: failureAdapter(400, blob as unknown as Record<string, unknown>)
      })
    ).rejects.toMatchObject({
      code: 'EXPORT_LIMIT_EXCEEDED',
      status: 400,
      requestId: 'req-export'
    })
  })
})
