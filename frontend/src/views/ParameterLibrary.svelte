<script lang="ts">
  import { onMount } from 'svelte'
  import { isApiError } from '../api/client'
  import {
    createParameter,
    deleteParameter,
    getParameterReferences,
    listParameters,
    updateParameter
  } from '../api/parameters'
  import type { Parameter, ParameterReferences, ParameterUpdate, Page, ValueType } from '../api/types'
  import ConfirmDialog from '../components/ConfirmDialog.svelte'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import Modal from '../components/Modal.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import Pagination from '../components/Pagination.svelte'
  import { can } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import { formatDateTime, valueTypeLabels } from '../utils/format'

  let data = $state<Page<Parameter> | null>(null)
  let loading = $state(true)
  let error = $state<unknown>(null)
  let actionError = $state<unknown>(null)
  let keyword = $state('')
  let page = $state(1)
  let size = $state(20)

  let modalOpen = $state(false)
  let editing = $state<Parameter | null>(null)
  let saving = $state(false)
  let formError = $state<unknown>(null)
  let fieldErrors = $state<Record<string, string>>({})
  let form = $state({
    paramCode: '',
    name: '',
    unit: '',
    valueType: 'FLOAT' as ValueType,
    rangeMin: '',
    rangeMax: '',
    precision: '',
    description: '',
    relatedModels: ''
  })

  let pendingDelete = $state<Parameter | null>(null)
  let deleting = $state(false)
  let references = $state<ParameterReferences | null>(null)
  let referencesOpen = $state(false)

  const valueTypes: ValueType[] = ['FLOAT', 'INT', 'BOOL']
  let requestSeq = 0

  async function load(): Promise<void> {
    const seq = ++requestSeq
    loading = true
    error = null
    try {
      const result = await listParameters({ keyword, page, size })
      if (seq === requestSeq) data = result
    } catch (err) {
      if (seq === requestSeq) error = err
    } finally {
      if (seq === requestSeq) loading = false
    }
  }

  onMount(load)

  function search(event: SubmitEvent): void {
    event.preventDefault()
    page = 1
    void load()
  }

  function reset(): void {
    keyword = ''
    page = 1
    void load()
  }

  function changePage(next: number): void {
    page = next
    void load()
  }

  function openCreate(): void {
    editing = null
    form = { paramCode: '', name: '', unit: '', valueType: 'FLOAT', rangeMin: '', rangeMax: '', precision: '', description: '', relatedModels: '' }
    fieldErrors = {}
    formError = null
    modalOpen = true
  }

  function openEdit(item: Parameter): void {
    editing = item
    form = {
      paramCode: item.paramCode,
      name: item.name,
      unit: item.unit,
      valueType: item.valueType,
      rangeMin: item.rangeMin?.toString() ?? '',
      rangeMax: item.rangeMax?.toString() ?? '',
      precision: item.precision?.toString() ?? '',
      description: item.description || '',
      relatedModels: (item.relatedModels || []).map((model) => model.modelCode).join(', ')
    }
    fieldErrors = {}
    formError = null
    modalOpen = true
  }

  function validate(): boolean {
    const errors: Record<string, string> = {}
    if (!/^[A-Za-z0-9_]{2,64}$/.test(form.paramCode.trim())) {
      errors.paramCode = '参数编码需为 2–64 位字母、数字或下划线'
    }
    if (!form.name.trim()) errors.name = '参数名称必填'
    if (!form.unit.trim()) errors.unit = '单位必填（可为空字符串以外的描述）'
    const min = form.rangeMin === '' ? null : Number(form.rangeMin)
    const max = form.rangeMax === '' ? null : Number(form.rangeMax)
    if (min !== null && !Number.isFinite(min)) errors.rangeMin = '必须为数字'
    if (max !== null && !Number.isFinite(max)) errors.rangeMax = '必须为数字'
    if (min !== null && max !== null && min > max) errors.rangeMax = '范围上限必须大于下限'
    if (form.precision !== '') {
      const precision = Number(form.precision)
      if (!Number.isInteger(precision) || precision < 0 || precision > 6) {
        errors.precision = '精度必须在 0–6 之间'
      }
    }
    const models = parseModels(form.relatedModels)
    if (models.length > 50) errors.relatedModels = '关联型号最多 50 个'
    if (new Set(models.map((model) => model.modelCode)).size !== models.length) {
      errors.relatedModels = '关联型号不能重复'
    }
    fieldErrors = errors
    return Object.keys(errors).length === 0
  }

  function numberOrUndefined(value: string): number | undefined {
    if (value === '') return undefined
    const parsed = Number(value)
    return Number.isFinite(parsed) ? parsed : undefined
  }

  function parseModels(value: string): Array<{ modelCode: string; modelName?: string }> {
    return value
      .split(/[,，]/)
      .map((entry) => entry.trim())
      .filter(Boolean)
      .map((entry) => {
        const [modelCode, modelName] = entry.split(/[:：|]/).map((part) => part.trim())
        return { modelCode, ...(modelName ? { modelName } : {}) }
      })
  }

  async function save(event: SubmitEvent): Promise<void> {
    event.preventDefault()
    formError = null
    if (!validate()) return
    saving = true
    try {
      if (editing) {
        const payload: ParameterUpdate = {
          version: editing.version,
          name: form.name.trim(),
          unit: form.unit.trim(),
          valueType: form.valueType,
          rangeMin: form.rangeMin === '' ? null : Number(form.rangeMin),
          rangeMax: form.rangeMax === '' ? null : Number(form.rangeMax),
          precision: form.precision === '' ? null : Number(form.precision),
          description: form.description.trim() || undefined,
          relatedModels: parseModels(form.relatedModels)
        }
        const updated = await updateParameter(editing.id, payload)
        notify('success', `参数 ${updated.paramCode} 已更新`)
      } else {
        const created = await createParameter({
          paramCode: form.paramCode.trim(),
          name: form.name.trim(),
          unit: form.unit.trim(),
          valueType: form.valueType,
          rangeMin: numberOrUndefined(form.rangeMin),
          rangeMax: numberOrUndefined(form.rangeMax),
          precision: numberOrUndefined(form.precision),
          description: form.description.trim() || undefined,
          relatedModels: parseModels(form.relatedModels)
        })
        notify('success', `参数 ${created.paramCode} 已创建`)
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
    const target = pendingDelete
    if (!target) return
    deleting = true
    actionError = null
    try {
      await deleteParameter(target.id)
      notify('success', `参数 ${target.paramCode} 已删除`)
      pendingDelete = null
      await load()
    } catch (err) {
      if (isApiError(err) && err.code === 'REFERENCED') {
        try {
          references = await getParameterReferences(target.id)
          referencesOpen = true
        } catch {
          actionError = err
        }
      } else {
        actionError = err
      }
      pendingDelete = null
    } finally {
      deleting = false
    }
  }
</script>

<PageHeader
  title="参数库"
  subtitle="参数编码全局唯一；引用数来自测点、传感器参数与关联型号，引用数 > 0 时删除返回 409 REFERENCED。"
  eyebrow="P0-A / 主数据"
>
  {#if can('parameter:write')}
    <button type="button" class="btn btn-sm btn-primary" onclick={openCreate} data-testid="create-parameter">新增参数</button>
  {/if}
</PageHeader>

{#if actionError}
  <div class="error-banner" role="alert" style="margin-bottom:14px">
    <span aria-hidden="true">!</span>
    <div>
      {isApiError(actionError) ? actionError.message : '操作失败'}
      {#if isApiError(actionError) && actionError.requestId}<span class="request-id">requestId: {actionError.requestId}</span>{/if}
    </div>
  </div>
{/if}

<section class="card">
  <form class="filter-bar" onsubmit={search}>
    <div class="field" style="min-width:220px">
      <label for="param-keyword">编码 / 名称</label>
      <input id="param-keyword" class="input" bind:value={keyword} placeholder="模糊匹配" maxlength="64" />
    </div>
    <button type="submit" class="btn btn-sm btn-primary">查询</button>
    <button type="button" class="btn btn-sm btn-ghost" onclick={reset}>重置</button>
    <span class="card-subtle" style="margin-left:auto">默认 page=1 · size=20 · 最大 200</span>
  </form>

  {#if loading && !data}
    <LoadingState label="正在加载参数库…" rows={5} />
  {:else if error && !data}
    <ErrorState {error} title="参数列表加载失败" onretry={load} />
  {:else if data && data.items.length === 0}
    <EmptyState icon="≡" title="参数库为空" description={'新增参数后，传感器与测点才能引用。参数编码需匹配 ^[A-Za-z0-9_]{2,64}$。'}>
      {#if can('parameter:write')}
        <button type="button" class="btn btn-sm btn-primary" onclick={openCreate}>新增参数</button>
      {/if}
    </EmptyState>
  {:else if data}
    <div class="table-wrap">
      <table class="data-table" data-testid="parameter-table">
        <thead>
          <tr>
            <th>参数编码</th>
            <th>名称</th>
            <th>单位</th>
            <th>值类型</th>
            <th>范围</th>
            <th>引用数</th>
            <th>关联型号</th>
            <th>更新时间</th>
            <th style="width:130px">操作</th>
          </tr>
        </thead>
        <tbody>
          {#each data.items as item (item.id)}
            <tr data-testid="parameter-row">
              <td class="cell-strong cell-mono">{item.paramCode}</td>
              <td>{item.name}</td>
              <td>{item.unit || '—'}</td>
              <td><span class="badge badge-blue">{valueTypeLabels[item.valueType] || item.valueType}</span></td>
              <td class="cell-muted">
                {item.rangeMin ?? '—'} ~ {item.rangeMax ?? '—'}
                {#if item.precision !== null && item.precision !== undefined}<span> · {item.precision} 位</span>{/if}
              </td>
              <td>
                <span class="badge {item.referenceCount > 0 ? 'badge-amber' : 'badge-gray'}">{item.referenceCount}</span>
              </td>
              <td class="cell-muted">
                {#if item.relatedModels.length}
                  {item.relatedModels.map((model) => model.modelCode).join('、')}
                {:else}—{/if}
              </td>
              <td class="cell-muted">{formatDateTime(item.updatedAt || item.createdAt)}</td>
              <td>
                <div class="cell-actions">
                  {#if can('parameter:write')}
                    <button type="button" class="btn-link" onclick={() => openEdit(item)}>编辑</button>
                    <button type="button" class="btn-link danger" onclick={() => (pendingDelete = item)}>删除</button>
                  {:else}
                    <span class="cell-muted">只读</span>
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

<Modal
  open={modalOpen}
  title={editing ? `编辑参数 ${editing.paramCode}` : '新增参数'}
  onclose={() => (modalOpen = false)}
>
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
        <label for="param-code">参数编码 <span class="required">*</span></label>
        <input id="param-code" class="input" bind:value={form.paramCode} disabled={!!editing} data-testid="param-code" />
        {#if fieldErrors.paramCode}<span class="form-error">{fieldErrors.paramCode}</span>{/if}
      </div>
      <div class="field">
        <label for="param-name">参数名称 <span class="required">*</span></label>
        <input id="param-name" class="input" bind:value={form.name} maxlength="128" data-testid="param-name" />
        {#if fieldErrors.name}<span class="form-error">{fieldErrors.name}</span>{/if}
      </div>
      <div class="field">
        <label for="param-unit">单位 <span class="required">*</span></label>
        <input id="param-unit" class="input" bind:value={form.unit} maxlength="32" placeholder="mm/s" data-testid="param-unit" />
        {#if fieldErrors.unit}<span class="form-error">{fieldErrors.unit}</span>{/if}
      </div>
      <div class="field">
        <label for="param-value-type">值类型</label>
        <select id="param-value-type" class="select" bind:value={form.valueType}>
          {#each valueTypes as type}<option value={type}>{valueTypeLabels[type]}</option>{/each}
        </select>
      </div>
      <div class="field">
        <label for="param-min">范围下限</label>
        <input id="param-min" class="input" type="number" step="any" bind:value={form.rangeMin} />
        {#if fieldErrors.rangeMin}<span class="form-error">{fieldErrors.rangeMin}</span>{/if}
      </div>
      <div class="field">
        <label for="param-max">范围上限</label>
        <input id="param-max" class="input" type="number" step="any" bind:value={form.rangeMax} />
        {#if fieldErrors.rangeMax}<span class="form-error">{fieldErrors.rangeMax}</span>{/if}
      </div>
      <div class="field">
        <label for="param-precision">精度（0–6）</label>
        <input id="param-precision" class="input" type="number" min="0" max="6" step="1" bind:value={form.precision} />
        {#if fieldErrors.precision}<span class="form-error">{fieldErrors.precision}</span>{/if}
      </div>
      <div class="field span-2">
        <label for="param-models">关联型号</label>
        <input
          id="param-models"
          class="input"
          bind:value={form.relatedModels}
          placeholder="以逗号分隔，例如 KSB-200, Y2-355；可用 code|名称 补充显示名"
          data-testid="param-models"
        />
        <span class="field-hint">最多 50 个；保存时与参数同事务替换，参与引用数统计。</span>
        {#if fieldErrors.relatedModels}<span class="form-error">{fieldErrors.relatedModels}</span>{/if}
      </div>
      <div class="field span-2">
        <label for="param-desc">描述</label>
        <textarea id="param-desc" class="textarea" bind:value={form.description} maxlength="512"></textarea>
      </div>
    </div>
    <div style="display:flex;justify-content:flex-end;gap:8px;margin-top:18px">
      <button type="button" class="btn" onclick={() => (modalOpen = false)} disabled={saving}>取消</button>
      <button type="submit" class="btn btn-primary" disabled={saving} data-testid="param-save">
        {#if saving}<span class="spinner" aria-hidden="true"></span>{/if}
        {saving ? '保存中…' : '保存'}
      </button>
    </div>
  </form>
</Modal>

<ConfirmDialog
  open={pendingDelete !== null}
  title="删除参数"
  message={pendingDelete
    ? `确认删除参数 ${pendingDelete.paramCode}？若被测点、传感器或型号引用，服务端将返回 409 REFERENCED 并给出引用明细。`
    : ''}
  confirmText="删除"
  danger
  loading={deleting}
  onconfirm={confirmDelete}
  oncancel={() => (pendingDelete = null)}
/>

<Modal open={referencesOpen} title="参数引用明细" onclose={() => (referencesOpen = false)}>
  {#if references}
    <div class="report-summary" style="grid-template-columns:repeat(3,1fr)">
      <div class="report-metric"><div class="report-metric-label">引用总数</div><div class="report-metric-value">{references.referenceCount}</div></div>
      <div class="report-metric"><div class="report-metric-label">测点</div><div class="report-metric-value">{references.points.length}</div></div>
      <div class="report-metric"><div class="report-metric-label">传感器</div><div class="report-metric-value">{references.sensors.length}</div></div>
    </div>
    <p class="warn-banner">参数被引用时禁止删除（DR-04-02）。请先解除测点/传感器/型号引用。</p>
    {#if references.points.length}
      <h3 class="card-title" style="margin-top:14px;margin-bottom:6px">测点</h3>
      <table class="data-table">
        <thead><tr><th>测点 ID</th><th>测点编码</th><th>设备 ID</th></tr></thead>
        <tbody>
          {#each references.points as point}
            <tr><td class="cell-mono">{point.id}</td><td>{point.pointCode}</td><td class="cell-mono">{point.equipmentId}</td></tr>
          {/each}
        </tbody>
      </table>
    {/if}
    {#if references.sensors.length}
      <h3 class="card-title" style="margin-top:14px;margin-bottom:6px">传感器</h3>
      <table class="data-table">
        <thead><tr><th>传感器 ID</th><th>SN</th></tr></thead>
        <tbody>
          {#each references.sensors as sensor}
            <tr><td class="cell-mono">{sensor.id}</td><td class="cell-mono">{sensor.sensorSn}</td></tr>
          {/each}
        </tbody>
      </table>
    {/if}
    {#if references.models.length}
      <h3 class="card-title" style="margin-top:14px;margin-bottom:6px">关联型号</h3>
      <div class="threshold-chips">
        {#each references.models as model}<span class="badge badge-gray">{model.modelCode} {model.modelName || ''}</span>{/each}
      </div>
    {/if}
  {/if}
</Modal>
