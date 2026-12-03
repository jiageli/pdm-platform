<script lang="ts">
  import { onMount } from 'svelte'
  import { isApiError } from '../api/client'
  import { listAllEquipments } from '../api/equipments'
  import { listAllParameters } from '../api/parameters'
  import { createSensor, deleteSensor, listSensors, updateSensor } from '../api/sensors'
  import type { Equipment, Parameter, Page, Sensor, SensorStatus, SensorUpdate } from '../api/types'
  import ConfirmDialog from '../components/ConfirmDialog.svelte'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import Modal from '../components/Modal.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import Pagination from '../components/Pagination.svelte'
  import { queryParam } from '../router'
  import { can } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import { formatDateTime, sensorStatusLabels } from '../utils/format'

  let data = $state<Page<Sensor> | null>(null)
  let loading = $state(true)
  let error = $state<unknown>(null)
  let actionError = $state<unknown>(null)
  let equipmentOptions = $state<Equipment[]>([])
  let parameterOptions = $state<Parameter[]>([])

  let keyword = $state('')
  let equipmentId = $state('')
  let type = $state('')
  let page = $state(1)
  let size = $state(20)

  let modalOpen = $state(false)
  let editing = $state<Sensor | null>(null)
  let saving = $state(false)
  let formError = $state<unknown>(null)
  let fieldErrors = $state<Record<string, string>>({})
  let form = $state({
    sensorSn: '',
    type: 'VIBRATION',
    manufacturer: '',
    model: '',
    equipmentId: '',
    paramCodes: [] as string[],
    installPosition: '',
    status: 'ENABLED' as SensorStatus
  })

  let pendingDelete = $state<Sensor | null>(null)
  let deleting = $state(false)
  let requestSeq = 0

  const statuses: SensorStatus[] = ['ENABLED', 'DISABLED']

  async function load(): Promise<void> {
    const seq = ++requestSeq
    loading = true
    error = null
    try {
      const result = await listSensors({ keyword, equipmentId, type, page, size })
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

  function search(event: SubmitEvent): void {
    event.preventDefault()
    page = 1
    void load()
  }

  function reset(): void {
    keyword = ''
    equipmentId = ''
    type = ''
    page = 1
    void load()
  }

  function changePage(next: number): void {
    page = next
    void load()
  }

  function openCreate(): void {
    editing = null
    form = {
      sensorSn: '',
      type: 'VIBRATION',
      manufacturer: '',
      model: '',
      equipmentId: equipmentId || '',
      paramCodes: [],
      installPosition: '',
      status: 'ENABLED'
    }
    fieldErrors = {}
    formError = null
    modalOpen = true
  }

  function openEdit(sensor: Sensor): void {
    editing = sensor
    form = {
      sensorSn: sensor.sensorSn,
      type: sensor.type,
      manufacturer: sensor.manufacturer || '',
      model: sensor.model || '',
      equipmentId: sensor.equipmentId || '',
      paramCodes: [...sensor.paramCodes],
      installPosition: sensor.installPosition || '',
      status: sensor.status
    }
    fieldErrors = {}
    formError = null
    modalOpen = true
  }

  function toggleParam(code: string): void {
    form.paramCodes = form.paramCodes.includes(code)
      ? form.paramCodes.filter((item) => item !== code)
      : [...form.paramCodes, code]
  }

  function validate(): boolean {
    const errors: Record<string, string> = {}
    if (!form.sensorSn.trim()) errors.sensorSn = '传感器 SN 必填'
    if (!form.type.trim()) errors.type = '传感器类型必填'
    if (form.paramCodes.length === 0) errors.paramCodes = '至少选择一个参数'
    if (form.paramCodes.length > 20) errors.paramCodes = '参数最多选择 20 个'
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
        type: form.type.trim(),
        manufacturer: form.manufacturer.trim() || undefined,
        model: form.model.trim() || undefined,
        equipmentId: form.equipmentId || undefined,
        paramCodes: form.paramCodes,
        installPosition: form.installPosition.trim() || undefined,
        status: form.status
      }
      if (editing) {
        const payload: SensorUpdate = {
          version: editing.version,
          ...common,
          equipmentId: form.equipmentId || null
        }
        const updated = await updateSensor(editing.id, payload)
        notify('success', `传感器 ${updated.sensorSn} 已更新`)
      } else {
        const created = await createSensor({ sensorSn: form.sensorSn.trim(), ...common })
        notify('success', `传感器 ${created.sensorSn} 已创建`)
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
      await deleteSensor(pendingDelete.id)
      notify('success', `传感器 ${pendingDelete.sensorSn} 已删除`)
      pendingDelete = null
      await load()
    } catch (err) {
      pendingDelete = null
      actionError = err
    } finally {
      deleting = false
    }
  }

  function equipmentName(id?: string | null): string {
    if (!id) return '未绑定设备'
    return equipmentOptions.find((item) => item.id === id)?.code || id
  }

  function referencesText(err: unknown): string {
    if (!isApiError(err)) return ''
    const refs = err.details?.references
    if (!Array.isArray(refs) || refs.length === 0) return ''
    return refs.map((item) => (typeof item === 'object' && item ? JSON.stringify(item) : String(item))).join('、')
  }
</script>

<PageHeader
  title="传感器"
  subtitle={'传感器 SN 全局唯一，多选参数至少 1 个；最多绑定一台设备（equipmentCount ∈ {0,1}），被有效测点引用时禁止删除。'}
  eyebrow="P0-A / 主数据"
>
  {#if can('sensor:write')}
    <button type="button" class="btn btn-sm btn-primary" onclick={openCreate} data-testid="create-sensor">新增传感器</button>
  {/if}
</PageHeader>

{#if actionError}
  <div class="error-banner" role="alert" style="margin-bottom:14px" data-testid="sensor-action-error">
    <span aria-hidden="true">!</span>
    <div>
      {isApiError(actionError) ? actionError.message : '操作失败'}
      {#if referencesText(actionError)}<div style="margin-top:4px">引用：{referencesText(actionError)}</div>{/if}
      {#if isApiError(actionError) && actionError.requestId}<span class="request-id">requestId: {actionError.requestId}</span>{/if}
    </div>
  </div>
{/if}

<section class="card">
  <form class="filter-bar" onsubmit={search}>
    <div class="field" style="min-width:200px">
      <label for="sensor-keyword">SN / 型号 / 厂商</label>
      <input id="sensor-keyword" class="input" bind:value={keyword} placeholder="模糊匹配" maxlength="64" />
    </div>
    <div class="field" style="min-width:160px">
      <label for="sensor-equipment">绑定设备</label>
      <select id="sensor-equipment" class="select" bind:value={equipmentId}>
        <option value="">全部设备</option>
        {#each equipmentOptions as equipment (equipment.id)}
          <option value={equipment.id}>{equipment.code} · {equipment.name}</option>
        {/each}
      </select>
    </div>
    <div class="field" style="min-width:130px">
      <label for="sensor-type">类型</label>
      <input id="sensor-type" class="input" bind:value={type} placeholder="VIBRATION" />
    </div>
    <button type="submit" class="btn btn-sm btn-primary">查询</button>
    <button type="button" class="btn btn-sm btn-ghost" onclick={reset}>重置</button>
  </form>

  {#if loading && !data}
    <LoadingState label="正在加载传感器…" rows={5} />
  {:else if error && !data}
    <ErrorState {error} title="传感器列表加载失败" onretry={load} />
  {:else if data && data.items.length === 0}
    <EmptyState icon="◎" title="当前条件下没有传感器" description="新增传感器并至少关联一个参数；绑定设备后即可创建测点。">
      {#if can('sensor:write')}
        <button type="button" class="btn btn-sm btn-primary" onclick={openCreate}>新增传感器</button>
      {/if}
    </EmptyState>
  {:else if data}
    <div class="table-wrap">
      <table class="data-table" data-testid="sensor-table">
        <thead>
          <tr>
            <th>传感器 SN</th>
            <th>类型</th>
            <th>厂商 / 型号</th>
            <th>绑定设备</th>
            <th>参数</th>
            <th>关联设备数</th>
            <th>状态</th>
            <th>更新时间</th>
            <th style="width:120px">操作</th>
          </tr>
        </thead>
        <tbody>
          {#each data.items as sensor (sensor.id)}
            <tr data-testid="sensor-row">
              <td class="cell-strong cell-mono">{sensor.sensorSn}</td>
              <td>{sensor.type}</td>
              <td>
                <div>{sensor.manufacturer || '—'}</div>
                {#if sensor.model}<div class="cell-muted">{sensor.model}</div>{/if}
              </td>
              <td>{sensor.equipmentName || equipmentName(sensor.equipmentId)}</td>
              <td>
                <div class="threshold-chips">
                  {#each sensor.paramCodes as code}<span class="badge badge-gray">{code}</span>{/each}
                </div>
              </td>
              <td><span class="badge {sensor.equipmentCount ? 'badge-teal' : 'badge-gray'}">{sensor.equipmentCount}</span></td>
              <td><span class="badge {sensor.status === 'ENABLED' ? 'badge-green' : 'badge-gray'}">{sensorStatusLabels[sensor.status]}</span></td>
              <td class="cell-muted">{formatDateTime(sensor.updatedAt || sensor.createdAt)}</td>
              <td>
                <div class="cell-actions">
                  {#if can('sensor:write')}
                    <button type="button" class="btn-link" onclick={() => openEdit(sensor)}>编辑</button>
                    <button type="button" class="btn-link danger" onclick={() => (pendingDelete = sensor)}>删除</button>
                  {:else}<span class="cell-muted">只读</span>{/if}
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

<Modal open={modalOpen} title={editing ? `编辑传感器 ${editing.sensorSn}` : '新增传感器'} onclose={() => (modalOpen = false)}>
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
        <label for="sensor-sn">传感器 SN <span class="required">*</span></label>
        <input id="sensor-sn" class="input" bind:value={form.sensorSn} disabled={!!editing} data-testid="sensor-sn" />
        {#if fieldErrors.sensorSn}<span class="form-error">{fieldErrors.sensorSn}</span>{/if}
      </div>
      <div class="field">
        <label for="sensor-form-type">类型 <span class="required">*</span></label>
        <input id="sensor-form-type" class="input" bind:value={form.type} maxlength="32" list="sensor-types" />
        <datalist id="sensor-types">
          <option value="VIBRATION"></option>
          <option value="TEMPERATURE"></option>
          <option value="PRESSURE"></option>
          <option value="SPEED"></option>
        </datalist>
        {#if fieldErrors.type}<span class="form-error">{fieldErrors.type}</span>{/if}
      </div>
      <div class="field">
        <label for="sensor-manufacturer">厂商</label>
        <input id="sensor-manufacturer" class="input" bind:value={form.manufacturer} maxlength="128" />
      </div>
      <div class="field">
        <label for="sensor-model">型号</label>
        <input id="sensor-model" class="input" bind:value={form.model} maxlength="64" />
      </div>
      <div class="field">
        <label for="sensor-bound">绑定设备</label>
        <select id="sensor-bound" class="select" bind:value={form.equipmentId}>
          <option value="">暂不绑定</option>
          {#each equipmentOptions as equipment (equipment.id)}
            <option value={equipment.id}>{equipment.code} · {equipment.name}</option>
          {/each}
        </select>
        <span class="field-hint">传感器与测点必须属于同一设备；最多绑定 1 台。</span>
      </div>
      <div class="field">
        <label for="sensor-position">安装位置</label>
        <input id="sensor-position" class="input" bind:value={form.installPosition} maxlength="128" />
      </div>
      <div class="field">
        <label for="sensor-status">状态</label>
        <select id="sensor-status" class="select" bind:value={form.status}>
          {#each statuses as status}<option value={status}>{sensorStatusLabels[status]}</option>{/each}
        </select>
      </div>
      <div class="field span-2">
        <div class="field-label">参数多选 <span class="required">*</span>（至少 1 个，最多 20 个）</div>
        {#if parameterOptions.length}
          <div class="checkbox-list">
            {#each parameterOptions as parameter (parameter.paramCode)}
              <label class="checkbox-row">
                <input
                  type="checkbox"
                  checked={form.paramCodes.includes(parameter.paramCode)}
                  onchange={() => toggleParam(parameter.paramCode)}
                />
                <span><strong>{parameter.paramCode}</strong> · {parameter.name}{parameter.unit ? ` (${parameter.unit})` : ''}</span>
              </label>
            {/each}
          </div>
        {:else}
          <div class="warn-banner">参数库为空，请先在参数库新增参数后再创建传感器。</div>
        {/if}
        {#if fieldErrors.paramCodes}<span class="form-error">{fieldErrors.paramCodes}</span>{/if}
      </div>
    </div>
    <div style="display:flex;justify-content:flex-end;gap:8px;margin-top:18px">
      <button type="button" class="btn" onclick={() => (modalOpen = false)} disabled={saving}>取消</button>
      <button type="submit" class="btn btn-primary" disabled={saving} data-testid="sensor-save">
        {#if saving}<span class="spinner" aria-hidden="true"></span>{/if}
        {saving ? '保存中…' : '保存'}
      </button>
    </div>
  </form>
</Modal>

<ConfirmDialog
  open={pendingDelete !== null}
  title="删除传感器"
  message={pendingDelete
    ? `确认删除传感器 ${pendingDelete.sensorSn}？被有效测点引用时服务端返回 409 REFERENCED，请先解绑或删除测点。`
    : ''}
  confirmText="删除"
  danger
  loading={deleting}
  onconfirm={confirmDelete}
  oncancel={() => (pendingDelete = null)}
/>
