/**
 * 浏览器整页跳转（SSO authorizeUrl 可能是相对路径或外部 IdP）。
 * 独立成函数便于单测 mock，避免 jsdom 的 location.assign 不可配置问题。
 */
export function assignLocation(url: string): void {
  if (typeof window === 'undefined') return
  if (!url) return
  window.location.assign(url)
}
