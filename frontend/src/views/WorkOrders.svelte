<script lang="ts">
  import { onMount } from 'svelte'
  import { isApiError } from '../api/client'
  import {
    createWorkOrder,
    getWorkOrder,
    listWorkOrders,
    transitionWorkOrder
  } from '../api/p1'
  import type {
    Page,
    WorkOrder,
    WorkOrderAction,
    WorkOrderPriority,
    WorkOrderStatus,
    WorkOrderType
  } from '../api/types'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import Modal from '../components/Modal.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import Pagination from '../components/Pagination.svelte'
  import { navigate, queryParam } from '../router'
  import { auth, can } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import { formatDateTime } from '../utils/format'
  import {
    priorityClass,
    workOrderActionLabels,
    workOrderPriorityLabels,
    workOrderStatusClass,
    workOrderStatusLabels,
    workOrderTypeLabels
  } from '../utils/p1'

  let { id = '' }: { id?: string } = $props()

  const statuses: WorkOrderStatus[] = ['PENDING', 'ASSIGNED', 'IN_PROGRESS', 'DONE', 'CLOSED', 'CANCELLED']
  const types: WorkOrderType[] = ['REPAIR', 'INSPECTION', 'PREVENTIVE']
  const priorities: WorkOrderPriority[] = ['URGENT', 'HIGH', 'NORMAL', 'LOW']

  let data = $state<Page<WorkOrder> | null>(null)
  let loading = $state(true)
  let error = $state<unknown>(null)
  let seq = 0

  let equipmentId = $state('')
  let status = $state<WorkOrderStatus | ''>('')
  let assigneeId = $state('')
  let page = $state(1)
  let size = $state(20)

  let createOpen = $state(false)
  let createBusy = $state(false)
  let createError = $state<unknown>(null)
  let form = $state({
    title: '',
    equipmentId: '',
    faultId: '',
    hazardId: '',
    type: 'REPAIR' as WorkOrderType,
    priority: 'NORMAL' as WorkOrderPriority,
    assigneeId: '',
    dueAt: '',
    description: ''
  })

  let detailOpen = $state(false)
  let selected = $state<WorkOrder | null>(null)
  let detailLoading = $state(false)
  let detailError = $state<unknown>(null)
  let actionBusy = $state(false)
  let actionError = $state<unknown>(null)
  let pendingAction = $state<WorkOrderAction | ''>('')
  let actionAssignee = $state('')
  let actionNote = $state('')
  let actionCloseNote = $state('')

  const currentUserId = $derived($auth.user?.id || '')

  const canHandleSelected = $derived(
    can('workorder:handle') &&
      Boolean(selected) &&
      (selected?.assigneeId === currentUserId || can('workorder:write'))
  )

  async function load(silent = false): Promise<void> {
    const current = ++seq
    if (!silent) loading = true
    error = null
    try {
      const result = await listWorkOrders({ equipmentId, status, assigneeId, page, size })
      if (current === seq) data = result
    } catch (err) {
      if (current === seq) error = err
    } finally {
      if (current === seq) loading = false
    }
  }

  onMount(() => {
    const faultId = queryParam('faultId') || ''
    const hazardId = queryParam('hazardId') || ''
    const equipment = queryParam('equipmentId') || ''
    if (equipment) equipmentId = equipment
    void load()
    if (id) {
      void openById(id)
    } else if (faultId || hazardId) {
      form = {
        title: faultId ? `关联故障 #${faultId} 检修` : `关联隐患 #${hazardId} 整改`,
        equipmentId: equipment,
        faultId,
        hazardId,
        type: faultId ? 'REPAIR' : 'INSPECTION',
        priority: faultId ? 'HIGH' : 'NORMAL',
        assigneeId: '',
        dueAt: '',
        description: ''
      }
      createOpen = true
    }
  })

  async function openById(orderId: string): Promise<void> {
    detailOpen = true
    detailLoading = true
    detailError = null
    selected = null
    try {
      selected = await getWorkOrder(orderId)
    } catch (err) {
      detailError = err
    } finally {
      detailLoading = false
    }
  }

  async function openDetail(order: WorkOrder): Promise<void> {
    selected = order
    detailOpen = true
    detailLoading = true
    detailError = null
    pendingAction = ''
    actionError = null
    actionAssignee = order.assigneeId || ''
    actionNote = ''
    actionCloseNote = ''
    try {
      selected = await getWorkOrder(order.id)
    } catch (err) {
      detailError = err
    } finally {
      detailLoading = false
    }
  }

  function closeDetail(): void {
    detailOpen = false
    selected = null
    pendingAction = ''
    if (id) navigate('/workorders', { replace: true })
  }

  function search(event: SubmitEvent): void {
    event.preventDefault()
    page = 1
    void load()
  }

  function reset(): void {
    equipmentId = ''
    status = ''
    assigneeId = ''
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
      title: '',
      equipmentId,
      faultId: '',
      hazardId: '',
      type: 'REPAIR',
      priority: 'NORMAL',
      assigneeId: '',
      dueAt: '',
      description: ''
    }
  }

  async function submitCreate(event: SubmitEvent): Promise<void> {
    event.preventDefault()
    if (!form.title.trim()) {
      createError = new Error('工单标题必填')
      return
    }
    if (!form.faultId && !form.hazardId && !form.equipmentId) {
      createError = new Error('工单必须关联故障、隐患或设备')
      return
    }
    createBusy = true
    createError = null
    try {
      const created = await createWorkOrder({
        title: form.title.trim(),
        equipmentId: form.equipmentId || undefined,
        faultId: form.faultId || undefined,
        hazardId: form.hazardId || undefined,
        type: form.type,
        priority: form.priority,
        assigneeId: form.assigneeId || undefined,
        dueAt: form.dueAt ? new Date(form.dueAt).toISOString() : undefined,
        description: form.description.trim() || undefined
      })
      createOpen = false
      notify('success', `工单 ${created.orderNo} 已创建，状态 ${workOrderStatusLabels[created.status]}`)
      await load(true)
      await openDetail(created)
    } catch (err) {
      createError = err
    } finally {
      createBusy = false
    }
  }

  function allowedActions(order: WorkOrder): WorkOrderAction[] {
    const actions: WorkOrderAction[] = []
    if (order.status === 'PENDING' && can('workorder:write')) actions.push('ASSIGN')
    if (order.status === 'ASSIGNED' && canHandleSelected) actions.push('START')
    if (order.status === 'IN_PROGRESS' && canHandleSelected) actions.push('COMPLETE')
    if (order.status === 'DONE' && canHandleSelected) actions.push('CLOSE')
    if (!['CLOSED', 'DONE', 'CANCELLED'].includes(order.status) && can('workorder:write')) actions.push('CANCEL')
    return actions
  }

  function beginAction(action: WorkOrderAction): void {
    pendingAction = action
    actionError = null
    actionNote = ''
    actionCloseNote = ''
    actionAssignee = selected?.assigneeId || currentUserId
  }

  async function submitAction(): Promise<void> {
    if (!selected || !pendingAction) return
    if (pendingAction === 'ASSIGN' && !actionAssignee) {
      actionError = new Error('派工必须指定 assigneeId')
      return
    }
    if (pendingAction === 'CLOSE' && !actionCloseNote.trim()) {
      actionError = new Error('关闭工单必须填写 closeNote')
      return
    }
    actionBusy = true
    actionError = null
    try {
      const next = await transitionWorkOrder(selected.id, {
        action: pendingAction,
        version: selected.version,
        assigneeId: pendingAction === 'ASSIGN' ? actionAssignee : undefined,
        note: actionNote.trim() || undefined,
        closeNote: pendingAction === 'CLOSE' ? actionCloseNote.trim() : undefined
      })
      selected = next
      pendingAction = ''
      notify('success', `工单 ${next.orderNo} 状态已更新为 ${workOrderStatusLabels[next.status]}`)
      await load(true)
    } catch (err) {
      actionError = err
    } finally {
      actionBusy = false
    }
  }

  function requestIdOf(err: unknown): string {
    return isApiError(err) ? err.requestId : ''
  }
</script>

<PageHeader
  title="工单中心"
  subtitle="PENDING → ASSIGNED → IN_PROGRESS → DONE → CLOSED；ASSIGN/CANCEL 需 workorder:write，START/COMPLETE/CLOSE 需 workorder:handle 且为本人被派工单。"
  eyebrow="P1 / 工单"
>
  <button type="button" class="btn btn-sm" onclick={() => load()} disabled={loading}>刷新</button>
  {#if can('workorder:write')}
    <button type="button" class="btn btn-sm btn-primary" onclick={openCreate} data-testid="create-workorder">新建工单</button>
  {:else}
    <span class="badge badge-gray" data-testid="workorder-readonly">只读 / 仅处理本人工单</span>
  {/if}
</PageHeader>

<section class="card">
  <form class="filter-bar" onsubmit={search}>
    <div class="field" style="min-width:140px">
      <label for="wo-equipment">设备 ID</label>
      <input id="wo-equipment" class="input" bind:value={equipmentId} inputmode="numeric" placeholder="数字 ID" />
    </div>
    <div class="field" style="min-width:120px">
      <label for="wo-status">状态</label>
      <select id="wo-status" class="select" bind:value={status}>
        <option value="">全部</option>
        {#each statuses as item (item)}<option value={item}>{workOrderStatusLabels[item]}</option>{/each}
      </select>
    </div>
    <div class="field" style="min-width:120px">
      <label for="wo-assignee">处理人 ID</label>
      <input id="wo-assignee" class="input" bind:value={assigneeId} inputmode="numeric" placeholder="assigneeId" />
    </div>
    <div class="field" style="min-width:80px">
      <label for="wo-size">每页</label>
      <select id="wo-size" class="select" bind:value={size} onchange={() => { page = 1; load() }}>
        <option value={10}>10</option><option value={20}>20</option><option value={50}>50</option>
      </select>
    </div>
    <button type="submit" class="btn btn-sm btn-primary">查询</button>
    <button type="button" class="btn btn-sm btn-ghost" onclick={reset}>重置</button>
  </form>

  {#if loading && !data}
    <LoadingState label="正在加载工单列表…" rows={5} />
  {:else if error && !data}
    <ErrorState {error} title="工单列表加载失败" onretry={() => load()} />
  {:else if data && data.items.length === 0}
    <EmptyState icon="☑" title="当前条件下没有工单" description="从故障或隐患详情创建工单；关闭工单会在同一事务回补健康分并写运行档案。" />
  {:else if data}
    <div class="table-wrap">
      <table class="data-table" data-testid="workorder-table">
        <thead>
          <tr><th>工单编号</th><th>标题</th><th>类型 / 优先级</th><th>状态</th><th>处理人</th><th>期限</th><th style="width:90px">操作</th></tr>
        </thead>
        <tbody>
          {#each data.items as order (order.id)}
            <tr data-testid="workorder-row">
              <td class="cell-mono">{order.orderNo}</td>
              <td>
                <div class="cell-strong">{order.title}</div>
                <div class="cell-muted">设备 #{order.equipmentId}{#if order.faultId} · 故障 #{order.faultId}{/if}{#if order.hazardId} · 隐患 #{order.hazardId}{/if}</div>
              </td>
              <td>
                <div>{workOrderTypeLabels[order.type || 'REPAIR']}</div>
                <span class="badge {priorityClass(order.priority)}">{workOrderPriorityLabels[order.priority || 'NORMAL']}</span>
              </td>
              <td><span class="badge {workOrderStatusClass(order.status)}">{workOrderStatusLabels[order.status]}</span></td>
              <td>{order.assigneeName || order.assigneeId || '—'}</td>
              <td class="cell-muted">{formatDateTime(order.dueAt)}</td>
              <td><button type="button" class="btn-link" onclick={() => openDetail(order)} data-testid="workorder-detail">详情</button></td>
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

<Modal open={createOpen} title="新建工单" size="wide" onclose={() => (createOpen = false)}>
  <form class="form-grid" onsubmit={submitCreate}>
    <div class="field span-2">
      <label for="new-wo-title">标题 <span class="required">*</span></label>
      <input id="new-wo-title" class="input" bind:value={form.title} maxlength="128" />
    </div>
    <div class="field">
      <label for="new-wo-equipment">设备 ID</label>
      <input id="new-wo-equipment" class="input" bind:value={form.equipmentId} inputmode="numeric" />
    </div>
    <div class="field">
      <label for="new-wo-fault">关联故障 ID</label>
      <input id="new-wo-fault" class="input" bind:value={form.faultId} inputmode="numeric" placeholder="可空" />
    </div>
    <div class="field">
      <label for="new-wo-hazard">关联隐患 ID</label>
      <input id="new-wo-hazard" class="input" bind:value={form.hazardId} inputmode="numeric" placeholder="可空" />
    </div>
    <div class="field">
      <label for="new-wo-assignee">处理人 ID</label>
      <input id="new-wo-assignee" class="input" bind:value={form.assigneeId} inputmode="numeric" placeholder="可空，后续派工" />
    </div>
    <div class="field">
      <label for="new-wo-type">类型</label>
      <select id="new-wo-type" class="select" bind:value={form.type}>
        {#each types as item (item)}<option value={item}>{workOrderTypeLabels[item]}</option>{/each}
      </select>
    </div>
    <div class="field">
      <label for="new-wo-priority">优先级</label>
      <select id="new-wo-priority" class="select" bind:value={form.priority}>
        {#each priorities as item (item)}<option value={item}>{workOrderPriorityLabels[item]}</option>{/each}
      </select>
    </div>
    <div class="field">
      <label for="new-wo-due">期限</label>
      <input id="new-wo-due" class="input" type="datetime-local" bind:value={form.dueAt} />
    </div>
    <div class="field span-2">
      <label for="new-wo-desc">描述</label>
      <textarea id="new-wo-desc" class="textarea" bind:value={form.description} maxlength="2048"></textarea>
    </div>
    {#if createError}
      <div class="form-error span-2" role="alert">
        {isApiError(createError) ? createError.message : '创建失败'}
        {#if requestIdOf(createError)}<span class="request-id">requestId: {requestIdOf(createError)}</span>{/if}
      </div>
    {/if}
    <div class="cell-actions span-2" style="justify-content:flex-end">
      <button type="button" class="btn btn-sm" onclick={() => (createOpen = false)} disabled={createBusy}>取消</button>
      <button type="submit" class="btn btn-sm btn-primary" disabled={createBusy} data-testid="workorder-submit">
        {createBusy ? '提交中…' : '创建'}
      </button>
    </div>
  </form>
</Modal>

<Modal open={detailOpen} title={selected ? `工单 ${selected.orderNo}` : '工单详情'} size="wide" onclose={closeDetail}>
  {#if detailLoading}
    <LoadingState label="正在加载工单详情…" rows={4} />
  {:else if detailError}
    <ErrorState error={detailError} title="工单详情加载失败" onretry={() => selected && openDetail(selected)} />
  {:else if selected}
    <div class="kv-grid" data-testid="workorder-detail-panel">
      <div class="kv"><div class="kv-label">状态</div><div class="kv-value"><span class="badge {workOrderStatusClass(selected.status)}">{workOrderStatusLabels[selected.status]}</span></div></div>
      <div class="kv"><div class="kv-label">优先级</div><div class="kv-value">{workOrderPriorityLabels[selected.priority || 'NORMAL']}</div></div>
      <div class="kv"><div class="kv-label">设备</div><div class="kv-value">#{selected.equipmentId}</div></div>
      <div class="kv"><div class="kv-label">处理人</div><div class="kv-value">{selected.assigneeName || selected.assigneeId || '—'}</div></div>
      <div class="kv"><div class="kv-label">关联故障</div><div class="kv-value">{selected.faultId || '—'}</div></div>
      <div class="kv"><div class="kv-label">关联隐患</div><div class="kv-value">{selected.hazardId || '—'}</div></div>
      <div class="kv"><div class="kv-label">期限</div><div class="kv-value">{formatDateTime(selected.dueAt)}</div></div>
      <div class="kv"><div class="kv-label">版本</div><div class="kv-value">{selected.version}</div></div>
      <div class="kv"><div class="kv-label">开始 / 完成</div><div class="kv-value">{formatDateTime(selected.startedAt)} / {formatDateTime(selected.doneAt)}</div></div>
      <div class="kv"><div class="kv-label">关闭</div><div class="kv-value">{formatDateTime(selected.closedAt)}</div></div>
      <div class="kv span-2"><div class="kv-label">标题</div><div class="kv-value">{selected.title}</div></div>
      <div class="kv span-2"><div class="kv-label">描述</div><div class="kv-value">{selected.description || '—'}</div></div>
      {#if selected.closeNote}<div class="kv span-2"><div class="kv-label">关闭说明</div><div class="kv-value">{selected.closeNote}</div></div>{/if}
    </div>

    <div class="cell-actions" style="margin-top:12px">
      {#each allowedActions(selected) as action (action)}
        <button
          type="button"
          class="btn btn-sm {action === 'CANCEL' ? 'btn-ghost' : 'btn-primary'}"
          onclick={() => beginAction(action)}
          data-testid={`workorder-action-${action.toLowerCase()}`}
        >
          {workOrderActionLabels[action]}
        </button>
      {/each}
      {#if allowedActions(selected).length === 0}
        <div class="field-hint">
          {selected.status === 'CLOSED' || selected.status === 'CANCELLED'
            ? '该工单已进入终态，仅可查看。'
            : '当前角色不能执行该工单的下一步（MAINTAINER 仅能处理派给本人的工单，且没有 workorder:write）。'}
        </div>
      {/if}
    </div>

    {#if pendingAction}
      <div class="form-section" style="margin-top:14px">
        <div class="form-section-head">
          <span class="form-section-title">执行「{workOrderActionLabels[pendingAction]}」 · 携带 version {selected.version}</span>
        </div>
        <div class="form-section-body">
          {#if pendingAction === 'ASSIGN'}
            <div class="field">
              <label for="wo-action-assignee">处理人 ID <span class="required">*</span></label>
              <input id="wo-action-assignee" class="input" bind:value={actionAssignee} inputmode="numeric" />
            </div>
          {/if}
          <div class="field">
            <label for="wo-action-note">处理说明</label>
            <input id="wo-action-note" class="input" bind:value={actionNote} maxlength="512" />
          </div>
          {#if pendingAction === 'CLOSE'}
            <div class="field">
              <label for="wo-action-close">关闭说明 <span class="required">*</span></label>
              <textarea id="wo-action-close" class="textarea" bind:value={actionCloseNote} maxlength="512"></textarea>
            </div>
          {/if}
          {#if actionError}
            <div class="form-error" role="alert">
              {isApiError(actionError) ? actionError.message : '状态迁移失败'}
              {#if requestIdOf(actionError)}<span class="request-id">requestId: {requestIdOf(actionError)}</span>{/if}
            </div>
          {/if}
          <div class="cell-actions" style="margin-top:8px">
            <button type="button" class="btn btn-sm" onclick={() => (pendingAction = '')} disabled={actionBusy}>取消</button>
            <button type="button" class="btn btn-sm btn-primary" onclick={submitAction} disabled={actionBusy} data-testid="workorder-transition-submit">
              {actionBusy ? '提交中…' : '确认执行'}
            </button>
          </div>
        </div>
      </div>
    {/if}

    <div class="modal-foot" style="padding:14px 0 0;border-top:1px solid var(--line);margin-top:14px;justify-content:flex-end">
      <button type="button" class="btn btn-sm btn-ghost" onclick={closeDetail}>关闭</button>
    </div>
  {:else}
    <EmptyState icon="◌" title="工单不存在" description="记录可能已被物理清理。" />
  {/if}
</Modal>
