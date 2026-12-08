<script lang="ts">
  import { onMount } from 'svelte'
  import { isApiError } from '../api/client'
  import { listEquipments } from '../api/equipments'
  import {
    closeFault,
    createDiagnosis,
    createFault,
    generateAdvice,
    getFault,
    listAdvices,
    listFaults,
    updateFault
  } from '../api/p1'
  import type {
    Advice,
    ConfidenceLabel,
    DiagnosisDetail,
    Equipment,
    FaultEvent,
    FaultSource,
    FaultStatus,
    Page,
    Severity
  } from '../api/types'
  import AdviceCard from '../components/AdviceCard.svelte'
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
  import { mechanismModeLabels } from '../utils/labels'
  import {
    aiStatusClass,
    aiStatusLabels,
    confidenceClass,
    confidenceLabelLabels,
    faultSourceLabels,
    faultStatusClass,
    faultStatusLabels,
    severityClass,
    severityDisplayLabel,
    severityLabels
  } from '../utils/p1'

  let { id = '' }: { id?: string } = $props()

  const statuses: FaultStatus[] = ['RECORDED', 'OBSERVING', 'CONFIRMED', 'HANDLING', 'CLOSED', 'IGNORED']
  const sources: FaultSource[] = ['ALARM', 'MECHANISM', 'MANUAL']
  const labels: ConfidenceLabel[] = ['CONFIRMED', 'SUSPECTED', 'RECORDED']
  const severities: Severity[] = ['CRITICAL', 'MAJOR', 'MINOR', 'INFO']

  let data = $state<Page<FaultEvent> | null>(null)
  let loading = $state(true)
  let error = $state<unknown>(null)
  let actionError = $state<unknown>(null)
  let seq = 0

  let equipmentId = $state('')
  let status = $state<FaultStatus | ''>('')
  let from = $state('')
  let to = $state('')
  let source = $state<FaultSource | ''>('')
  let confidenceLabel = $state<ConfidenceLabel | ''>('')
  let page = $state(1)
  let size = $state(20)

  let equipmentOptions = $state<Equipment[]>([])
  const equipmentById = $derived(new Map(equipmentOptions.map((item) => [item.id, item])))
  let createOpen = $state(false)
  let createBusy = $state(false)
  let createError = $state<unknown>(null)
  let form = $state({
    equipmentId: '',
    faultCode: '',
    faultName: '',
    severity: 'MINOR' as Severity,
    description: '',
    evidence: ''
  })

  let detailOpen = $state(false)
  let selected = $state<FaultEvent | null>(null)
  let detailLoading = $state(false)
  let detailError = $state<unknown>(null)
  let transitionBusy = $state(false)
  let transitionError = $state<unknown>(null)
  let closeNote = $state('')
  let note = $state('')

  let diagnosis = $state<DiagnosisDetail | null>(null)
  let advice = $state<Advice | null>(null)
  let aiBusy = $state(false)
  let aiError = $state<unknown>(null)

  async function load(silent = false): Promise<void> {
    const current = ++seq
    if (!silent) loading = true
    error = null
    try {
      const result = await listFaults({
        equipmentId,
        status,
        source,
        confidenceLabel,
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
      const result = await listEquipments({ page: 1, size: 200 })
      equipmentOptions = result.items
    } catch {
      equipmentOptions = []
    }
  }

  onMount(() => {
    void load()
    void loadEquipments()
    if (id) void openById(id)
  })

  async function openById(faultId: string): Promise<void> {
    detailOpen = true
    detailLoading = true
    detailError = null
    selected = null
    try {
      const fault = await getFault(faultId)
      selected = fault
      await loadAdviceFor(fault)
    } catch (err) {
      detailError = err
    } finally {
      detailLoading = false
    }
  }

  async function openDetail(fault: FaultEvent): Promise<void> {
    selected = fault
    detailOpen = true
    detailLoading = true
    detailError = null
    diagnosis = null
    advice = null
    aiError = null
    closeNote = ''
    note = ''
    try {
      selected = await getFault(fault.id)
      await loadAdviceFor(selected)
    } catch (err) {
      detailError = err
    } finally {
      detailLoading = false
    }
  }

  async function loadAdviceFor(fault: FaultEvent): Promise<void> {
    if (!can('ai:diagnose')) return
    try {
      const result = await listAdvices({ faultId: fault.id, page: 1, size: 1 })
      advice = result.items[0] || null
    } catch {
      advice = null
    }
  }

  function closeDetail(): void {
    detailOpen = false
    selected = null
    diagnosis = null
    advice = null
    aiError = null
    if (id) navigate('/faults', { replace: true })
  }

  function search(event: SubmitEvent): void {
    event.preventDefault()
    page = 1
    void load()
  }

  function reset(): void {
    equipmentId = ''
    status = ''
    source = ''
    confidenceLabel = ''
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
      faultCode: '',
      faultName: '',
      severity: 'MINOR',
      description: '',
      evidence: ''
    }
  }

  async function submitCreate(event: SubmitEvent): Promise<void> {
    event.preventDefault()
    if (!form.equipmentId || !form.faultCode.trim()) {
      createError = new Error('设备与故障编码必填')
      return
    }
    createBusy = true
    createError = null
    try {
      const created = await createFault({
        equipmentId: form.equipmentId,
        faultCode: form.faultCode.trim(),
        faultName: form.faultName.trim() || undefined,
        severity: form.severity,
        description: form.description.trim() || undefined,
        evidence: form.evidence
          .split('\n')
          .map((item) => item.trim())
          .filter(Boolean)
      })
      createOpen = false
      notify('success', `故障 ${created.faultNo} 已上报，状态 ${faultStatusLabels[created.status]}`)
      await load(true)
      if (!id) await openDetail(created)
    } catch (err) {
      createError = err
    } finally {
      createBusy = false
    }
  }

  async function applyStatus(next: 'CONFIRMED' | 'HANDLING' | 'IGNORED'): Promise<void> {
    if (!selected || selected.version === undefined) return
    transitionBusy = true
    transitionError = null
    try {
      selected = await updateFault(selected.id, {
        version: selected.version,
        status: next,
        note: note.trim() || undefined,
        handlerId: undefined
      })
      note = ''
      notify('success', `故障状态已更新为 ${faultStatusLabels[selected.status]}`)
      await load(true)
    } catch (err) {
      transitionError = err
    } finally {
      transitionBusy = false
    }
  }

  async function submitClose(): Promise<void> {
    if (!selected || selected.version === undefined) return
    transitionBusy = true
    transitionError = null
    try {
      selected = await closeFault(selected.id, {
        version: selected.version,
        closeNote: closeNote.trim() || undefined
      })
      closeNote = ''
      notify('success', `故障 ${selected.faultNo} 已关闭，健康分回补由服务端幂等处理`)
      await load(true)
    } catch (err) {
      transitionError = err
    } finally {
      transitionBusy = false
    }
  }

  async function runDiagnosis(): Promise<void> {
    if (!selected) return
    aiBusy = true
    aiError = null
    diagnosis = null
    advice = null
    try {
      const result = await createDiagnosis({
        equipmentId: selected.equipmentId,
        alarmId: selected.alarmId || undefined,
        includeAdvice: false
      })
      diagnosis = result
      if (result.status === 'NO_MECHANISM' || !result.mechanism?.diagnosisEligible) {
        aiError = new Error('无明确机理结论：未调用大模型，请先补齐工况/转速并重新诊断')
        return
      }
      const generated = await generateAdvice({
        faultId: selected.id,
        diagnosisId: result.diagnosisId
      })
      advice = generated
      notify(
        generated.status === 'OK' ? 'success' : 'warning',
        `建议生成结果：${aiStatusLabels[generated.status] || generated.status}`
      )
    } catch (err) {
      aiError = err
    } finally {
      aiBusy = false
    }
  }

  function openWorkOrder(): void {
    if (!selected) return
    navigate(`/workorders?faultId=${selected.id}&equipmentId=${selected.equipmentId}`)
  }
</script>

<PageHeader
  title="故障清单"
  subtitle="故障确认、处理与关闭闭环。"
  eyebrow="业务闭环"
>
  <button type="button" class="btn btn-sm" onclick={() => load()} disabled={loading}>刷新</button>
  {#if can('fault:write')}
    <button type="button" class="btn btn-sm btn-primary" onclick={openCreate} data-testid="create-fault">人工上报故障</button>
  {/if}
</PageHeader>

{#if actionError}
  <div class="error-banner" role="alert" style="margin-bottom:14px">
    {isApiError(actionError) ? actionError.message : '操作失败'}
    <button type="button" class="icon-btn" aria-label="关闭" onclick={() => (actionError = null)}>×</button>
  </div>
{/if}

<section class="card">
  <form class="filter-bar" onsubmit={search}>
    <div class="field" style="min-width:170px">
      <label for="fault-equipment">设备名称</label>
      <select id="fault-equipment" class="select" bind:value={equipmentId} onchange={() => { page = 1; load() }}>
        <option value="">全部设备</option>
        {#each equipmentOptions as equipment (equipment.id)}
          <option value={equipment.id}>{equipment.name}</option>
        {/each}
      </select>
    </div>
    <div class="field" style="min-width:130px">
      <label for="fault-reporter">上报人</label>
      <input id="fault-reporter" class="input" placeholder="暂不支持" disabled title="上报人筛选接口暂未开放" />
    </div>
    <div class="field" style="min-width:160px">
      <label for="fault-from">上报开始</label>
      <input id="fault-from" class="input" type="datetime-local" bind:value={from} />
    </div>
    <div class="field" style="min-width:160px">
      <label for="fault-to">上报结束</label>
      <input id="fault-to" class="input" type="datetime-local" bind:value={to} />
    </div>
    <div class="field" style="min-width:120px">
      <label for="fault-status">状态</label>
      <select id="fault-status" class="select" bind:value={status}>
        <option value="">全部</option>
        {#each statuses as item (item)}<option value={item}>{faultStatusLabels[item]}</option>{/each}
      </select>
    </div>
    <div class="field" style="min-width:120px">
      <label for="fault-source">来源</label>
      <select id="fault-source" class="select" bind:value={source}>
        <option value="">全部</option>
        {#each sources as item (item)}<option value={item}>{faultSourceLabels[item]}</option>{/each}
      </select>
    </div>
    <div class="field" style="min-width:120px">
      <label for="fault-confidence">置信度</label>
      <select id="fault-confidence" class="select" bind:value={confidenceLabel}>
        <option value="">全部</option>
        {#each labels as item (item)}<option value={item}>{confidenceLabelLabels[item]}</option>{/each}
      </select>
    </div>
    <div class="field" style="min-width:80px">
      <label for="fault-size">每页</label>
      <select id="fault-size" class="select" bind:value={size} onchange={() => { page = 1; load() }}>
        <option value={10}>10</option><option value={20}>20</option><option value={50}>50</option><option value={100}>100</option>
      </select>
    </div>
    <button type="submit" class="btn btn-sm btn-primary">查询</button>
    <button type="button" class="btn btn-sm btn-ghost" onclick={reset}>重置</button>
  </form>

  {#if loading && !data}
    <LoadingState label="正在加载故障清单…" rows={5} />
  {:else if error && !data}
    <ErrorState {error} title="故障清单加载失败" onretry={() => load()} />
  {:else if data && data.items.length === 0}
    <EmptyState
      icon="⚑"
      title="当前条件下没有故障"
      description="严重告警可一键转故障；置信度 ≥0.75 自动确认故障，0.60～0.75 进入观察中。"
    />
  {:else if data}
    <div class="table-wrap">
      <table class="data-table" data-testid="fault-table">
        <thead>
          <tr>
            <th>上报人</th>
            <th>设备分类</th>
            <th>设备名称</th>
            <th>故障类型</th>
            <th>故障描述</th>
            <th>故障来源</th>
            <th>故障等级</th>
            <th>上报时间</th>
            <th style="width:120px">操作</th>
          </tr>
        </thead>
        <tbody>
          {#each data.items as fault (fault.id)}
            <tr data-testid="fault-row">
              <td class="cell-muted">—</td>
              <td>{equipmentById.get(fault.equipmentId)?.type ? equipmentTypeLabels[equipmentById.get(fault.equipmentId)?.type || 'OTHER'] : '—'}</td>
              <td>
                <div class="cell-strong">{equipmentById.get(fault.equipmentId)?.name || fault.equipmentCode || `设备 #${fault.equipmentId}`}</div>
                <div class="cell-muted">{fault.faultNo} · {fault.equipmentCode || ''}</div>
              </td>
              <td>
                <div>{fault.faultName || fault.faultCode}</div>
                <div class="cell-mono cell-muted">{fault.faultCode}</div>
              </td>
              <td class="cell-muted">{fault.description || '—'}</td>
              <td>{faultSourceLabels[fault.source] || '人工上报'}</td>
              <td>
                <div class="cell-actions" style="gap:4px">
                  <span class="badge {severityClass(fault.severity)}">{severityDisplayLabel(fault.severity)}</span>
                  <span class="badge {faultStatusClass(fault.status)}">{faultStatusLabels[fault.status]}</span>
                </div>
                <div class="cell-muted">{confidenceLabelLabels[fault.confidenceLabel] || '已记录'}{#if fault.confidence !== undefined} {Math.round(Number(fault.confidence) * 100)}%{/if}</div>
              </td>
              <td class="cell-muted">
                <div>{formatDateTime(fault.occurredAt)}</div>
                <div>{formatDateTime(fault.closedAt)}</div>
              </td>
              <td>
                <div class="cell-actions">
                  <button type="button" class="btn-link" onclick={() => openDetail(fault)} data-testid="fault-detail">查看</button>
                  {#if can('ai:diagnose')}
                    <button type="button" class="btn-link" onclick={() => openDetail(fault)} data-testid="fault-ai-entry">AI</button>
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

<Modal open={createOpen} title="人工上报故障" size="wide" onclose={() => (createOpen = false)}>
  <form class="form-grid" onsubmit={submitCreate}>
    <div class="field">
      <label for="new-fault-equipment">设备 <span class="required">*</span></label>
      <select id="new-fault-equipment" class="select" bind:value={form.equipmentId}>
        <option value="">请选择设备</option>
        {#each equipmentOptions as equipment (equipment.id)}
          <option value={equipment.id}>{equipment.code} · {equipment.name}</option>
        {/each}
      </select>
    </div>
    <div class="field">
      <label for="new-fault-code">故障编码 <span class="required">*</span></label>
      <input id="new-fault-code" class="input" bind:value={form.faultCode} placeholder="例如 BEARING_OVERHEAT" maxlength="64" />
    </div>
    <div class="field">
      <label for="new-fault-name">故障名称</label>
      <input id="new-fault-name" class="input" bind:value={form.faultName} maxlength="128" />
    </div>
    <div class="field">
      <label for="new-fault-severity">等级</label>
      <select id="new-fault-severity" class="select" bind:value={form.severity}>
        {#each severities as item (item)}<option value={item}>{severityLabels[item]}</option>{/each}
      </select>
    </div>
    <div class="field span-2">
      <label for="new-fault-desc">描述</label>
      <textarea id="new-fault-desc" class="textarea" bind:value={form.description} maxlength="1024"></textarea>
    </div>
    <div class="field span-2">
      <label for="new-fault-evidence">证据（每行一条）</label>
      <textarea id="new-fault-evidence" class="textarea" bind:value={form.evidence} placeholder="振动 9.2 mm/s&#10;轴承温度 86 ℃"></textarea>
    </div>
    {#if createError}
      <div class="form-error span-2" role="alert">
        {isApiError(createError) ? createError.message : '上报失败'}
      </div>
    {/if}
    <div class="cell-actions span-2" style="justify-content:flex-end">
      <button type="button" class="btn btn-sm" onclick={() => (createOpen = false)} disabled={createBusy}>取消</button>
      <button type="submit" class="btn btn-sm btn-primary" disabled={createBusy} data-testid="fault-submit">
        {createBusy ? '提交中…' : '上报'}
      </button>
    </div>
  </form>
</Modal>

<Modal open={detailOpen} title={selected ? `故障 ${selected.faultNo}` : '故障详情'} size="wide" onclose={closeDetail}>
  {#if detailLoading}
    <LoadingState label="正在加载故障详情与建议…" rows={4} />
  {:else if detailError}
    <ErrorState error={detailError} title="故障详情加载失败" onretry={() => selected && openDetail(selected)} />
  {:else if selected}
    <div class="kv-grid" data-testid="fault-detail-panel">
      <div class="kv"><div class="kv-label">状态</div><div class="kv-value"><span class="badge {faultStatusClass(selected.status)}">{faultStatusLabels[selected.status]}</span></div></div>
      <div class="kv"><div class="kv-label">来源</div><div class="kv-value">{faultSourceLabels[selected.source]} · {selected.sourceId || '—'}</div></div>
      <div class="kv"><div class="kv-label">设备</div><div class="kv-value">#{selected.equipmentId}</div></div>
      <div class="kv"><div class="kv-label">故障编码 / 名称</div><div class="kv-value">{selected.faultCode} / {selected.faultName || '—'}</div></div>
      <div class="kv"><div class="kv-label">置信度</div><div class="kv-value">{selected.confidence !== undefined ? Number(selected.confidence).toFixed(2) : '—'}（{confidenceLabelLabels[selected.confidenceLabel]}）</div></div>
      <div class="kv"><div class="kv-label">等级</div><div class="kv-value">{severityDisplayLabel(selected.severity)}</div></div>
      <div class="kv"><div class="kv-label">机理来源</div><div class="kv-value">{mechanismModeLabels[selected.mechanismMode || ''] || '规则推理'}</div></div>
      <div class="kv"><div class="kv-label">发生时间</div><div class="kv-value">{formatDateTime(selected.occurredAt)}</div></div>
      <div class="kv"><div class="kv-label">关闭时间</div><div class="kv-value">{formatDateTime(selected.closedAt)}</div></div>
      <div class="kv span-2"><div class="kv-label">描述</div><div class="kv-value">{selected.description || '—'}</div></div>
      <div class="kv span-2">
        <div class="kv-label">证据</div>
        <div class="kv-value">
          {#if selected.evidence?.length}
            <ul style="margin:0;padding-left:18px">{#each selected.evidence as item}<li>{item}</li>{/each}</ul>
          {:else}—{/if}
        </div>
      </div>
    </div>

    {#if selected.status !== 'CLOSED' && selected.status !== 'IGNORED' && can('fault:write')}
      <div class="form-section" style="margin-top:14px">
        <div class="form-section-head"><span class="form-section-title">状态处理</span></div>
        <div class="form-section-body">
          <div class="field">
            <label for="fault-note">处理说明</label>
            <input id="fault-note" class="input" bind:value={note} maxlength="512" placeholder="可选：处理人/处理动作" />
          </div>
          <div class="cell-actions" style="margin-top:8px">
            {#if ['RECORDED', 'OBSERVING'].includes(selected.status)}
              <button type="button" class="btn btn-sm btn-primary" onclick={() => applyStatus('CONFIRMED')} disabled={transitionBusy} data-testid="fault-confirm">确认故障</button>
            {/if}
            {#if selected.status === 'CONFIRMED'}
              <button type="button" class="btn btn-sm" onclick={() => applyStatus('HANDLING')} disabled={transitionBusy} data-testid="fault-handle">转处理中</button>
            {/if}
            <button type="button" class="btn btn-sm btn-ghost" onclick={() => applyStatus('IGNORED')} disabled={transitionBusy} data-testid="fault-ignore">忽略</button>
          </div>
        </div>
      </div>
      {#if selected.status === 'CONFIRMED'}
        <div class="field-hint" style="margin-top:8px">关闭故障前需先「转处理中」，状态机只允许「处理中 → 已关闭」。</div>
      {/if}
    {/if}

    {#if selected.status === 'HANDLING'}
      {#if can('fault:write')}
        <div class="form-section" style="margin-top:14px">
          <div class="form-section-head"><span class="form-section-title">关闭故障（幂等回补健康分）</span></div>
          <div class="form-section-body">
            <div class="field">
              <label for="fault-close-note">关闭说明</label>
              <textarea id="fault-close-note" class="textarea" bind:value={closeNote} maxlength="512" placeholder="例如：更换轴承并复测振动合格"></textarea>
            </div>
            <button type="button" class="btn btn-sm btn-primary" onclick={submitClose} disabled={transitionBusy} data-testid="fault-close">
              {transitionBusy ? '提交中…' : '关闭故障'}
            </button>
          </div>
        </div>
      {/if}
    {/if}

    {#if transitionError}
      <div class="form-error" role="alert" style="margin-top:10px">
        {isApiError(transitionError) ? transitionError.message : '状态更新失败'}
      </div>
    {/if}

    <section class="card" style="margin-top:14px" data-testid="diagnosis-panel">
      <header class="card-header">
        <div>
          <div class="card-title">AI 诊断与建议</div>
          <div class="card-subtle">先机理 adapter，再决定是否调用大模型；无机理结论不调用 LLM，失败自动降级。</div>
        </div>
        {#if can('ai:diagnose')}
          <button type="button" class="btn btn-sm btn-primary" onclick={runDiagnosis} disabled={aiBusy} data-testid="fault-diagnose">
            {aiBusy ? '生成中…' : '生成诊断/建议'}
          </button>
        {/if}
      </header>
      <div class="card-pad">
        {#if !can('ai:diagnose')}
          <div class="field-hint">当前角色没有 ai:diagnose 权限（VIEWER 只能查看，不渲染生成按钮）。</div>
        {:else if aiError}
          <div class="error-banner" role="alert" data-testid="diagnosis-error">
            <span aria-hidden="true">!</span>
            <div>
              {isApiError(aiError) ? aiError.message : aiError instanceof Error ? aiError.message : '诊断失败'}
            </div>
          </div>
        {/if}

        {#if diagnosis}
          <div class="kv-grid" style="margin-top:10px">
            <div class="kv"><div class="kv-label">诊断状态</div><div class="kv-value"><span class="badge {aiStatusClass(diagnosis.status)}">{aiStatusLabels[diagnosis.status]}</span></div></div>
            <div class="kv"><div class="kv-label">机理来源</div><div class="kv-value">{mechanismModeLabels[diagnosis.mechanism.mode] || '规则推理'}</div></div>
            <div class="kv"><div class="kv-label">工况</div><div class="kv-value">{diagnosis.mechanism.condition || '—'}</div></div>
            <div class="kv"><div class="kv-label">置信度</div><div class="kv-value">{diagnosis.confidence !== undefined ? Number(diagnosis.confidence).toFixed(2) : '—'}（{confidenceLabelLabels[diagnosis.confidenceLabel]}）</div></div>
          </div>
          {#if diagnosis.mechanism.faults?.length}
            <div class="table-wrap" style="margin-top:10px">
              <table class="data-table">
                <thead><tr><th>候选</th><th>概率</th><th>置信度</th><th>等级</th><th>证据</th></tr></thead>
                <tbody>
                  {#each diagnosis.mechanism.faults as candidate (candidate.faultCode)}
                    <tr>
                      <td class="cell-strong">{candidate.faultCode}<div class="cell-muted">{candidate.name || ''}</div></td>
                      <td>{Number(candidate.probability).toFixed(2)}</td>
                      <td><span class="badge {confidenceClass(candidate.confidenceLabel)}">{confidenceLabelLabels[candidate.confidenceLabel]}</span></td>
                      <td>{severityDisplayLabel(candidate.severity)}</td>
                      <td class="cell-muted">{candidate.evidence?.join('；') || '—'}</td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {:else}
            <div class="warn-banner" style="margin-top:10px">机理无候选，未调用大模型，仅返回规则/通用内容。</div>
          {/if}
          {#if diagnosis.faultIds?.length}
            <div class="field-hint" style="margin-top:8px">已落库故障 ID：{diagnosis.faultIds.join(', ')}</div>
          {/if}
        {/if}

        {#if advice}
          <div style="margin-top:12px">
            <AdviceCard {advice} onupdated={(next) => (advice = next)} />
          </div>
        {:else if !aiBusy && !aiError && !diagnosis}
          <EmptyState icon="✦" title="尚未生成建议" description="点击「生成诊断/建议」；无机理结论时后端会拒绝调用 LLM。" />
        {/if}
      </div>
    </section>

    <div class="modal-foot" style="padding:14px 0 0;border-top:1px solid var(--line);margin-top:14px;justify-content:space-between">
      <div class="cell-muted">数据已被他人修改时，请刷新后重试；重复提交不会重复回补健康分。</div>
      <div class="cell-actions">
        {#if can('workorder:write') && selected.status !== 'CLOSED' && selected.status !== 'IGNORED'}
          <button type="button" class="btn btn-sm" onclick={openWorkOrder}>创建工单</button>
        {/if}
        <button type="button" class="btn btn-sm btn-ghost" onclick={closeDetail}>关闭</button>
      </div>
    </div>
  {:else}
    <EmptyState icon="◌" title="故障不存在" description="记录可能已被物理清理。" />
  {/if}
</Modal>
