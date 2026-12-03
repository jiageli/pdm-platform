<script lang="ts">
  import { onMount } from 'svelte'
  import { isApiError } from '../api/client'
  import { listAllEquipments } from '../api/equipments'
  import { listAllParameters } from '../api/parameters'
  import { createPoint, deletePoint, listPoints, updatePoint } from '../api/points'
  import { listSensors } from '../api/sensors'
  import type { Equipment, Page, Parameter, Point, PointStatus, PointUpdate, Sensor } from '../api/types'
  import ConfirmDialog from '../components/ConfirmDialog.svelte'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import Modal from '../components/Modal.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import Pagination from '../components/Pagination.svelte'
  import { navigate, queryParam } from '../router'
  import { can } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import { formatDateTime, pointStatusLabels } from '../utils/format'

  let data = $state<Page<Point> | null>(null)
  let loading = $state(true)
  let error = $state<unknown>(null)
  let actionError = $state<unknown>(null)
  let equipmentOptions = $state<Equipment[]>([])
  let parameterOptions = $state<Parameter[]>([])
  let sensorOptions = $state<Sensor[]>([])

  let equipmentId = $state('')
  let paramCode = $state('')
  let page = $state(1)
  let size = $state(20)

  let modalOpen = $state(false)
  let editing = $state<Point | null>(null)
  let saving = $state(false)
  let formError = $state<unknown>(null)
  let fieldErrors = $state<Record<string, string>>({})
  let form = $state({
    equipmentId: '',
    pointCode: '',
    name: '',
    sensorId: '',
    paramCode: '',
    unit: '',
    speedHz: '',
    status: 'ENABLED' as PointStatus
  })

  let pendingDelete = $state<Point | null>(null)
  let deleting = $state(false)
  let requestSeq = 0

  const statuses: PointStatus[] = ['ENABLED', 'DISABLED']

  async function load(): Promise<void> {
    const seq = ++requestSeq
    loading = true
    error = null
    try {
      const result = await listPoints({ equipmentId, paramCode, page, size })
      if (seq === requestSeq) data = result
    } catch (err) {
      if (seq === requestSeq) error = err
    } finally {
      if (seq === requestSeq) loading = false
    }
  }

  onMount(async () => {
    const preset = queryParam('equipmentId')
    if (preset) equipmentId = preset
    void load()
    try {
      equipmentOptions = await listAllEquipments()
    } catch {
      equipmentOptions = []
    }
    try {
      parameterOptions = await listAllParameters()
    } catch {
      parameterOptions = []
    }
  })

  async function loadSensorsFor(equipment: string): Promise<void> {
    sensorOptions = []
    if (!equipment) return
    try {
      const result = await listSensors({ page: 1, size: 200 })
      sensorOptions = result.items.filter(
        (sensor) => !sensor.equipmentId || sensor.equipmentId === equipment
      )
    } catch {
      sensorOptions = []
    }
  }

  function search(event: SubmitEvent): void {
    event.preventDefault()
    page = 1
    void load()
  }

  function reset(): void {
    equipmentId = ''
    paramCode = ''
    page = 1
    void load()
  }

  function changePage(next: number): void {
    page = next
    void load()
  }

  async function openCreate(): Promise<void> {
    editing = null
    form = {
      equipmentId: equipmentId || '',
      pointCode: '',
      name: '',
      sensorId: '',
      paramCode: '',
      unit: '',
      speedHz: '',
      status: 'ENABLED'
    }
    fieldErrors = {}
    formError = null
    modalOpen = true
    await loadSensorsFor(form.equipmentId)
  }

  async function openEdit(point: Point): Promise<void> {
    editing = point
    form = {
      equipmentId: point.equipmentId,
      pointCode: point.pointCode,
      name: point.name,
      sensorId: point.sensorId,
      paramCode: point.paramCode,
      unit: point.unit || '',
      speedHz: point.speedHz?.toString() ?? '',
      status: point.status
    }
    fieldErrors = {}
    formError = null
    modalOpen = true
    await loadSensorsFor(point.equipmentId)
  }

  async function onEquipmentChange(): Promise<void> {
    form.sensorId = ''
    form.paramCode = ''
    await loadSensorsFor(form.equipmentId)
  }

  function onSensorChange(): void {
    const sensor = sensorOptions.find((item) => item.id === form.sensorId)
    if (sensor && sensor.paramCodes.length) {
      form.paramCode = sensor.paramCodes[0]
      const parameter = parameterOptions.find((item) => item.paramCode === sensor.paramCodes[0])
      if (parameter && !form.unit) form.unit = parameter.unit
    }
  }

  function validate(): boolean {
    const errors: Record<string, string> = {}
    if (!form.equipmentId) errors.equipmentId = '必须选择设备'
    if (!form.pointCode.trim()) errors.pointCode = '测点编码必填'
    if (!form.name.trim()) errors.name = '测点名称必填'
    if (!form.sensorId) errors.sensorId = '必须绑定传感器'
    if (!form.paramCode) errors.paramCode = '必须选择参数'
    if (form.speedHz !== '') {
      const speed = Number(form.speedHz)
      if (!Number.isFinite(speed) || speed < 0.1 || speed > 1000) {
        errors.speedHz = '采样频率存在时必须在 0.1–1000 Hz'
      }
    }
    fieldErrors = errors
    return Object.keys(errors).length === 0
  }

  async function save(event: SubmitEvent): Promise<void> {
    event.preventDefault()
    formError = null
    if (!validate()) return
    saving = true
    try {
      const common = {
        pointCode: form.pointCode.trim(),
        name: form.name.trim(),
        sensorId: form.sensorId,
        paramCode: form.paramCode,
        unit: form.unit.trim() || undefined,
        speedHz: form.speedHz === '' ? undefined : Number(form.speedHz),
        status: form.status
      }
      if (editing) {
        const payload: PointUpdate = {
          version: editing.version,
          equipmentId: form.equipmentId,
          ...common,
          speedHz: form.speedHz === '' ? null : Number(form.speedHz)
        }
        const updated = await updatePoint(editing.id, payload)
        notify('success', `测点 ${updated.pointCode} 已更新`)
      } else {
        const created = await createPoint({ equipmentId: form.equipmentId, ...common })
        notify('success', `测点 ${created.pointCode} 已创建`)
      }
      modalOpen = false
      await load()
    } catch (err) {
      formError = err
      if (isApiError(err) && err.field) fieldErrors = { ...fieldErrors, [err.field]: err.message }
    } finally {
      saving = false
    }
  }

  async function confirmDelete(): Promise<void> {
    if (!pendingDelete) return
    deleting = true
    actionError = null
    try {
      await deletePoint(pendingDelete.id)
      notify('success', `测点 ${pendingDelete.pointCode} 及其阈值已软删除`)
      pendingDelete = null
      await load()
    } catch (err) {
      pendingDelete = null
      actionError = err
    } finally {
      deleting = false
    }
  }

  const sensorHint = $derived(
    sensorOptions.length === 0
      ? '该设备暂无传感器，请先在传感器页面新增并绑定设备。'
      : '仅展示绑定到该设备或尚未绑定设备的传感器；一个传感器最多绑定一个有效测点。'
  )
</script>

<PageHeader
  title="测点与阈值"
  subtitle="测点编码在同一设备内唯一；传感器与参数必须匹配且设备一致。speedHz 为空时 diagnosisEligible=false，仅做趋势展示。"
  eyebrow="P0-A / 主数据"
>
  {#if can('point:write')}
    <button type="button" class="btn btn-sm btn-primary" onclick={openCreate} data-testid="create-point">新增测点</button>
  {/if}
</PageHeader>

{#if actionError}
  <div class="error-banner" role="alert" style="margin-bottom:14px" data-testid="point-action-error">
    <span aria-hidden="true">!</span>
    <div>
      {isApiError(actionError) ? actionError.message : '操作失败'}
      {#if isApiError(actionError) && actionError.requestId}<span class="request-id">requestId: {actionError.requestId}</span>{/if}
    </div>
  </div>
{/if}

<section class="card">
  <form class="filter-bar" onsubmit={search}>
    <div class="field" style="min-width:180px">
      <label for="point-equipment">设备</label>
      <select id="point-equipment" class="select" bind:value={equipmentId}>
        <option value="">全部设备</option>
        {#each equipmentOptions as equipment (equipment.id)}
          <option value={equipment.id}>{equipment.code} · {equipment.name}</option>
        {/each}
      </select>
    </div>
    <div class="field" style="min-width:150px">
      <label for="point-param">参数</label>
      <select id="point-param" class="select" bind:value={paramCode}>
        <option value="">全部参数</option>
        {#each parameterOptions as parameter (parameter.paramCode)}
          <option value={parameter.paramCode}>{parameter.paramCode} · {parameter.name}</option>
        {/each}
      </select>
    </div>
    <button type="submit" class="btn btn-sm btn-primary">查询</button>
    <button type="button" class="btn btn-sm btn-ghost" onclick={reset}>重置</button>
  </form>

  {#if loading && !data}
    <LoadingState label="正在加载测点…" rows={5} />
  {:else if error && !data}
    <ErrorState {error} title="测点列表加载失败" onretry={load} />
  {:else if data && data.items.length === 0}
    <EmptyState icon="⌁" title="当前条件下没有测点" description="测点需要设备、传感器与参数。创建后即可配置预警/报警/严重/停机四级阈值。">
      {#if can('point:write')}
        <button type="button" class="btn btn-sm btn-primary" onclick={openCreate}>新增测点</button>
      {/if}
    </EmptyState>
  {:else if data}
    <div class="table-wrap">
      <table class="data-table" data-testid="point-table">
        <thead>
          <tr>
            <th>测点编码</th>
            <th>名称</th>
            <th>设备</th>
            <th>传感器</th>
            <th>参数</th>
            <th>采样频率</th>
            <th>诊断资格</th>
            <th>状态</th>
            <th>更新时间</th>
            <th style="width:160px">操作</th>
          </tr>
        </thead>
        <tbody>
          {#each data.items as point (point.id)}
            <tr data-testid="point-row">
              <td class="cell-strong cell-mono">{point.pointCode}</td>
              <td>{point.name}</td>
              <td>
                <div>{point.equipmentCode || point.equipmentId}</div>
                <div class="cell-muted cell-mono">#{point.equipmentId}</div>
              </td>
              <td class="cell-mono">{point.sensorSn || point.sensorId}</td>
              <td>{point.paramCode}{#if point.unit}<span class="cell-muted"> · {point.unit}</span>{/if}</td>
              <td>{point.speedHz !== null && point.speedHz !== undefined ? `${point.speedHz} Hz` : '—'}</td>
              <td>
                <span class="badge {point.diagnosisEligible ? 'badge-green' : 'badge-gray'}">
                  {point.diagnosisEligible ? '可诊断' : '仅趋势'}
                </span>
              </td>
              <td><span class="badge {point.status === 'ENABLED' ? 'badge-green' : 'badge-gray'}">{pointStatusLabels[point.status]}</span></td>
              <td class="cell-muted">{formatDateTime(point.updatedAt || point.createdAt)}</td>
              <td>
                <div class="cell-actions">
                  <button type="button" class="btn-link" onclick={() => navigate(`/points/${point.id}/thresholds`)}>阈值</button>
                  {#if can('point:write')}
                    <button type="button" class="btn-link" onclick={() => openEdit(point)}>编辑</button>
                    <button type="button" class="btn-link danger" onclick={() => (pendingDelete = point)}>删除</button>
                  {/if}
                </div>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    <Pagination page={data.page} size={data.size} total={data.total} onpage={changePage} />
  {/if}
</section>

<Modal open={modalOpen} title={editing ? `编辑测点 ${editing.pointCode}` : '新增测点'} size="wide" onclose={() => (modalOpen = false)}>
  {#if formError}
    <div class="error-banner" style="margin-bottom:14px">
      <span aria-hidden="true">!</span>
      <div>
        {isApiError(formError) ? formError.message : '保存失败'}
        {#if isApiError(formError) && formError.requestId}<span class="request-id">requestId: {formError.requestId}</span>{/if}
      </div>
    </div>
  {/if}
  <form onsubmit={save} novalidate>
    <div class="form-grid">
      <div class="field">
        <label for="point-form-equipment">设备 <span class="required">*</span></label>
        <select id="point-form-equipment" class="select" bind:value={form.equipmentId} onchange={onEquipmentChange}>
          <option value="">请选择设备</option>
          {#each equipmentOptions as equipment (equipment.id)}
            <option value={equipment.id}>{equipment.code} · {equipment.name}</option>
          {/each}
        </select>
        {#if fieldErrors.equipmentId}<span class="form-error">{fieldErrors.equipmentId}</span>{/if}
      </div>
      <div class="field">
        <label for="point-form-sensor">传感器 <span class="required">*</span></label>
        <select id="point-form-sensor" class="select" bind:value={form.sensorId} onchange={onSensorChange} disabled={!form.equipmentId}>
          <option value="">请选择传感器</option>
          {#each sensorOptions as sensor (sensor.id)}
            <option value={sensor.id}>{sensor.sensorSn} · {sensor.paramCodes.join('/')}</option>
          {/each}
        </select>
        <span class="field-hint">{sensorHint}</span>
        {#if fieldErrors.sensorId}<span class="form-error">{fieldErrors.sensorId}</span>{/if}
      </div>
      <div class="field">
        <label for="point-form-code">测点编码 <span class="required">*</span></label>
        <input id="point-form-code" class="input" bind:value={form.pointCode} maxlength="64" data-testid="point-code" />
        {#if fieldErrors.pointCode}<span class="form-error">{fieldErrors.pointCode}</span>{/if}
      </div>
      <div class="field">
        <label for="point-form-name">测点名称 <span class="required">*</span></label>
        <input id="point-form-name" class="input" bind:value={form.name} maxlength="128" data-testid="point-name" />
        {#if fieldErrors.name}<span class="form-error">{fieldErrors.name}</span>{/if}
      </div>
      <div class="field">
        <label for="point-form-param">参数 <span class="required">*</span></label>
        <select id="point-form-param" class="select" bind:value={form.paramCode}>
          <option value="">请选择参数</option>
          {#each parameterOptions as parameter (parameter.paramCode)}
            <option value={parameter.paramCode}>{parameter.paramCode} · {parameter.name}</option>
          {/each}
        </select>
        {#if fieldErrors.paramCode}<span class="form-error">{fieldErrors.paramCode}</span>{/if}
      </div>
      <div class="field">
        <label for="point-form-unit">单位</label>
        <input id="point-form-unit" class="input" bind:value={form.unit} maxlength="32" />
      </div>
      <div class="field">
        <label for="point-form-speed">采样频率（Hz，选填）</label>
        <input id="point-form-speed" class="input" type="number" min="0.1" max="1000" step="any" bind:value={form.speedHz} />
        <span class="field-hint">0.1–1000；留空允许入库，diagnosisEligible=false，P1 诊断剔除。</span>
        {#if fieldErrors.speedHz}<span class="form-error">{fieldErrors.speedHz}</span>{/if}
      </div>
      <div class="field">
        <label for="point-form-status">状态</label>
        <select id="point-form-status" class="select" bind:value={form.status}>
          {#each statuses as status}<option value={status}>{pointStatusLabels[status]}</option>{/each}
        </select>
      </div>
    </div>
    <div style="display:flex;justify-content:flex-end;gap:8px;margin-top:18px">
      <button type="button" class="btn" onclick={() => (modalOpen = false)} disabled={saving}>取消</button>
      <button type="submit" class="btn btn-primary" disabled={saving} data-testid="point-save">
        {#if saving}<span class="spinner" aria-hidden="true"></span>{/if}
        {saving ? '保存中…' : '保存'}
      </button>
    </div>
  </form>
</Modal>

<ConfirmDialog
  open={pendingDelete !== null}
  title="删除测点"
  message={pendingDelete
    ? `确认删除测点 ${pendingDelete.pointCode}？其全部阈值将在同一事务内软删除，审计记录包含被删阈值快照。`
    : ''}
  confirmText="删除"
  danger
  loading={deleting}
  onconfirm={confirmDelete}
  oncancel={() => (pendingDelete = null)}
/>
