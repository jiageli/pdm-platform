<script lang="ts">
  import { onMount } from 'svelte'
  import { isApiError } from '../api/client'
  import { getHealthHistory, getHealthReport, getHealthSnapshot } from '../api/p1'
  import type { HealthChange, HealthDeduction, HealthReport, HealthSnapshot, Page } from '../api/types'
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

  // 统一台账：Σdelta + 100 必须对账到 score（openapi HealthDeduction/HealthSnapshot）。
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

  onMount(load)

  function changePage(next: number): void {
    page = next
    void loadHistory()
  }

  function requestIdOf(err: unknown): string {
    return isApiError(err) ? err.requestId : ''
  }
</script>

<PageHeader
  title="设备健康度"
  subtitle={`设备 #${id} 当前快照、近 ${windowDays} 日扣分明细与 Top3 故障；健康诊断报告由规则聚合生成，不调用 LLM。`}
  eyebrow="业务闭环"
>
  <button type="button" class="btn btn-sm" onclick={() => navigate(`/equipments/${id}`)}>返回设备</button>
  {#if can('archive:read')}
    <button type="button" class="btn btn-sm" onclick={() => navigate(`/equipments/${id}/archive`)}>运行档案</button>
  {/if}
  <button type="button" class="btn btn-sm" onclick={load} disabled={loading}>刷新</button>
</PageHeader>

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
      <div class="stat-foot">同 dedupKey 同日只扣一次</div>
    </div>
    <div class="stat-card">
      <div class="stat-label">近 {windowDays} 日净变化</div>
      <div class="stat-value" data-testid="health-deduction-total">{deductionTotal > 0 ? '+' : ''}{deductionTotal}</div>
      <div class="stat-foot">
        Σdelta + 100 = {report?.score ?? snapshot.score} ·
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

  <div class="detail-grid">
    <div class="detail-main">
      <TrendChart
        title="健康度趋势"
        subtitle="来自 /health-history 分页记录（scoreAfter）；图表只展示当前页样本"
        series={healthSeries}
        emptyTitle="暂无健康分变化"
        emptyHint="故障/隐患扣分与关闭回补会写入 health_changes；至少 1 条记录后展示趋势。"
      />

      <section class="card">
        <header class="card-header">
          <div>
            <div class="card-title">健康分变化历史</div>
            <div class="card-subtle">分页查询 health_changes，不加载全量数据</div>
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
              <thead><tr><th>时间</th><th>原因</th><th>变化</th><th>before → after</th><th>说明</th></tr></thead>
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
            {#each report.deductions.slice(0, 10) as item, index (`${item.sourceType}-${item.sourceId || item.reasonId || item.ruleCode}-${index}`)}
              <div class="health-row" data-testid="health-deduction-row">
                <span>
                  <span class="badge {sourceTypeClass[item.sourceType] || 'badge-gray'}">{sourceTypeLabels[item.sourceType] || item.sourceType}</span>
                  {item.reason || item.ruleCode}
                  <div class="cell-muted" style="font-size: var(--font-size-xs)">{kindLabels[item.kind] || item.kind}{#if item.restored} · 已回补{/if} · {item.sourceId || item.reasonId || '—'}</div>
                </span>
                <span class="badge {item.delta >= 0 ? 'badge-green' : 'badge-red'}" data-testid="health-deduction-delta">{item.delta >= 0 ? '+' : ''}{item.delta}</span>
              </div>
              <div class="cell-muted" style="font-size: var(--font-size-xs);margin:-4px 0 6px">{formatDateTime(item.occurredAt)} · {item.ruleCode}</div>
            {/each}
            {#if report.deductions.length > 10}
              <div class="field-hint">共 {report.deductions.length} 条，仅展示最近 10 条；完整明细见 /health 与 /health-history。</div>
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
    </div>
  </div>

  {#if snapshot.deductions?.length}
    <section class="card" style="margin-top:14px">
      <header class="card-header"><div class="card-title">快照扣分明细</div><span class="card-subtle">来自 /health 快照</span></header>
      <div class="card-pad">
        <div class="health-row"><span class="health-label">最近计算</span><span>{formatDateTime(snapshot.lastCalculatedAt)}</span></div>
        <div class="health-row"><span class="health-label">同日去重</span><span>{snapshot.sameDayDedup ? '是' : '否'}</span></div>
        <div class="health-row"><span class="health-label">Σdelta + 100</span><span>{snapshot.deductionTotal > 0 ? '+' : ''}{snapshot.deductionTotal} + 100 = {snapshot.score} · {snapshot.scoreReconciled ? '对账一致' : '存在未入明细调整'}</span></div>
        {#each snapshot.deductions.slice(0, 20) as item, index (`snapshot-${item.sourceType}-${item.sourceId || item.reasonId || item.ruleCode}-${index}`)}
          <div class="health-row">
            <span>
              <span class="badge {sourceTypeClass[item.sourceType] || 'badge-gray'}">{sourceTypeLabels[item.sourceType] || item.sourceType}</span>
              {item.reason || item.ruleCode}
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
    <EmptyState icon="♡" title="暂无健康数据" description="设备可能尚未建立健康快照。">
      {#if historyError && requestIdOf(historyError)}<span class="cell-muted">requestId: {requestIdOf(historyError)}</span>{/if}
    </EmptyState>
  </div>
{/if}
