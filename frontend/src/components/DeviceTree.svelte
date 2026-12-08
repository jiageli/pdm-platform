<script lang="ts">
  import type { HealthStatus } from '../api/types'
  import { healthStatusLabels } from '../utils/format'

  interface TreeItem {
    id: string
    name: string
    code?: string
    healthStatus?: HealthStatus
    online?: boolean
    alarmFlag?: boolean
  }

  let {
    title = '设备列表',
    items,
    selectedId = '',
    onselect
  }: {
    title?: string
    items: TreeItem[]
    selectedId?: string
    onselect: (id: string) => void
  } = $props()

  let keyword = $state('')
  const visible = $derived(
    items.filter((item) => {
      if (!keyword.trim()) return true
      const text = `${item.name} ${item.code || ''}`.toLowerCase()
      return text.includes(keyword.trim().toLowerCase())
    })
  )
</script>

<aside class="device-tree card" aria-label={title}>
  <header class="card-header">
    <div class="card-title" style="font-size:var(--font-size-sm)">{title}</div>
    <span class="badge badge-gray">{items.length}</span>
  </header>
  <div class="device-tree-filter">
    <input class="input" bind:value={keyword} placeholder="输入名称或编号" maxlength="64" aria-label="筛选设备" />
  </div>
  <div class="device-tree-list">
    {#if visible.length === 0}
      <div class="device-tree-empty">暂无匹配设备</div>
    {:else}
      {#each visible as item (item.id)}
        <button
          type="button"
          class="device-tree-item"
          class:active={selectedId === item.id}
          onclick={() => onselect(item.id)}
        >
          <span class="device-tree-dot" class:online={item.online} class:alarm={item.alarmFlag} aria-hidden="true"></span>
          <span class="device-tree-main">
            <span class="device-tree-name">{item.name}</span>
            <span class="device-tree-code">{item.code || item.id}</span>
          </span>
          {#if item.healthStatus}
            <span class="device-tree-health">{healthStatusLabels[item.healthStatus] || '—'}</span>
          {/if}
        </button>
      {/each}
    {/if}
  </div>
</aside>
