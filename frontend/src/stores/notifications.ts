import { writable } from 'svelte/store'

export type NotificationKind = 'info' | 'success' | 'warning' | 'error'

export interface NotificationItem {
  id: number
  kind: NotificationKind
  message: string
  requestId?: string
}

let nextId = 1
export const notifications = writable<NotificationItem[]>([])

export function notify(kind: NotificationKind, message: string, requestId?: string): number {
  const id = nextId++
  notifications.update((items) => [...items, { id, kind, message, requestId }])
  if (typeof window !== 'undefined') {
    window.setTimeout(() => dismiss(id), kind === 'error' ? 8000 : 4500)
  }
  return id
}

export function dismiss(id: number): void {
  notifications.update((items) => items.filter((item) => item.id !== id))
}

export function clearNotifications(): void {
  notifications.set([])
}
