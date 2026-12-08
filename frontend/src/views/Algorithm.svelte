<script lang="ts">
  import { onMount } from 'svelte'
  import { isApiError } from '../api/client'
  import { listEquipments } from '../api/equipments'
  import { getThresholds, listPoints, putThresholds } from '../api/points'
  import { listFaults } from '../api/p1'
  import type { Equipment, EquipmentType, FaultEvent, Point, Threshold, ThresholdSet } from '../api/types'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import ThresholdEditor from '../components/ThresholdEditor.svelte'
  import { navigate, queryParam } from '../router'
  import { can } from '../stores/auth'
  import { notify } from '../stores/notifications'
  import { equipmentTypeLabels, formatDateTime, thresholdDirectionLabels, thresholdLevelLabels, thresholdOpLabels } from '../utils/format'
  import { confidenceLabelLabels, faultStatusLabels, severityClass, severityDisplayLabel } from '../utils/p1'
  import { defaultThresholds, validateThresholdLevels, type ThresholdValidationError } from '../utils/thresholds'

  type TabKey = 'threshold' | 'health' | 'feedback'

  const TABS: Array<{ key: TabKey; label: string }> = [
    { key: 'threshold', label: '阈值管理' },
    { key: 'health', label: '健康评估' },
    { key: 'feedback', label: '故障反馈优化' }
  ]

  const HEALTH_WEIGHTS = [
    { source: '故障', detail: '关闭后回补', score: '-30' },
    { source: '隐患', detail: '关闭后回补', score: '-15' },
    { source: '告警 · 轻微', detail: '处理后回补', score: '-3' },
    { source: '告警 · 一般', detail: '处理后回补', score: '-10' },
    { source: '告警 · 严重', detail: '处理后回补', score: '-15' },
    { source: '告警 · 特别严重', detail: '处理后回补', score: '-20' }
  ]

  function readTab(): TabKey {
    const value = queryParam('tab')
    return value === 'health' || value === 'feedback' ? value : 'threshold'
  }

  let tab = $state<TabKey>(readTab())
  let equipments = $state<Equipment[]>([])
  let points = $state<Point[]>([])
  let pointId = $state('')
  let typeFilter = $state<EquipmentType | ''>('')
  let thresholdSet = $state<ThresholdSet | null>(null)
  let levels = $state<Threshold[]>([])
  let version = $state(1)
  let loading = $state(true)
  let error = $state<unknown>(null)
  let thresholdLoading = $state(false)
  let thresholdError = $state<unknown>(null)
  let saving = $state(false)
  let saveError = $state<unknown>(null)
  let clientError = $state<ThresholdValidationError | null>(null)
  let faults = $state<FaultEvent[]>([])
  let faultsLoading = $state(false)
  let faultsError = $state<unknown>(null)
  let faultsLoaded = $state(false)

  const equipmentTypes: EquipmentType[] = ['PUMP', 'MOTOR', 'COMPRESSOR', 'FAN', 'OTHER']

  const equipmentById = $derived(new Map(equipments.map((item) => [item.id, item])))
  const visiblePoints = $derived(
    points.filter((point) => {
      if (!typeFilter) return true
      return equipmentById.get(point.equipmentId)?.type === typeFilter
    })
  )
  const selectedPoint = $derived(points.find((point) => point.id === pointId) || null)
  const canWrite = $derived(can('threshold:write'))

  async function loadOptions(): Promise<void> {
    loading = true
    error = null
    try {
      const [equipmentPage, pointPage] = await Promise.all([
        listEquipments({ page: 1, size: 200 }),
        listPoints({ page: 1, size: 200 })
      ])
      equipments = equipmentPage.items || []
      points = pointPage.items || []
      if (!pointId && points.length > 0) await selectPoint(points[0].id)
    } catch (err) {
      error = err
    } finally {
      loading = false
    }
  }

  async function selectPoint(id: string): Promise<void> {
    pointId = id
    thresholdError = null
    saveError = null
    clientError = null
    if (!id) {
      thresholdSet = null
      levels = []
      return
    }
    thresholdLoading = true
    try {
      const set = await getThresholds(id)
      thresholdSet = set
      version = set.version || 1
      levels = set.levels.length ? set.levels.map((item) => ({ ...item, enabled: item.enabled !== false })) : defaultThresholds()
    } catch (err) {
      thresholdError = err
    } finally {
      thresholdLoading = false
    }
  }

  async function loadFaults(): Promise<void> {
    if (faultsLoaded) return
    faultsLoading = true
    faultsError = null
    try {
      const page = await listFaults({ page: 1, size: 10 })
      faults = page.items || []
      faultsLoaded = true
    } catch (err) {
      faultsError = err
    } finally {
      faultsLoading = false
    }
  }

  function setTab(next: TabKey): void {
    tab = next
    navigate(`/algorithms?tab=${next}`, { replace: true })
    if (next === 'feedback') void loadFaults()
  }

  function updateLevels(next: Threshold[]): void {
    levels = next
    clientError = validateThresholdLevels(next)
  }

  function lower(level: Threshold): string {
    if (level.direction === 'HIGH') return '—'
    return String(level.value)
  }

  function upper(level: Threshold): string {
    if (level.direction === 'LOW') return '—'
    return String(level.direction === 'BOTH' ? (level.valueHigh ?? '—') : level.value)
  }

  async function save(): Promise<void> {
    saveError = null
    clientError = validateThresholdLevels(levels)
    if (clientError) return
    if (!canWrite) {
      saveError = new Error('当前角色无保存权限')
      return
    }
    saving = true
    try {
      const updated = await putThresholds(pointId, { version, levels })
      thresholdSet = updated
      version = updated.version
      levels = updated.levels.length ? updated.levels.map((item) => ({ ...item, enabled: item.enabled !== false })) : levels
      clientError = null
      notify('success', '已生效，新数据按新阈值判定')
    } catch (err) {
      saveError = err
    } finally {
      saving = false
    }
  }

  onMount(() => {
    void loadOptions()
    if (tab === 'feedback') void loadFaults()
    const syncTab = (): void => {
      tab = readTab()
      if (tab === 'feedback') void loadFaults()
    }
    window.addEventListener('pdm:navigate', syncTab)
    window.addEventListener('popstate', syncTab)
    return () => {
      window.removeEventListener('pdm:navigate', syncTab)
      window.removeEventListener('popstate', syncTab)
    }
  })
</script>

<PageHeader
  title="算法管理"
  subtitle="阈值、健康评估与故障反馈统一维护。阈值保存后即时生效。"
  eyebrow="算法与规则"
/>

{#if !can('threshold:read')}
  <div class="card"><EmptyState icon="⚿" title="无权访问该页面" description="当前角色缺少算法管理的查看权限。" /></div>
{:else}
  <div class="tabs algorithm-tabs" role="tablist" aria-label="算法管理页签">
    {#each TABS as item (item.key)}
      <button
        type="button"
        class="tab"
        class:active={tab === item.key}
        role="tab"
        aria-selected={tab === item.key}
        onclick={() => setTab(item.key)}
      >
        {item.label}
      </button>
    {/each}
  </div>

  {#if tab === 'threshold'}
    {#if loading}
      <LoadingState label="正在加载设备与测点…" rows={4} />
    {:else if error}
      <div class="card"><ErrorState error={error} title="算法数据加载失败" onretry={loadOptions} /></div>
    {:else if points.length === 0}
      <div class="card">
        <EmptyState icon="⌁" title="暂无测点" description="先在设备管理中为设备配置传感器与测点，再设置四级阈值。">
          <button type="button" class="btn btn-sm" onclick={() => navigate('/equipments')}>前往设备台账</button>
        </EmptyState>
      </div>
    {:else}
      <section class="card" style="margin-bottom:14px">
        <form class="filter-bar" onsubmit={(event) => { event.preventDefault(); void selectPoint(visiblePoints[0]?.id || '') }}>
          <div class="field" style="min-width:160px">
            <label for="algo-type">设备分类</label>
            <select id="algo-type" class="select" bind:value={typeFilter}>
              <option value="">全部分类</option>
              {#each equipmentTypes as type (type)}
                <option value={type}>{equipmentTypeLabels[type]}</option>
              {/each}
            </select>
          </div>
          <div class="field" style="min-width:180px">
            <label for="algo-scheme">阈值方案</label>
            <select id="algo-scheme" class="select" value="default">
              <option value="default">默认工况</option>
              <option value="special" disabled>特殊工况（暂未开放）</option>
            </select>
          </div>
          <div class="field" style="min-width:260px">
            <label for="algo-point">测点</label>
            <select id="algo-point" class="select" value={pointId} onchange={(event) => selectPoint(event.currentTarget.value)}>
              {#each visiblePoints as point (point.id)}
                <option value={point.id}>
                  {point.pointCode} · {point.name}{equipmentById.get(point.equipmentId) ? ` · ${equipmentById.get(point.equipmentId)?.name}` : ''}
                </option>
              {/each}
            </select>
          </div>
          <button type="submit" class="btn btn-sm btn-primary" disabled={visiblePoints.length === 0}>查询</button>
        </form>
        <div class="card-pad" style="padding-top:0">
          <div class="field-hint">阈值为服务端统一判定口径；多套工况方案尚未开放，当前只维护默认方案。</div>
        </div>
      </section>

      {#if thresholdLoading}
        <LoadingState label="正在加载阈值…" rows={4} />
      {:else if thresholdError}
        <div class="card"><ErrorState error={thresholdError} title="阈值加载失败" onretry={() => selectPoint(pointId)} /></div>
      {:else if !selectedPoint}
        <div class="card"><EmptyState icon="⌁" title="请选择测点" description="选择设备分类与测点后查看并修改四级阈值。" /></div>
      {:else}
        <section class="card" style="margin-bottom:14px">
          <header class="card-header">
            <div>
              <div class="card-title">参数阈值</div>
              <div class="card-subtle">
                {selectedPoint.pointCode} · {selectedPoint.name}
                {#if selectedPoint.unit}（{selectedPoint.unit}）{/if}
              </div>
            </div>
            <span class="badge badge-gray">方向：{thresholdDirectionLabels[levels[0]?.direction || 'HIGH']}</span>
          </header>
          <div class="table-wrap">
            <table class="data-table" data-testid="algorithm-threshold-table">
              <thead>
                <tr>
                  <th>参数</th>
                  <th>级别</th>
                  <th>下限</th>
                  <th>上限</th>
                  <th>比较符</th>
                  <th>持续点数</th>
                  <th>状态</th>
                </tr>
              </thead>
              <tbody>
                {#each levels as level (level.level)}
                  <tr>
                    <td>{selectedPoint.name}<div class="cell-muted">{selectedPoint.paramCode}</div></td>
                    <td><span class="badge badge-blue">{thresholdLevelLabels[level.level]}</span></td>
                    <td>{lower(level)}</td>
                    <td>{upper(level)}</td>
                    <td>{thresholdOpLabels[level.op]}</td>
                    <td>{level.durationPoints}</td>
                    <td>{level.enabled === false ? '停用' : '启用'}</td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        </section>

        {#if saveError}
          <div class="error-banner" role="alert" style="margin-bottom:14px">
            <span aria-hidden="true">!</span>
            <div>{isApiError(saveError) ? saveError.display() : '保存失败，请重试'}</div>
          </div>
        {/if}
        {#if clientError}
          <div class="warn-banner" role="status" style="margin-bottom:14px">
            校验未通过：{clientError.message}
          </div>
        {/if}

        <section class="card">
          <header class="card-header">
            <div>
              <div class="card-title">四级阈值编辑</div>
              <div class="card-subtle">下限小于上限，级别间按方向递增；保存前本地校验，服务端二次校验。</div>
            </div>
            {#if canWrite}
              <button type="button" class="btn btn-sm btn-primary" onclick={save} disabled={saving} data-testid="algorithm-save">
                {#if saving}<span class="spinner" aria-hidden="true"></span>{/if}
                {saving ? '保存中…' : '保存并生效'}
              </button>
            {:else}
              <span class="badge badge-gray">只读</span>
            {/if}
          </header>
          <div class="card-pad">
            <ThresholdEditor
              {levels}
              onchange={updateLevels}
              errorField={clientError?.field || (isApiError(saveError) ? saveError.field : '')}
              readonly={!canWrite}
            />
            {#if thresholdSet?.updatedAt}
              <div class="field-hint" style="margin-top:10px">上次保存：{formatDateTime(thresholdSet.updatedAt)}</div>
            {/if}
          </div>
        </section>
      {/if}
    {/if}
  {:else if tab === 'health'}
    <section class="card" style="margin-bottom:14px">
      <header class="card-header">
        <div>
          <div class="card-title">健康扣分权重</div>
          <div class="card-subtle">与告警、故障、隐患事件联动；关闭或处理后自动回补。</div>
        </div>
        <button type="button" class="btn btn-sm" disabled title="由平台统一维护">保存配置</button>
      </header>
      <div class="table-wrap">
        <table class="data-table">
          <thead><tr><th>事件类型</th><th>说明</th><th>分值</th></tr></thead>
          <tbody>
            {#each HEALTH_WEIGHTS as item (item.source)}
              <tr><td>{item.source}</td><td class="cell-muted">{item.detail}</td><td><strong>{item.score}</strong></td></tr>
            {/each}
          </tbody>
        </table>
      </div>
      <div class="card-pad">
        <div class="field-hint">健康展示口径由平台统一维护，本页只读；在线修改权重尚未开放。</div>
      </div>
    </section>

    <section class="card">
      <header class="card-header"><div class="card-title">健康等级区间</div><span class="badge badge-gray">固定规则</span></header>
      <div class="card-pad">
        <div class="health-row"><span class="health-label">健康</span><span>90 – 100</span></div>
        <div class="health-row"><span class="health-label">亚健康</span><span>70 – 89</span></div>
        <div class="health-row"><span class="health-label">故障</span><span>60 – 69</span></div>
        <div class="health-row"><span class="health-label">严重故障</span><span>低于 60</span></div>
      </div>
    </section>
  {:else}
    <section class="card">
      <header class="card-header">
        <div>
          <div class="card-title">诊断结果标记</div>
          <div class="card-subtle">用于后续模型优化，标记结果仅记录，不改变历史诊断。</div>
        </div>
      </header>
      {#if faultsLoading}
        <div class="card-pad"><LoadingState label="正在加载诊断结果…" rows={4} /></div>
      {:else if faultsError}
        <div class="card-pad"><ErrorState error={faultsError} title="诊断结果加载失败" onretry={() => { faultsLoaded = false; loadFaults() }} /></div>
      {:else if faults.length === 0}
        <EmptyState icon="✦" title="暂无诊断结果" description="设备产生故障诊断后，可在此标记诊断是否正确。" />
      {:else}
        <div class="table-wrap">
          <table class="data-table" data-testid="algorithm-feedback-table">
            <thead><tr><th>故障编号</th><th>设备</th><th>故障类型</th><th>置信度</th><th>等级 / 状态</th><th>诊断时间</th><th>标记</th></tr></thead>
            <tbody>
              {#each faults as fault (fault.id)}
                <tr>
                  <td class="cell-mono">{fault.faultNo}</td>
                  <td>{fault.equipmentCode || fault.equipmentId}</td>
                  <td>{fault.faultName || fault.faultCode}</td>
                  <td>{fault.confidence != null ? `${Math.round(fault.confidence * 100)}%` : '—'} · {confidenceLabelLabels[fault.confidenceLabel] || '已记录'}</td>
                  <td>
                    <span class="badge {severityClass(fault.severity)}">{severityDisplayLabel(fault.severity)}</span>
                    <span class="badge badge-gray">{faultStatusLabels[fault.status] || '待处理'}</span>
                  </td>
                  <td class="cell-muted">{formatDateTime(fault.occurredAt)}</td>
                  <td>
                    <button type="button" class="btn btn-sm" disabled title="由平台统一维护">标记正确</button>
                    <button type="button" class="btn btn-sm" disabled title="由平台统一维护">标记错误</button>
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
        <div class="card-pad">
          <div class="field-hint">诊断反馈提交接口尚未开放，当前仅展示记录；标记操作待平台统一维护。</div>
        </div>
      {/if}
    </section>
  {/if}
{/if}
