import { api } from './client'
import type { MenuItem } from './types'

export async function getMenus(): Promise<MenuItem[]> {
  const { data } = await api.get<{ items: MenuItem[] }>('/api/v1/menus')
  return data.items
}
