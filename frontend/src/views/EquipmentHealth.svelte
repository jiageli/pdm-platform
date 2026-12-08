<script lang="ts">
  import { onMount } from 'svelte'
  import { isApiError } from '../api/client'
  import { listEquipments } from '../api/equipments'
  import { getHealthHistory, getHealthReport, getHealthSnapshot } from '../api/p1'
  import type { Equipment, HealthChange, HealthDeduction, HealthReport, HealthSnapshot, Page, Threshold } from '../api/types'
  import DeviceTree from '../components/DeviceTree.svelte'
  import EmptyState from '../components/EmptyState.svelte'
  import ErrorState from '../components/ErrorState.svelte'
  import LoadingState from '../components/LoadingState.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import Pagination from '../components/Pagination.svelte'
  import TrendChart from '../components/TrendChart.svelte'
  import { navigate } from '../router'
  import { can } from '../stores/auth'
  import { formatDateTime } from '../utils/format'
  import { healthStatusLabels } from '../utils/format'
  import { faultStatusLabels, severityClass, severityDisplayLabel } from '../utils/p1'

  let { id }: { id: string } = $props()

  let snapshot = $state<HealthSnapshot | null>(null)
  let report = $state<HealthReport | null>(null)
  let history = $state<Page<HealthChange> | null>(null)
  let loading = $state(true)
  let error = $state<unknown>(null)
  let historyError = $state<unknown>(null)
  let page = $state(1)
  let size = $state(20)
  let windowDays = $state(30)
  const eventCounts = $derived.by(() => {
    const counts = { FAULT: 0, HAZARD: 0, ALARM: 0, REPAIR: 0 } as Record<string, number>
    for (const item of report?.deductions || []) {
      const key = String(item.sourceType || '').toUpperCase()
      if (key in counts) counts[key] += 1
      if (item.restored) counts.REPAIR += 1
    }
    return counts
  })
  let equipmentOptions = $state<Equipment[]>([])

  const healthThresholds: Threshold[] = [
    { level: 'WARNING', direction: 'HIGH', op: 'GT', value: 90, durationPoints: 1, enabled: true },
    { level: 'ALARM', direction: 'HIGH', op: 'GT', value: 70, durationPoints: 1, enabled: true },
    { level: 'CRITICAL', direction: 'HIGH', op: 'GT', value: 60, durationPoints: 1, enabled: true }
  ]

  const healthSeries = $derived(
    (history?.items || []).length > 0
      ? [
          {
            name: '健康分',
            data: [...(history?.items || [])]
              .sort((a, b) => new Date(a.createdAt).getTime() - new Date(b.createdAt).getTime())
              .map((item) => ({ time: item.createdAt, value: item.scoreAfter }))
          }
        ]
      : []
  )

  const sourceTypeLabels: Record<HealthDeduction['sourceType'], string> = {
    ALARM: '告警',
    FAULT: '故障',
    HAZARD: '隐患'
  }
  const sourceTypeClass: Record<HealthDeduction['sourceType'], string> = {
    ALARM: 'badge-amber',
    FAULT: 'badge-red',
    HAZARD: 'badge-orange'
  }
  const kindLabels: Record<HealthDeduction['kind'], string> = {
    DEDUCT: '扣分',
    RESTORE: '回补'
  }

  // 扣分明细合计需与当前健康分对账一致。
  const deductionTotal = $derived(
    report?.deductionTotal ??
      (report?.deductions || []).reduce((sum, item) => sum + item.delta, 0)
  )
  const scoreReconciled = $derived(
    report?.scoreReconciled ??
      Math.max(0, Math.min(100, 100 + deductionTotal)) === (report?.score ?? snapshot?.score ?? 0)
  )

  const levelClass = $derived(
    snapshot?.level === 'HEALTHY'
      ? 'badge-green'
      : snapshot?.level === 'SUB_HEALTHY'
        ? 'badge-amber'
        : snapshot?.level === 'FAULT'
          ? 'badge-red'
          : 'badge-purple'
  )

  async function loadHistory(silent = false): Promise<void> {
    if (!silent) historyError = null
    try {
      history = await getHealthHistory(id, { page, size })
    } catch (err) {
      historyError = err
    }
  }

  async function load(): Promise<void> {
    loading = true
    error = null
    try {
      const [nextSnapshot, nextReport] = await Promise.all([
        getHealthSnapshot(id),
        getHealthReport(id, windowDays)
      ])
      snapshot = nextSnapshot
      report = nextReport
      await loadHistory()
    } catch (err) {
      error = err
    } finally {
      loading = false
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
  })

  function changePage(next: number): void {
    page = next
    void loadHistory()
  }
</script>

<PageHeader
  title="设备健康度"
  subtitle={`近 ${windowDays} 日健康分与扣分明细`}
  eyebrow="业务闭环"
>
  <button type="button" class="btn btn-sm" onclick={() => navigate(`/equipments/${id}`)}>返回设备</button>
  {#if can('archive:read')}
    <button type="button" class="btn btn-sm" onclick={() => navigate(`/equipments/${id}/archive`)}>运行档案</button>
  {/if}
  <button type="button" class="btn btn-sm" onclick={load} disabled={loading}>刷新</button>
</PageHeader>

<div class="health-layout">
  <DeviceTree
    title="设备树"
    items={equipmentOptions.map((item) => ({ id: item.id, name: item.name, code: item.code, healthStatus: item.healthStatus, online: item.status === 'RUNNING' }))}
    selectedId={id}
    onselect={(nextId) => navigate(`/equipments/${nextId}/health`)}
  />
  <div>
{#if loading && !snapshot}
  <LoadingState label="正在聚合健康快照与诊断报告…" rows={5} />
{:else if error && !snapshot}
  <div class="card"><ErrorState {error} title="健康数据加载失败" onretry={load} /></div>
{:else if snapshot}
  <div class="stat-grid" data-testid="health-summary">
    <div class="stat-card">
      <div class="stat-label">当前健康分</div>
      <div class="stat-value">{snapshot.score}</div>
      <div class="stat-foot">≥90 健康 · ≥70 亚健康 · ≥60 故障 · &lt;60 严重故障</div>
    </div>
    <div class="stat-card">
      <div class="stat-label">健康等级</div>
      <div class="stat-value"><span class="badge {levelClass}" style="font-size: var(--font-size-xs)">{healthStatusLabels[snapshot.level] || snapshot.level}</span></div>
      <div class="stat-foot">同类事件同日只扣一次</div>
    </div>
    <div class="stat-card">
      <div class="stat-label">近 {windowDays} 日净变化</div>
      <div class="stat-value" data-testid="health-deduction-total">{deductionTotal > 0 ? '+' : ''}{deductionTotal}</div>
      <div class="stat-foot">
        当前健康分 {report?.score ?? snapshot.score} ·
        <span data-testid="health-reconcile">{scoreReconciled ? '对账一致' : '存在未入明细调整'}</span>
        · {(report?.deductions || []).length} 条记录
      </div>
    </div>
    <div class="stat-card">
      <div class="stat-label">Top 故障</div>
      <div class="stat-value">{(report?.topFaults || []).length}</div>
      <div class="stat-foot">按置信度倒序，最多 3 条</div>
    </div>
  </div>

  <div class="health-counts" data-testid="health-event-counts">
    <div class="count-item"><span class="dot dot-red"></span>故障 <b>{eventCounts.FAULT}</b></div>
    <div class="count-item"><span class="dot dot-amber"></span>隐患 <b>{eventCounts.HAZARD}</b></div>
    <div class="count-item"><span class="dot dot-blue"></span>告警 <b>{eventCounts.ALARM}</b></div>
    <div class="count-item"><span class="dot dot-green"></span>已处理回补 <b>{eventCounts.REPAIR}</b></div>
    <div class="range-quick">
      {#each [7, 30, 90] as days (days)}
        <button type="button" class="btn btn-sm" class:btn-primary={windowDays === days} onclick={() => { windowDays = days; load() }}>{days} 日</button>
      {/each}
    </div>
  </div>

  <div class="detail-grid">
    <div class="detail-main">
      <TrendChart
        title="健康度趋势"
        subtitle="按时间顺序展示健康分变化"
        series={healthSeries}
        thresholds={healthThresholds}
        emptyTitle="暂无健康分变化"
        emptyHint="故障或隐患扣分、关闭回补后自动展示趋势。"
      />

      <section class="card">
        <header class="card-header">
          <div>
            <div class="card-title">健康分变化历史</div>
            <div class="card-subtle">按时间倒序分页展示</div>
          </div>
          <select class="select" style="width:130px" bind:value={size} onchange={() => { page = 1; loadHistory() }}>
            <option value={10}>10 条/页</option>
            <option value={20}>20 条/页</option>
            <option value={50}>50 条/页</option>
          </select>
        </header>
        {#if historyError}
          <div class="card-pad"><ErrorState error={historyError} title="健康历史加载失败" onretry={() => loadHistory()} /></div>
        {:else if history && history.items.length === 0}
          <EmptyState icon="♡" title="暂无健康分变化" description="故障/隐患扣分与工单关闭后的回补会记录在此。" />
        {:else if history}
          <div class="table-wrap">
            <table class="data-table" data-testid="health-history-table">
              <thead><tr><th>时间</th><th>原因</th><th>变化</th><th>变更前 → 变更后</th><th>说明</th></tr></thead>
              <tbody>
                {#each history.items as item (item.id)}
                  <tr>
                    <td class="cell-muted">{formatDateTime(item.createdAt)}</td>
                    <td>{item.reasonType || '—'}<div class="cell-muted">{item.reasonId || ''}</div></td>
                    <td><span class="badge {item.delta >= 0 ? 'badge-green' : 'badge-red'}">{item.delta >= 0 ? '+' : ''}{item.delta}</span></td>
                    <td>{item.scoreBefore} → <strong>{item.scoreAfter}</strong></td>
                    <td class="cell-muted">{item.note || '—'}</td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
          <Pagination page={history.page} size={history.size} total={history.total} onpage={changePage} />
        {/if}
      </section>
    </div>

    <div class="detail-side">
      <section class="card">
        <header class="card-header">
          <div class="card-title">近 {windowDays} 日扣分明细</div>
          <select class="select" style="width:100px" bind:value={windowDays} onchange={() => load()}>
            <option value={7}>7 日</option>
            <option value={30}>30 日</option>
            <option value={90}>90 日</option>
          </select>
        </header>
        <div class="card-pad">
          {#if !report?.deductions?.length}
            <div class="field-hint">窗口内没有扣分或回补记录。</div>
          {:else}
            <div class="table-wrap">
              <table class="data-table" data-testid="health-deduction-table">
                <thead><tr><th>时间</th><th>事件类型</th><th>等级</th><th>扣分</th><th>说明</th><th>关联ID</th></tr></thead>
                <tbody>
                  {#each report.deductions.slice(0, 10) as item, index (`${item.sourceType}-${item.sourceId || item.reasonId || item.ruleCode}-${index}`)}
                    <tr data-testid="health-deduction-row">
                      <td class="cell-muted">{formatDateTime(item.occurredAt)}</td>
                      <td><span class="badge {sourceTypeClass[item.sourceType] || 'badge-gray'}">{sourceTypeLabels[item.sourceType] || item.sourceType}</span></td>
                      <td class="cell-muted">{kindLabels[item.kind] || '—'}</td>
                      <td><span class="badge {item.delta >= 0 ? 'badge-green' : 'badge-red'}">{item.delta >= 0 ? '+' : ''}{item.delta}</span></td>
                      <td class="cell-muted">{item.reason || '系统自动判定'}{#if item.restored} · 已回补{/if}</td>
                      <td class="cell-mono cell-muted">{item.sourceId || item.reasonId || '—'}</td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
            {#if report.deductions.length > 10}
              <div class="field-hint">共 {report.deductions.length} 条，仅展示最近 10 条。</div>
            {/if}
          {/if}
        </div>
      </section>

      <section class="card">
        <header class="card-header"><div class="card-title">Top3 故障</div></header>
        <div class="card-pad">
          {#if !report?.topFaults?.length}
            <EmptyState icon="⚑" title="暂无故障" description="窗口内没有与该设备关联的故障记录。" />
          {:else}
            {#each report.topFaults as fault (fault.id)}
              <div class="health-row">
                <span>
                  <strong>{fault.faultName || fault.faultCode}</strong>
                  <div class="cell-muted">{fault.faultNo} · {faultStatusLabels[fault.status]}</div>
                </span>
                <span class="badge {severityClass(fault.severity)}">{severityDisplayLabel(fault.severity)}</span>
              </div>
            {/each}
          {/if}
        </div>
      </section>

      <section class="card">
        <header class="card-header"><div class="card-title">规则建议</div></header>
        <div class="card-pad">
          {#if !report?.recommendations?.length}
            <div class="field-hint">暂无建议。</div>
          {:else}
            <ol class="advice-suggestions">
              {#each report.recommendations as item, index (index)}<li><span class="advice-index">{index + 1}</span>{item}</li>{/each}
            </ol>
          {/if}
          {#if report?.disclaimer}<div class="timeline-note" style="margin-top:8px"><span>ⓘ</span><span>{report.disclaimer}</span></div>{/if}
        </div>
      </section>

      <section class="card">
        <header class="card-header"><div class="card-title">反馈修正</div></header>
        <div class="card-pad">
          <div class="field-hint">若评估结果与现场情况不符，请在「智能问答」或「诊断建议」中提交修正说明，由管理员在审核流程中处理；本页不提供直接改写入口，避免绕过审计。</div>
        </div>
      </section>
    </div>
  </div>

  {#if snapshot.deductions?.length}
    <section class="card" style="margin-top:14px">
      <header class="card-header"><div class="card-title">快照扣分明细</div><span class="card-subtle">当前健康快照</span></header>
      <div class="card-pad">
        <div class="health-row"><span class="health-label">最近计算</span><span>{formatDateTime(snapshot.lastCalculatedAt)}</span></div>
        <div class="health-row"><span class="health-label">同日去重</span><span>{snapshot.sameDayDedup ? '是' : '否'}</span></div>
        <div class="health-row"><span class="health-label">扣分合计</span><span>{snapshot.deductionTotal > 0 ? '+' : ''}{snapshot.deductionTotal} · 当前 {snapshot.score} · {snapshot.scoreReconciled ? '对账一致' : '存在未入明细调整'}</span></div>
        {#each snapshot.deductions.slice(0, 20) as item, index (`snapshot-${item.sourceType}-${item.sourceId || item.reasonId || item.ruleCode}-${index}`)}
          <div class="health-row">
            <span>
              <span class="badge {sourceTypeClass[item.sourceType] || 'badge-gray'}">{sourceTypeLabels[item.sourceType] || item.sourceType}</span>
              {item.reason || '系统自动判定'}
              <div class="cell-muted" style="font-size: var(--font-size-xs)">{kindLabels[item.kind] || item.kind}{#if item.restored} · 已回补{/if} · {item.sourceId || item.reasonId || '—'}</div>
            </span>
            <span class="badge {item.delta >= 0 ? 'badge-green' : 'badge-red'}">{item.delta >= 0 ? '+' : ''}{item.delta}</span>
          </div>
        {/each}
      </div>
    </section>
  {/if}
{:else}
  <div class="card">
    <EmptyState icon="♡" title="暂无健康数据" description="设备可能尚未建立健康快照。" />
  </div>
{/if}
  </div>
</div>
<style>
  .health-counts {
    display: flex; align-items: center; gap: 18px; flex-wrap: wrap;
    background: #fff; border: 1px solid #e8edf5; border-radius: 12px;
    padding: 12px 16px; margin-bottom: 14px;
  }
  .count-item { font-size: 13px; color: #475569; }
  .count-item b { color: #0f172a; font-size: 16px; margin-left: 4px; }
  .dot { width: 8px; height: 8px; border-radius: 50%; display: inline-block; margin-right: 4px; }
  .dot-red { background: #dc2626; } .dot-amber { background: #d97706; }
  .dot-blue { background: #2563eb; } .dot-green { background: #16a34a; }
  .range-quick { margin-left: auto; display: flex; gap: 6px; }
</style>
