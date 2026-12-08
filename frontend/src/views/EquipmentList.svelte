<script lang="ts">
  import { onMount } from 'svelte'
  import { isApiError } from '../api/client'
  import {
    deleteEquipment,
    exportEquipmentsCsv,
    listEquipments,
    restoreEquipment
  } from '../api/equipments'
  import { getOrgTree, flattenOrgTree } from '../api/stats'
  import type { Equipment, EquipmentListQuery, EquipmentStatus, EquipmentType, OrgNode, Page } from '../api/types'
  import ConfirmDialog from '../components/ConfirmDialog.svelte'
  import DeviceTree from '../components/DeviceTree.svelte'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import Pagination from '../components/Pagination.svelte'
  import { navigate } from '../router'
  import { auth, can } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import {
    downloadBlob,
    equipmentStatusLabels,
    equipmentTypeLabels,
    formatDateTime,
    healthStatusLabels
  } from '../utils/format'

  let data = $state<Page<Equipment> | null>(null)
  let loading = $state(true)
  let error = $state<unknown>(null)
  let actionError = $state<unknown>(null)
  let orgs = $state<Array<OrgNode & { depth: number }>>([])

  let keyword = $state('')
  let orgId = $state('')
  let type = $state<EquipmentType | ''>('')
  let status = $state<EquipmentStatus | ''>('')
  let includeDeleted = $state(false)
  let sort = $state<EquipmentListQuery['sort']>('createdAt')
  let order = $state<'asc' | 'desc'>('desc')
  let page = $state(1)
  let size = $state(20)

  let pending = $state<{ kind: 'delete' | 'restore'; equipment: Equipment } | null>(null)
  let pendingBusy = $state(false)
  let exporting = $state(false)
  let requestSeq = 0

  const typeOptions: EquipmentType[] = ['PUMP', 'MOTOR', 'COMPRESSOR', 'FAN', 'OTHER']
  const statuses: EquipmentStatus[] = ['RUNNING', 'STOPPED', 'MAINTENANCE', 'RETIRED']
  const admin = $derived($auth.user?.roles.includes('ADMIN') ?? false)

  async function load(): Promise<void> {
    const seq = ++requestSeq
    loading = true
    error = null
    try {
      const result = await listEquipments({
        keyword,
        orgId,
        type,
        status,
        includeDeleted,
        sort,
        order,
        page,
        size
      })
      if (seq !== requestSeq) return
      data = result
    } catch (err) {
      if (seq !== requestSeq) return
      error = err
    } finally {
      if (seq === requestSeq) loading = false
    }
  }

  onMount(async () => {
    void load()
    if (can('org:read')) {
      try {
        orgs = flattenOrgTree(await getOrgTree())
      } catch {
        orgs = []
      }
    }
  })

  function applyFilters(event: SubmitEvent): void {
    event.preventDefault()
    page = 1
    void load()
  }

  function resetFilters(): void {
    keyword = ''
    orgId = ''
    type = ''
    status = ''
    includeDeleted = false
    sort = 'createdAt'
    order = 'desc'
    page = 1
    void load()
  }

  function changePage(next: number): void {
    page = next
    void load()
  }

  function askDelete(equipment: Equipment): void {
    actionError = null
    pending = { kind: 'delete', equipment }
  }

  function askRestore(equipment: Equipment): void {
    actionError = null
    pending = { kind: 'restore', equipment }
  }

  async function confirmPending(): Promise<void> {
    if (!pending) return
    pendingBusy = true
    actionError = null
    const current = pending
    try {
      if (current.kind === 'delete') {
        await deleteEquipment(current.equipment.id)
        notify('success', `设备 ${current.equipment.code} 已软删除，180 天内可恢复`)
      } else {
        await restoreEquipment(current.equipment.id, current.equipment.version)
        notify('success', `设备 ${current.equipment.code} 已恢复`)
      }
      pending = null
      await load()
    } catch (err) {
      pending = null
      actionError = err
      if (isApiError(err)) notify('error', err.display())
    } finally {
      pendingBusy = false
    }
  }

  async function exportCsv(): Promise<void> {
    exporting = true
    actionError = null
    try {
      const blob = await exportEquipmentsCsv({ keyword, orgId, type, status })
      downloadBlob(blob, `equipments-${new Date().toISOString().slice(0, 10)}.csv`)
      notify('success', 'CSV 导出已开始（UTF-8 BOM，最多 50000 行）')
    } catch (err) {
      actionError = err
    } finally {
      exporting = false
    }
  }

  function healthClass(health: string): string {
    if (health === 'HEALTHY') return 'badge-green'
    if (health === 'SUB_HEALTHY') return 'badge-amber'
    if (health === 'FAULT') return 'badge-red'
    return 'badge-purple'
  }

  function statusClass(value: string): string {
    if (value === 'RUNNING') return 'badge-green'
    if (value === 'MAINTENANCE') return 'badge-amber'
    if (value === 'RETIRED') return 'badge-gray'
    return 'badge-blue'
  }

  function referencesText(err: unknown): string {
    if (!isApiError(err)) return ''
    const refs = err.details?.references
    if (!Array.isArray(refs) || refs.length === 0) return ''
    return refs
      .map((item) => {
        if (item && typeof item === 'object') {
          const record = item as Record<string, unknown>
          return [record.type, record.code || record.name || record.id].filter(Boolean).join(':')
        }
        return String(item)
      })
      .join('、')
  }
</script>

<PageHeader
  title="设备台账"
  subtitle="设备台账、筛选与批量操作。"
  eyebrow="主数据"
>
  {#if can('equipment:import')}
    <button type="button" class="btn btn-sm" onclick={() => navigate('/equipments/import')}>批量导入</button>
  {/if}
  {#if can('equipment:export')}
    <button type="button" class="btn btn-sm" onclick={exportCsv} disabled={exporting}>
      {exporting ? '导出中…' : '导出 CSV'}
    </button>
  {/if}
  {#if can('equipment:write')}
    <button type="button" class="btn btn-sm btn-primary" onclick={() => navigate('/equipments/new')} data-testid="create-equipment">
      新增设备
    </button>
  {/if}
</PageHeader>

{#if actionError}
  <div class="error-banner" role="alert" style="margin-bottom:14px" data-testid="equipment-action-error">
    <span aria-hidden="true">!</span>
    <div>
      {isApiError(actionError) ? actionError.message : '操作失败'}
      {#if referencesText(actionError)}
        <div style="margin-top:4px">引用对象：{referencesText(actionError)}</div>
      {/if}
    </div>
    <button type="button" class="icon-btn" aria-label="关闭" onclick={() => (actionError = null)}>×</button>
  </div>
{/if}

<div class="equipment-layout">
  <DeviceTree
    title="设备树"
    items={(data?.items || []).map((equipment) => ({ id: equipment.id, name: equipment.name, code: equipment.code, healthStatus: equipment.healthStatus, online: equipment.status === 'RUNNING' }))}
    onselect={(id) => {
      const target = data?.items.find((item) => item.id === id)
      if (target) {
        keyword = target.code
        page = 1
        void load()
      }
    }}
  />
  <section class="card" style="margin-top:0">
  <form class="filter-bar" onsubmit={applyFilters}>
    <div class="field" style="min-width:180px">
      <label for="eq-keyword">编号 / 名称</label>
      <input id="eq-keyword" class="input" bind:value={keyword} placeholder="模糊匹配" maxlength="64" />
    </div>
    {#if orgs.length}
      <div class="field" style="min-width:150px">
        <label for="eq-org">所属组织</label>
        <select id="eq-org" class="select" bind:value={orgId}>
          <option value="">全部可见组织</option>
          {#each orgs as org (org.id)}
            <option value={org.id}>{'　'.repeat(org.depth)}{org.name}</option>
          {/each}
        </select>
      </div>
    {/if}
    <div class="field" style="min-width:120px">
      <label for="eq-type">设备类型</label>
      <select id="eq-type" class="select" bind:value={type}>
        <option value="">全部</option>
        {#each typeOptions as option}
          <option value={option}>{equipmentTypeLabels[option]}</option>
        {/each}
      </select>
    </div>
    <div class="field" style="min-width:110px">
      <label for="eq-status">运行状态</label>
      <select id="eq-status" class="select" bind:value={status}>
        <option value="">全部</option>
        {#each statuses as option}
          <option value={option}>{equipmentStatusLabels[option]}</option>
        {/each}
      </select>
    </div>
    <div class="field" style="min-width:130px">
      <label for="eq-sort">排序</label>
      <select id="eq-sort" class="select" bind:value={sort}>
        <option value="createdAt">创建时间</option>
        <option value="updatedAt">更新时间</option>
        <option value="code">设备编号</option>
        <option value="name">设备名称</option>
      </select>
    </div>
    <div class="field" style="min-width:80px">
      <label for="eq-order">方向</label>
      <select id="eq-order" class="select" bind:value={order}>
        <option value="desc">降序</option>
        <option value="asc">升序</option>
      </select>
    </div>
    <label class="checkbox-row" style="padding-bottom:8px">
      <input type="checkbox" bind:checked={includeDeleted} disabled={!admin} /> 含软删记录
    </label>
    <div class="field" style="min-width:80px">
      <label for="eq-size">每页</label>
      <select id="eq-size" class="select" bind:value={size} onchange={() => { page = 1; load() }}>
        <option value={10}>10</option>
        <option value={20}>20</option>
        <option value={50}>50</option>
        <option value={100}>100</option>
      </select>
    </div>
    <button type="submit" class="btn btn-sm btn-primary">查询</button>
    <button type="button" class="btn btn-sm btn-ghost" onclick={resetFilters}>重置</button>
  </form>

  {#if loading && !data}
    <LoadingState label="正在加载设备台账…" rows={5} />
  {:else if error && !data}
    <ErrorState {error} title="设备列表加载失败" onretry={load} />
  {:else if data && data.items.length === 0}
    <EmptyState
      icon="⚙"
      title="当前条件下没有设备"
      description={'调整筛选条件，或新增第一台设备。编号需符合 ^[A-Z0-9][A-Z0-9-]{2,63}$ 且全局唯一。'}
    >
      {#if can('equipment:write')}
        <button type="button" class="btn btn-sm btn-primary" onclick={() => navigate('/equipments/new')}>新增设备</button>
      {/if}
    </EmptyState>
  {:else if data}
    <div class="table-wrap">
      <table class="data-table" data-testid="equipment-table">
        <thead>
          <tr>
            <th>设备图片</th>
            <th>设备编号</th>
            <th>设备名称</th>
            <th>设备分类</th>
            <th>使用状态</th>
            <th>负责人</th>
            <th style="width:190px">操作</th>
          </tr>
        </thead>
        <tbody>
          {#each data.items as equipment (equipment.id)}
            <tr data-testid="equipment-row">
              <td><span class="equipment-thumb" aria-hidden="true">{equipment.type === 'PUMP' ? '⚙' : equipment.type === 'MOTOR' ? '◉' : equipment.type === 'FAN' ? '✧' : '▣'}</span></td>
              <td>
                <div class="cell-strong cell-mono">{equipment.code}</div>
                {#if equipment.deletedAt}<span class="badge badge-gray">已软删</span>{/if}
              </td>
              <td>
                <div>{equipment.name}</div>
                <div class="cell-muted">
                  {#if equipment.model}{equipment.model} · {/if}
                  <span class="badge {healthClass(equipment.healthStatus)}">{healthStatusLabels[equipment.healthStatus] || equipment.healthStatus}</span>
                </div>
              </td>
              <td>{equipmentTypeLabels[equipment.type] || '其他'}</td>
              <td><span class="badge {statusClass(equipment.status)}">{equipmentStatusLabels[equipment.status] || '运行'}</span></td>
              <td class="cell-muted">—</td>
              <td>
                <div class="cell-actions">
                  <button type="button" class="btn-link" onclick={() => navigate(`/equipments/${equipment.id}`)}>查看</button>
                  {#if can('equipment:write') && !equipment.deletedAt}
                    <button type="button" class="btn-link" onclick={() => navigate(`/equipments/${equipment.id}/edit`)}>编辑</button>
                    <button type="button" class="btn-link danger" onclick={() => askDelete(equipment)}>删除</button>
                  {/if}
                  {#if can('equipment:restore') && equipment.deletedAt}
                    <button type="button" class="btn-link" onclick={() => askRestore(equipment)}>恢复</button>
                  {/if}
                </div>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    <Pagination page={data.page} size={data.size} total={data.total} onpage={changePage} />
  {:else}
    <EmptyState icon="◌" title="暂无数据" description="请调整筛选条件后重试。" />
  {/if}
</section>
</div>


<ConfirmDialog
  open={pending !== null}
  title={pending?.kind === 'restore' ? '恢复设备' : '软删除设备'}
  message={pending
    ? pending.kind === 'restore'
      ? `确认恢复设备 ${pending.equipment.code}？恢复后重新进入可见范围，编号不变。`
      : `确认软删除设备 ${pending.equipment.code}？记录保留 180 天，被测点或传感器引用时服务端将返回 409 REFERENCED。`
    : ''}
  confirmText={pending?.kind === 'restore' ? '恢复' : '软删除'}
  danger={pending?.kind !== 'restore'}
  loading={pendingBusy}
  onconfirm={confirmPending}
  oncancel={() => (pending = null)}
/>
