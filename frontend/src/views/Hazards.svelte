<script lang="ts">
  import { onMount } from 'svelte'
  import { isApiError } from '../api/client'
  import { listEquipments } from '../api/equipments'
  import { closeHazard, createHazard, getHazard, listHazards, updateHazard } from '../api/p1'
  import type { Equipment, Hazard, HazardSourceType, HazardStatus, Page, Severity } from '../api/types'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import Modal from '../components/Modal.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import Pagination from '../components/Pagination.svelte'
  import { navigate } from '../router'
  import { can } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import { equipmentTypeLabels, formatDateTime } from '../utils/format'
  import { hazardSourceLabel, hazardStatusLabels } from '../utils/labels'
  import { hazardStatusClass, severityClass, severityDisplayLabel, severityLabels } from '../utils/p1'

  let { id = '' }: { id?: string } = $props()

  const statuses: HazardStatus[] = ['OPEN', 'HANDLING', 'CLOSED']
  const severities: Severity[] = ['CRITICAL', 'MAJOR', 'MINOR', 'INFO']
  const sourceTypes: HazardSourceType[] = ['FAULT', 'INSPECTION', 'MANUAL']

  let data = $state<Page<Hazard> | null>(null)
  let loading = $state(true)
  let error = $state<unknown>(null)
  let seq = 0

  let equipmentId = $state('')
  let status = $state<HazardStatus | ''>('')
  let from = $state('')
  let to = $state('')
  let page = $state(1)
  let size = $state(20)

  let equipmentOptions = $state<Equipment[]>([])
  const equipmentById = $derived(new Map(equipmentOptions.map((item) => [item.id, item])))
  let createOpen = $state(false)
  let createBusy = $state(false)
  let createError = $state<unknown>(null)
  let form = $state({
    equipmentId: '',
    title: '',
    description: '',
    severity: 'MINOR' as Severity,
    sourceType: 'MANUAL' as HazardSourceType,
    dueAt: ''
  })

  let detailOpen = $state(false)
  let selected = $state<Hazard | null>(null)
  let detailLoading = $state(false)
  let detailError = $state<unknown>(null)
  let busy = $state(false)
  let transitionError = $state<unknown>(null)
  let closeNote = $state('')

  async function load(silent = false): Promise<void> {
    const current = ++seq
    if (!silent) loading = true
    error = null
    try {
      const result = await listHazards({
        equipmentId,
        status,
        from: from ? new Date(from).toISOString() : '',
        to: to ? new Date(to).toISOString() : '',
        page,
        size
      })
      if (current === seq) data = result
    } catch (err) {
      if (current === seq) error = err
    } finally {
      if (current === seq) loading = false
    }
  }

  async function loadEquipments(): Promise<void> {
    if (!can('equipment:read')) return
    try {
      equipmentOptions = (await listEquipments({ page: 1, size: 200 })).items
    } catch {
      equipmentOptions = []
    }
  }

  onMount(() => {
    void load()
    void loadEquipments()
    if (id) void openById(id)
  })

  async function openById(hazardId: string): Promise<void> {
    detailOpen = true
    detailLoading = true
    detailError = null
    selected = null
    try {
      selected = await getHazard(hazardId)
    } catch (err) {
      detailError = err
    } finally {
      detailLoading = false
    }
  }

  async function openDetail(hazard: Hazard): Promise<void> {
    selected = hazard
    detailOpen = true
    detailLoading = true
    detailError = null
    closeNote = ''
    try {
      selected = await getHazard(hazard.id)
    } catch (err) {
      detailError = err
    } finally {
      detailLoading = false
    }
  }

  function closeDetail(): void {
    detailOpen = false
    selected = null
    if (id) navigate('/hazards', { replace: true })
  }

  function search(event: SubmitEvent): void {
    event.preventDefault()
    page = 1
    void load()
  }

  function reset(): void {
    equipmentId = ''
    status = ''
    from = ''
    to = ''
    page = 1
    void load()
  }

  function changePage(next: number): void {
    page = next
    void load()
  }

  function openCreate(): void {
    createOpen = true
    createError = null
    form = {
      equipmentId: equipmentOptions[0]?.id || '',
      title: '',
      description: '',
      severity: 'MINOR',
      sourceType: 'MANUAL',
      dueAt: ''
    }
  }

  async function submitCreate(event: SubmitEvent): Promise<void> {
    event.preventDefault()
    if (!form.equipmentId || !form.title.trim()) {
      createError = new Error('设备与隐患标题必填')
      return
    }
    createBusy = true
    createError = null
    try {
      const created = await createHazard({
        equipmentId: form.equipmentId,
        title: form.title.trim(),
        description: form.description.trim() || undefined,
        severity: form.severity,
        sourceType: form.sourceType,
        dueAt: form.dueAt ? new Date(form.dueAt).toISOString() : undefined
      })
      createOpen = false
      notify('success', `隐患 ${created.hazardNo} 已上报，整改期限 ${formatDateTime(created.dueAt)}`)
      await load(true)
      await openDetail(created)
    } catch (err) {
      createError = err
    } finally {
      createBusy = false
    }
  }

  async function applyStatus(next: 'HANDLING' | 'IGNORED'): Promise<void> {
    if (!selected) return
    busy = true
    transitionError = null
    try {
      selected = await updateHazard(selected.id, { version: selected.version, status: next })
      notify('success', `隐患状态已更新为 ${hazardStatusLabels[selected.status]}`)
      await load(true)
    } catch (err) {
      transitionError = err
    } finally {
      busy = false
    }
  }

  async function submitClose(): Promise<void> {
    if (!selected) return
    busy = true
    transitionError = null
    try {
      selected = await closeHazard(selected.id, {
        version: selected.version,
        closeNote: closeNote.trim() || undefined
      })
      closeNote = ''
      notify('success', `隐患 ${selected.hazardNo} 已关闭，健康分按唯一键幂等回补`)
      await load(true)
    } catch (err) {
      transitionError = err
    } finally {
      busy = false
    }
  }
</script>

<PageHeader
  title="隐患清单"
  subtitle="隐患上报、整改与关闭闭环。"
  eyebrow="业务闭环"
>
  <button type="button" class="btn btn-sm" onclick={() => load()} disabled={loading}>刷新</button>
  {#if can('hazard:write')}
    <button type="button" class="btn btn-sm btn-primary" onclick={openCreate} data-testid="create-hazard">上报隐患</button>
  {/if}
</PageHeader>

<section class="card">
  <form class="filter-bar" onsubmit={search}>
    <div class="field" style="min-width:170px">
      <label for="hazard-equipment">设备名称</label>
      <select id="hazard-equipment" class="select" bind:value={equipmentId} onchange={() => { page = 1; load() }}>
        <option value="">全部设备</option>
        {#each equipmentOptions as equipment (equipment.id)}
          <option value={equipment.id}>{equipment.name}</option>
        {/each}
      </select>
    </div>
    <div class="field" style="min-width:130px">
      <label for="hazard-reporter">上报人</label>
      <input id="hazard-reporter" class="input" placeholder="暂不支持" disabled title="上报人筛选接口暂未开放" />
    </div>
    <div class="field" style="min-width:160px">
      <label for="hazard-from">上报开始</label>
      <input id="hazard-from" class="input" type="datetime-local" bind:value={from} />
    </div>
    <div class="field" style="min-width:160px">
      <label for="hazard-to">上报结束</label>
      <input id="hazard-to" class="input" type="datetime-local" bind:value={to} />
    </div>
    <div class="field" style="min-width:120px">
      <label for="hazard-status">状态</label>
      <select id="hazard-status" class="select" bind:value={status}>
        <option value="">全部</option>
        {#each statuses as item (item)}<option value={item}>{hazardStatusLabels[item]}</option>{/each}
      </select>
    </div>
    <div class="field" style="min-width:80px">
      <label for="hazard-size">每页</label>
      <select id="hazard-size" class="select" bind:value={size} onchange={() => { page = 1; load() }}>
        <option value={10}>10</option><option value={20}>20</option><option value={50}>50</option>
      </select>
    </div>
    <button type="submit" class="btn btn-sm btn-primary">查询</button>
    <button type="button" class="btn btn-sm btn-ghost" onclick={reset}>重置</button>
  </form>

  {#if loading && !data}
    <LoadingState label="正在加载隐患清单…" rows={5} />
  {:else if error && !data}
    <ErrorState {error} title="隐患清单加载失败" onretry={() => load()} />
  {:else if data && data.items.length === 0}
    <EmptyState icon="⚐" title="当前条件下没有隐患" description="巡检发现问题或人工上报后会出现在这里。" />
  {:else if data}
    <div class="table-wrap">
      <table class="data-table" data-testid="hazard-table">
        <thead>
          <tr><th>上报人</th><th>设备分类</th><th>设备名称</th><th>隐患类型</th><th>隐患描述</th><th>隐患等级</th><th>上报时间</th><th style="width:90px">操作</th></tr>
        </thead>
        <tbody>
          {#each data.items as hazard (hazard.id)}
            <tr data-testid="hazard-row">
              <td class="cell-muted">—</td>
              <td>{equipmentById.get(hazard.equipmentId)?.type ? equipmentTypeLabels[equipmentById.get(hazard.equipmentId)?.type || 'OTHER'] : '—'}</td>
              <td>
                <div class="cell-strong">{equipmentById.get(hazard.equipmentId)?.name || hazard.equipmentCode || `设备 #${hazard.equipmentId}`}</div>
                <div class="cell-muted">{hazard.hazardNo}</div>
              </td>
              <td>{hazardSourceLabel(hazard.sourceType)}</td>
              <td>
                <div>{hazard.title}</div>
                <div class="cell-muted">{hazard.description || '—'}</div>
              </td>
              <td>
                <div class="cell-actions" style="gap:4px">
                  <span class="badge {severityClass(hazard.severity)}">{severityDisplayLabel(hazard.severity)}</span>
                  <span class="badge {hazardStatusClass(hazard.status)}">{hazardStatusLabels[hazard.status] || '待处理'}</span>
                </div>
                <div class="cell-muted">期限 {formatDateTime(hazard.dueAt)}</div>
              </td>
              <td class="cell-muted">{formatDateTime(hazard.discoveredAt)}</td>
              <td><button type="button" class="btn-link" onclick={() => openDetail(hazard)} data-testid="hazard-detail">详情</button></td>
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

<Modal open={createOpen} title="上报隐患" size="wide" onclose={() => (createOpen = false)}>
  <form class="form-grid" onsubmit={submitCreate}>
    <div class="field">
      <label for="new-hazard-equipment">设备 <span class="required">*</span></label>
      <select id="new-hazard-equipment" class="select" bind:value={form.equipmentId}>
        <option value="">请选择设备</option>
        {#each equipmentOptions as equipment (equipment.id)}
          <option value={equipment.id}>{equipment.code} · {equipment.name}</option>
        {/each}
      </select>
    </div>
    <div class="field">
      <label for="new-hazard-source">来源</label>
      <select id="new-hazard-source" class="select" bind:value={form.sourceType}>
        {#each sourceTypes as item (item)}<option value={item}>{hazardSourceLabel(item)}</option>{/each}
      </select>
    </div>
    <div class="field span-2">
      <label for="new-hazard-title">标题 <span class="required">*</span></label>
      <input id="new-hazard-title" class="input" bind:value={form.title} maxlength="128" placeholder="例如：轴承座渗油" />
    </div>
    <div class="field">
      <label for="new-hazard-severity">等级</label>
      <select id="new-hazard-severity" class="select" bind:value={form.severity}>
        {#each severities as item (item)}<option value={item}>{severityLabels[item]}</option>{/each}
      </select>
    </div>
    <div class="field">
      <label for="new-hazard-due">整改期限</label>
      <input id="new-hazard-due" class="input" type="datetime-local" bind:value={form.dueAt} />
    </div>
    <div class="field span-2">
      <label for="new-hazard-desc">描述</label>
      <textarea id="new-hazard-desc" class="textarea" bind:value={form.description} maxlength="1024"></textarea>
    </div>
    {#if createError}
      <div class="form-error span-2" role="alert">
        {isApiError(createError) ? createError.message : '上报失败'}
      </div>
    {/if}
    <div class="cell-actions span-2" style="justify-content:flex-end">
      <button type="button" class="btn btn-sm" onclick={() => (createOpen = false)} disabled={createBusy}>取消</button>
      <button type="submit" class="btn btn-sm btn-primary" disabled={createBusy} data-testid="hazard-submit">
        {createBusy ? '提交中…' : '上报'}
      </button>
    </div>
  </form>
</Modal>

<Modal open={detailOpen} title={selected ? `隐患 ${selected.hazardNo}` : '隐患详情'} size="wide" onclose={closeDetail}>
  {#if detailLoading}
    <LoadingState label="正在加载隐患详情…" rows={4} />
  {:else if detailError}
    <ErrorState error={detailError} title="隐患详情加载失败" onretry={() => selected && openDetail(selected)} />
  {:else if selected}
    <div class="kv-grid" data-testid="hazard-detail-panel">
      <div class="kv"><div class="kv-label">状态</div><div class="kv-value"><span class="badge {hazardStatusClass(selected.status)}">{hazardStatusLabels[selected.status]}</span></div></div>
      <div class="kv"><div class="kv-label">来源</div><div class="kv-value">{hazardSourceLabel(selected.sourceType)}{#if selected.sourceId} · 关联 #{selected.sourceId}{/if}</div></div>
      <div class="kv"><div class="kv-label">设备</div><div class="kv-value">#{selected.equipmentId}</div></div>
      <div class="kv"><div class="kv-label">等级</div><div class="kv-value">{severityDisplayLabel(selected.severity)}</div></div>
      <div class="kv"><div class="kv-label">发现时间</div><div class="kv-value">{formatDateTime(selected.discoveredAt)}</div></div>
      <div class="kv"><div class="kv-label">整改期限</div><div class="kv-value">{formatDateTime(selected.dueAt)}</div></div>
      <div class="kv"><div class="kv-label">关闭时间</div><div class="kv-value">{formatDateTime(selected.closedAt)}</div></div>
      <div class="kv"><div class="kv-label">版本</div><div class="kv-value">{selected.version}</div></div>
      <div class="kv span-2"><div class="kv-label">标题</div><div class="kv-value">{selected.title}</div></div>
      <div class="kv span-2"><div class="kv-label">描述</div><div class="kv-value">{selected.description || '—'}</div></div>
      {#if selected.closeNote}<div class="kv span-2"><div class="kv-label">关闭说明</div><div class="kv-value">{selected.closeNote}</div></div>{/if}
    </div>

    {#if selected.status === 'OPEN' && can('hazard:write')}
      <div class="cell-actions" style="margin-top:12px">
        <button type="button" class="btn btn-sm btn-primary" onclick={() => applyStatus('HANDLING')} disabled={busy} data-testid="hazard-handle">开始整改</button>
        <button type="button" class="btn btn-sm btn-ghost" onclick={() => applyStatus('IGNORED')} disabled={busy} data-testid="hazard-ignore">忽略</button>
      </div>
      <div class="field-hint" style="margin-top:8px">待处理隐患需先「开始整改」进入整改中，才允许关闭。</div>
    {/if}

    {#if selected.status === 'HANDLING' && can('hazard:write')}
      <div class="form-section" style="margin-top:14px">
        <div class="form-section-head"><span class="form-section-title">关闭隐患（幂等）</span></div>
        <div class="form-section-body">
          <div class="field">
            <label for="hazard-close-note">关闭说明</label>
            <textarea id="hazard-close-note" class="textarea" bind:value={closeNote} maxlength="512" placeholder="例如：更换密封并清理油污"></textarea>
          </div>
          <button type="button" class="btn btn-sm btn-primary" onclick={submitClose} disabled={busy} data-testid="hazard-close">
            {busy ? '提交中…' : '关闭隐患'}
          </button>
        </div>
      </div>
    {/if}

    {#if transitionError}
      <div class="form-error" role="alert" style="margin-top:10px">
        {isApiError(transitionError) ? transitionError.message : '操作失败'}
      </div>
    {/if}

    <div class="modal-foot" style="padding:14px 0 0;border-top:1px solid var(--line);margin-top:14px;justify-content:flex-end">
      {#if can('workorder:write') && selected.status !== 'CLOSED' && selected.status !== 'IGNORED'}
        <button type="button" class="btn btn-sm" onclick={() => navigate(`/workorders?hazardId=${selected?.id}&equipmentId=${selected?.equipmentId}`)}>创建工单</button>
      {/if}
      <button type="button" class="btn btn-sm btn-ghost" onclick={closeDetail}>关闭</button>
    </div>
  {:else}
    <EmptyState icon="◌" title="隐患不存在" description="记录可能已被物理清理。" />
  {/if}
</Modal>
