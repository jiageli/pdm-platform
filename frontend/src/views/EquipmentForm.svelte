<script lang="ts">
  import { onMount } from 'svelte'
  import { isApiError } from '../api/client'
  import { createEquipment, getEquipment, updateEquipment } from '../api/equipments'
  import { flattenOrgTree, getOrgTree } from '../api/stats'
  import type { EquipmentStatus, EquipmentType, OrgNode } from '../api/types'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import { navigate } from '../router'
  import { notify } from '../stores/notifications'
  import {
    equipmentStatusLabels,
    equipmentTypeLabels,
    healthStatusLabels,
    toDateInput
  } from '../utils/format'

  let { id = '' }: { id?: string } = $props()
  const editing = $derived(Boolean(id))

  let form = $state({
    code: '',
    name: '',
    type: 'PUMP' as EquipmentType,
    orgId: '',
    model: '',
    manufacturer: '',
    commissionDate: '',
    location: '',
    line: '',
    ratedPowerKw: '',
    ratedSpeedRpm: '',
    ratedVoltageV: '',
    ratedCurrentA: '',
    status: 'RUNNING' as EquipmentStatus,
    tags: '',
    remark: ''
  })
  let version = $state(1)
  let healthStatus = $state('HEALTHY')
  let orgs = $state<Array<OrgNode & { depth: number }>>([])
  let loading = $state(true)
  let loadError = $state<unknown>(null)
  let saving = $state(false)
  let saveError = $state<unknown>(null)
  let fieldErrors = $state<Record<string, string>>({})

  const typeOptions: EquipmentType[] = ['PUMP', 'MOTOR', 'COMPRESSOR', 'FAN', 'OTHER']
  const statuses: EquipmentStatus[] = ['RUNNING', 'STOPPED', 'MAINTENANCE', 'RETIRED']

  onMount(async () => {
    try {
      orgs = flattenOrgTree(await getOrgTree())
      if (!editing && orgs.length > 0) form.orgId = orgs[0].id
    } catch {
      orgs = []
    }
    if (editing) {
      try {
        const equipment = await getEquipment(id)
        form = {
          code: equipment.code,
          name: equipment.name,
          type: equipment.type,
          orgId: equipment.orgId,
          model: equipment.model || '',
          manufacturer: equipment.manufacturer || '',
          commissionDate: toDateInput(equipment.commissionDate),
          location: equipment.location || '',
          line: equipment.line || '',
          ratedPowerKw: equipment.ratedPowerKw?.toString() ?? '',
          ratedSpeedRpm: equipment.ratedSpeedRpm?.toString() ?? '',
          ratedVoltageV: equipment.ratedVoltageV?.toString() ?? '',
          ratedCurrentA: equipment.ratedCurrentA?.toString() ?? '',
          status: equipment.status,
          tags: (equipment.tags || []).join(', '),
          remark: equipment.remark || ''
        }
        version = equipment.version
        healthStatus = equipment.healthStatus
      } catch (err) {
        loadError = err
      } finally {
        loading = false
      }
    } else {
      loading = false
    }
  })

  function validate(): boolean {
    const errors: Record<string, string> = {}
    if (!form.code.trim()) errors.code = '设备编号必填'
    else if (!/^[A-Z0-9][A-Z0-9-]{2,63}$/.test(form.code.trim())) {
      errors.code = '编号需为 3–64 位大写字母、数字或连字符，且以字母/数字开头'
    }
    if (!form.name.trim()) errors.name = '设备名称必填'
    if (!form.orgId) errors.orgId = '所属组织必填'
    for (const key of ['ratedPowerKw', 'ratedSpeedRpm', 'ratedVoltageV', 'ratedCurrentA'] as const) {
      const raw = form[key]
      if (raw !== '' && (!Number.isFinite(Number(raw)) || Number(raw) < 0)) {
        errors[key] = '必须为不小于 0 的数字'
      }
    }
    if (form.ratedSpeedRpm !== '' && (!Number.isInteger(Number(form.ratedSpeedRpm)) || Number(form.ratedSpeedRpm) < 0)) {
      errors.ratedSpeedRpm = '额定转速必须为非负整数'
    }
    const tags = form.tags
      .split(/[,，]/)
      .map((tag) => tag.trim())
      .filter(Boolean)
    if (tags.length > 20) errors.tags = '标签最多 20 个'
    else if (tags.some((tag) => tag.length > 32)) errors.tags = '每个标签最多 32 个字符'
    fieldErrors = errors
    return Object.keys(errors).length === 0
  }

  function numeric(value: string): number | undefined {
    if (value === '') return undefined
    const parsed = Number(value)
    return Number.isFinite(parsed) ? parsed : undefined
  }

  function optional(value: string): string | undefined {
    return value.trim() ? value.trim() : undefined
  }

  async function submit(event: SubmitEvent): Promise<void> {
    event.preventDefault()
    saveError = null
    if (!validate()) return
    saving = true
    const tags = form.tags
      .split(/[,，]/)
      .map((tag) => tag.trim())
      .filter(Boolean)
    try {
      if (editing) {
        const updated = await updateEquipment(id, {
          version,
          name: form.name.trim(),
          type: form.type,
          // 编辑时显式提交空串以支持清空可选文本字段（后端 *string 语义）。
          model: form.model.trim(),
          manufacturer: form.manufacturer.trim(),
          commissionDate: form.commissionDate,
          location: form.location.trim(),
          line: form.line.trim(),
          ratedPowerKw: numeric(form.ratedPowerKw),
          ratedSpeedRpm: numeric(form.ratedSpeedRpm),
          ratedVoltageV: numeric(form.ratedVoltageV),
          ratedCurrentA: numeric(form.ratedCurrentA),
          status: form.status,
          tags,
          remark: form.remark.trim()
        })
        notify('success', `设备 ${updated.code} 已更新（version ${updated.version}）`)
        navigate(`/equipments/${updated.id}`, { replace: true })
      } else {
        const created = await createEquipment({
          orgId: form.orgId,
          code: form.code.trim().toUpperCase(),
          name: form.name.trim(),
          type: form.type,
          model: optional(form.model),
          manufacturer: optional(form.manufacturer),
          commissionDate: optional(form.commissionDate),
          location: optional(form.location),
          line: optional(form.line),
          ratedPowerKw: numeric(form.ratedPowerKw),
          ratedSpeedRpm: numeric(form.ratedSpeedRpm),
          ratedVoltageV: numeric(form.ratedVoltageV),
          ratedCurrentA: numeric(form.ratedCurrentA),
          status: form.status,
          tags,
          remark: optional(form.remark)
        })
        notify('success', `设备 ${created.code} 已创建`)
        navigate(`/equipments/${created.id}`, { replace: true })
      }
    } catch (err) {
      saveError = err
      if (isApiError(err) && err.field) fieldErrors = { ...fieldErrors, [err.field]: err.message }
    } finally {
      saving = false
    }
  }
</script>

<PageHeader
  title={editing ? `编辑设备 ${form.code || ''}` : '新增设备'}
  subtitle={editing
    ? '设备编号创建后禁止修改；健康状态由健康度服务写入，本表单不提交该字段。保存使用 version 乐观锁。'
    : '设备编号全局唯一（含软删记录），创建后不可修改；健康状态默认 HEALTHY 且只读。'}
  eyebrow="P0-A / 设备台账"
>
  <button type="button" class="btn btn-sm" onclick={() => navigate(editing ? `/equipments/${id}` : '/equipments')}>返回</button>
</PageHeader>

{#if loading}
  <LoadingState label="正在加载设备…" rows={6} />
{:else if loadError}
  <div class="card"><ErrorState error={loadError} title="设备加载失败" onretry={() => location.reload()} /></div>
{:else}
  {#if saveError}
    <div class="error-banner" role="alert" style="margin-bottom:14px" data-testid="equipment-save-error">
      <span aria-hidden="true">!</span>
      <div>
        {isApiError(saveError) ? saveError.message : '保存失败'}
        {#if isApiError(saveError) && saveError.code === 'VERSION_CONFLICT'}
          <div style="margin-top:4px">记录已被其他用户修改，请返回详情刷新后重试。</div>
        {/if}
        {#if isApiError(saveError) && saveError.requestId}
          <span class="request-id">requestId: {saveError.requestId}</span>
        {/if}
      </div>
    </div>
  {/if}

  <form onsubmit={submit} novalidate>
    <section class="form-section">
      <header class="form-section-head">
        <div class="form-section-title">① 基本字段</div>
        <span class="card-subtle">编号唯一且禁改</span>
      </header>
      <div class="form-section-body">
        <div class="form-grid">
          <div class="field">
            <label for="code">设备编号 <span class="required">*</span></label>
            <input
              id="code"
              class="input"
              bind:value={form.code}
              disabled={editing}
              placeholder="PUMP-2026-0001"
              data-testid="equipment-code"
            />
            {#if editing}<span class="field-hint">创建后编号不可修改（CODE_IMMUTABLE）。</span>{/if}
            {#if fieldErrors.code}<span class="form-error">{fieldErrors.code}</span>{/if}
          </div>
          <div class="field">
            <label for="name">设备名称 <span class="required">*</span></label>
            <input id="name" class="input" bind:value={form.name} maxlength="128" data-testid="equipment-name" />
            {#if fieldErrors.name}<span class="form-error">{fieldErrors.name}</span>{/if}
          </div>
          <div class="field">
            <label for="type">设备类型 <span class="required">*</span></label>
            <select id="type" class="select" bind:value={form.type}>
              {#each typeOptions as option}
                <option value={option}>{equipmentTypeLabels[option]}</option>
              {/each}
            </select>
          </div>
          <div class="field">
            <label for="model">型号</label>
            <input id="model" class="input" bind:value={form.model} maxlength="64" />
          </div>
          <div class="field">
            <label for="manufacturer">制造商</label>
            <input id="manufacturer" class="input" bind:value={form.manufacturer} maxlength="128" />
          </div>
          <div class="field">
            <label for="commissionDate">投运日期</label>
            <input id="commissionDate" class="input" type="date" bind:value={form.commissionDate} />
          </div>
        </div>
      </div>
    </section>

    <section class="form-section">
      <header class="form-section-head">
        <div class="form-section-title">② 归属字段</div>
        <span class="card-subtle">服务端再次校验组织闭包</span>
      </header>
      <div class="form-section-body">
        <div class="form-grid">
          <div class="field">
            <label for="orgId">所属组织 <span class="required">*</span></label>
            {#if orgs.length}
              <select id="orgId" class="select" bind:value={form.orgId} disabled={editing}>
                <option value="">请选择组织</option>
                {#each orgs as org (org.id)}
                  <option value={org.id}>{'　'.repeat(org.depth)}{org.name}（{org.id}）</option>
                {/each}
              </select>
            {:else}
              <input id="orgId" class="input" bind:value={form.orgId} placeholder="组织 ID，例如 1" disabled={editing} />
            {/if}
            {#if editing}<span class="field-hint">编辑接口不接受 orgId 变更；如需迁移组织请走管理员流程。</span>{/if}
            {#if fieldErrors.orgId}<span class="form-error">{fieldErrors.orgId}</span>{/if}
          </div>
          <div class="field">
            <label for="location">安装位置</label>
            <input id="location" class="input" bind:value={form.location} maxlength="255" />
          </div>
          <div class="field">
            <label for="line">产线 / 工艺线</label>
            <input id="line" class="input" bind:value={form.line} maxlength="128" />
          </div>
        </div>
      </div>
    </section>

    <section class="form-section">
      <header class="form-section-head">
        <div class="form-section-title">③ 运行字段</div>
        <span class="card-subtle">额定参数仅用于展示与诊断配置</span>
      </header>
      <div class="form-section-body">
        <div class="form-grid">
          <div class="field">
            <label for="ratedPowerKw">额定功率（kW）</label>
            <input id="ratedPowerKw" class="input" type="number" min="0" step="any" bind:value={form.ratedPowerKw} />
            {#if fieldErrors.ratedPowerKw}<span class="form-error">{fieldErrors.ratedPowerKw}</span>{/if}
          </div>
          <div class="field">
            <label for="ratedSpeedRpm">额定转速（rpm）</label>
            <input id="ratedSpeedRpm" class="input" type="number" min="0" step="1" bind:value={form.ratedSpeedRpm} />
            {#if fieldErrors.ratedSpeedRpm}<span class="form-error">{fieldErrors.ratedSpeedRpm}</span>{/if}
          </div>
          <div class="field">
            <label for="ratedVoltageV">额定电压（V）</label>
            <input id="ratedVoltageV" class="input" type="number" min="0" step="any" bind:value={form.ratedVoltageV} />
            {#if fieldErrors.ratedVoltageV}<span class="form-error">{fieldErrors.ratedVoltageV}</span>{/if}
          </div>
          <div class="field">
            <label for="ratedCurrentA">额定电流（A）</label>
            <input id="ratedCurrentA" class="input" type="number" min="0" step="any" bind:value={form.ratedCurrentA} />
            {#if fieldErrors.ratedCurrentA}<span class="form-error">{fieldErrors.ratedCurrentA}</span>{/if}
          </div>
        </div>
      </div>
    </section>

    <section class="form-section">
      <header class="form-section-head">
        <div class="form-section-title">④ 管理字段</div>
        <span class="card-subtle">healthStatus 只读，不随表单提交</span>
      </header>
      <div class="form-section-body">
        <div class="form-grid">
          <div class="field">
            <label for="status">运行状态</label>
            <select id="status" class="select" bind:value={form.status}>
              {#each statuses as option}
                <option value={option}>{equipmentStatusLabels[option]}</option>
              {/each}
            </select>
          </div>
          <div class="field">
            <label for="healthStatus">健康状态（只读）</label>
            <input id="healthStatus" class="input" value={healthStatusLabels[healthStatus as keyof typeof healthStatusLabels] || healthStatus} disabled />
            <span class="field-hint">healthStatus 由 P1 健康度服务写入；请求体出现即返回 400 READ_ONLY_FIELD。</span>
          </div>
          <div class="field span-2">
            <label for="tags">标签</label>
            <input id="tags" class="input" bind:value={form.tags} placeholder="以逗号分隔，例如 关键机组, 高温" />
            {#if fieldErrors.tags}<span class="form-error">{fieldErrors.tags}</span>{/if}
          </div>
          <div class="field span-2">
            <label for="remark">备注</label>
            <textarea id="remark" class="textarea" bind:value={form.remark} maxlength="512"></textarea>
          </div>
        </div>
      </div>
    </section>

    <div style="display:flex;justify-content:flex-end;gap:8px;margin-top:4px">
      <button type="button" class="btn" onclick={() => navigate(editing ? `/equipments/${id}` : '/equipments')}>取消</button>
      <button type="submit" class="btn btn-primary" disabled={saving} data-testid="equipment-save">
        {#if saving}<span class="spinner" aria-hidden="true"></span>{/if}
        {saving ? '保存中…' : editing ? '保存修改' : '创建设备'}
      </button>
    </div>
  </form>
{/if}
